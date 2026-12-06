package turn

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"strings"
	"unicode"

	"tns65/internal/db"
	"tns65/internal/psychotype"
)

// Пассивная подстройка психотипа по ходам (механика №39): после коммита хода
// сигналы реплики игрока двигают одну-две метрики профиля по EMA — сигнальный
// Director без вопросов игроку и без LLM. Психотип не пересчитывается заново
// (B-06.2): метрики приращиваются по наблюдениям, а оси и голос остаются
// снимком рождения (D-22-2), код выводится из знаков осей.

const (
	// psychotypeEmaAlpha — доля сигнала в EMA метрики: α=0.25 из первоисточника
	// (jungian-profiler BLEND_CONFIG.emaAlpha).
	psychotypeEmaAlpha = 0.25
	// psychotypeMaxShift — предел сдвига метрики за ход: Δ кламп ±0.10.
	psychotypeMaxShift = 0.10
	// psychotypeMaxMetrics — сколько метрик профиля двигает одна реплика.
	psychotypeMaxMetrics = 2
	// signalWordsFull — длина реплики в словах, дающая полный сигнал длины.
	signalWordsFull = 60
	// signalWeight — вес поведенческого сигнала реплики в [0,1]: EMA переводит
	// его в шаг не больше клампа.
	signalWeight = 0.4

	// profileLayer — слой живого профиля психотипа героя в character_layers
	// (D-22-2): оси, метрики и голос. Пишет writer core.
	profileLayer = "profile"
	// profileMetricsKey — ключ метрик внутри слоя профиля.
	profileMetricsKey = "metrics"
)

// signal — поведенческий признак реплики: метрика профиля и значение в [−1,1].
// Знак задаёт направление сдвига, модуль — силу сигнала.
type signal struct {
	metric string
	value  float64
}

// signalsOf — сигналы реплики для подстройки психотипа (механика №39): длина
// реплики двигает expressiveness, «?» — sociability, «!» и CAPS —
// expressiveness. Пустая реплика сигналов не даёт; значения зажаты к [−1,1].
func signalsOf(text string) []signal {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	var signals []signal
	if words := len(strings.Fields(text)); words > 0 {
		signals = append(signals, signal{metric: "expressiveness", value: lengthSignal(words)})
	}
	if strings.Contains(text, "?") {
		signals = append(signals, signal{metric: "sociability", value: signalWeight})
	}
	if strings.Contains(text, "!") || isShouting(text) {
		signals = append(signals, signal{metric: "expressiveness", value: signalWeight})
	}
	for i := range signals {
		signals[i].value = clampMetric(signals[i].value)
	}
	return signals
}

// lengthSignal — сигнал длины реплики: 60 слов дают полный вес, дальше — плато.
func lengthSignal(words int) float64 {
	if words <= 0 {
		return 0
	}
	return math.Min(float64(words)/signalWordsFull, 1) * signalWeight
}

// isShouting — реплика капсом: не меньше двух букв, и все они заглавные.
func isShouting(text string) bool {
	letters, upper := 0, 0
	for _, r := range text {
		if !unicode.IsLetter(r) {
			continue
		}
		letters++
		if unicode.IsUpper(r) {
			upper++
		}
	}
	return letters > 1 && upper == letters
}

// psychotypeDriftStage — стадия подстройки психотипа после коммита хода:
// сигналы реплики двигают одну-две метрики профиля по EMA с клампом сдвига.
// Профиль пишется слоем profile в character_layers хэндлом core, матрица
// пересчитывается и пишется в world_meta.psychotype_matrix хэндлом forge.
type psychotypeDriftStage struct {
	db    *db.Handle // core: профиль в character_layers
	forge *db.Handle // forge: матрица в world_meta; nil — матрица не пишется
}

func (*psychotypeDriftStage) Name() string { return "psychotype" }

func (s *psychotypeDriftStage) Run(_ context.Context, st *TurnState) error {
	if s.db == nil || st.Command != nil {
		return nil
	}
	signals := signalsOf(st.Input.PlayerText)
	if len(signals) == 0 {
		return nil
	}
	layer, metrics, err := readProfileMetrics(s.db)
	if err != nil || len(metrics) == 0 {
		return nil
	}
	shifted := shiftMetrics(metrics, signals, psychotypeMaxMetrics)
	if len(shifted) == 0 {
		return nil
	}
	// Сбой подстройки ход не валит: ход уже закоммичен, профиль — украшение
	// следующего хода, а не его условие.
	_ = writeProfileMetrics(s.db, layer, metrics)
	_ = writePsychotypeMatrix(s.forge, metrics)
	return nil
}

