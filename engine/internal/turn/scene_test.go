package turn

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"tns65/internal/book"
	"tns65/internal/db"
	"tns65/internal/psychotype"
	"tns65/internal/selector"
)

// sceneWorld — мир живой проводки Пилы и границы сцены: core для saw_state,
// scene_arc и хода, forge для снимка признаков сцены в world_meta.
type sceneWorld struct {
	pipeline *Pipeline
	core     *db.Handle
	forge    *db.Handle
}

// newSceneWorld поднимает базу мира с профилем героя (экстраверт-логик, K=1) и
// местом героя placeID; место 0 — строки character_state нет.
func newSceneWorld(t *testing.T, placeID int64) *sceneWorld {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world(scene).db")

	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(raw, "world", "shared"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate: %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs core: %v", err)
	}
	t.Cleanup(func() { _ = core.Close() })
	forge, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs forge: %v", err)
	}
	t.Cleanup(func() { _ = forge.Close() })

	metrics := make(map[string]float64, len(driftMetrics))
	for _, name := range driftMetrics {
		metrics[name] = 0
	}
	metrics["extraversion"], metrics["rationality"] = 1, 1
	rawLayer, err := json.Marshal(map[string]any{"metrics": metrics})
	if err != nil {
		t.Fatalf("Marshal слоя профиля: %v", err)
	}
	if _, err := core.Exec("character_layers",
		`INSERT INTO character_layers (character_id, layer, payload_json) VALUES (?, ?, ?)`,
		heroCharacterID, profileLayer, string(rawLayer)); err != nil {
		t.Fatalf("INSERT character_layers: %v", err)
	}
	if placeID != 0 {
		if _, err := core.Exec("character_state",
			`INSERT INTO character_state (character_id, place_id) VALUES (?, ?)`,
			heroCharacterID, placeID); err != nil {
			t.Fatalf("INSERT character_state: %v", err)
		}
	}

	// Пакета в тестах нет: лексикон не загружен, стоп-кран ход не прерывает и
	// коммит пишет строку turns (как в TestPipelineDelivers).
	packDir := filepath.Join(t.TempDir(), "packs", "ru")
	return &sceneWorld{
		pipeline: &Pipeline{DB: core, ForgeDB: forge, PackDir: packDir},
		core:     core,
		forge:    forge,
	}
}

// run прогоняет ход конвейером: ошибка хода — провал теста.
func (w *sceneWorld) run(t *testing.T, text string) {
	t.Helper()
	out, err := w.pipeline.Run(context.Background(), TurnInput{SessionID: 1, PlayerText: text, At: time.Now()})
	if err != nil {
		t.Fatalf("ход %q: %v", text, err)
	}
	if out.ReplyText == "" {
		t.Fatalf("ход %q: reply_text пуст", text)
	}
}

// TestSawWiredTurn — Пила подключена к живому ходу (D-155): рекомендация
// записывается в turns.saw_recommendation, а нить — в saw_state.
func TestSawWiredTurn(t *testing.T) {
	w := newSceneWorld(t, 0)
	if _, err := w.pipeline.Run(context.Background(), TurnInput{
		SessionID: 1, PlayerText: "Я иду по дороге к городу.", At: time.Now(),
	}); err != nil {
		t.Fatalf("Run: %v", err)
	}

	var rec int
	if err := w.core.QueryRow(`SELECT saw_recommendation FROM turns`).Scan(&rec); err != nil {
		t.Fatalf("turns.saw_recommendation: %v", err)
	}
	// K=1: один шаг Пилы даёт 0.08 < flat — рекомендация «Челнок», не «нет».
	if want := selector.RecommendationCode(selector.RecommendBank); rec != want {
		t.Errorf("saw_recommendation = %d, want %d (Челнок)", rec, want)
	}

	var n int
	if err := w.core.QueryRow(`SELECT COUNT(*) FROM saw_state WHERE character_id = ?`, heroCharacterID).Scan(&n); err != nil {
		t.Fatalf("saw_state: %v", err)
	}
	if n == 0 {
		t.Error("нить Пилы не записана в saw_state")
	}
}

// TestSawPhaseBreakFromWorldEvents — событие мира (неожиданная весть) сбивает
// фазу Пилы в живом ходе (D-199): нить уменьшается вдвое до шага хода.
func TestSawPhaseBreakFromWorldEvents(t *testing.T) {
	w := newSceneWorld(t, 0)
	w.run(t, "Я иду по дороге к городу.")

	var before float64
	if err := w.core.QueryRow(`SELECT value FROM saw_state WHERE character_id = ? AND thread_id = 0`,
		heroCharacterID).Scan(&before); err != nil {
		t.Fatalf("saw_state до события: %v", err)
	}
	if _, err := w.core.Exec("events",
		`INSERT INTO events (day, kind, payload_json, source) VALUES (0, 'news', '{"texts":["Весть"]}', 'core')`); err != nil {
		t.Fatalf("INSERT news: %v", err)
	}
	w.run(t, "Я иду по дороге к городу.")

	var after float64
	if err := w.core.QueryRow(`SELECT value FROM saw_state WHERE character_id = ? AND thread_id = 0`,
		heroCharacterID).Scan(&after); err != nil {
		t.Fatalf("saw_state после события: %v", err)
	}
	// K=1: rise = 0.08; сбой фазы даёт before/2 + 0.08 вместо before + 0.08.
	if want := before*0.5 + 0.08; !driftCloseEnough(after, want) {
		t.Errorf("нить после вести = %v, want %v (сбой фазы)", after, want)
	}
}

