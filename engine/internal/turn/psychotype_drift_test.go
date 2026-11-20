package turn

import (
	"context"
	"encoding/json"
	"math"
	"path/filepath"
	"testing"
	"time"

	"tns65/internal/db"
	"tns65/internal/psychotype"
)

// driftMetrics — 14 метрик профиля в каноническом порядке birth/data/metrics.json.
var driftMetrics = []string{
	"extraversion", "sociability", "expressiveness", "initiative",
	"intuition", "abstractness", "foresight", "imagination",
	"rationality", "logic", "analysis",
	"orderliness", "decisiveness", "structure",
}

// driftWorld — копия мира шага 5: профиль из player_profile и два хэндла —
// core для профиля, forge для матрицы.
type driftWorld struct {
	pipeline *Pipeline
	core     *db.Handle
	forge    *db.Handle
}

// newDriftWorld открывает базу мира с профилем из 14 нулевых метрик (шаг 4.2
// уже отработал) и алгоритм хода с детерминированным броском ГПСЧ.
func newDriftWorld(t *testing.T, draw func() float64) *driftWorld {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "world(drift).db")

	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(raw, "world", "shared"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate: %v", err)
	}
	metrics := make(map[string]float64, len(driftMetrics))
	for _, name := range driftMetrics {
		metrics[name] = 0
	}
	rawMetrics, err := json.Marshal(metrics)
	if err != nil {
		_ = raw.Close()
		t.Fatalf("Marshal метрик: %v", err)
	}
	if _, err := raw.Exec(`INSERT INTO player_profile (id, axes_json, metrics_json, type_code, voice_json, updated_at)
		VALUES (1, '{}', ?, 'ENTJ', '{}', '2026-01-01T00:00:00Z')`, string(rawMetrics)); err != nil {
		_ = raw.Close()
		t.Fatalf("INSERT player_profile: %v", err)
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

	return &driftWorld{
		pipeline: &Pipeline{DB: core, DriftDB: core, ForgeDB: forge, Draw: draw},
		core:     core,
		forge:    forge,
	}
}

// metrics читает метрики профиля из player_profile.
func (w *driftWorld) metrics(t *testing.T) map[string]float64 {
	t.Helper()
	got, err := readPlayerMetrics(w.core)
	if err != nil {
		t.Fatalf("readPlayerMetrics: %v", err)
	}
	return got
}

// run прогоняет ход алгоритмом хода: ошибка хода — провал теста.
func (w *driftWorld) run(t *testing.T, text string) {
	t.Helper()
	out, err := w.pipeline.Run(context.Background(), TurnInput{SessionID: 1, PlayerText: text, At: time.Now()})
	if err != nil {
		t.Fatalf("ход %q: %v", text, err)
	}
	if out.ReplyText == "" {
		t.Fatalf("ход %q: reply_text пуст", text)
	}
}

