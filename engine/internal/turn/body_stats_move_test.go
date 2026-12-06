package turn

import (
	"context"
	"encoding/json"
	"testing"
)

// bodyStateSeed — payload слоя state на входе теста: восемь статов и мировая
// минута прошлого применения движения (T-33-01).
type bodyStateSeed struct {
	Health     int   `json:"health"`
	Hunger     int   `json:"hunger"`
	Thirst     int   `json:"thirst"`
	Fatigue    int   `json:"fatigue"`
	Comfort    int   `json:"comfort"`
	Spirit     int   `json:"spirit"`
	Bladder    int   `json:"bladder"`
	Bowel      int   `json:"bowel"`
	AppliedMin int64 `json:"applied_min"`
}

// TestBodyStatsMove — движение статов тела по мировым часам (T-33-01, B-07.1,
// LT-10.1): стадия читает слой state героя и мировую минуту прошлого
// применения, двигает статы за прошедшие часы и пишет слой обратно.
func TestBodyStatsMove(t *testing.T) {
	ctx := context.Background()

	t.Run("10 мировых часов: голод 10, жажда 20", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		now := int64(600)
		seedBodyState(t, p, bodyStateSeed{Health: 100, Comfort: 100, Spirit: 100, AppliedMin: now - 600})

		st := &TurnState{WorldMin: now}
		if err := (&bodyStatsStage{db: p.DB}).Run(ctx, st); err != nil {
			t.Fatalf("body_stats: %v", err)
		}
		got, ok, err := readHeroBodyStats(p.DB)
		if err != nil || !ok {
			t.Fatalf("статы после движения: ok=%v, err=%v", ok, err)
		}
		if got.Hunger != 10 || got.Thirst != 20 {
			t.Fatalf("голод/жажда = %d/%d, want 10/20", got.Hunger, got.Thirst)
		}
		if got.Health != 100 || got.Comfort != 100 || got.Spirit != 100 {
			t.Fatalf("здоровье/комфорт/дух = %d/%d/%d, want 100/100/100",
				got.Health, got.Comfort, got.Spirit)
		}
		if applied := readAppliedMin(t, p); applied != now {
			t.Fatalf("applied_min = %d, want %d", applied, now)
		}
	})

	t.Run("жажда 80 — здоровье падает", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		now := int64(600)
		seedBodyState(t, p, bodyStateSeed{Health: 100, Thirst: 80, Comfort: 100, Spirit: 100, AppliedMin: now - 600})

		st := &TurnState{WorldMin: now}
		if err := (&bodyStatsStage{db: p.DB}).Run(ctx, st); err != nil {
			t.Fatalf("body_stats: %v", err)
		}
		got, ok, err := readHeroBodyStats(p.DB)
		if err != nil || !ok {
			t.Fatalf("статы после движения: ok=%v, err=%v", ok, err)
		}
		if got.Health >= 100 {
			t.Fatalf("здоровье при жажде 80 = %d, want меньше 100", got.Health)
		}
		if got.Thirst != 100 {
			t.Fatalf("жажда = %d, want 100 (кламп [0,100])", got.Thirst)
		}
	})

	t.Run("падение здоровья ≥ 15 — событие body_stats", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		now := int64(1200)
		seedBodyState(t, p, bodyStateSeed{Health: 100, Thirst: 80, Comfort: 100, Spirit: 100, AppliedMin: now - 1200})

		st := &TurnState{WorldMin: now}
		if err := (&bodyStatsStage{db: p.DB}).Run(ctx, st); err != nil {
			t.Fatalf("body_stats: %v", err)
		}
		var raw string
		if err := p.DB.QueryRow(
			`SELECT payload_json FROM events WHERE kind = ?`, bodyStatsEventKind).Scan(&raw); err != nil {
			t.Fatalf("событие body_stats не записано: %v", err)
		}
		var payload struct {
			Health int   `json:"health"`
			Delta  int   `json:"delta"`
			Hours  int64 `json:"hours"`
		}
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			t.Fatalf("разбор события body_stats: %v", err)
		}
		if payload.Health != 80 || payload.Delta != -20 || payload.Hours != 20 {
			t.Fatalf("событие = %+v, want health 80, delta -20, hours 20", payload)
		}
	})

	t.Run("повторный прогон той же минуты ничего не меняет", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		now := int64(600)
		seedBodyState(t, p, bodyStateSeed{Health: 100, Thirst: 80, Comfort: 100, Spirit: 100, AppliedMin: now - 600})
		stage := &bodyStatsStage{db: p.DB}

		st := &TurnState{WorldMin: now}
		if err := stage.Run(ctx, st); err != nil {
			t.Fatalf("первый прогон: %v", err)
		}
		if err := stage.Run(ctx, st); err != nil {
			t.Fatalf("повторный прогон: %v", err)
		}
		got, ok, err := readHeroBodyStats(p.DB)
		if err != nil || !ok {
			t.Fatalf("статы после повтора: ok=%v, err=%v", ok, err)
		}
		if got.Hunger != 10 || got.Thirst != 100 || got.Health != 90 {
			t.Fatalf("статы после повтора = %+v, want голод 10, жажда 100, здоровье 90", got)
		}
		var events int
		if err := p.DB.QueryRow(`SELECT COUNT(*) FROM events WHERE kind = ?`, bodyStatsEventKind).Scan(&events); err != nil {
			t.Fatalf("события body_stats: %v", err)
		}
		if events != 0 {
			t.Fatalf("событий body_stats = %d, want 0: Δ здоровья 10 ниже порога", events)
		}
	})

	t.Run("здоровье ниже 50 — строка телесного состояния", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		now := int64(600)
		seedBodyState(t, p, bodyStateSeed{Health: 40, Fatigue: 65, Comfort: 100, Spirit: 100, AppliedMin: now})

		st := &TurnState{WorldMin: now}
		if err := (&bodyStatsStage{db: p.DB}).Run(ctx, st); err != nil {
			t.Fatalf("body_stats: %v", err)
		}
		if st.BodyState == "" {
			t.Fatal("строка телесного состояния пуста при здоровье 40 и усталости 65")
		}
	})

	t.Run("слоя нет — стадия молчит", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		st := &TurnState{WorldMin: 600}
		if err := (&bodyStatsStage{db: p.DB}).Run(ctx, st); err != nil {
			t.Fatalf("body_stats: %v", err)
		}
		if _, ok, err := readHeroBodyStats(p.DB); err != nil || ok {
			t.Fatalf("без слоя состояния создан слой: ok=%v, err=%v", ok, err)
		}
		if st.BodyState != "" {
			t.Fatalf("строка телесного состояния без слоя: %q", st.BodyState)
		}
	})

	t.Run("посев здоровья 2 — deathStage даёт Farewell", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		now := int64(600)
		// Порог смерти deathHealthThreshold = 2 (LT-16.7): слой state с таким
		// здоровьем — тот же посев, что рождение даёт герою при критическом теле.
		seedBodyState(t, p, bodyStateSeed{Health: 2, Comfort: 100, Spirit: 100, AppliedMin: now})

		st := &TurnState{WorldMin: now, Reply: "обычный ответ"}
		if err := (&deathStage{db: p.DB}).Run(ctx, st); err != nil {
			t.Fatalf("death: %v", err)
		}
		if !st.Farewell {
			t.Fatal("сцена прощания не выдана при здоровье 2")
		}
	})
}

