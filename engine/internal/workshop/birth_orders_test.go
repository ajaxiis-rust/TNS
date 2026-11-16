package workshop_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"tns65/internal/db"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

// recordingSlot — слот, запоминающий роль и промпт вызова: проверяет, что
// промпт заказа рождения собран из world_meta, а не из payload заказа.
type recordingSlot struct {
	mu      sync.Mutex
	answers map[string]string
	prompts map[string]string
}

func (s *recordingSlot) Generate(_ context.Context, role, prompt string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.prompts == nil {
		s.prompts = map[string]string{}
	}
	s.prompts[role] = prompt
	return s.answers[role], nil
}

func (s *recordingSlot) Prompt(role string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.prompts[role]
}

// newOrdersWorld создаёт базу мира с тремя ключами анкеты, из которых
// собираются промпты заказов рождения; возвращает хэндлы core и forge.
func newOrdersWorld(t *testing.T) (*db.Handle, *db.Handle) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world(a).db")

	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(raw, "world", "shared"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate(world, shared): %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	t.Cleanup(func() { _ = core.Close() })
	forge, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(forge): %v", err)
	}
	t.Cleanup(func() { _ = forge.Close() })

	for key, value := range map[string]string{
		"prologue":    "Ты просыпаешься в доме на краю гавани.",
		"description": "Портовый город на краю холодного моря.",
		"synopsis":    "Герой ищет пропавшего брата.",
	} {
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("Marshal %s: %v", key, err)
		}
		if _, err := forge.Exec("world_meta",
			`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, key, string(encoded)); err != nil {
			t.Fatalf("INSERT world_meta.%s: %v", key, err)
		}
	}
	return core, forge
}

// TestExecuteBirthOrders — с подставным слотом analysis и forge_plan
// исполняются: промпт собран из world_meta, ответ лёг в checkpoint_json заказа и
// в world_meta ключами analysis/forge_plan.
func TestExecuteBirthOrders(t *testing.T) {
	core, forge := newOrdersWorld(t)
	if err := workshop.EnqueueBirthOrders(core); err != nil {
		t.Fatalf("EnqueueBirthOrders: %v", err)
	}

	analysisAnswer := `{"psychotype": {"code": "ENTJ", "axes": {}, "metrics": {}}, "voice": {}}`
	slot := &recordingSlot{answers: map[string]string{
		"analysis":   analysisAnswer,
		"forge_plan": `{"premise": "пропавший брат"}`,
	}}
	workshop.SetSlot(slot)
	defer workshop.SetSlot(nil)

	if err := workshop.ExecuteBirthOrders(core, forge); err != nil {
		t.Fatalf("ExecuteBirthOrders: %v", err)
	}

	// Промпты заказов собраны из пролога, описания и синопсиса world_meta.
	for _, role := range []string{"analysis", "forge_plan"} {
		prompt := slot.Prompt(role)
		if !strings.Contains(prompt, "Ты просыпаешься в доме на краю гавани.") {
			t.Errorf("промпт %s без пролога мира: %q", role, prompt)
		}
		if !strings.Contains(prompt, "Портовый город на краю холодного моря.") {
			t.Errorf("промпт %s без описания мира: %q", role, prompt)
		}
		if !strings.Contains(prompt, "Герой ищет пропавшего брата.") {
			t.Errorf("промпт %s без синопсиса: %q", role, prompt)
		}
	}
	if !strings.Contains(slot.Prompt("analysis"), "extraversion") {
		t.Errorf("промпт analysis без метрик психотипа: %q", slot.Prompt("analysis"))
	}

	// Ответы модели: world_meta.analysis/forge_plan и checkpoint_json заказа.
	checks := map[string]struct {
		metaKey string
		answer  string
	}{
		"analysis":   {workshop.MetaKeyAnalysis, analysisAnswer},
		"forge_plan": {workshop.MetaKeyForgePlan, `{"premise": "пропавший брат"}`},
	}
	for kind, want := range checks {
		var value string
		if err := forge.QueryRow(`SELECT value FROM world_meta WHERE "key" = ?`, want.metaKey).Scan(&value); err != nil {
			t.Fatalf("world_meta.%s: %v", want.metaKey, err)
		}
		if value != want.answer {
			t.Errorf("world_meta.%s = %q, want %q", want.metaKey, value, want.answer)
		}

		var status, checkpoint string
		if err := core.QueryRow(`SELECT status, checkpoint_json FROM workshop_queue WHERE kind = ?`, kind).
			Scan(&status, &checkpoint); err != nil {
			t.Fatalf("workshop_queue %s: %v", kind, err)
		}
		if status != string(workshop.StatusDone) {
			t.Errorf("статус заказа %s: %q, want done", kind, status)
		}
		if checkpoint != want.answer {
			t.Errorf("checkpoint_json заказа %s = %q, want %q", kind, checkpoint, want.answer)
		}
	}
}

// TestExecuteBirthOrdersNoSlot — внешний слот не подключён: заказ остаётся
// queued, ключи world_meta не пишутся, ошибки нет (B-14).
func TestExecuteBirthOrdersNoSlot(t *testing.T) {
	core, forge := newOrdersWorld(t)
	if err := workshop.EnqueueBirthOrders(core); err != nil {
		t.Fatalf("EnqueueBirthOrders: %v", err)
	}
	workshop.SetSlot(nil)

	if err := workshop.ExecuteBirthOrders(core, forge); err != nil {
		t.Fatalf("ExecuteBirthOrders без слота: %v", err)
	}

	var queued int
	if err := core.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE status = ?`, string(workshop.StatusQueued)).Scan(&queued); err != nil {
		t.Fatalf("workshop_queue count: %v", err)
	}
	if queued != 2 {
		t.Fatalf("заказов queued: %d, want 2", queued)
	}
	for _, key := range []string{workshop.MetaKeyAnalysis, workshop.MetaKeyForgePlan} {
		var n int
		if err := forge.QueryRow(`SELECT COUNT(*) FROM world_meta WHERE "key" = ?`, key).Scan(&n); err != nil {
			t.Fatalf("world_meta count: %v", err)
		}
		if n != 0 {
			t.Errorf("ключ world_meta.%s без слота записан (%d строк)", key, n)
		}
	}
}