// closeEnough сравнивает значения метрик с точностью шага.
func closeEnough(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// TestPsychotypeDriftMovesMetrics — реплика с явным признаком (вопрос) двигает
// ровно две метрики на заданный шаг, остальные не меняет; матрица пересчитана и
// записана в world_meta (шаг 5).
func TestPsychotypeDriftMovesMetrics(t *testing.T) {
	w := newDriftWorld(t, func() float64 { return 0 })
	w.run(t, "Почему небо красное?")

	want := map[string]float64{"analysis": psychotypeDriftStep, "intuition": psychotypeDriftStep}
	got := w.metrics(t)
	if len(got) != len(driftMetrics) {
		t.Fatalf("метрик профиля: %d, want %d", len(got), len(driftMetrics))
	}
	shifted := 0
	for name, v := range got {
		expected, ok := want[name]
		if !ok {
			expected = 0
		}
		if !closeEnough(v, expected) {
			t.Errorf("метрика %s = %v, want %v", name, v, expected)
		}
		if v != 0 {
			shifted++
		}
	}
	if shifted != 2 {
		t.Fatalf("сдвинутых метрик: %d, want 2", shifted)
	}

	matrix := psychotype.Read(w.forge)
	if len(matrix) != len(driftMetrics) {
		t.Fatalf("ключей матрицы: %d, want %d", len(matrix), len(driftMetrics))
	}
	if got := matrix["analysis"]; !closeEnough(got, (psychotypeDriftStep+1)/2) {
		t.Errorf("вес analysis = %v, want %v", got, (psychotypeDriftStep+1)/2)
	}
	if got := matrix["structure"]; !closeEnough(got, 0.5) {
		t.Errorf("вес structure = %v, want 0.5", got)
	}
}

// TestPsychotypeDriftAccumulates — подстройка приращивает метрики, а не
// пересчитывает профиль заново: второй ход даёт второй шаг (B-06.2).
func TestPsychotypeDriftAccumulates(t *testing.T) {
	w := newDriftWorld(t, func() float64 { return 0 })
	w.run(t, "Почему небо красное?")
	w.run(t, "Почему вода мокрая?")

	got := w.metrics(t)
	want := 2 * psychotypeDriftStep
	if !closeEnough(got["analysis"], want) {
		t.Errorf("метрика analysis = %v, want %v", got["analysis"], want)
	}
	if !closeEnough(got["intuition"], want) {
		t.Errorf("метрика intuition = %v, want %v", got["intuition"], want)
	}
	if got := w.metrics(t)["extraversion"]; got != 0 {
		t.Errorf("метрика extraversion = %v, want 0", got)
	}
}

// TestPsychotypeDriftNeutral — нейтральная реплика профиль не меняет: матрицы
// в world_meta нет, метрики на нуле.
func TestPsychotypeDriftNeutral(t *testing.T) {
	w := newDriftWorld(t, func() float64 { return 0 })
	w.run(t, "Я иду по дороге к городу.")

	for name, v := range w.metrics(t) {
		if v != 0 {
			t.Errorf("метрика %s = %v после нейтральной реплики, want 0", name, v)
		}
	}
	if matrix := psychotype.Read(w.forge); len(matrix) != 0 {
		t.Errorf("матрица после нейтральной реплики = %v, want пусто", matrix)
	}
}

// TestPsychotypeDriftChanceGate — подстройка — умеренно редкое событие: бросок
// выше вероятности оставляет профиль прежним.
func TestPsychotypeDriftChanceGate(t *testing.T) {
	w := newDriftWorld(t, func() float64 { return psychotypeDriftChance })
	w.run(t, "Почему небо красное?")

	if got := w.metrics(t)["analysis"]; got != 0 {
		t.Errorf("метрика analysis = %v при несработавшей вероятности, want 0", got)
	}
}

// TestPsychotypeDriftDoesNotBlockTurn — сбой записи матрицы ход не валит:
// профиль обновлён хэндлом core, ответ игроку доставлен.
func TestPsychotypeDriftDoesNotBlockTurn(t *testing.T) {
	w := newDriftWorld(t, func() float64 { return 0 })
	if err := w.forge.Close(); err != nil {
		t.Fatalf("Close forge: %v", err)
	}

	out, err := w.pipeline.Run(context.Background(), TurnInput{
		SessionID:  1,
		PlayerText: "Почему небо красное?",
		At:         time.Now(),
	})
	if err != nil {
		t.Fatalf("ход со сломанным хэндлом матрицы: %v", err)
	}
	if out.ReplyText == "" {
		t.Fatal("ответ игроку пуст")
	}
	if got := w.metrics(t)["analysis"]; !closeEnough(got, psychotypeDriftStep) {
		t.Errorf("метрика analysis = %v, want %v", got, psychotypeDriftStep)
	}
}

// TestObservePsychotype — признаки реплики: первый по приоритету, нейтральная
// реплика без признака.
func TestObservePsychotype(t *testing.T) {
	cases := []struct {
		text string
		want string
	}{
		{"Почему небо красное?", "вопрос"},
		{"Сначала собери вещи, затем выходи.", "план"},
		{"Спасибо, друг.", "общение"},
		{"Мне грустно.", "чувство"},
		{"Я иду по дороге к городу.", ""},
		{"Мысль о доме не уходит.", ""},
	}
	for _, c := range cases {
		if got := observePsychotype(c.text).name; got != c.want {
			t.Errorf("признак реплики %q = %q, want %q", c.text, got, c.want)
		}
	}
}
