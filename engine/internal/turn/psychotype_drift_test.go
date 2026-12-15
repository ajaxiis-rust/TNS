package turn

import (
	"context"
	"encoding/json"
	"math"
	"path/filepath"
	"strings"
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
// и голос уже разобраны T-22-13) и конвейер подстройки психотипа.
func newDriftWorld(t *testing.T) *driftWorld {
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
		pipeline: &Pipeline{DB: core, ForgeDB: forge},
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

// TestPsychotypeDriftMovesMetrics — реплика длины 60 слов двигает
// expressiveness по EMA со сдвигом не больше ±0.10, остальные метрики не
// меняет; матрица пересчитана и записана в world_meta.
func TestPsychotypeDriftMovesMetrics(t *testing.T) {
	w := newDriftWorld(t)
	w.run(t, strings.Repeat("слово ", signalWordsFull))

	want := signalWeight * psychotypeEmaAlpha // 0.4·0.25 = 0.10
	got := w.metrics(t)
	if len(got) != len(driftMetrics) {
		t.Fatalf("метрик профиля: %d, want %d", len(got), len(driftMetrics))
	}
	shifted := 0
	for name, v := range got {
		expected := 0.0
		if name == "expressiveness" {
			expected = want
		}
		if !driftCloseEnough(v, expected) {
			t.Errorf("метрика %s = %v, want %v", name, v, expected)
		}
		if v != 0 {
			shifted++
		}
	}
	if shifted != 1 {
		t.Fatalf("сдвинутых метрик: %d, want 1", shifted)
	}
	if got := got["expressiveness"]; got > psychotypeMaxShift+1e-9 {
		t.Errorf("сдвиг expressiveness = %v, want ≤ %v", got, psychotypeMaxShift)
	}

	matrix := psychotype.Read(w.forge)
	if len(matrix) != len(driftMetrics) {
		t.Fatalf("ключей матрицы: %d, want %d", len(matrix), len(driftMetrics))
	}
	if got := matrix["expressiveness"]; !driftCloseEnough(got, (want+1)/2) {
		t.Errorf("вес expressiveness = %v, want %v", got, (want+1)/2)
	}
	if got := matrix["structure"]; !driftCloseEnough(got, 0.5) {
		t.Errorf("вес structure = %v, want 0.5", got)
	}

	// Следующий ход читает пересчитанную матрицу в состояние.
	st := w.pipeline.newTurnState(TurnInput{SessionID: 1, PlayerText: "Я иду."}, time.Now())
	if got := st.Psychotype["expressiveness"]; !driftCloseEnough(got, (want+1)/2) {
		t.Errorf("вес expressiveness в состоянии хода = %v, want %v", got, (want+1)/2)
	}
}

// TestPsychotypeDriftAccumulates — подстройка приращивает метрики по EMA, а не
// пересчитывает профиль заново: второй ход даёт второй шаг (B-06.2).
func TestPsychotypeDriftAccumulates(t *testing.T) {
	w := newDriftWorld(t)
	long := strings.Repeat("слово ", signalWordsFull)
	w.run(t, long)
	w.run(t, long)

	// Первый ход: 0 → 0.1. Второй: ema = 0.1·0.75 + 0.4·0.25 = 0.175.
	first := signalWeight * psychotypeEmaAlpha
	want := first*0.75 + signalWeight*psychotypeEmaAlpha
	got := w.metrics(t)
	if !driftCloseEnough(got["expressiveness"], want) {
		t.Errorf("метрика expressiveness = %v, want %v", got["expressiveness"], want)
	}
	if got["expressiveness"] <= first {
		t.Errorf("метрика expressiveness не накопилась: %v ≤ %v", got["expressiveness"], first)
	}
	if got := got["extraversion"]; got != 0 {
		t.Errorf("метрика extraversion = %v, want 0", got)
	}
}

// TestPsychotypeDriftPreservesBirthSnapshot — оси и голос остаются снимком
// рождения (D-22-2): подстройка трогает только метрики, код выводится из знаков
// осей и не меняется.
func TestPsychotypeDriftPreservesBirthSnapshot(t *testing.T) {
	w := newDriftWorld(t)
	w.run(t, strings.Repeat("слово ", signalWordsFull))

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

// TestPsychotypeDriftEmptyReply — пустая реплика сигналов не даёт: профиль не
// меняется, матрицы в world_meta нет.
func TestPsychotypeDriftEmptyReply(t *testing.T) {
	w := newDriftWorld(t)
	stage := &psychotypeDriftStage{db: w.core, forge: w.forge}
	if err := stage.Run(context.Background(), &TurnState{Input: TurnInput{PlayerText: "   "}}); err != nil {
		t.Fatalf("Run: %v", err)
	}

	for name, v := range w.metrics(t) {
		if v != 0 {
			t.Errorf("метрика %s = %v после пустой реплики, want 0", name, v)
		}
	}
	if matrix := psychotype.Read(w.forge); len(matrix) != 0 {
		t.Errorf("матрица после пустой реплики = %v, want пусто", matrix)
	}
}

// TestPsychotypeDriftAtMostTwoMetrics — реплика с вопросом двигает не больше
// двух метрик: expressiveness (длина) и sociability («?»).
func TestPsychotypeDriftAtMostTwoMetrics(t *testing.T) {
	w := newDriftWorld(t)
	w.run(t, strings.Repeat("слово ", signalWordsFull)+"?")

	shifted := 0
	for name, v := range w.metrics(t) {
		if v == 0 {
			continue
		}
		shifted++
		if name != "expressiveness" && name != "sociability" {
			t.Errorf("метрика %s = %v сдвинута, want только expressiveness/sociability", name, v)
		}
	}
	if shifted != 2 {
		t.Fatalf("сдвинутых метрик: %d, want 2", shifted)
	}
}

// TestPsychotypeDriftEmaClamp — шаг EMA зажат к ±0.10: сильный сигнал не
// проскакивает предел, метрика на границе не меняется.
func TestPsychotypeDriftEmaClamp(t *testing.T) {
	metrics := map[string]float64{"expressiveness": 0}
	strong := []signal{{metric: "expressiveness", value: 1}}
	if shifted := shiftMetrics(metrics, strong, psychotypeMaxMetrics); len(shifted) != 1 {
		t.Fatalf("сдвинутых метрик: %d, want 1", len(shifted))
	}
	if got := metrics["expressiveness"]; !driftCloseEnough(got, psychotypeMaxShift) {
		t.Errorf("сдвиг expressiveness = %v, want кламп %v", got, psychotypeMaxShift)
	}
	// Второй шаг: ema = 0.1·0.75 + 1·0.25 = 0.325, Δ = 0.225 → кламп 0.1.
	shiftMetrics(metrics, strong, psychotypeMaxMetrics)
	if got := metrics["expressiveness"]; !driftCloseEnough(got, 2*psychotypeMaxShift) {
		t.Errorf("сдвиг expressiveness = %v, want %v", got, 2*psychotypeMaxShift)
	}

	atLimit := map[string]float64{"expressiveness": 1}
	if shifted := shiftMetrics(atLimit, strong, psychotypeMaxMetrics); len(shifted) != 0 {
		t.Errorf("метрика на границе сдвинута: %v", shifted)
	}
}

// TestPsychotypeDriftDoesNotBlockTurn — сбой записи матрицы ход не валит:
// профиль обновлён хэндлом core, ответ игроку доставлен.
func TestPsychotypeDriftDoesNotBlockTurn(t *testing.T) {
	w := newDriftWorld(t)
	if err := w.forge.Close(); err != nil {
		t.Fatalf("Close forge: %v", err)
	}

	out, err := w.pipeline.Run(context.Background(), TurnInput{
		SessionID:  1,
		PlayerText: strings.Repeat("слово ", signalWordsFull),
		At:         time.Now(),
	})
	if err != nil {
		t.Fatalf("ход со сломанным хэндлом матрицы: %v", err)
	}
	if out.ReplyText == "" {
		t.Fatal("ответ игроку пуст")
	}
	want := signalWeight * psychotypeEmaAlpha
	if got := w.metrics(t)["expressiveness"]; !driftCloseEnough(got, want) {
		t.Errorf("метрика expressiveness = %v, want %v", got, want)
	}
}

// TestSignalsOf — сигналы реплики: пустая реплика их не даёт, длина 60 слов
// даёт полный expressiveness, «?» — sociability, «!» и CAPS — expressiveness;
// значения зажаты к [−1,1].
func TestSignalsOf(t *testing.T) {
	if got := signalsOf(""); len(got) != 0 {
		t.Errorf("signalsOf(пусто) = %v, want пусто", got)
	}
	if got := signalsOf("   "); len(got) != 0 {
		t.Errorf("signalsOf(пробелы) = %v, want пусто", got)
	}

	if got := signalValue(t, signalsOf(strings.Repeat("слово ", signalWordsFull)), "expressiveness"); !driftCloseEnough(got, signalWeight) {
		t.Errorf("сигнал длины = %v, want %v", got, signalWeight)
	}
	if got := signalValue(t, signalsOf("Почему небо красное?"), "sociability"); got <= 0 {
		t.Errorf("сигнал вопроса = %v, want > 0", got)
	}
	if got := signalValue(t, signalsOf("Стой!"), "expressiveness"); got <= 0 {
		t.Errorf("сигнал восклицания = %v, want > 0", got)
	}
	if got := signalValue(t, signalsOf("СТОЙ"), "expressiveness"); got <= 0 {
		t.Errorf("сигнал капса = %v, want > 0", got)
	}
	for _, sig := range signalsOf(strings.Repeat("слово ", 1000) + "?!") {
		if sig.value < -1 || sig.value > 1 {
			t.Errorf("сигнал %s = %v, want [−1,1]", sig.metric, sig.value)
		}
	}
}

// signalValue — значение сигнала метрики; метрики нет — провал теста.
func signalValue(t *testing.T, signals []signal, metric string) float64 {
	t.Helper()
	for _, sig := range signals {
		if sig.metric == metric {
			return sig.value
		}
	}
	t.Fatalf("сигнала %s нет в %v", metric, signals)
	return 0
}
