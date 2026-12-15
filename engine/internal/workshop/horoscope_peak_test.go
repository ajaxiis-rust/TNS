package workshop_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"tns65/internal/db"
	"tns65/internal/workshop"
)

// TestHoroscopeSawState — заказ гороскопа несёт состояние Пилы (saw_state,
// D-199), а промпт ковки передаёт его мастерской для подготовки к пику.
func TestHoroscopeSawState(t *testing.T) {
	const sawState = `{"threads":{"1":0.4},"total":0.4,"peak":false}`

	prompt := workshop.HoroscopePrompt(workshop.HoroscopePayload{
		SceneID:  7,
		Pythia:   "карта игрока",
		Forecast: "echo",
		SawState: sawState,
	})
	if !strings.Contains(prompt, `"saw_state"`) {
		t.Fatalf("промпт гороскопа без saw_state: %s", prompt)
	}
	// В JSON промпта saw_state передан как значение-строка.
	var m map[string]any
	if err := json.Unmarshal([]byte(prompt), &m); err != nil {
		t.Fatalf("промпт не JSON: %v: %s", err, prompt)
	}
	if got, _ := m["saw_state"].(string); got != sawState {
		t.Errorf("промпт saw_state = %v, want %s", m["saw_state"], sawState)
	}

	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")
	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()
	sceneID := insertScene(t, world, "open")

	payload := workshop.HoroscopePayload{
		SceneID:  sceneID,
		Pythia:   "карта игрока",
		Forecast: "echo",
		SawState: sawState,
	}
	if placed, err := workshop.EnsureHoroscopeOrder(world, payload); err != nil || !placed {
		t.Fatalf("EnsureHoroscopeOrder: placed=%v err=%v", placed, err)
	}
	var raw string
	if err := world.QueryRow(`SELECT payload_json FROM workshop_queue WHERE kind = ?`,
		string(workshop.KindHoroscope)).Scan(&raw); err != nil {
		t.Fatalf("SELECT payload_json: %v", err)
	}
	var queued workshop.HoroscopePayload
	if err := json.Unmarshal([]byte(raw), &queued); err != nil {
		t.Fatalf("payload не JSON: %v", err)
	}
	if queued.SawState != sawState {
		t.Errorf("payload заказа saw_state = %q, want %q", queued.SawState, sawState)
	}
}
