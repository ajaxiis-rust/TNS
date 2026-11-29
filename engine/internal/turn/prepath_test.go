package turn

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tns65/internal/book"
	"tns65/internal/testkit"
)

// writeLexicon создаёт во временном каталоге лексикон языкового пакета формата
// T-01-08: lexicon_intents.jsonl и detectors_mood.json.
func writeLexicon(t *testing.T, dir string) {
	t.Helper()
	intents := "{\"intent\":\"перемещение\",\"lemmas\":[\"идти\",\"ехать\",\"плыть\"],\"verbs\":[\"идти\",\"двигаться\"]}\n" +
		"{\"intent\":\"речь\",\"lemmas\":[\"говорить\",\"сказать\"],\"verbs\":[\"говорить\",\"спросить\"]}\n"
	if err := os.WriteFile(filepath.Join(dir, "lexicon_intents.jsonl"), []byte(intents), 0o644); err != nil {
		t.Fatal(err)
	}
	mood := "{\"mood\":\"тревога\",\"lemmas\":[\"бояться\",\"страх\",\"опасность\"]}\n"
	if err := os.WriteFile(filepath.Join(dir, "detectors_mood.json"), []byte(mood), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestPrepath(t *testing.T) {
	p, _ := newTestPipeline(t)

	lexDir := t.TempDir()
	writeLexicon(t, lexDir)
	lex, err := LoadLexicon(lexDir)
	if err != nil {
		t.Fatalf("LoadLexicon: %v", err)
	}

	roster := Roster{
		NPCs: []NPC{
			{ID: 1, Name: "Иван", NameActive: "Ивана", NamePassive: "Иваном", Role: "кузнец", Group: "ремесленник"},
			{ID: 2, Name: "Судьба", Role: "судьба", Deity: true},
		},
		Places: []Place{{ID: 10, Name: "город"}},
	}

	embed := testkit.NewFakeEmbed()
	slot := testkit.NewFakeSlot()

	st := &TurnState{
		Input: TurnInput{SessionID: 1, PlayerText: "Иду в город к Ивану."},
		Cut: Cut{
			Segments: []Segment{{Text: "Иду в город к Ивану", Lemmas: []string{"идти", "город", "иван"}}},
		},
		Embedder: embed,
	}

	stage := &prepathStage{db: p.DB, lexicon: lex, binder: NewSlotBinder(roster)}
	if err := stage.Run(context.Background(), st); err != nil {
		t.Fatalf("prepath: %v", err)
	}

	// Гипотеза намерения взята из лексикона без LLM.
	if st.Prepath.Intent.Name != "перемещение" {
		t.Fatalf("намерение = %q, want перемещение", st.Prepath.Intent.Name)
	}
	if st.Prepath.Intent.Quote != "идти" {
		t.Fatalf("цитата намерения = %q, want идти", st.Prepath.Intent.Quote)
	}

	// Для реплики с именем и топонимом подготовлены привязки в памяти хода.
	if !hasBinding(st.Bindings, TokenNPCName) {
		t.Fatalf("нет привязки %s: %+v", TokenNPCName, st.Bindings)
	}
	if !hasBinding(st.Bindings, TokenPlace) {
		t.Fatalf("нет привязки %s: %+v", TokenPlace, st.Bindings)
	}

	// Промпт Ткача не содержит токенов-заменителей.
	if strings.Contains(st.Prepath.Prompt, "[") || strings.Contains(st.Prepath.Prompt, "]") {
		t.Fatalf("промпт содержит токен-заменитель: %q", st.Prepath.Prompt)
	}

	// Предвыбор завершился без внешних вызовов: ни слота генерации, ни эмбеддера.
	if slot.Calls() != 0 {
		t.Fatalf("вызовов слота генерации = %d, want 0", slot.Calls())
	}
	if embed.Calls() != 0 {
		t.Fatalf("вызовов эмбеддера в предпути = %d, want 0", embed.Calls())
	}
}

// TestPrepathBindsHeroPlace — имя места героя из places закрывает [PLACE], даже
// если игрок место не называл: промпт Ткача не теряет место («входишь в .»).
func TestPrepathBindsHeroPlace(t *testing.T) {
	p, path := newPositionPipeline(t)
	seedPlaces(t, path, []placeCoord{{X: 0, Y: 0}})
	insertHeroPosition(t, p, 1, 0, 0)

	lex := stopCraneLexicon(t)
	roster := Roster{NPCs: []NPC{{ID: 1, Name: "Иван", Role: "кузнец"}}}
	stage := &prepathStage{db: p.DB, lexicon: lex, binder: NewSlotBinder(roster)}
	st := &TurnState{
		Input: TurnInput{SessionID: 1, PlayerText: "Иду."},
		Cut: Cut{
			Segments: []Segment{{Text: "Иду", Lemmas: []string{"идти"}}},
		},
	}
	if err := stage.Run(context.Background(), st); err != nil {
		t.Fatalf("prepath: %v", err)
	}

	if st.Prepath.Frame.HeroPlaceName != "место0" {
		t.Fatalf("имя места героя = %q, want место0", st.Prepath.Frame.HeroPlaceName)
	}
	if !strings.Contains(st.Prepath.Prompt, "входишь в место0") {
		t.Fatalf("промпт без имени места героя: %q", st.Prepath.Prompt)
	}
	if strings.Contains(st.Prepath.Prompt, "входишь в .") {
		t.Fatalf("в промпте пустое место: %q", st.Prepath.Prompt)
	}
	place := findBinding(st.Bindings, TokenPlace)
	if place == nil || place.PlaceID != 1 || place.Value != "место0" {
		t.Fatalf("привязка %s = %+v, want место0/place_id=1", TokenPlace, place)
	}
}

func TestSlotBinder(t *testing.T) {
	roster := Roster{
		NPCs: []NPC{
			{ID: 1, Name: "Иван", NameActive: "Ивана", NamePassive: "Иваном", Role: "кузнец", Group: "ремесленник"},
			{ID: 2, Name: "Судьба", Role: "судьба", Deity: true},
		},
		Places: []Place{{ID: 10, Name: "город"}},
	}
	b := NewSlotBinder(roster)

	mentions := b.DetectMentions("Иван пришёл в город")
	template := "[NPCname] кланяется. [NPCroleDeity] молчит."

	res, bindings := b.Bind(template, mentions, 0, 1)
	if strings.Contains(res, "[") || strings.Contains(res, "]") {
		t.Fatalf("закрытый текст содержит токен: %q", res)
	}

	// [NPCroleDeity] привязан к влиятельной сущности, не к смертному.
	deity := findBinding(bindings, TokenNPCRoleDeity)
	if deity == nil {
		t.Fatalf("нет привязки %s: %+v", TokenNPCRoleDeity, bindings)
	}
	if deity.CharacterID != 2 {
		t.Fatalf("%s привязан к character_id=%d, want 2 (не смертный)", TokenNPCRoleDeity, deity.CharacterID)
	}
	if deity.CharacterID == 1 {
		t.Fatalf("%s привязан к смертному Ивану", TokenNPCRoleDeity)
	}

	// Одинаковый токен в двух арках одной главы даёт две разные привязки.
	_, arcOne := b.Bind("[NPCname] здесь.", mentions, 1, 1)
	_, arcTwo := b.Bind("[NPCname] здесь.", mentions, 2, 1)
	n1 := findBinding(arcOne, TokenNPCName)
	n2 := findBinding(arcTwo, TokenNPCName)
	if n1 == nil || n2 == nil {
		t.Fatalf("нет привязки %s в арках: %+v / %+v", TokenNPCName, arcOne, arcTwo)
	}
	if n1.ID == n2.ID {
		t.Fatalf("одинаковый токен в двух арках дал один номер привязки: %d", n1.ID)
	}
}

func hasBinding(bindings []Binding, token string) bool {
	return findBinding(bindings, token) != nil
}

func findBinding(bindings []Binding, token string) *Binding {
	for i := range bindings {
		if bindings[i].Token == token {
			return &bindings[i]
		}
	}
	return nil
}

// TestChapterClosesOnSleepAfterCommit — D-019: предпуть только распознаёт сон,
// даёт короткий ответ и пропускает исполнение; глава закрывается на коммите
// после записи закрывающего хода.
func TestChapterClosesOnSleepAfterCommit(t *testing.T) {
	p, _ := newTestPipeline(t)
	ch, err := book.OpenChapter(p.DB, 1, "2026-10-27T08:00:00Z")
	if err != nil {
		t.Fatalf("OpenChapter: %v", err)
	}
	lex := loadRealLexicon(t)

	st := &TurnState{
		Input:      TurnInput{SessionID: ch.SessionID, PlayerText: "Мы легли спать"},
		StartedAt:  time.Date(2026, 10, 27, 22, 0, 0, 0, time.UTC),
		Lemmatizer: wordLemmatizer{},
	}
	if err := (&prepathStage{db: p.DB, lexicon: lex}).Run(context.Background(), st); err != nil {
		t.Fatalf("prepath: %v", err)
	}
	if !st.ChapterClosed {
		t.Fatal("сон не распознан")
	}
	if st.Reply != chapterSleepReply {
		t.Fatalf("ответ = %q, want %q", st.Reply, chapterSleepReply)
	}
	// Предпуть — только чтение: глава открыта, ходов ещё нет.
	if got := chapterStatus(t, p, ch.ID); got != string(book.StatusOpen) {
		t.Fatalf("статус главы после предпути = %q, want open", got)
	}
	if n := tableCount(t, p, "turns"); n != 0 {
		t.Fatalf("turns после предпути = %d, want 0", n)
	}
	if n := tableCount(t, p, "workshop_queue"); n != 0 {
		t.Fatalf("очередь мастерской после предпути = %d, want 0", n)
	}

	// Политика Confirm: закрывающее намерение форсируется подтверждённым, даже
	// когда словарный голос не набрал порог (у хода нет резки).
	if err := (&confirmStage{Config: DefaultConfirmConfig()}).Run(context.Background(), st); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	if !st.Confirm.Confirmed() {
		t.Fatalf("закрывающий ход не подтверждён: %+v", st.Confirm)
	}

	// Исполнение пути не перетирает короткий ответ.
	if err := (&executeStage{}).Run(context.Background(), st); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if st.Reply != chapterSleepReply {
		t.Fatalf("execute перетёр ответ: %q", st.Reply)
	}

	// Коммит пишет закрывающий ход и только затем закрывает главу.
	if err := (&commitStage{db: p.DB}).Run(context.Background(), st); err != nil {
		t.Fatalf("commit: %v", err)
	}
	var player, reply string
	if err := p.DB.QueryRow(
		`SELECT player_text, reply_text FROM turns WHERE session_id = ?`, ch.SessionID).
		Scan(&player, &reply); err != nil {
		t.Fatalf("SELECT turns: %v", err)
	}
	if player != "Мы легли спать" || reply != chapterSleepReply {
		t.Fatalf("журнал закрывающего хода = (%q, %q)", player, reply)
	}
	if got := chapterStatus(t, p, ch.ID); got != string(book.StatusClosed) {
		t.Fatalf("статус главы после коммита = %q, want closed", got)
	}
	var ended int
	if err := p.DB.QueryRow(`SELECT ended_at IS NOT NULL FROM sessions WHERE id = ?`, ch.SessionID).
		Scan(&ended); err != nil {
		t.Fatalf("SELECT sessions.ended_at: %v", err)
	}
	if ended == 0 {
		t.Fatal("сессия закрывающего хода не закрыта")
	}
	var edits int
	if err := p.DB.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE kind = 'edit'`).Scan(&edits); err != nil {
		t.Fatalf("COUNT(workshop_queue edit): %v", err)
	}
	if edits != 1 {
		t.Fatalf("заказов редактуры = %d, want 1", edits)
	}
}

// chapterStatus читает статус главы.
func chapterStatus(t *testing.T, p *Pipeline, chapterID int64) string {
	t.Helper()
	var status string
	if err := p.DB.QueryRow(`SELECT status FROM book_chapters WHERE id = ?`, chapterID).Scan(&status); err != nil {
		t.Fatalf("SELECT book_chapters.status: %v", err)
	}
	return status
}

// TestPrepathVerdicts — D-050: детекторы издёвки и флирта спрашиваются в живом
// предпути и сохраняются в состоянии хода.
func TestPrepathVerdicts(t *testing.T) {
	p, _ := newTestPipeline(t)
	lex := loadRealLexicon(t)

	cases := []struct {
		name      string
		text      string
		sarcastic bool
		flirt     bool
	}{
		{"сарказм", "Ну да, конечно, гениально.", true, false},
		{"флирт", "Ты такая горячая сегодня.", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := &TurnState{Input: TurnInput{SessionID: 1, PlayerText: tc.text}}
			if err := (&prepathStage{db: p.DB, lexicon: lex}).Run(context.Background(), st); err != nil {
				t.Fatalf("prepath: %v", err)
			}
			if st.Prepath.Sarcasm.Sarcastic != tc.sarcastic {
				t.Fatalf("сарказм %q = %+v, want %v", tc.text, st.Prepath.Sarcasm, tc.sarcastic)
			}
			if st.Prepath.Flirt.Flirt != tc.flirt {
				t.Fatalf("флирт %q = %+v, want %v", tc.text, st.Prepath.Flirt, tc.flirt)
			}
		})
	}
}

// loadRealLexicon читает лексикон языкового пакета ru из корня движка.
func loadRealLexicon(t *testing.T) *Lexicon {
	t.Helper()
	lex, err := LoadLexicon(filepath.Join("..", "..", "packs", "ru"))
	if err != nil {
		t.Fatalf("LoadLexicon(packs/ru): %v", err)
	}
	return lex
}

// TestPrepathLexiconFromPackDir — лексикон предпути берётся из st.PackDir:
// каталог пакета из конфигурации даёт намерение, пустой каталог — деградация
// без ошибки и без лексикона.
func TestPrepathLexiconFromPackDir(t *testing.T) {
	t.Run("каталог из состояния даёт намерение", func(t *testing.T) {
		dir := t.TempDir()
		writeLexicon(t, dir)
		st := &TurnState{
			Input:   TurnInput{PlayerText: "Иду в город."},
			Cut:     Cut{Segments: []Segment{{Lemmas: []string{"идти", "город"}}}},
			PackDir: dir,
		}
		if err := (&prepathStage{}).Run(context.Background(), st); err != nil {
			t.Fatalf("prepath: %v", err)
		}
		if !st.Prepath.LexiconLoaded {
			t.Fatal("LexiconLoaded = false, want лексикон из st.PackDir")
		}
		if st.Prepath.Intent.Name != "перемещение" {
			t.Fatalf("намерение = %q, want перемещение", st.Prepath.Intent.Name)
		}
	})

	t.Run("пустой каталог — деградация без ошибки", func(t *testing.T) {
		st := &TurnState{
			Input: TurnInput{PlayerText: "Иду в город."},
			Cut:   Cut{Segments: []Segment{{Lemmas: []string{"идти", "город"}}}},
		}
		if err := (&prepathStage{}).Run(context.Background(), st); err != nil {
			t.Fatalf("prepath: %v", err)
		}
		if st.Prepath.LexiconLoaded {
			t.Fatal("LexiconLoaded = true, want деградацию без лексикона")
		}
		if st.Prepath.Intent.Name != "" {
			t.Fatalf("намерение = %q, want пусто", st.Prepath.Intent.Name)
		}
	})
}
