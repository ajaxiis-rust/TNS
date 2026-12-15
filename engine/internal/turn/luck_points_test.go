package turn

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"tns65/internal/db"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

// newLuckTestWorld создаёт мир с хэндлами core (events) и forge (world_meta)
// для проверки потока ГСЧ удачи (D-194) по карте писателей T-01-07.
func newLuckTestWorld(t *testing.T) (*db.Handle, *db.Handle) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world(alpha).db")
	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(raw, "world", "shared"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate: %v", err)
	}
	_ = raw.Close()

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
	if _, err := forge.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES ('slug', '"alpha"')`); err != nil {
		t.Fatalf("world_meta.slug: %v", err)
	}
	return core, forge
}

// TestLuckThreePoints — T-37-11 (D-194, «Проверка»): три точки входа удачи
// вызывают NewLuck/Roll, пополняют журнал событием luck_roll и продолжают
// поток ГСЧ от снапшота: последовательные броски берут разные r, снапшот растёт,
// ReplayRolls воспроизводит всю последовательность журнала.
func TestLuckThreePoints(t *testing.T) {
	core, forge := newLuckTestWorld(t)
	if _, err := core.Exec("characters",
		`INSERT INTO characters (id, name, psychotype, estate, card_json) VALUES (3, 'Иван', 'ENTJ', 'купец', '{}')`); err != nil {
		t.Fatalf("insert characters: %v", err)
	}

	stage := &prepathStage{db: core, forge: forge}
	run := func() {
		t.Helper()
		st := &TurnState{
			Input:  TurnInput{SessionID: 1, PlayerText: "Иван, отзовись."},
			Roster: &Roster{NPCs: []NPC{{ID: 3, Name: "Иван"}}},
			Troupe: NewTroupe(core),
		}
		if err := stage.Run(context.Background(), st); err != nil {
			t.Fatalf("prepath: %v", err)
		}
	}
	run() // первая встреча: точка встречи.
	run() // повторное обращение: точка назначения тайны.

	clock := testkit.NewClock()
	lastActive := clock.Now()
	clock.Advance(24 * time.Hour)
	if _, err := advanceAbsenceWithForge(core, forge, clock, nil, lastActive); err != nil {
		t.Fatalf("advanceAbsenceWithForge: %v", err)
	}

	events, err := workshop.LoadRollEvents(core)
	if err != nil {
		t.Fatalf("LoadRollEvents: %v", err)
	}
	points := map[string]int{}
	rs := map[float64]bool{}
	for _, ev := range events {
		points[ev.Point]++
		rs[ev.R] = true
		if ev.CharacterID == 0 {
			t.Fatalf("luck_roll без лица: %+v", ev)
		}
		if ev.P <= 0 {
			t.Fatalf("luck_roll с нулевой вероятностью: %+v", ev)
		}
	}
	for _, want := range []string{
		workshop.LuckPointEncounter,
		workshop.LuckPointSecret,
		workshop.LuckPointSurvival,
	} {
		if points[want] == 0 {
			t.Fatalf("точка %q не сработала: %+v", want, points)
		}
	}
	if len(rs) != len(events) {
		t.Fatalf("последовательные броски повторили r: событий %d, различных r %d", len(events), len(rs))
	}

	c, ok, err := workshop.NewLuck(forge, "alpha").LoadCheckpoint()
	if err != nil {
		t.Fatalf("LoadCheckpoint: %v", err)
	}
	if !ok || c.Draws != uint64(len(events)) {
		t.Fatalf("снапшот ГСЧ = (%+v, %v), want Draws=%d", c, ok, len(events))
	}
	if matched := workshop.ReplayRolls(workshop.Checkpoint{Seed: c.Seed}, events); matched != len(events) {
		t.Fatalf("ReplayRolls совпало %d бросков из %d", matched, len(events))
	}

	var rows int
	if err := core.QueryRow(`SELECT COUNT(*) FROM events WHERE kind = ?`, "luck_roll").Scan(&rows); err != nil {
		t.Fatalf("COUNT(events luck_roll): %v", err)
	}
	if rows != len(events) {
		t.Fatalf("событий luck_roll в базе %d, прочитано %d", rows, len(events))
	}
}
