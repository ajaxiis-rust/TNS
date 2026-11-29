package turn

import (
	"context"
	"encoding/json"
	"math/rand"
	"sort"
	"strings"
	"unicode"

	"tns65/internal/db"
	"tns65/internal/psychotype"
)

// Пассивная подстройка психотипа по ходам (механика №39): после коммита хода
// реплика игрока двигает одну-две метрики профиля — вероятностный Director без
// вопросов игроку и без LLM. Психотип не пересчитывается заново (B-06.2):
// метрики приращиваются по наблюдениям, а оси и голос остаются снимком рождения
// (D-22-2), код выводится из знаков осей.

const (
	// psychotypeDriftChance — вероятность подстройки за ход: умеренно редкое
	// событие, а не реакция на каждую реплику.
	psychotypeDriftChance = 0.15
	// psychotypeDriftStep — шаг приращения метрики профиля за срабатывание.
	psychotypeDriftStep = 0.05

	// profileLayer — слой живого профиля психотипа героя в character_layers
	// (D-22-2): оси, метрики и голос. Пишет writer core.
	profileLayer = "profile"
	// profileMetricsKey — ключ метрик внутри слоя профиля.
	profileMetricsKey = "metrics"
)

// psychotypeSignal — признак реплики и метрики, которые он двигает: значение —
// направление и кратность шага. Порядок таблицы — приоритет: срабатывает первый
// подошедший признак, поэтому за ход двигаются не больше двух метрик. Слова
// сверяются целым словом и в нижнем регистре без «ё»; признак — приближение к
// смыслу реплики, а не разбор морфологии.
type psychotypeSignal struct {
	name  string
	punct string   // знак реплики; пусто — не проверяется
	words []string // слова-маркеры реплики
	delta map[string]float64
}

// psychotypeSignals — признаки реплики в порядке приоритета.
var psychotypeSignals = []psychotypeSignal{
	// Вопрос: игрок разбирает мир — аналитика и чутьё вперёд.
	{name: "вопрос", punct: "?", delta: map[string]float64{"analysis": 1, "intuition": 1}},
	// Приказ: решительность и порядок действий.
	{name: "приказ", words: []string{"иди", "дай", "сделай", "немедленно", "приказываю", "решаю", "хватит"},
		delta: map[string]float64{"decisiveness": 1, "orderliness": 1}},
	// План: распорядок и структура.
	{name: "план", words: []string{"план", "сначала", "затем", "порядок", "правило", "список", "шаг"},
		delta: map[string]float64{"orderliness": 1, "structure": 1}},
	// Воображение: гипотезы и образы.
	{name: "воображение", words: []string{"если", "представь", "возможно", "наверное", "кажется", "будто", "словно", "мечта"},
		delta: map[string]float64{"imagination": 1, "abstractness": 1}},
	// Чувство: полюс F — меньше рассудочности, больше выразительности.
	{name: "чувство", words: []string{"чувствую", "люблю", "ненавижу", "боюсь", "рад", "грустно", "сердце", "обидно"},
		delta: map[string]float64{"rationality": -1, "expressiveness": 1}},
	// Общение: контакт с лицами мира.
	{name: "общение", words: []string{"спасибо", "привет", "здравствуй", "пожалуйста", "друг", "вместе", "мы"},
		delta: map[string]float64{"sociability": 1, "extraversion": 1}},
	// Вывод: логика и рассудочность.
	{name: "вывод", words: []string{"значит", "следовательно", "потому", "отсюда", "факт", "вывод"},
		delta: map[string]float64{"logic": 1, "rationality": 1}},
}

// observePsychotype возвращает первый подошедший признак реплики; пустое имя —
// признаков нет, реплика нейтральная.
func observePsychotype(text string) psychotypeSignal {
	lower := strings.ReplaceAll(strings.ToLower(text), "ё", "е")
	words := psychotypeWordSet(lower)
	for _, sig := range psychotypeSignals {
		if sig.punct != "" && strings.Contains(lower, sig.punct) {
			return sig
		}
		for _, w := range sig.words {
			if words[w] {
				return sig
			}
		}
	}
	return psychotypeSignal{}
}

// psychotypeWordSet — слова реплики: признак сверяется по целому слову, иначе
// «мы» срабатывало бы внутри «мысль».
func psychotypeWordSet(text string) map[string]bool {
	set := make(map[string]bool)
	for _, w := range strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		set[w] = true
	}
	return set
}

// psychotypeDriftStage — стадия подстройки психотипа после коммита хода:
// признак реплики двигает метрики профиля на psychotypeDriftStep с вероятностью
// psychotypeDriftChance. Профиль пишется слоем profile в character_layers
// хэндлом core, матрица пересчитывается и пишется в world_meta.psychotype_matrix
// хэндлом forge.
type psychotypeDriftStage struct {
	db     *db.Handle     // core: профиль в character_layers
	forge  *db.Handle     // forge: матрица в world_meta; nil — матрица не пишется
	chance float64        // вероятность срабатывания; 0 — psychotypeDriftChance
	draw   func() float64 // ГПСЧ [0,1); nil — math/rand
}

func (*psychotypeDriftStage) Name() string { return "psychotype" }

func (s *psychotypeDriftStage) Run(_ context.Context, st *TurnState) error {
	if s.db == nil || st.Command != nil {
		return nil
	}
	signal := observePsychotype(st.Input.PlayerText)
	if signal.name == "" {
		return nil
	}
	if s.roll() >= s.chanceOf() {
		return nil
	}
	layer, metrics, err := readProfileMetrics(s.db)
	if err != nil || len(metrics) == 0 {
		return nil
	}
	shifted := shiftMetrics(metrics, signal)
	if len(shifted) == 0 {
		return nil
	}
	// Сбой подстройки ход не валит: ход уже закоммичен, профиль — украшение
	// следующего хода, а не его условие.
	_ = writeProfileMetrics(s.db, layer, metrics)
	_ = writePsychotypeMatrix(s.forge, metrics)
	return nil
}

// chanceOf — вероятность срабатывания: нулевое поле — константа стадии.
func (s *psychotypeDriftStage) chanceOf() float64 {
	if s.chance > 0 {
		return s.chance
	}
	return psychotypeDriftChance
}

// roll — бросок ГПСЧ: подставная функция в тестах, иначе math/rand.
func (s *psychotypeDriftStage) roll() float64 {
	if s.draw != nil {
		return s.draw()
	}
	return rand.Float64()
}

// shiftMetrics приращивает метрики признака в профиле и возвращает сдвинутые
// имена: значение зажимается к [−1, 1], метрика вне профиля и метрика на
// границе не меняются.
func shiftMetrics(metrics map[string]float64, signal psychotypeSignal) []string {
	var shifted []string
	for name, direction := range signal.delta {
		v, ok := metrics[name]
		if !ok {
			continue
		}
		next := clampMetric(v + direction*psychotypeDriftStep)
		if next == v {
			continue
		}
		metrics[name] = next
		shifted = append(shifted, name)
	}
	sort.Strings(shifted)
	return shifted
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
