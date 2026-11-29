package turn

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"tns65/internal/db"
	"tns65/internal/models"
	"tns65/internal/sediment"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

// gatedSlot — слот Ткача, чьи чанки отдаются только по команде теста: сигналом
// started помечается начало генерации, сам поток остаётся открытым до close(ch).
type gatedSlot struct {
	started chan struct{}
	ch      chan string
}

func (s *gatedSlot) Stream(_ context.Context, _ string) (<-chan string, error) {
	close(s.started)
	return s.ch, nil
}

func TestStream(t *testing.T) {
	t.Run("подкладка приходит до завершения генерации Ткача", func(t *testing.T) {
		clk := testkit.NewClock()
		slot := &gatedSlot{started: make(chan struct{}), ch: make(chan string)}
		st := &TurnState{Prepath: Prepath{Prompt: "Иван смотрит, как ты входишь в город. Судьба молчит."}}

		portions := streamScene(context.Background(), st, slot, "промпт", clk, nil)

		// Первые порции — мгновенная подкладка, без единого чанка Ткача.
		var underlays []Portion
		for i, n := 0, len(underlayPortions(st)); i < n; i++ {
			p := <-portions
			if p.Kind != portionUnderlay {
				t.Fatalf("порция %d = %q, ожидалась подкладка", i, p.Kind)
			}
			if strings.TrimSpace(p.Text) == "" {
				t.Fatalf("подкладка %d пуста", i)
			}
			underlays = append(underlays, p)
		}

		// Ткач начал генерацию (Stream гарантированно вызван после подкладки), но ни
		// одного живого фрагмента ещё не отдал.
		<-slot.started
		select {
		case p := <-portions:
			if p.Kind == portionWeaver {
				t.Fatal("порция Ткача пришла до завершения генерации")
			}
		default:
		}

		// Завершаем генерацию: живой фрагмент доставляется следом за подкладкой.
		slot.ch <- "Он шагает навстречу."
		close(slot.ch)

		var weaver []Portion
		for p := range portions {
			if p.Kind == portionWeaver {
				weaver = append(weaver, p)
			}
		}
		if len(weaver) != 1 {
			t.Fatalf("живых порций Ткача = %d, ожидалась 1", len(weaver))
		}
		if weaver[0].Text != "Он шагает навстречу." {
			t.Fatalf("живой фрагмент = %q", weaver[0].Text)
		}
		if weaver[0].Degraded {
			t.Fatalf("успешная генерация ошибочно помечена деградацией")
		}
		if len(underlays) == 0 {
			t.Fatalf("подкладка не доставлена")
		}
	})

	t.Run("игрок получает читаемый поток", func(t *testing.T) {
		clk := testkit.NewClock()
		ch := make(chan string, 2)
		ch <- "Он смотрит "
		ch <- "в твою сторону."
		close(ch)
		slot := &fakeProseSlot{ch: ch}
		st := &TurnState{Prepath: Prepath{Prompt: "Иван смотрит, как ты входишь в город. Судьба молчит."}}

		var parts []string
		for p := range streamScene(context.Background(), st, slot, "промпт", clk, nil) {
			parts = append(parts, p.Text)
		}
		reply := strings.Join(parts, "")
		if strings.TrimSpace(reply) == "" {
			t.Fatal("поток пуст")
		}
		if strings.Contains(reply, "[") && strings.Contains(reply, "]") {
			t.Fatalf("поток содержит токен-заменитель: %q", reply)
		}
		if !strings.Contains(reply, "Иван смотрит") {
			t.Fatalf("в потоке нет описания подкладки: %q", reply)
		}
		if !strings.Contains(reply, "Он смотрит в твою сторону.") {
			t.Fatalf("в потоке нет живого фрагмента Ткача: %q", reply)
		}
	})

	t.Run("невошедшая ветка не пишется в scenes и уходит заказом sediment", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		lex := stopCraneLexicon(t)
		cfg := DefaultConfirmConfig()
		roster := Roster{
			NPCs: []NPC{
				{ID: 1, Name: "Иван", Role: "кузнец", Group: "ремесленник"},
				{ID: 2, Name: "Судьба", Role: "судьба", Deity: true},
			},
			Places: []Place{{ID: 10, Name: "город"}},
		}
		ch := make(chan string, 1)
		ch <- "Он шагает навстречу."
		close(ch)
		slot := &fakeProseSlot{ch: ch}

		stages := []Stage{
			&cutStage{logger: p.Logger},
			&prepathStage{db: p.DB, lexicon: lex, binder: NewSlotBinder(roster)},
			&confirmStage{Config: cfg},
			&selectStage{weaver: slot},
			&executeStage{weaver: slot},
			&safetyStage{},
			&commitStage{db: p.DB},
		}

		st := &TurnState{
			Input:      TurnInput{SessionID: 42, PlayerText: "идти ехать плыть бежать Иван в город", At: time.Now()},
			Embedder:   constEmbed{},
			Lemmatizer: wordLemmatizer{},
		}
		for _, s := range stages {
			if err := s.Run(context.Background(), st); err != nil {
				t.Fatalf("%s: %v", s.Name(), err)
			}
		}

		// Невошедшая (неподтверждённая) ветка в scenes не пишется: только одна
		// сцена выбранного хода.
		if n := tableCount(t, p, "scenes"); n != 1 {
			t.Fatalf("строк в scenes = %d, ожидалась 1 (кандидат не пишется)", n)
		}

		// После закрытия сцены в workshop_queue стоит ровно один заказ sediment.
		var n int
		if err := p.DB.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE kind = ?`, string(workshop.KindSediment)).Scan(&n); err != nil {
			t.Fatalf("COUNT(workshop_queue sediment): %v", err)
		}
		if n != 1 {
			t.Fatalf("заказов sediment = %d, ожидался 1", n)
		}

		var kind, payload string
		var priority int
		if err := p.DB.QueryRow(`SELECT kind, priority, payload_json FROM workshop_queue WHERE kind = ?`, string(workshop.KindSediment)).Scan(&kind, &priority, &payload); err != nil {
			t.Fatalf("workshop_queue sediment query: %v", err)
		}
		if priority != 50 {
			t.Fatalf("приоритет заказа sediment = %d, ожидался 50", priority)
		}

		// Payload — ссылка на сцену-кандидата: ветка, не вошедшая в ход.
		var c SedimentCandidate
		if err := json.Unmarshal([]byte(payload), &c); err != nil {
			t.Fatalf("payload заказа sediment не JSON: %v", err)
		}
		if c.TurnID == 0 {
			t.Fatalf("payload без turn_id: %s", payload)
		}
		if c.SessionID != st.Input.SessionID {
			t.Fatalf("session_id кандидата = %d, ожидался %d", c.SessionID, st.Input.SessionID)
		}
		if c.Kind != BranchBank {
			t.Fatalf("вид кандидата = %q, ожидался %q", c.Kind, BranchBank)
		}
		// Кандидат несёт теги сцены из разбора хода (D-080): без них запись
		// банка после переплавки не выберется Челноком.
		if !slices.Contains(c.Tags, "перемещение") {
			t.Fatalf("теги кандидата = %v, ожидалось намерение перемещение", c.Tags)
		}
	})
}

// TestStreamOnChunk — доставка по ходу (D-061): каждый чанк слота уходит в
// колбэк до накопления; nil-колбэк оставляет ответ прежним.
func TestStreamOnChunk(t *testing.T) {
	clk := testkit.NewClock()
	chunks := []string{"Он смотрит ", "в твою сторону."}
	newSlot := func() *fakeProseSlot {
		ch := make(chan string, len(chunks))
		for _, c := range chunks {
			ch <- c
		}
		close(ch)
		return &fakeProseSlot{ch: ch}
	}

	var got []string
	reply, degraded := streamWeaver(context.Background(), newSlot(), "промпт", clk, fallbackReply,
		func(text string) { got = append(got, text) })
	if degraded {
		t.Fatalf("успешная генерация помечена деградацией")
	}
	if want := strings.Join(chunks, ""); reply != want {
		t.Fatalf("ответ = %q, want %q", reply, want)
	}
	if !slices.Equal(got, chunks) {
		t.Fatalf("колбэк получил чанки %v, want %v", got, chunks)
	}

	// nil-колбэк: собирается тот же ответ, доставки нет.
	plain, plainDegraded := streamWeaver(context.Background(), newSlot(), "промпт", clk, fallbackReply, nil)
	if plain != reply || plainDegraded != degraded {
		t.Fatalf("без колбэка ответ = %q/%v, want %q/%v", plain, plainDegraded, reply, degraded)
	}
}

// TestStreamSceneOnChunk — streamScene зовёт колбэк только на живых чанках
// Ткача: подкладка в него не попадает.
func TestStreamSceneOnChunk(t *testing.T) {
	clk := testkit.NewClock()
	chunks := []string{"Иван кивает. ", "Дорога зовёт."}
	ch := make(chan string, len(chunks))
	for _, c := range chunks {
		ch <- c
	}
	close(ch)
	slot := &fakeProseSlot{ch: ch}
	st := &TurnState{Prepath: Prepath{Prompt: "Иван смотрит на тебя у ворот. Судьба молчит."}}

	var got []string
	for range streamScene(context.Background(), st, slot, "промпт", clk,
		func(text string) { got = append(got, text) }) {
	}
	if !slices.Equal(got, chunks) {
		t.Fatalf("колбэк получил чанки %v, want %v", got, chunks)
	}
}

// passSedimentCensor — Цензор оседания в тесте живой цепочки: пропускает текст.
type passSedimentCensor struct{}

func (passSedimentCensor) Check(string) (bool, []string) { return true, nil }

// TestSedimentCandidateTagsReachBank — живой путь D-080: продюсер хода кладёт
// теги сцены в кандидата, заказ оседания несёт их в payload, мастерская
// переплавляет осевшее в bank_pool с непустыми тегами.
func TestSedimentCandidateTagsReachBank(t *testing.T) {
	p, logPath := newTestPipeline(t)
	lex := stopCraneLexicon(t)
	cfg := DefaultConfirmConfig()
	roster := Roster{
		NPCs: []NPC{
			{ID: 1, Name: "Иван", Role: "кузнец", Group: "ремесленник"},
			{ID: 2, Name: "Судьба", Role: "судьба", Deity: true},
		},
		Places: []Place{{ID: 10, Name: "город"}},
	}
	ch := make(chan string, 1)
	ch <- "Он шагает навстречу."
	close(ch)
	slot := &fakeProseSlot{ch: ch}

	stages := []Stage{
		&cutStage{logger: p.Logger},
		&prepathStage{db: p.DB, lexicon: lex, binder: NewSlotBinder(roster)},
		&confirmStage{Config: cfg},
		&selectStage{weaver: slot},
		&executeStage{weaver: slot},
		&safetyStage{},
		&commitStage{db: p.DB},
	}
	// Очередь оседания ссылается на сцену по turn_id: номер хода в памяти
	// выравнивается с id будущей строки turns свежей базы.
	var dbTurnID int64
	if err := p.DB.QueryRow(`SELECT COALESCE(MAX(id), 0) + 1 FROM turns`).Scan(&dbTurnID); err != nil {
		t.Fatalf("номер хода: %v", err)
	}
	st := &TurnState{
		TurnID:     dbTurnID,
		Input:      TurnInput{SessionID: 7, PlayerText: "идти ехать плыть бежать Иван в город", At: time.Now()},
		Embedder:   constEmbed{},
		Lemmatizer: wordLemmatizer{},
	}
	for _, s := range stages {
		if err := s.Run(context.Background(), st); err != nil {
			t.Fatalf("%s: %v", s.Name(), err)
		}
	}

	var orderID int64
	var payload string
	if err := p.DB.QueryRow(`SELECT id, payload_json FROM workshop_queue WHERE kind = ? ORDER BY id DESC LIMIT 1`,
		string(workshop.KindSediment)).Scan(&orderID, &payload); err != nil {
		t.Fatalf("заказ оседания: %v", err)
	}
	var c SedimentCandidate
	if err := json.Unmarshal([]byte(payload), &c); err != nil {
		t.Fatalf("payload заказа sediment не JSON: %v", err)
	}
	if !slices.Contains(c.Tags, "перемещение") {
		t.Fatalf("теги кандидата = %v, ожидалось намерение перемещение", c.Tags)
	}

	// Сцену закрывает глава: оседание берёт только закрытую сцену.
	if _, err := p.DB.Exec("scenes", `UPDATE scenes SET status = 'closed'`); err != nil {
		t.Fatalf("закрытие сцены: %v", err)
	}

	litPath := filepath.Join(filepath.Dir(logPath), "literary.db")
	raw, err := db.OpenWriter(litPath)
	if err != nil {
		t.Fatalf("OpenWriter(literary): %v", err)
	}
	if err := db.Migrate(raw, "literary", "shared"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate(literary): %v", err)
	}
	_ = raw.Close()
	lit, err := db.OpenWriterAs(litPath, db.DBLiterary, db.WriterSediment, p.Logger)
	if err != nil {
		t.Fatalf("OpenWriterAs(literary): %v", err)
	}
	defer lit.Close()

	fakeSlot := testkit.NewFakeSlot()
	fakeSlot.SetResponse("autocritic", `{"verdict":"clean"}`)
	pipeline := sediment.NewPipeline(testkit.NewFakeEmbed(), fakeSlot, passSedimentCensor{}, p.Logger, nil)
	o := &workshop.Order{ID: orderID, Kind: workshop.KindSediment, Payload: payload}
	if _, err := workshop.RunSedimentOrder(context.Background(), p.DB, lit, pipeline, o, p.Logger); err != nil {
		t.Fatalf("RunSedimentOrder: %v", err)
	}

	var tags string
	if err := lit.QueryRow(`SELECT tags FROM bank_pool`).Scan(&tags); err != nil {
		t.Fatalf("SELECT bank_pool.tags: %v", err)
	}
	if tags == "" {
		t.Fatal("bank_pool.tags пуст: теги сцены не дошли до переплавки")
	}
	if !strings.Contains(tags, "перемещение") {
		t.Fatalf("bank_pool.tags = %q, ожидалось намерение перемещение", tags)
	}
}

// metaProseSlot — подставной слот с метаданными журнала вызовов (FIX-4).
type metaProseSlot struct {
	fakeProseSlot
	provider string
	limit    string
}

func (s *metaProseSlot) ProviderName() string   { return s.provider }
func (s *metaProseSlot) LimitRemaining() string { return s.limit }

// TestWeaverCallJournal — «Проверка» FIX-4: вызов слота Ткача пишется в журнал
// вызовов с ролью, провайдером, временем, длительностью, ошибкой и остатком
// лимита из ответа провайдера.
func TestWeaverCallJournal(t *testing.T) {
	journalPath := filepath.Join(t.TempDir(), "usage.jsonl")
	old := models.CallJournalPath
	models.CallJournalPath = journalPath
	t.Cleanup(func() { models.CallJournalPath = old })

	ch := make(chan string, 1)
	ch <- "Он шагает навстречу."
	close(ch)
	slot := &metaProseSlot{
		fakeProseSlot: fakeProseSlot{ch: ch},
		provider:      "deepseek",
		limit:         "17",
	}
	stage := &executeStage{weaver: slot}
	st := &TurnState{Path: pathWeaver, Prepath: Prepath{Prompt: "Иван смотрит"}}
	if _, degraded := stage.weaverReply(context.Background(), st); degraded {
		t.Fatal("живой ответ слота помечен деградацией")
	}

	calls := models.ReadCalls(journalPath)
	if len(calls) != 1 {
		t.Fatalf("записей журнала = %d, want 1", len(calls))
	}
	rec := calls[0]
	if rec.Role != roleWeaver || rec.Provider != "deepseek" || rec.Calls != 1 {
		t.Fatalf("запись вызова = %+v", rec)
	}
	if rec.Error != "" {
		t.Fatalf("успешный вызов помечен ошибкой: %+v", rec)
	}
	if rec.LimitRemaining != "17" {
		t.Fatalf("остаток лимита = %q, want 17", rec.LimitRemaining)
	}
	if _, err := time.Parse(time.RFC3339, rec.TS); err != nil {
		t.Fatalf("время вызова %q не RFC3339: %v", rec.TS, err)
	}

	// Отказ слота — запись с ошибкой.
	bad := &metaProseSlot{
		fakeProseSlot: fakeProseSlot{err: errors.New("отказ")},
		provider:      "deepseek",
	}
	if _, degraded := (&executeStage{weaver: bad}).weaverReply(context.Background(), st); !degraded {
		t.Fatal("отказ слота не помечен деградацией")
	}
	calls = models.ReadCalls(journalPath)
	if len(calls) != 2 || calls[1].Error == "" {
		t.Fatalf("запись отказа = %+v", calls)
	}
}
