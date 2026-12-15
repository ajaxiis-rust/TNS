package selector_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tns65/internal/journal"
	"tns65/internal/selector"
)

// TestApplyWorldEventsPhaseBreak — сбой фазы Пилы событиями мира (D-199):
// смерть, разрыв связи и весть уменьшают нити вдвое и пишут событие журнала;
// повторный проход по тем же событиям фазу не сбивает.
func TestApplyWorldEventsPhaseBreak(t *testing.T) {
	dir := t.TempDir()
	h := openWorldCore(t, dir)
	logger, err := journal.New(filepath.Join(dir, "engine.log"))
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}
	cfg := selector.DefaultSawConfig()
	profile := selector.Profile{"extraversion": 1, "rationality": 1}

	saw := selector.NewSaw(profile, cfg, 0, h, logger)
	for i := 0; i < 5; i++ {
		if _, err := saw.Step(1, selector.MoodNeutral); err != nil {
			t.Fatalf("Step: %v", err)
		}
	}
	if !near(saw.ThreadValue(1), 0.4, 1e-9) {
		t.Fatalf("нить до сбоя = %v, want 0.4", saw.ThreadValue(1))
	}

	// Смерть персонажа (фактическое событие мира past_hero).
	if _, err := h.Exec("events",
		`INSERT INTO events (day, kind, payload_json, source) VALUES (0, 'past_hero', '{"reason":"death"}', 'core')`); err != nil {
		t.Fatalf("INSERT past_hero: %v", err)
	}
	saw = selector.NewSaw(profile, cfg, 0, h, logger)
	n, err := saw.ApplyWorldEvents()
	if err != nil {
		t.Fatalf("ApplyWorldEvents: %v", err)
	}
	if n != 1 {
		t.Fatalf("сбоев фазы = %d, want 1", n)
	}
	if !near(saw.ThreadValue(1), 0.2, 1e-9) {
		t.Errorf("нить после смерти = %v, want 0.2", saw.ThreadValue(1))
	}
	// Повтор по тому же событию фазу не сбивает (курсор в character_layers).
	if n, err := saw.ApplyWorldEvents(); err != nil || n != 0 {
		t.Errorf("повторный проход: n=%d err=%v, want 0", n, err)
	}

	// Неожиданная весть.
	if _, err := h.Exec("events",
		`INSERT INTO events (day, kind, payload_json, source) VALUES (0, 'news', '{"texts":["Весть"]}', 'core')`); err != nil {
		t.Fatalf("INSERT news: %v", err)
	}
	saw = selector.NewSaw(profile, cfg, 0, h, logger)
	if n, err := saw.ApplyWorldEvents(); err != nil || n != 1 {
		t.Fatalf("весть: n=%d err=%v, want 1", n, err)
	}
	if !near(saw.ThreadValue(1), 0.1, 1e-9) {
		t.Errorf("нить после вести = %v, want 0.1", saw.ThreadValue(1))
	}

	// Разрыв связи событием hero_tools (снятие bond); снятие предмета фазу не сбивает.
	if _, err := h.Exec("events",
		`INSERT INTO events (day, kind, payload_json, source) VALUES (0, 'hero_tools', '{"remove":[{"kind":"item","name":"меч"}]}', 'core')`); err != nil {
		t.Fatalf("INSERT hero_tools item: %v", err)
	}
	saw = selector.NewSaw(profile, cfg, 0, h, logger)
	if n, err := saw.ApplyWorldEvents(); err != nil || n != 0 {
		t.Fatalf("снятие предмета: n=%d err=%v, want 0", n, err)
	}
	if _, err := h.Exec("events",
		`INSERT INTO events (day, kind, payload_json, source) VALUES (0, 'hero_tools', '{"remove":[{"kind":"bond","name":"семья"}]}', 'core')`); err != nil {
		t.Fatalf("INSERT hero_tools bond: %v", err)
	}
	saw = selector.NewSaw(profile, cfg, 0, h, logger)
	if n, err := saw.ApplyWorldEvents(); err != nil || n != 1 {
		t.Fatalf("разрыв связи: n=%d err=%v, want 1", n, err)
	}
	if !near(saw.ThreadValue(1), 0.05, 1e-9) {
		t.Errorf("нить после разрыва связи = %v, want 0.05", saw.ThreadValue(1))
	}

	b, err := os.ReadFile(filepath.Join(dir, "engine.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"event":"`+journal.EventSawPhaseBreak+`"`) {
		t.Errorf("в журнале нет события %s", journal.EventSawPhaseBreak)
	}
}

// TestStateJSON — снимок состояния Пилы для payload заказа гороскопа содержит
// нити, сумму и признак пика.
func TestStateJSON(t *testing.T) {
	h := openWorldCore(t, t.TempDir())
	if _, err := h.Exec("saw_state",
		`INSERT INTO saw_state (character_id, thread_id, value, updated_at) VALUES (0, 1, 0.5, '2026-01-01T00:00:00Z'), (0, 2, 0.4, '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("INSERT saw_state: %v", err)
	}
	raw := selector.StateJSON(h, selector.HeroCharacterID)
	if raw == "" {
		t.Fatal("StateJSON пуст")
	}
	var st selector.State
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		t.Fatalf("StateJSON не JSON: %v: %s", err, raw)
	}
	if !near(st.Threads[1], 0.5, 1e-9) || !near(st.Total, 0.9, 1e-9) || !st.Peak {
		t.Errorf("состояние Пилы = %+v, want нити 0.5/0.4, total 0.9, peak", st)
	}
}
