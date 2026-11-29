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

// driftWorld — мир T-22-15: живой профиль психотипа слоем profile и два хэндла —
// core для профиля, forge для матрицы.
type driftWorld struct {
	pipeline *Pipeline
	core     *db.Handle
	forge    *db.Handle
}

// newDriftWorld поднимает базу мира с профилем рождения (оси, 14 нулевых метрик
// и голос уже разобраны T-22-13) и конвейер с детерминированным броском ГПСЧ.
func newDriftWorld(t *testing.T, draw func() float64) *driftWorld {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world(drift).db")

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
	rawLayer, err := json.Marshal(map[string]any{
		"axes":    map[string]float64{"E/I": 0.4, "N/S": -0.2, "T/F": 0.3, "J/P": -0.1},
		"metrics": metrics,
		"voice":   map[string]string{"voice": "низкий", "language": "ru", "narration": "от третьего лица"},
	})
	if err != nil {
		t.Fatalf("Marshal слоя профиля: %v", err)
	}
	if _, err := core.Exec("character_layers",
		`INSERT INTO character_layers (character_id, layer, payload_json) VALUES (?, ?, ?)`,
		heroCharacterID, profileLayer, string(rawLayer)); err != nil {
		t.Fatalf("INSERT character_layers: %v", err)
	}

	return &driftWorld{
		pipeline: &Pipeline{DB: core, ForgeDB: forge, Draw: draw},
		core:     core,
		forge:    forge,
	}
}

// metrics читает метрики профиля из слоя profile.
func (w *driftWorld) metrics(t *testing.T) map[string]float64 {
	t.Helper()
	_, got, err := readProfileMetrics(w.core)
	if err != nil {
		t.Fatalf("readProfileMetrics: %v", err)
	}
	return got
}

// layer читает слой профиля целиком.
func (w *driftWorld) layer(t *testing.T) map[string]json.RawMessage {
	t.Helper()
	layer, _, err := readProfileMetrics(w.core)
	if err != nil {
		t.Fatalf("readProfileMetrics: %v", err)
	}
	return layer
}

// run прогоняет ход конвейером: ошибка хода — провал теста.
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

// driftCloseEnough сравнивает значения метрик с точностью шага.
func driftCloseEnough(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// TestPsychotypeDriftMovesMetrics — реплика с явным признаком (вопрос) двигает
// ровно две метрики на заданный шаг, остальные не меняет; матрица пересчитана и
// записана в world_meta.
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
		if !driftCloseEnough(v, expected) {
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
	if got := matrix["analysis"]; !driftCloseEnough(got, (psychotypeDriftStep+1)/2) {
		t.Errorf("вес analysis = %v, want %v", got, (psychotypeDriftStep+1)/2)
	}
	if got := matrix["structure"]; !driftCloseEnough(got, 0.5) {
		t.Errorf("вес structure = %v, want 0.5", got)
	}

	// Следующий ход читает пересчитанную матрицу в состояние.
	st := w.pipeline.newTurnState(TurnInput{SessionID: 1, PlayerText: "Я иду."}, time.Now())
	if got := st.Psychotype["intuition"]; !driftCloseEnough(got, (psychotypeDriftStep+1)/2) {
		t.Errorf("вес intuition в состоянии хода = %v, want %v", got, (psychotypeDriftStep+1)/2)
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
	if !driftCloseEnough(got["analysis"], want) {
		t.Errorf("метрика analysis = %v, want %v", got["analysis"], want)
	}
	if !driftCloseEnough(got["intuition"], want) {
		t.Errorf("метрика intuition = %v, want %v", got["intuition"], want)
	}
	if got := got["extraversion"]; got != 0 {
		t.Errorf("метрика extraversion = %v, want 0", got)
	}
}

// TestPsychotypeDriftPreservesBirthSnapshot — оси и голос остаются снимком
// рождения (D-22-2): подстройка трогает только метрики, код выводится из знаков
// осей и не меняется.
func TestPsychotypeDriftPreservesBirthSnapshot(t *testing.T) {
	w := newDriftWorld(t, func() float64 { return 0 })
	w.run(t, "Почему небо красное?")

	layer := w.layer(t)
	var axes map[string]float64
	if err := json.Unmarshal(layer["axes"], &axes); err != nil {
		t.Fatalf("оси слоя: %v", err)
	}
	wantAxes := map[string]float64{"E/I": 0.4, "N/S": -0.2, "T/F": 0.3, "J/P": -0.1}
	for name, want := range wantAxes {
		if !driftCloseEnough(axes[name], want) {
			t.Errorf("ось %s = %v, want %v", name, axes[name], want)
		}
	}
	var voice map[string]string
	if err := json.Unmarshal(layer["voice"], &voice); err != nil {
		t.Fatalf("голос слоя: %v", err)
	}
	if voice["voice"] != "низкий" || voice["language"] != "ru" || voice["narration"] != "от третьего лица" {
		t.Errorf("голос = %v, want снимок рождения", voice)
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
// выше вероятности оставляет профиль прежним; шанс и шаг — из механики №39.
func TestPsychotypeDriftChanceGate(t *testing.T) {
	if psychotypeDriftChance != 0.15 {
		t.Fatalf("вероятность подстройки = %v, want 0.15", psychotypeDriftChance)
	}
	if psychotypeDriftStep != 0.05 {
		t.Fatalf("шаг подстройки = %v, want 0.05", psychotypeDriftStep)
	}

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
	if got := w.metrics(t)["analysis"]; !driftCloseEnough(got, psychotypeDriftStep) {
		t.Errorf("метрика analysis = %v, want %v", got, psychotypeDriftStep)
	}
}

// TestObservePsychotype — таблица семи признаков реплики: первый по приоритету,
// нейтральная реплика без признака, слово сверяется целиком.
func TestObservePsychotype(t *testing.T) {
	if len(psychotypeSignals) != 7 {
		t.Fatalf("признаков реплики: %d, want 7", len(psychotypeSignals))
	}
	for _, sig := range psychotypeSignals {
		if len(sig.delta) == 0 || len(sig.delta) > 2 {
			t.Errorf("признак %q двигает %d метрик, want 1–2", sig.name, len(sig.delta))
		}
	}

	cases := []struct {
		text string
		want string
	}{
		{"Почему небо красное?", "вопрос"},
		{"Иди за мной немедленно.", "приказ"},
		{"Сначала собери вещи, затем выходи.", "план"},
		{"Представь, что дверь открыта.", "воображение"},
		{"Мне грустно.", "чувство"},
		{"Спасибо, друг.", "общение"},
		{"Значит, это факт.", "вывод"},
		{"Я иду по дороге к городу.", ""},
		{"Мысль о доме не уходит.", ""},
	}
	for _, c := range cases {
		if got := observePsychotype(c.text).name; got != c.want {
			t.Errorf("признак реплики %q = %q, want %q", c.text, got, c.want)
		}
	}
}
