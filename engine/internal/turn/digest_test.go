package turn

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tns65/internal/book"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

// runDigest прогоняет возврат и стадию сводки/вестей с подставными часами и
// моментом последней активности; возвращает состояние хода для проверки.
func runDigest(t *testing.T, p *Pipeline, clock ClockSource, lastActive time.Time, reply string) *TurnState {
	t.Helper()
	st := &TurnState{
		Input: TurnInput{SessionID: 1, PlayerText: "Я вернулся.", At: time.Now()},
		Reply: reply,
	}
	for _, s := range []Stage{
		&returnStage{db: p.DB, clock: clock, lastActive: lastActive},
		&digestStage{db: p.DB},
	} {
		if err := s.Run(context.Background(), st); err != nil {
			t.Fatalf("%s: %v", s.Name(), err)
		}
	}
	return st
}

// captureNewsSlot — слот сцены вести, запоминающий промпт (D-051).
type captureNewsSlot struct {
	prompt string
	role   string
	out    string
}

func (s *captureNewsSlot) Generate(_ context.Context, role, prompt string) (string, error) {
	s.role = role
	s.prompt = prompt
	return s.out, nil
}

// TestDigestSpawn — появление лица в вести возврата (D-051): пустое имя карточки
// назначается пулом имён, и новое лицо получает сцену вести.
func TestDigestSpawn(t *testing.T) {
	t.Run("вести без действующего лица появляется лицо из книги", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		base := filepath.Join(t.TempDir(), "base.ru.db")
		writeNamePoolBaseDB(t, base)
		insertDigestCharacter(t, p, 3)

		slot := &captureNewsSlot{out: "— Весть пришла.\n"}
		stage := &digestStage{db: p.DB, scene: slot, sceneCfg: DefaultNewsSceneConfig()}
		st := &TurnState{
			Input:   TurnInput{SessionID: 1, PlayerText: "Я вернулся.", At: time.Now()},
			Reply:   "Он ждёт.",
			Absence: AbsenceReport{FatesAdvanced: 2},
			Roster:  &Roster{NPCs: []NPC{{ID: 3}}},
			Troupe:  NewTroupe(p.DB).WithNamePool(base, "ru"),
		}
		if err := stage.Run(context.Background(), st); err != nil {
			t.Fatalf("digest: %v", err)
		}

		// Имя из пула назначено и записано в characters.
		var stored string
		if err := p.DB.QueryRow(`SELECT name FROM characters WHERE id = 3`).Scan(&stored); err != nil {
			t.Fatalf("SELECT name: %v", err)
		}
		if stored != "Боярин" {
			t.Fatalf("имя карточки = %q, want %q", stored, "Боярин")
		}
		if st.Roster.NPCs[0].Name != "Боярин" {
			t.Fatalf("имя в труппе = %q, want %q", st.Roster.NPCs[0].Name, "Боярин")
		}
		if !strings.Contains(slot.prompt, "Боярин") {
			t.Fatalf("промпт сцены вести без имени лица: %q", slot.prompt)
		}
		if st.DigestScene.SceneID == 0 {
			t.Fatal("сцена вести не записана")
		}
	})

	t.Run("сцена выключена — лицо не появляется", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		base := filepath.Join(t.TempDir(), "base.ru.db")
		writeNamePoolBaseDB(t, base)
		insertDigestCharacter(t, p, 4)

		stage := &digestStage{db: p.DB}
		st := &TurnState{
			Input:   TurnInput{SessionID: 2, PlayerText: "Я вернулся.", At: time.Now()},
			Reply:   "Он ждёт.",
			Absence: AbsenceReport{FatesAdvanced: 2},
			Roster:  &Roster{NPCs: []NPC{{ID: 4}}},
			Troupe:  NewTroupe(p.DB).WithNamePool(base, "ru"),
		}
		if err := stage.Run(context.Background(), st); err != nil {
			t.Fatalf("digest: %v", err)
		}

		var stored string
		if err := p.DB.QueryRow(`SELECT name FROM characters WHERE id = 4`).Scan(&stored); err != nil {
			t.Fatalf("SELECT name: %v", err)
		}
		if stored != "" {
			t.Fatalf("имя карточки без сцены = %q, want пусто", stored)
		}
	})
}

func insertDigestCharacter(t *testing.T, p *Pipeline, id int64) {
	t.Helper()
	if _, err := p.DB.Exec("characters",
		`INSERT INTO characters (id, name, psychotype, estate, card_json) VALUES (?, '', 'INTJ', 'крестьянин', '{}')`,
		id); err != nil {
		t.Fatalf("insert characters %d: %v", id, err)
	}
}