// TestBodyStatsStageWire — стадия body_stats стоит в конвейере после коммита
// хода (T-33-01): движение статов идёт по часам мира, а не до ответа сцены.
func TestBodyStatsStageWire(t *testing.T) {
	p, _ := newTestPipeline(t)
	names := make(map[string]int)
	for i, s := range p.stages() {
		names[s.Name()] = i
	}
	body, ok := names["body_stats"]
	if !ok {
		t.Fatal("стадии body_stats нет в конвейере")
	}
	commit, ok := names["commit"]
	if !ok {
		t.Fatal("стадии commit нет в конвейере")
	}
	if body < commit {
		t.Fatalf("body_stats (%d) стоит до commit (%d)", body, commit)
	}
}

// seedBodyState сеет слой состояния героя с мировой минутой применения.
func seedBodyState(t *testing.T, p *Pipeline, seed bodyStateSeed) {
	t.Helper()
	raw, err := json.Marshal(seed)
	if err != nil {
		t.Fatalf("marshal body state: %v", err)
	}
	if _, err := p.DB.Exec("character_layers",
		`INSERT INTO character_layers (character_id, layer, payload_json) VALUES (?, ?, ?)`,
		heroCharacterID, stateLayer, string(raw)); err != nil {
		t.Fatalf("insert body state: %v", err)
	}
}

// readAppliedMin читает мировую минуту прошлого применения движения.
func readAppliedMin(t *testing.T, p *Pipeline) int64 {
	t.Helper()
	var raw string
	if err := p.DB.QueryRow(
		`SELECT payload_json FROM character_layers WHERE character_id = ? AND layer = ?`,
		heroCharacterID, stateLayer).Scan(&raw); err != nil {
		t.Fatalf("слой состояния: %v", err)
	}
	var got struct {
		AppliedMin int64 `json:"applied_min"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("разбор слоя состояния: %v", err)
	}
	return got.AppliedMin
}