// TestSceneBoundaryTurn — граница сцены подключена к ходу (D-156): смена места
// обнуляет арку, повтор места растит её; снимок признаков живёт в world_meta.
func TestSceneBoundaryTurn(t *testing.T) {
	w := newSceneWorld(t, 42)
	w.run(t, "Я иду по дороге к городу.")

	var v float64
	if err := w.core.QueryRow(`SELECT value FROM scene_arc WHERE scene_id = 42`).Scan(&v); err != nil {
		t.Fatalf("scene_arc: %v", err)
	}
	// K=1: первый ход не граница, арка растёт на 0.08.
	if !driftCloseEnough(v, 0.08) {
		t.Errorf("арка первого хода = %v, want 0.08", v)
	}
	if sign, ok := readSceneSign(w.forge); !ok || sign.Place != 42 {
		t.Errorf("снимок сцены = %+v (ok=%v), want место 42", sign, ok)
	}

	// Герой перешёл в другое место: граница по месту, новая арка начинается с нуля.
	if _, err := w.core.Exec("character_state",
		`UPDATE character_state SET place_id = ? WHERE character_id = ?`, 43, heroCharacterID); err != nil {
		t.Fatalf("UPDATE character_state: %v", err)
	}
	w.run(t, "Я иду по дороге к городу.")
	if err := w.core.QueryRow(`SELECT value FROM scene_arc WHERE scene_id = 43`).Scan(&v); err != nil {
		t.Fatalf("scene_arc 43: %v", err)
	}
	if !driftCloseEnough(v, 0) {
		t.Errorf("арка после границы = %v, want 0", v)
	}
	if sign, ok := readSceneSign(w.forge); !ok || sign.Place != 43 {
		t.Errorf("снимок сцены после границы = %+v (ok=%v), want место 43", sign, ok)
	}
}

// TestSceneBoundaryDetectorKind — стадия различает причины границы и не считает
// границей первый ход (D-156).
func TestSceneBoundaryDetectorKind(t *testing.T) {
	w := newSceneWorld(t, 7)
	stage := &sceneStage{db: w.core, forge: w.forge, cfg: selector.DefaultSawConfig()}
	st := &TurnState{WorldMin: 0, Prepath: Prepath{Frame: SceneFrame{HeroPlaceID: 7}}}

	if err := stage.Run(context.Background(), st); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if st.SceneBoundary.Changed {
		t.Errorf("первый ход дал границу: %+v", st.SceneBoundary)
	}

	// Новый день мира — граница по времени.
	st = &TurnState{WorldMin: 2 * book.DayMinutes, Prepath: Prepath{Frame: SceneFrame{HeroPlaceID: 7}}}
	if err := stage.Run(context.Background(), st); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !st.SceneBoundary.Changed || st.SceneBoundary.Reason != selector.ReasonTime {
		t.Errorf("смена дня: %+v, want границу по времени", st.SceneBoundary)
	}
}

// TestSawLinkOf — связь настроения реплики с психотипом (LT-09.9): тип связи
// задаёт порог expressiveness, а множитель наклона растёт линейно от веса.
func TestSawLinkOf(t *testing.T) {
	cases := []struct {
		name   string
		mood   string
		matrix psychotype.Matrix
		link   selector.MoodLink
		mult   float64
	}{
		{"настроения нет", "", psychotype.Matrix{"expressiveness": 1}, selector.MoodNeutral, 0},
		{"выразительный", "радость", psychotype.Matrix{"expressiveness": 1}, selector.MoodEcho, 1.25},
		{"середина", "радость", psychotype.Matrix{"expressiveness": 0.5}, selector.MoodEcho, 1.0},
		{"сдержанный", "радость", psychotype.Matrix{"expressiveness": 0}, selector.MoodCounterpoint, 0.75},
		{"ниже середины", "радость", psychotype.Matrix{"expressiveness": 0.1}, selector.MoodCounterpoint, 0.8},
		{"матрицы нет", "радость", nil, selector.MoodCounterpoint, 0.75},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st := &TurnState{Psychotype: c.matrix, Prepath: Prepath{Mood: c.mood}}
			link, mult := sawLinkOf(st)
			if link != c.link {
				t.Errorf("sawLinkOf link = %v, want %v", link, c.link)
			}
			if !driftCloseEnough(mult, c.mult) {
				t.Errorf("sawLinkOf mult = %v, want %v", mult, c.mult)
			}
		})
	}
}

// TestSawThreadOf — нить отношений хода (LT-09.3): названное лицо, иначе первое
// именованное лицо труппы; божество и герой нитью не становятся.
func TestSawThreadOf(t *testing.T) {
	roster := &Roster{NPCs: []NPC{
		{ID: heroCharacterID, Name: "Герой"},
		{ID: 3, Name: "Оракул", Deity: true},
		{ID: 5, Name: "Иван"},
		{ID: 6, Name: "Марфа"},
	}}

	st := &TurnState{Roster: roster, Input: TurnInput{PlayerText: "Марфа, ты здесь?"}}
	if got := sawThreadOf(st); got != 6 {
		t.Errorf("нить по названному лицу = %d, want 6", got)
	}
	st = &TurnState{Roster: roster, Input: TurnInput{PlayerText: "осмотреться"}}
	if got := sawThreadOf(st); got != 5 {
		t.Errorf("нить по первому лицу = %d, want 5", got)
	}
	if got := sawThreadOf(&TurnState{}); got != 0 {
		t.Errorf("нить без труппы = %d, want 0", got)
	}
}