// TestDigest — разделение сводки и вести (T-03-14, «Проверка»): при возврате
// после ночного отсутствия выдана сводка; при коротком отсутствии без отложенных
// событий сводка не формируется, накопленное приходит вестями; число LLM-вызовов 0.
func TestDigest(t *testing.T) {
	t.Run("стадия digest в реестре", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		found := false
		for _, s := range p.stages() {
			if s.Name() == "digest" {
				found = true
			}
		}
		if !found {
			t.Fatal("в реестре стадий нет digest")
		}
	})

	t.Run("ночное отсутствие формирует сводку", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		insertDigestCharacter(t, p, 1)

		slot := testkit.NewFakeSlot()
		workshop.SetSlot(slot)
		defer workshop.SetSlot(nil)

		clock := testkit.NewClock()
		lastActive := clock.Now()
		clock.Advance(9 * time.Hour) // дольше порога ночи (8 часов).

		st := runDigest(t, p, clock, lastActive, "Он шагает навстречу.")

		if st.DigestSummary == "" {
			t.Fatal("сводка не сформирована после ночного отсутствия")
		}
		if !strings.HasPrefix(st.Reply, st.DigestSummary) {
			t.Fatalf("сводка не легла перед ответом: %q", st.Reply)
		}

		var n int
		if err := p.DB.QueryRow(`SELECT COUNT(*) FROM events WHERE kind = ?`, digestEventKind).Scan(&n); err != nil {
			t.Fatalf("COUNT(digest): %v", err)
		}
		if n != 1 {
			t.Fatalf("событий digest = %d, want 1", n)
		}

		if slot.Calls() != 0 {
			t.Fatalf("вызовов слота = %d, want 0", slot.Calls())
		}
	})

	t.Run("короткое отсутствие без отложенных событий не формирует сводку", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		insertDigestCharacter(t, p, 1)

		slot := testkit.NewFakeSlot()
		workshop.SetSlot(slot)
		defer workshop.SetSlot(nil)

		clock := testkit.NewClock()
		lastActive := clock.Now()
		clock.Advance(30 * time.Minute) // короче порога ночи, отложенных нет.

		st := runDigest(t, p, clock, lastActive, "Он шагает навстречу.")

		if st.DigestSummary != "" {
			t.Fatalf("сводка сформирована при коротком отсутствии без событий: %q", st.DigestSummary)
		}
		if len(st.DigestNews) == 0 {
			t.Fatal("накопленное не пришло вестями")
		}

		var d int
		if err := p.DB.QueryRow(`SELECT COUNT(*) FROM events WHERE kind = ?`, digestEventKind).Scan(&d); err != nil {
			t.Fatalf("COUNT(digest): %v", err)
		}
		if d != 0 {
			t.Fatalf("событий digest = %d, want 0", d)
		}

		var news int
		if err := p.DB.QueryRow(`SELECT COUNT(*) FROM events WHERE kind = ?`, newsEventKind).Scan(&news); err != nil {
			t.Fatalf("COUNT(news): %v", err)
		}
		if news != 1 {
			t.Fatalf("событий news = %d, want 1 (один возврат — одно событие)", news)
		}

		// Вести одного возврата лежат в одном событии со списком текстов: их
		// читает GET /api/state в поле return_news.
		var raw string
		if err := p.DB.QueryRow(`SELECT payload_json FROM events WHERE kind = ? ORDER BY id DESC LIMIT 1`, newsEventKind).Scan(&raw); err != nil {
			t.Fatalf("payload news: %v", err)
		}
		var batch struct {
			Texts []string `json:"texts"`
		}
		if err := json.Unmarshal([]byte(raw), &batch); err != nil {
			t.Fatalf("payload news: %v", err)
		}
		if strings.Join(batch.Texts, "\n") != strings.Join(st.DigestNews, "\n") {
			t.Fatalf("вести в events = %v, want %v", batch.Texts, st.DigestNews)
		}

		if slot.Calls() != 0 {
			t.Fatalf("вызовов слота = %d, want 0", slot.Calls())
		}
	})

	t.Run("сработавшее отложенное событие формирует сводку и без ночного порога", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		insertDigestCharacter(t, p, 1)
		if _, err := p.DB.Exec("deferred_events",
			`INSERT INTO deferred_events (kind, payload_json, due_day, status, created_at) VALUES (?, ?, ?, ?, ?)`,
			"corridor_stop", `{}`, 5, deferredPending, "2026-01-01T00:00:00Z"); err != nil {
			t.Fatalf("insert deferred: %v", err)
		}

		clock := testkit.NewClock()
		lastActive := clock.Now()
		clock.Advance(30 * time.Minute)

		st := runDigest(t, p, clock, lastActive, "Он шагает навстречу.")

		if st.DigestSummary == "" {
			t.Fatal("сводка не сформирована при сработавшем отложенном событии")
		}
	})

	t.Run("события сводки несут день мира из часов", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		st := &TurnState{
			Input:    TurnInput{SessionID: 1, PlayerText: "Я вернулся.", At: time.Now()},
			Reply:    "Он ждёт.",
			Absence:  AbsenceReport{DeferredFired: 1},
			WorldMin: 2 * book.DayMinutes,
		}
		if err := (&digestStage{db: p.DB}).Run(context.Background(), st); err != nil {
			t.Fatalf("digest: %v", err)
		}
		var day int64
		if err := p.DB.QueryRow(`SELECT day FROM events WHERE kind = ?`, digestEventKind).Scan(&day); err != nil {
			t.Fatalf("day digest: %v", err)
		}
		if day != 3 {
			t.Fatalf("день события digest = %d, want 3 (день мира из часов)", day)
		}
	})
}
