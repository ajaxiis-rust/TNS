package turn

import (
	"context"
	"encoding/json"
	"math/rand"
	"sort"
	"strings"
	"time"
	"unicode"

	"tns65/internal/db"
	"tns65/internal/psychotype"
)

// Пассивная подстройка психотипа по ходам (шаг 5, механика №39): после коммита
// хода реплика игрока двигает одну-две метрики профиля — вероятностный Director
// без вопросов игроку и без LLM. Психотип не пересчитывается заново (B-06.2):
// метрики приращиваются по наблюдениям, код типа остаётся прежним.

const (
	// psychotypeDriftChance — вероятность подстройки за ход: умеренно редкое
	// событие, а не реакция на каждую реплику.
	psychotypeDriftChance = 0.15
	// psychotypeDriftStep — шаг приращения метрики профиля за срабатывание.
	psychotypeDriftStep = 0.05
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

// psychotypeSignals — признаки реплики в порядке приоритета (шаг 5).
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
	words := wordSet(lower)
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

// wordSet — слова реплики: признак сверяется по целому слову, иначе «мы»
// срабатывало бы внутри «мысль».
func wordSet(text string) map[string]bool {
	set := make(map[string]bool)
	for _, w := range strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		set[w] = true
	}
	return set
}

// psychotypeDriftStage — стадия подстройки психотипа после коммита хода (шаг 5):
// признак реплики двигает метрики профиля на psychotypeDriftStep с вероятностью
// psychotypeDriftChance. Профиль пишется в player_profile хэндлом core, матрица
// пересчитывается функцией шага 4.3 и пишется в world_meta хэндлом forge.
type psychotypeDriftStage struct {
	db     *db.Handle     // core: профиль в player_profile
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
	metrics, err := readPlayerMetrics(s.db)
	if err != nil || len(metrics) == 0 {
		return nil
	}
	shifted := shiftMetrics(metrics, signal)
	if len(shifted) == 0 {
		return nil
	}
	// Сбой подстройки ход не валит: ход уже закоммичен, профиль — украшение
	// следующего хода, а не его условие.
	_ = writePlayerMetrics(s.db, metrics, time.Now().UTC().Format(time.RFC3339))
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

// readPlayerMetrics читает метрики профиля из player_profile: ключи профиля —
// канон метрик, записанный шагом 4.2. Строки нет — профиль не заведён.
func readPlayerMetrics(h *db.Handle) (map[string]float64, error) {
	var raw string
	if err := h.QueryRow(`SELECT metrics_json FROM player_profile WHERE id = 1`).Scan(&raw); err != nil {
		return nil, err
	}
	var metrics map[string]float64
	if err := json.Unmarshal([]byte(raw), &metrics); err != nil {
		return nil, err
	}
	return metrics, nil
}

// writePlayerMetrics пишет обновлённые метрики профиля хэндлом core; код типа,
// оси и голос не меняются — психотип не пересчитывается заново (B-06.2).
func writePlayerMetrics(h *db.Handle, metrics map[string]float64, now string) error {
	raw, err := json.Marshal(metrics)
	if err != nil {
		return err
	}
	_, err = h.Exec("player_profile",
		`UPDATE player_profile SET metrics_json = ?, updated_at = ? WHERE id = 1`, string(raw), now)
	return err
}

// writePsychotypeMatrix пересчитывает весовую матрицу функцией шага 4.3 и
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