// TestExecuteBirthOrdersSlotFailure — отказ слота рождение не валит: заказ
// возвращается в queued, attempts растёт, ключи world_meta не пишутся.
func TestExecuteBirthOrdersSlotFailure(t *testing.T) {
	core, forge := newOrdersWorld(t)
	if err := workshop.EnqueueBirthOrders(core); err != nil {
		t.Fatalf("EnqueueBirthOrders: %v", err)
	}
	slot := testkit.NewFakeSlot()
	slot.FailWith(errors.New("slot down"))
	workshop.SetSlot(slot)
	defer workshop.SetSlot(nil)

	if err := workshop.ExecuteBirthOrders(core, forge); err != nil {
		t.Fatalf("ExecuteBirthOrders при отказе слота: %v", err)
	}
	if got := slot.Calls(); got != 2 {
		t.Errorf("вызовов слота: %d, want 2 (analysis и forge_plan)", got)
	}

	rows, err := core.Query(`SELECT status, attempts FROM workshop_queue ORDER BY kind`)
	if err != nil {
		t.Fatalf("workshop_queue: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var attempts int
		if err := rows.Scan(&status, &attempts); err != nil {
			t.Fatalf("workshop_queue scan: %v", err)
		}
		if status != string(workshop.StatusQueued) {
			t.Errorf("статус заказа: %q, want queued", status)
		}
		if attempts == 0 {
			t.Errorf("attempts заказа: 0, want > 0")
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("workshop_queue rows: %v", err)
	}
}
