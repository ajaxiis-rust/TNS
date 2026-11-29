package turn

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tns65/internal/cast"
	"tns65/internal/db"
	"tns65/internal/journal"
)

func TestTroupe(t *testing.T) {
	t.Run("новый NPC появляется без предыстории", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		tr := NewTroupe(p.DB)

		cardJSON, err := json.Marshal(card{
			Archetype:  "Trickster",
			Voice:      "скрипучий",
			Appearance: "низкий, коренастый",
		})
		if err != nil {
			t.Fatalf("marshal card: %v", err)
		}
		if _, err := p.DB.Exec("characters",
			`INSERT INTO characters (id, name, psychotype, estate, card_json) VALUES (3, '', 'ENTJ', 'купец', ?)`,
			string(cardJSON)); err != nil {
			t.Fatalf("insert characters: %v", err)
		}

		npc, err := tr.Spawn(3)
		if err != nil {
			t.Fatalf("Spawn: %v", err)
		}
		// Архетип, голос и внешность пришли из карточки; предыстории нет.
		if npc.Role != "Trickster" {
			t.Fatalf("архетип = %q, want Trickster", npc.Role)
		}
		if npc.Group != "низкий, коренастый" {
			t.Fatalf("внешность = %q, want %q", npc.Group, "низкий, коренастый")
		}
		if !containsTag(npc.Tags, "скрипучий") {
			t.Fatalf("в тегах нет голоса: %v", npc.Tags)
		}
		if npc.Backstory != "" {
			t.Fatalf("предыстория при первом появлении = %q, want пусто", npc.Backstory)
		}
	})

	t.Run("после встречи в memory_topics есть запись памяти реакций", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		tr := NewTroupe(p.DB)

		if err := tr.RecordMeeting(5, ReactionFed); err != nil {
			t.Fatalf("RecordMeeting: %v", err)
		}

		var n int
		if err := p.DB.QueryRow(`SELECT COUNT(*) FROM memory_topics WHERE character_id = 5`).Scan(&n); err != nil {
			t.Fatalf("COUNT(memory_topics): %v", err)
		}
		if n != 1 {
			t.Fatalf("записей памяти реакций = %d, want 1", n)
		}

		var theme string
		var weight float64
		if err := p.DB.QueryRow(`SELECT theme, weight FROM memory_topics WHERE character_id = 5`).
			Scan(&theme, &weight); err != nil {
			t.Fatalf("memory_topics query: %v", err)
		}
		if theme != ReactionFed {
			t.Fatalf("тема реакции = %q, want %q", theme, ReactionFed)
		}
		if weight != 1 {
			t.Fatalf("вес реакции = %v, want 1", weight)
		}
	})

	t.Run("при планировании нового элемента сначала проверен реестр ружей", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		tr := NewTroupe(p.DB)

		// Показанное ружьё зарегистрировано, но не заряжено.
		if err := tr.RegisterGun(gun{CharacterID: 7, Label: "крючок"}, 3); err != nil {
			t.Fatalf("RegisterGun: %v", err)
		}
		var day int64
		if err := p.DB.QueryRow(`SELECT day FROM events WHERE kind = ?`, gunKind).Scan(&day); err != nil {
			t.Fatalf("day ружья: %v", err)
		}
		if day != 3 {
			t.Fatalf("день ружья = %d, want 3", day)
		}

		// Планирование нового элемента сначала находит незаряженное ружьё и не
		// вводит новый элемент.
		g, err := tr.NextElement("", 3)
		if err != nil {
			t.Fatalf("NextElement: %v", err)
		}
		if g.CharacterID != 7 {
			t.Fatalf("планирование вернуло character_id=%d, want 7 (незаряженное ружьё)", g.CharacterID)
		}
		if g.Label != "крючок" {
			t.Fatalf("планирование вернуло label=%q, want %q", g.Label, "крючок")
		}

		// Реестр по-прежнему содержит ровно одно ружьё.
		var n int
		if err := p.DB.QueryRow(`SELECT COUNT(*) FROM events WHERE kind = ?`, gunKind).Scan(&n); err != nil {
			t.Fatalf("COUNT(events gun): %v", err)
		}
		if n != 1 {
			t.Fatalf("ружей в реестре = %d, want 1", n)
		}
		// Переиспользованное ружьё отмечено выстрелившим и больше не выдаётся.
		if _, _, ok, err := tr.FirstUnfiredGun(); err != nil {
			t.Fatalf("FirstUnfiredGun: %v", err)
		} else if ok {
			t.Fatal("переиспользованное ружьё осталось незаряженным")
		}
	})
}