// shiftMetrics двигает метрики профиля по сигналам реплики: за ход — не больше
// limit метрик, сигналы одной метрики склеиваются по наибольшему модулю. Новое
// значение — EMA со сдвигом не больше ±0.10 и клампом к [−1,1]; метрика вне
// профиля и метрика на границе не меняются.
func shiftMetrics(metrics map[string]float64, signals []signal, limit int) []string {
	order := make([]string, 0, len(signals))
	value := make(map[string]float64, len(signals))
	for _, sig := range signals {
		if _, ok := metrics[sig.metric]; !ok {
			continue
		}
		if _, seen := value[sig.metric]; !seen {
			order = append(order, sig.metric)
		}
		if math.Abs(sig.value) > math.Abs(value[sig.metric]) {
			value[sig.metric] = sig.value
		}
	}
	var shifted []string
	for _, name := range order {
		if len(shifted) >= limit {
			break
		}
		current := metrics[name]
		next := emaMetric(current, value[name])
		if next == current {
			continue
		}
		metrics[name] = next
		shifted = append(shifted, name)
	}
	sort.Strings(shifted)
	return shifted
}

// emaMetric — шаг EMA метрики: ema = m·0.75 + s·0.25, сдвиг зажат к ±0.10,
// значение — к [−1,1] (первоисточник jungian-profiler.updateAxis).
func emaMetric(current, signal float64) float64 {
	ema := current*(1-psychotypeEmaAlpha) + clampMetric(signal)*psychotypeEmaAlpha
	delta := ema - current
	if delta > psychotypeMaxShift {
		delta = psychotypeMaxShift
	}
	if delta < -psychotypeMaxShift {
		delta = -psychotypeMaxShift
	}
	return clampMetric(current + delta)
}

// clampMetric зажимает значение метрики к [−1, 1] (контракт профиля B-06.2).
func clampMetric(v float64) float64 {
	if v < -1 {
		return -1
	}
	if v > 1 {
		return 1
	}
	return v
}

// readProfileMetrics читает слой profile героя: метрики — карта имя → значение,
// остальные ключи слоя (оси, голос) возвращаются как есть, чтобы запись не
// меняла снимок рождения.
func readProfileMetrics(h *db.Handle) (map[string]json.RawMessage, map[string]float64, error) {
	var payload string
	if err := h.QueryRow(
		`SELECT payload_json FROM character_layers WHERE character_id = ? AND layer = ?`,
		heroCharacterID, profileLayer).Scan(&payload); err != nil {
		return nil, nil, err
	}
	var layer map[string]json.RawMessage
	if err := json.Unmarshal([]byte(payload), &layer); err != nil {
		return nil, nil, err
	}
	var metrics map[string]float64
	if raw, ok := layer[profileMetricsKey]; ok {
		if err := json.Unmarshal(raw, &metrics); err != nil {
			return nil, nil, err
		}
	}
	return layer, metrics, nil
}

// writeProfileMetrics перекрывает метрики слоя profile (DELETE+INSERT, как
// will/tools): оси и голос остаются прежними — психотип не пересчитывается.
func writeProfileMetrics(h *db.Handle, layer map[string]json.RawMessage, metrics map[string]float64) error {
	rawMetrics, err := json.Marshal(metrics)
	if err != nil {
		return err
	}
	layer[profileMetricsKey] = rawMetrics
	raw, err := json.Marshal(layer)
	if err != nil {
		return err
	}
	if _, err := h.Exec("character_layers",
		`DELETE FROM character_layers WHERE character_id = ? AND layer = ?`,
		heroCharacterID, profileLayer); err != nil {
		return err
	}
	_, err = h.Exec("character_layers",
		`INSERT INTO character_layers (character_id, layer, payload_json) VALUES (?, ?, ?)`,
		heroCharacterID, profileLayer, string(raw))
	return err
}

// writePsychotypeMatrix пересчитывает весовую матрицу функцией T-22-02 и
// пишет её в world_meta. Хэндл не задан — матрица не пишется.
func writePsychotypeMatrix(h *db.Handle, metrics map[string]float64) error {
	if h == nil {
		return nil
	}
	names := make([]string, 0, len(metrics))
	for name := range metrics {
		names = append(names, name)
	}
	sort.Strings(names)
	raw, err := json.Marshal(psychotype.MatrixOf(names, metrics))
	if err != nil {
		return err
	}
	_, err = h.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES (?, ?)
		 ON CONFLICT("key") DO UPDATE SET value = excluded.value`,
		psychotype.MetaKey, string(raw))
	return err
}