// newTestLiterary создаёт литературную базу мира для тестов описаний по имени.
func newTestLiterary(t *testing.T) *db.Handle {
	t.Helper()
	path := filepath.Join(t.TempDir(), "literary.db")
	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter(literary): %v", err)
	}
	if err := db.Migrate(raw, "literary"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate(literary): %v", err)
	}
	_ = raw.Close()
	lit, err := db.OpenWriterAs(path, db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(literary): %v", err)
	}
	t.Cleanup(func() { _ = lit.Close() })

	res, err := lit.Exec("book",
		`INSERT INTO book (shelf_id, name, lang, genres, rating, chapters, status, created_at) VALUES ('hp-1997', 'Гарри Поттер', 'ru', 'фэнтези', '16+', 17, 'ready', '2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatalf("INSERT book: %v", err)
	}
	if _, err := res.LastInsertId(); err != nil {
		t.Fatalf("book LastInsertId: %v", err)
	}
	return lit
}

// TestTroupeBookDescription — «Проверка» T-12-25 (пустая карточка по имени):
// пустая карточка отдаёт описание героя из книги, регистронезависимо.
func TestTroupeBookDescription(t *testing.T) {
	p, _ := newTestPipeline(t)
	lit := newTestLiterary(t)
	tr := NewTroupe(p.DB).WithLiterary(lit)

	if _, err := cast.InsertCharacter(lit, cast.BookCharacter{
		BookID:      1,
		Name:        "Снейп",
		Description: "мастер зелий",
		Status:      cast.StatusConfirmed,
	}); err != nil {
		t.Fatalf("InsertCharacter(Снейп): %v", err)
	}

	// Пустая карточка (без внешности) с именем героя книги.
	cardJSON, err := json.Marshal(card{})
	if err != nil {
		t.Fatalf("marshal card: %v", err)
	}
	if _, err := p.DB.Exec("characters",
		`INSERT INTO characters (id, name, psychotype, estate, card_json) VALUES (10, 'Снейп', 'ENTJ', 'купец', ?)`,
		string(cardJSON)); err != nil {
		t.Fatalf("insert characters: %v", err)
	}

	npc, err := tr.Spawn(10)
	if err != nil {
		t.Fatalf("Spawn: %v", err)
	}
	if npc.Group != "мастер зелий" {
		t.Errorf("внешность пустой карточки = %q, want «мастер зелий»", npc.Group)
	}

	if d, ok, err := tr.BookDescription("снейп"); err != nil || !ok || d != "мастер зелий" {
		t.Errorf("BookDescription(снейп) = (%q, %v, %v), want («мастер зелий», true, nil)", d, ok, err)
	}
	if _, ok, err := tr.BookDescription("Гарри"); err != nil || ok {
		t.Errorf("BookDescription(Гарри) = (_, %v, %v), want (false, nil): героя нет", ok, err)
	}
}

// TestTroupeBookDescriptionReadError — «Проверка» T-24-04 (D-034): сбой чтения
// справки виден в журнале станка и не валит ход, а «героя нет» — тихий случай.
func TestTroupeBookDescriptionReadError(t *testing.T) {
	p, logPath := newTestPipeline(t)
	lit := newTestLiterary(t)
	tr := NewTroupe(p.DB).WithLiterary(lit).WithJournal(p.Logger)

	cardJSON, err := json.Marshal(card{})
	if err != nil {
		t.Fatalf("marshal card: %v", err)
	}
	if _, err := p.DB.Exec("characters",
		`INSERT INTO characters (id, name, psychotype, estate, card_json) VALUES (11, 'Снейп', 'ENTJ', 'купец', ?)`,
		string(cardJSON)); err != nil {
		t.Fatalf("insert characters: %v", err)
	}
	if err := lit.Close(); err != nil {
		t.Fatalf("Close(literary): %v", err)
	}

	npc, err := tr.Spawn(11)
	if err != nil {
		t.Fatalf("Spawn при сбое справки упал: %v (подстановка декоративная)", err)
	}
	if npc.Group != "" {
		t.Errorf("внешность при сбое справки = %q, want пусто", npc.Group)
	}
	if !eventNames(t, logPath)[journal.EventTurnTroupeLookup] {
		t.Fatalf("сбой чтения справки не виден в журнале событием %s", journal.EventTurnTroupeLookup)
	}
	if e := fieldValue(t, logPath, journal.EventTurnTroupeLookup, "error"); e == "" {
		t.Errorf("событие %s без причины", journal.EventTurnTroupeLookup)
	}
}

// containsTag проверяет, что тег встречается в списке.
func containsTag(tags []string, want string) bool {
	for _, tag := range tags {
		if tag == want {
			return true
		}
	}
	return false
}

// TestTroupeStage — труппа в реестре стадий (T-03-11, «Правится» stages.go):
// до предпути лиц мира появляется из карточек, после встречи названного лица в
// memory_topics остаётся запись памяти реакций.
func TestTroupeStage(t *testing.T) {
	p, _ := newTestPipeline(t)
	lex := stopCraneLexicon(t)
	cfg := DefaultConfirmConfig()

	cardJSON, err := json.Marshal(card{
		Archetype:  "Trickster",
		Voice:      "скрипучий",
		Appearance: "низкий, коренастый",
	})
	if err != nil {
		t.Fatalf("marshal card: %v", err)
	}
	if _, err := p.DB.Exec("characters",
		`INSERT INTO characters (id, name, psychotype, estate, card_json) VALUES (9, 'Иван', 'ENTJ', 'купец', ?)`,
		string(cardJSON)); err != nil {
		t.Fatalf("insert characters: %v", err)
	}

	stages := []Stage{
		&cutStage{logger: p.Logger},
		&troupeStage{db: p.DB},
		&prepathStage{db: p.DB, lexicon: lex},
		&confirmStage{Config: cfg},
		&selectStage{},
		&executeStage{},
		&safetyStage{},
		&commitStage{db: p.DB},
	}

	st := &TurnState{
		Input:      TurnInput{SessionID: 11, PlayerText: "идти ехать плыть бежать Иван", At: time.Now()},
		Embedder:   constEmbed{},
		Lemmatizer: wordLemmatizer{},
	}
	for _, s := range stages {
		if err := s.Run(context.Background(), st); err != nil {
			t.Fatalf("%s: %v", s.Name(), err)
		}
	}

	// Труппа наполнила биндер: предпуть увидел названное лицо и записал встречу.
	var n int
	if err := p.DB.QueryRow(`SELECT COUNT(*) FROM memory_topics WHERE character_id = 9`).Scan(&n); err != nil {
		t.Fatalf("COUNT(memory_topics): %v", err)
	}
	if n == 0 {
		t.Fatal("после встречи названного лица в memory_topics нет записи памяти реакций")
	}

	// Лицо появилось из карточки: привязка имени ушла в память хода до коммита.
	if !hasBinding(st.Bindings, TokenNPCName) {
		t.Fatalf("нет привязки %s: %+v", TokenNPCName, st.Bindings)
	}

	// Селектор не сломан труппой: решение и путь заполнены.
	if st.SelectorDecision == "" || st.Path == "" {
		t.Fatalf("селектор после труппы: decision=%q path=%q", st.SelectorDecision, st.Path)
	}
}

// TestWeaverGunPlan — планирование элемента при генерации (D-051): сначала
// берётся незаряженное ружьё, лишь потом вводится новый элемент; элемент
// попадает в промпт сцены.
func TestWeaverGunPlan(t *testing.T) {
	t.Run("незаряженное ружьё возвращается в сцену по имени лица", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		tr := NewTroupe(p.DB)
		if err := tr.RegisterGun(gun{CharacterID: 7, Label: "крючок"}, 2); err != nil {
			t.Fatalf("RegisterGun: %v", err)
		}

		ch := make(chan string, 1)
		ch <- "Гаврила ждёт."
		close(ch)
		slot := &fakeProseSlot{ch: ch}
		st := &TurnState{
			Path:    pathWeaver,
			Prepath: Prepath{Prompt: "Иван смотрит."},
			Troupe:  tr,
			Roster:  &Roster{NPCs: []NPC{{ID: 7, Name: "Гаврила"}}},
		}
		if _, degraded := (&executeStage{weaver: slot}).weaverReply(context.Background(), st); degraded {
			t.Fatal("живой ответ слота помечен деградацией")
		}

		prompt := slot.lastPrompt()
		if !strings.Contains(prompt, "Гаврила") {
			t.Fatalf("промпт сцены без незаряженного ружья: %q", prompt)
		}
		var n int
		if err := p.DB.QueryRow(`SELECT COUNT(*) FROM events WHERE kind = ?`, gunKind).Scan(&n); err != nil {
			t.Fatalf("COUNT(events gun): %v", err)
		}
		if n != 1 {
			t.Fatalf("ружей в реестре = %d, want 1 (незаряженное переиспользовано)", n)
		}
	})

	t.Run("пустой реестр вводит новый элемент", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		tr := NewTroupe(p.DB)

		ch := make(chan string, 1)
		ch <- "Он шагает навстречу."
		close(ch)
		slot := &fakeProseSlot{ch: ch}
		st := &TurnState{
			Path:    pathWeaver,
			Prepath: Prepath{Prompt: "Иван смотрит."},
			Troupe:  tr,
		}
		if _, degraded := (&executeStage{weaver: slot}).weaverReply(context.Background(), st); degraded {
			t.Fatal("живой ответ слота помечен деградацией")
		}

		if prompt := slot.lastPrompt(); !strings.Contains(prompt, "Введи в сцену новый элемент.") {
			t.Fatalf("промпт сцены без плана нового элемента: %q", prompt)
		}
		var n int
		if err := p.DB.QueryRow(`SELECT COUNT(*) FROM events WHERE kind = ?`, gunKind).Scan(&n); err != nil {
			t.Fatalf("COUNT(events gun): %v", err)
		}
		if n != 1 {
			t.Fatalf("ружей в реестре = %d, want 1 (новый элемент)", n)
		}
	})
}
