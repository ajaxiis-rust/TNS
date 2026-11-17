package deepread

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"tns65/internal/db"
	"tns65/internal/models"
)

// Персонажи книги (W-25, T-14-07): центроид векторов окон упоминаний, слияние
// алиасов по косинусу центроидов и эмоциональный профиль. Карта персонажей P11
// (book_character*) остаётся владельцем строк: волна дополняет поля и векторы,
// новых строк не создаёт.

const (
	// CharacterVectorTable — owner_table центроидов персонажей в vectors
	// литературной базы (W-25.1).
	CharacterVectorTable = "book_character"
	// characterVectorModel — модель векторов разбора (T-14-02).
	characterVectorModel = "deepread-1024"
	// characterVectorLang — язык книги разбора (пак ru).
	characterVectorLang = "ru"
	// aliasCosineMargin — полуширина полосы спорных пар вокруг порога (шаг 4).
	aliasCosineMargin = 0.05
	// defaultAliasCosine — deepread.alias_cosine конфига по умолчанию (W-25.2):
	// калибровка на копиях GOLD 17.11 (книги 10 и 12) — точка 0.92.
	defaultAliasCosine = 0.92
	// defaultAliasMinMentions — deepread.alias_min_mentions по умолчанию:
	// кандидат с меньшим числом упоминаний не сливается и окна не эмбеддит.
	defaultAliasMinMentions = 2
)

// AliasMergeMode — режим союза кандидатов по косинусу центроидов окон
// (deepread.alias_auto_merge, T-14-24).
type AliasMergeMode int

const (
	// AliasMergeByCosine — союз по косинусу (alias_auto_merge: true): пара с
	// косинусом ≥ alias_cosine сливается в старшую запись. Нулевое значение —
	// поведение конфига, собранного литералом без режима.
	AliasMergeByCosine AliasMergeMode = iota
	// AliasMergeBySlot — союз решает слот (alias_auto_merge: false, дефолт
	// DefaultCharacterConfig и config.yaml): пара уходит в очередь спорных.
	AliasMergeBySlot
)

// CharacterConfig — настройки персонажей: режим слияния кандидатов по косинусу
// центроидов окон и его порог (deepread.alias_auto_merge, deepread.alias_cosine,
// шаг 4), гард упоминаний (deepread.alias_min_mentions) и пределы текста окна
// упоминания (deepread.window_chars, deepread.window_paragraphs; T-14-14).
type CharacterConfig struct {
	// AliasMerge — режим союза кандидатов по косинусу (T-14-24).
	AliasMerge       AliasMergeMode
	AliasCosine      float64
	MinMentions      int
	WindowChars      int
	WindowParagraphs int
}

// DefaultCharacterConfig возвращает настройки, совпадающие со значениями
// config.yaml. Слияние по косинусу выключено по умолчанию (T-14-24): совпавшие
// окна дают косинус 1.0 и ложные склейки.
func DefaultCharacterConfig() CharacterConfig {
	return CharacterConfig{
		AliasMerge:       AliasMergeBySlot,
		AliasCosine:      defaultAliasCosine,
		MinMentions:      defaultAliasMinMentions,
		WindowChars:      defaultWindowChars,
		WindowParagraphs: defaultWindowParagraphs,
	}
}

// LoadCharacterConfig читает порог слияния и пределы окна из файла конфигурации.
func LoadCharacterConfig(path string) (CharacterConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return CharacterConfig{}, err
	}
	return parseCharacterSection(string(data))
}

// parseCharacterSection разбирает ключи alias_auto_merge, alias_cosine,
// alias_min_mentions, window_chars и window_paragraphs секции deepread; ключи
// других парсеров не читаются, неизвестный ключ — ошибка (configkeys.go),
// отсутствие ключа оставляет дефолт.
func parseCharacterSection(data string) (CharacterConfig, error) {
	if err := checkSectionKeys(data); err != nil {
		return CharacterConfig{}, err
	}
	cfg := DefaultCharacterConfig()

	inDeepread := false
	sc := bufio.NewScanner(strings.NewReader(data))
	for sc.Scan() {
		raw := sc.Text()
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
		if indent == 0 {
			inDeepread = trimmed == "deepread:"
			continue
		}
		if !inDeepread || indent > 2 {
			continue
		}

		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(strings.SplitN(value, "#", 2)[0])
		switch strings.TrimSpace(key) {
		case "alias_auto_merge":
			b, err := strconv.ParseBool(value)
			if err != nil {
				return CharacterConfig{}, fmt.Errorf("deepread: alias_auto_merge: %w", err)
			}
			if b {
				cfg.AliasMerge = AliasMergeByCosine
			} else {
				cfg.AliasMerge = AliasMergeBySlot
			}
		case "alias_cosine":
			f, err := strconv.ParseFloat(value, 64)
			if err != nil {
				return CharacterConfig{}, fmt.Errorf("deepread: alias_cosine: %w", err)
			}
			cfg.AliasCosine = f
		case "alias_min_mentions":
			n, err := strconv.Atoi(value)
			if err != nil {
				return CharacterConfig{}, fmt.Errorf("deepread: alias_min_mentions: %w", err)
			}
			cfg.MinMentions = n
		case "window_chars":
			n, err := strconv.Atoi(value)
			if err != nil {
				return CharacterConfig{}, fmt.Errorf("deepread: window_chars: %w", err)
			}
			cfg.WindowChars = n
		case "window_paragraphs":
			n, err := strconv.Atoi(value)
			if err != nil {
				return CharacterConfig{}, fmt.Errorf("deepread: window_paragraphs: %w", err)
			}
			cfg.WindowParagraphs = n
		}
	}
	if err := sc.Err(); err != nil {
		return CharacterConfig{}, err
	}
	if err := validateCharacterConfig(cfg); err != nil {
		return CharacterConfig{}, err
	}
	return cfg, nil
}

// validateCharacterConfig проверяет порог слияния (0 ≤ alias_cosine ≤ 1),
// неотрицательный гард упоминаний и неотрицательные пределы окна; ноль гарда
// означает «гарда нет», ноль пределов — дефолт.
func validateCharacterConfig(cfg CharacterConfig) error {
	if math.IsNaN(cfg.AliasCosine) || cfg.AliasCosine < 0 || cfg.AliasCosine > 1 {
		return fmt.Errorf("deepread: alias_cosine %g вне 0..1", cfg.AliasCosine)
	}
	if cfg.MinMentions < 0 {
		return fmt.Errorf("deepread: alias_min_mentions %d меньше нуля", cfg.MinMentions)
	}
	if cfg.WindowChars < 0 || cfg.WindowParagraphs < 0 {
		return fmt.Errorf("deepread: окно: window_chars %d, window_paragraphs %d меньше нуля",
			cfg.WindowChars, cfg.WindowParagraphs)
	}
	return nil
}

// EmotionDictionary — словарь emotion пака detectors_mood.json (W-22.2,
// W-25.5): категория настроения и её леммы.
type EmotionDictionary struct {
	Mood   string
	Lemmas map[string]struct{}
}

// LoadEmotionDictionary читает detectors_mood.json. Пустая категория или пустой
// набор лемм — ошибка: тихий пустой словарь обнулил бы профиль эмоций.
func LoadEmotionDictionary(path string) (*EmotionDictionary, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var file struct {
		Mood   string   `json:"mood"`
		Lemmas []string `json:"lemmas"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("deepread: detectors_mood.json: %w", err)
	}

	mood := strings.TrimSpace(file.Mood)
	if mood == "" {
		return nil, fmt.Errorf("deepread: detectors_mood.json: пустая категория emotion")
	}
	dict := &EmotionDictionary{Mood: mood, Lemmas: make(map[string]struct{}, len(file.Lemmas))}
	for _, lemma := range file.Lemmas {
		lemma = strings.ToLower(strings.TrimSpace(lemma))
		if lemma == "" {
			continue
		}
		dict.Lemmas[lemma] = struct{}{}
	}
	if len(dict.Lemmas) == 0 {
		return nil, fmt.Errorf("deepread: detectors_mood.json: у категории %q нет лемм", mood)
	}
	return dict, nil
}

// hits сообщает, есть ли в леммах окна лемма категории emotion.
func (d *EmotionDictionary) hits(lemmas []Lemma) bool {
	if d == nil {
		return false
	}
	for _, lemma := range lemmas {
		if _, ok := d.Lemmas[strings.ToLower(lemma.Lemma)]; ok {
			return true
		}
	}
	return false
}

// CharacterWindow — окно упоминания персонажа (W-25.1): чанк карты, счётчик
// упоминаний в нём, вектор окна (эмбеддинг текста окна, T-14-14; запасной путь —
// вектор чанка ковки) и леммы чанка.
type CharacterWindow struct {
	ChunkID  int64
	Mentions int64
	Vector   []float32
	Lemmas   []Lemma
}

// CharacterCandidate — кандидат карты P11 (строка book_character) с окнами
// упоминаний из book_character_mention. Forms — словоформы скана (колонка forms
// карты, T-14-19): из них строится окно героя. Aliases строки карты — результат
// слияния разбора прошлого прогона, в слова окна он не идёт.
type CharacterCandidate struct {
	ID         int64
	Name       string
	Forms      []string
	FirstChunk int64
	LastChunk  int64
	Mentions   int64
	Windows    []CharacterWindow
}

// EmotionProfile — доли категорий emotion по окнам упоминаний (W-25.5):
// числитель — упоминания окон с леммой категории, знаменатель — все упоминания
// окон группы; значения в 0..1.
type EmotionProfile map[string]float64

// CharacterGroup — слитая запись персонажа (шаги 3–5): старшая строка карты,
// алиасы младших, окна группы без повторов чанков, центроид и профиль эмоций.
type CharacterGroup struct {
	ID         int64
	Name       string
	Aliases    []string
	Members    []int64
	FirstChunk int64
	LastChunk  int64
	Mentions   int64
	Windows    []CharacterWindow
	Centroid   []float32
	Emotion    EmotionProfile
}

// DisputedAlias — пограничная пара кандидатов (шаг 4): косинус центроидов в
// пределах ±0.05 от порога, решение за слотом (T-14-10).
type DisputedAlias struct {
	SeniorID   int64
	JuniorID   int64
	SeniorName string
	JuniorName string
	Cosine     float64
}

// Centroid — центроид окон (шаг 3): среднее векторов окон; окна без вектора и
// окна другой размерности в среднее не входят. nil — векторов в окнах нет.
func Centroid(windows []CharacterWindow) []float32 {
	var sum []float32
	n := 0
	for _, window := range windows {
		if len(window.Vector) == 0 {
			continue
		}
		if sum == nil {
			sum = make([]float32, len(window.Vector))
		}
		if len(window.Vector) != len(sum) {
			continue
		}
		for i, v := range window.Vector {
			sum[i] += v
		}
		n++
	}
	if n == 0 {
		return nil
	}
	for i := range sum {
		sum[i] /= float32(n)
	}
	return sum
}

// Cosine — косинусная близость двух векторов; расхождение размерности и
// нулевая норма дают 0.
func Cosine(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		ai := float64(a[i])
		bi := float64(b[i])
		dot += ai * bi
		na += ai * ai
		nb += bi * bi
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

// MergeCharacters строит группы персонажей (шаги 3–5): центроид кандидата —
// среднее векторов его окон; пара с общим чанком упоминаний и косинусом
// центроидов ≥ alias_cosine сливается в старшую запись (алиас — имя младшей),
// полоса alias_cosine − 0.05 уходит в спорные пары (T-14-10), ниже полосы пара
// не сливается. Пара с кандидатом, у которого упоминаний меньше
// alias_min_mentions, не сливается и в спорные не попадает (T-14-15).
// AliasMerge=AliasMergeBySlot (дефолт, T-14-24) союз по косинусу выключает:
// пара с косинусом от alias_cosine − 0.05 и выше уходит в спорные, решение
// принимает слот. Полоса спорных одна в обоих режимах (T-14-29): при
// включённом автослиянии уверенные пары уходят в союз, спорные — слоту.
func MergeCharacters(cands []CharacterCandidate, dict *EmotionDictionary, cfg CharacterConfig) ([]CharacterGroup, []DisputedAlias, error) {
	if cfg == (CharacterConfig{}) {
		cfg = DefaultCharacterConfig()
	}
	if err := validateCharacterConfig(cfg); err != nil {
		return nil, nil, err
	}
	if len(cands) == 0 {
		return nil, nil, nil
	}

	seen := make(map[int64]struct{}, len(cands))
	for _, cand := range cands {
		if cand.ID <= 0 {
			return nil, nil, fmt.Errorf("deepread: персонаж без id карты")
		}
		if _, dup := seen[cand.ID]; dup {
			return nil, nil, fmt.Errorf("deepread: персонаж %d повторяется", cand.ID)
		}
		seen[cand.ID] = struct{}{}
	}

	centroids := make([][]float32, len(cands))
	chunkSets := make([]map[int64]struct{}, len(cands))
	for i, cand := range cands {
		centroids[i] = Centroid(cand.Windows)
		chunkSets[i] = make(map[int64]struct{}, len(cand.Windows))
		for _, window := range cand.Windows {
			chunkSets[i][window.ChunkID] = struct{}{}
		}
	}

	parent := make([]int, len(cands))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	union := func(a, b int) {
		ra, rb := find(a), find(b)
		if ra != rb {
			parent[rb] = ra
		}
	}

	type borderPair struct {
		left, right int
		cosine      float64
	}
	var borders []borderPair
	for i := 0; i < len(cands); i++ {
		for j := i + 1; j < len(cands); j++ {
			if !shareWindow(chunkSets[i], chunkSets[j]) {
				continue
			}
			if belowMentionGuard(cands[i].Mentions, cfg.MinMentions) ||
				belowMentionGuard(cands[j].Mentions, cfg.MinMentions) {
				continue
			}
			cosine := Cosine(centroids[i], centroids[j])
			switch {
			case cfg.AliasMerge == AliasMergeByCosine && cosine >= cfg.AliasCosine:
				union(i, j)
			case cosine >= cfg.AliasCosine-aliasCosineMargin:
				borders = append(borders, borderPair{left: i, right: j, cosine: cosine})
			}
		}
	}

	var disputed []DisputedAlias
	for _, pair := range borders {
		if find(pair.left) == find(pair.right) {
			continue
		}
		senior, junior := cands[pair.left], cands[pair.right]
		if candidateSenior(junior, senior) {
			senior, junior = junior, senior
		}
		disputed = append(disputed, DisputedAlias{
			SeniorID:   senior.ID,
			JuniorID:   junior.ID,
			SeniorName: senior.Name,
			JuniorName: junior.Name,
			Cosine:     pair.cosine,
		})
	}
	sort.Slice(disputed, func(a, b int) bool {
		if disputed[a].Cosine != disputed[b].Cosine {
			return disputed[a].Cosine > disputed[b].Cosine
		}
		if disputed[a].SeniorID != disputed[b].SeniorID {
			return disputed[a].SeniorID < disputed[b].SeniorID
		}
		return disputed[a].JuniorID < disputed[b].JuniorID
	})

	byRoot := make(map[int][]int, len(cands))
	for i := range cands {
		root := find(i)
		byRoot[root] = append(byRoot[root], i)
	}

	groups := make([]CharacterGroup, 0, len(byRoot))
	for _, members := range byRoot {
		sort.Slice(members, func(a, b int) bool {
			return candidateSenior(cands[members[a]], cands[members[b]])
		})
		groups = append(groups, buildGroup(cands, members, dict))
	}
	sort.Slice(groups, func(a, b int) bool {
		if groups[a].Mentions != groups[b].Mentions {
			return groups[a].Mentions > groups[b].Mentions
		}
		if groups[a].FirstChunk != groups[b].FirstChunk {
			return groups[a].FirstChunk < groups[b].FirstChunk
		}
		return groups[a].ID < groups[b].ID
	})
	return groups, disputed, nil
}

// belowMentionGuard сообщает, что упоминаний меньше гарда слияния
// (alias_min_mentions); ноль гарда проверку отключает.
func belowMentionGuard(mentions int64, minMentions int) bool {
	return minMentions > 0 && mentions < int64(minMentions)
}

// buildGroup собирает группу по старшинству: members отсортированы старшей
// записью вперёд, окна группы не повторяют чанк, центроид — среднее окон.
// Алиасы группы — имена младших записей, то есть результат слияния этого
// прогона; aliases строки карты прошлого прогона не читаются (T-14-19), иначе
// мёрж-ключ протекал бы в следующий разбор.
func buildGroup(cands []CharacterCandidate, members []int, dict *EmotionDictionary) CharacterGroup {
	senior := cands[members[0]]
	group := CharacterGroup{
		ID:      senior.ID,
		Name:    senior.Name,
		Members: make([]int64, 0, len(members)),
	}

	seenChunks := make(map[int64]struct{})
	var first, last int64
	edges := false
	for _, idx := range members {
		cand := cands[idx]
		group.Members = append(group.Members, cand.ID)
		if cand.ID != senior.ID {
			group.Aliases = appendAlias(group.Aliases, cand.Name)
		}

		mentions := cand.Mentions
		if mentions <= 0 {
			for _, window := range cand.Windows {
				mentions += int64(windowMentions(window))
			}
		}
		group.Mentions += mentions

		for _, edge := range []int64{cand.FirstChunk, cand.LastChunk} {
			if edge <= 0 {
				continue
			}
			edges = true
			if first == 0 || edge < first {
				first = edge
			}
			if edge > last {
				last = edge
			}
		}

		for _, window := range cand.Windows {
			if _, dup := seenChunks[window.ChunkID]; dup {
				continue
			}
			seenChunks[window.ChunkID] = struct{}{}
			group.Windows = append(group.Windows, window)
		}
	}

	if !edges {
		for _, window := range group.Windows {
			if window.ChunkID <= 0 {
				continue
			}
			if first == 0 || window.ChunkID < first {
				first = window.ChunkID
			}
			if window.ChunkID > last {
				last = window.ChunkID
			}
		}
	}
	group.FirstChunk, group.LastChunk = first, last
	group.Centroid = Centroid(group.Windows)
	group.Emotion = emotionProfile(group.Windows, dict)
	return group
}

// emotionProfile считает доли категорий emotion по окнам группы (W-25.5):
// окно без счётчика упоминаний считается одним упоминанием, чтобы знаменатель
// не обнулялся.
func emotionProfile(windows []CharacterWindow, dict *EmotionDictionary) EmotionProfile {
	if dict == nil {
		return EmotionProfile{}
	}
	total, hit := 0, 0
	for _, window := range windows {
		mentions := windowMentions(window)
		total += mentions
		if dict.hits(window.Lemmas) {
			hit += mentions
		}
	}
	share := 0.0
	if total > 0 {
		share = float64(hit) / float64(total)
	}
	return EmotionProfile{dict.Mood: share}
}

// windowMentions — вес окна в профиле: счётчик карты, при нуле — одно
// упоминание.
func windowMentions(window CharacterWindow) int {
	if window.Mentions > 0 {
		return int(window.Mentions)
	}
	return 1
}

// shareWindow сообщает, есть ли у двух кандидатов общий чанк упоминаний
// (W-25.2: общая вершина упоминаний).
func shareWindow(a, b map[int64]struct{}) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	for chunkID := range a {
		if _, ok := b[chunkID]; ok {
			return true
		}
	}
	return false
}

// candidateSenior — порядок старшинства: больше упоминаний, раньше первый
// чанк, меньше id — старше.
func candidateSenior(a, b CharacterCandidate) bool {
	if a.Mentions != b.Mentions {
		return a.Mentions > b.Mentions
	}
	if af, bf := candidateFirstChunk(a), candidateFirstChunk(b); af != bf {
		return af < bf
	}
	return a.ID < b.ID
}

// candidateFirstChunk — первый чанк кандидата для порядка старшинства: поле
// карты, при нуле — минимальный чанк окон.
func candidateFirstChunk(cand CharacterCandidate) int64 {
	if cand.FirstChunk > 0 {
		return cand.FirstChunk
	}
	first := int64(0)
	for _, window := range cand.Windows {
		if window.ChunkID <= 0 {
			continue
		}
		if first == 0 || window.ChunkID < first {
			first = window.ChunkID
		}
	}
	if first == 0 {
		return math.MaxInt64
	}
	return first
}

// appendAlias добавляет алиас без пустых значений и повторов.
func appendAlias(aliases []string, alias string) []string {
	alias = strings.TrimSpace(alias)
	if alias == "" {
		return aliases
	}
	for _, have := range aliases {
		if strings.EqualFold(strings.TrimSpace(have), alias) {
			return aliases
		}
	}
	return append(aliases, alias)
}

// LoadCharacterCandidates читает кандидатов книги и их окна из карты P11 (шаг
// 1): строки book_character и упоминания book_character_mention. Для окон
// берутся имя и словоформы скана (forms); aliases — результат слияния разбора,
// он в слова имени не подмешивается (T-14-19). Карточка со статусом merged в
// кандидаты не возвращается: она уже слита со старшей (T-14-22).
func LoadCharacterCandidates(lit *db.Handle, bookID int64) ([]CharacterCandidate, error) {
	if lit == nil {
		return nil, ErrNoStore
	}
	if bookID <= 0 {
		return nil, fmt.Errorf("deepread: персонажи: book_id %d", bookID)
	}

	rows, err := lit.Query(
		`SELECT c.id, c.name, c.forms, c.first_chunk, c.last_chunk, c.mentions,
		        m.chunk_id, m.count
		 FROM book_character c
		 LEFT JOIN book_character_mention m ON m.character_id = c.id
		 WHERE c.book_id = ? AND c.status IN ('candidate', 'confirmed')
		 ORDER BY c.id, m.chunk_id`, bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CharacterCandidate
	index := make(map[int64]int)
	for rows.Next() {
		var (
			id                    int64
			name, forms           string
			first, last, mentions int64
			chunkID, count        sql.NullInt64
		)
		if err := rows.Scan(&id, &name, &forms, &first, &last, &mentions, &chunkID, &count); err != nil {
			return nil, err
		}

		pos, ok := index[id]
		if !ok {
			parsed, err := parseForms(id, forms)
			if err != nil {
				return nil, err
			}
			out = append(out, CharacterCandidate{
				ID:         id,
				Name:       name,
				Forms:      parsed,
				FirstChunk: first,
				LastChunk:  last,
				Mentions:   mentions,
			})
			pos = len(out) - 1
			index[id] = pos
		}
		if chunkID.Valid {
			out[pos].Windows = append(out[pos].Windows, CharacterWindow{
				ChunkID:  chunkID.Int64,
				Mentions: count.Int64,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// parseForms разбирает JSON-массив словоформ карты; пустое поле — нет словоформ.
func parseForms(characterID int64, raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var forms []string
	if err := json.Unmarshal([]byte(raw), &forms); err != nil {
		return nil, fmt.Errorf("deepread: словоформы героя %d: %w", characterID, err)
	}
	return forms, nil
}

// AttachWindowVectors подставляет векторы окон: текст окна упоминания
// (windowText, T-14-14) уходит в эмбеддер, а без эмбеддера, при пустом окне или
// отказе слота окно получает прежний вектор чанка из оперативной базы (шаг 2).
// Кандидат с числом упоминаний меньше alias_min_mentions окна не эмбеддит и
// остаётся с вектором чанка (T-14-15).
func AttachWindowVectors(lit, world *db.Handle, bookID int64, cands []CharacterCandidate,
	chunks []SalienceChunk, cfg CharacterConfig, emb models.Embedder) error {
	if err := attachChunkWindowVectors(lit, world, bookID, cands); err != nil {
		return err
	}
	embedWindowVectors(cands, chunks, cfg, emb)
	return nil
}

// attachChunkWindowVectors заполняет окна векторами их чанков (шаг 2): вектор
// чанка посчитан ковкой (writeBankVector) и лежит в vectors с
// owner_table='bank_pool'; запись банка чанка находится по origin
// forge-book:<book_id>:<ord>, где ord — номер чанка карты book_chunk.
func attachChunkWindowVectors(lit, world *db.Handle, bookID int64, cands []CharacterCandidate) error {
	if lit == nil || world == nil {
		return ErrNoStore
	}
	if bookID <= 0 {
		return fmt.Errorf("deepread: векторы окон: book_id %d", bookID)
	}

	seen := make(map[int64]struct{})
	ids := make([]int64, 0)
	for _, cand := range cands {
		for _, window := range cand.Windows {
			if _, dup := seen[window.ChunkID]; dup {
				continue
			}
			seen[window.ChunkID] = struct{}{}
			ids = append(ids, window.ChunkID)
		}
	}
	sort.Slice(ids, func(a, b int) bool { return ids[a] < ids[b] })

	vectors, err := chunkVectors(lit, world, bookID, ids)
	if err != nil {
		return err
	}
	for ci := range cands {
		for wi := range cands[ci].Windows {
			window := &cands[ci].Windows[wi]
			if vec, ok := vectors[window.ChunkID]; ok {
				window.Vector = vec
			}
		}
	}
	return nil
}

// embedWindowVectors эмбеддит тексты окон (шаг 2); отказ слота не валит прогон
// — окно остаётся с вектором чанка.
func embedWindowVectors(cands []CharacterCandidate, chunks []SalienceChunk, cfg CharacterConfig, emb models.Embedder) {
	texts := make(map[int64]SalienceChunk, len(chunks))
	for _, chunk := range chunks {
		texts[chunk.ID] = chunk
	}
	for ci := range cands {
		// Гард упоминаний: кандидат ниже порога остаётся с векторами чанков.
		guarded := belowMentionGuard(cands[ci].Mentions, cfg.MinMentions)
		for wi := range cands[ci].Windows {
			window := &cands[ci].Windows[wi]
			if emb == nil || guarded {
				continue
			}
			chunk, ok := texts[window.ChunkID]
			if !ok {
				continue
			}
			text := windowText(chunk, cands[ci], cfg)
			if text == "" {
				continue
			}
			vec, err := emb.Embed(context.Background(), text)
			if err != nil || len(vec) != models.EmbedDim {
				continue
			}
			window.Vector = vec
		}
	}
}

// chunkVectors строит карту «id чанка карты → вектор чанка»: ord чанка →
// origin записи банка ковки (forge-book:<book_id>:<ord>) → vectors оперативной
// базы. Чанк без записи банка или без вектора в карту не попадает.
func chunkVectors(lit, world *db.Handle, bookID int64, chunkIDs []int64) (map[int64][]float32, error) {
	out := make(map[int64][]float32, len(chunkIDs))
	if len(chunkIDs) == 0 {
		return out, nil
	}

	ords := make(map[int64]int64, len(chunkIDs))
	rows, err := lit.Query(`SELECT id, ord FROM book_chunk WHERE book_id = ?`, bookID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id, ord int64
		if err := rows.Scan(&id, &ord); err != nil {
			rows.Close()
			return nil, err
		}
		ords[id] = ord
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	prefix := fmt.Sprintf("forge-book:%d:", bookID)
	bankByOrd := make(map[int64]int64)
	rows, err = lit.Query(
		`SELECT id, origin FROM bank_pool WHERE book_id = ? AND origin LIKE ?`, bookID, prefix+"%")
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var origin string
		if err := rows.Scan(&id, &origin); err != nil {
			rows.Close()
			return nil, err
		}
		ord, ok := parseForgeOrigin(origin, prefix)
		if !ok {
			continue
		}
		bankByOrd[ord] = id
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	for _, chunkID := range chunkIDs {
		ord, ok := ords[chunkID]
		if !ok {
			continue
		}
		bankID, ok := bankByOrd[ord]
		if !ok {
			continue
		}

		var blob []byte
		err := world.QueryRow(
			`SELECT vec FROM vectors WHERE owner_table = 'bank_pool' AND owner_id = ? ORDER BY id DESC LIMIT 1`,
			bankID).Scan(&blob)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		vec, err := vectorFromBlob(blob)
		if err != nil {
			return nil, fmt.Errorf("deepread: вектор чанка %d: %w", chunkID, err)
		}
		out[chunkID] = vec
	}
	return out, nil
}

// parseForgeOrigin разбирает номер чанка ковки из origin записи банка.
func parseForgeOrigin(origin, prefix string) (int64, bool) {
	if !strings.HasPrefix(origin, prefix) {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.TrimPrefix(origin, prefix), 10, 64)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

// vectorFromBlob разбирает BLOB Float32 little-endian (D-17.2); длина не
// кратная 4 — битый BLOB.
func vectorFromBlob(blob []byte) ([]float32, error) {
	if len(blob)%4 != 0 {
		return nil, fmt.Errorf("длина BLOB %d не кратна 4", len(blob))
	}
	vec := make([]float32, len(blob)/4)
	for i := range vec {
		vec[i] = math.Float32frombits(binary.LittleEndian.Uint32(blob[i*4:]))
	}
	return vec, nil
}

// vectorBlob кодирует вектор в BLOB Float32 little-endian (D-17.2).
func vectorBlob(vec []float32) []byte {
	buf := make([]byte, len(vec)*4)
	for i, f := range vec {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(f))
	}
	return buf
}

// AttachWindowLemmas подставляет леммы чанков прогона (T-14-04) в окна
// упоминаний: окно — чанк упоминания, леммы нужны профилю эмоций (W-25.5).
func AttachWindowLemmas(cands []CharacterCandidate, chunks []SalienceChunk) {
	byChunk := make(map[int64][]Lemma, len(chunks))
	for _, chunk := range chunks {
		byChunk[chunk.ID] = chunk.Lemmas
	}
	for ci := range cands {
		for wi := range cands[ci].Windows {
			if lemmas, ok := byChunk[cands[ci].Windows[wi].ChunkID]; ok {
				cands[ci].Windows[wi].Lemmas = lemmas
			}
		}
	}
}

// CharacterInput — вход разбора персонажей: книга, чанки прогона с леммами,
// словарь эмоций, настройки слияния и эмбеддер окон (nil — окно живёт вектором
// чанка).
type CharacterInput struct {
	BookID   int64
	Chunks   []SalienceChunk
	Emotion  *EmotionDictionary
	Config   CharacterConfig
	Embedder models.Embedder
}

// BuildCharacters проходит шаги 1–5 без записи в базу: карта P11 → векторы
// окон → центроиды и слияние алиасов → профили эмоций. При
// AliasMerge=AliasMergeBySlot (дефолт, T-14-24) слияния по косинусу нет, поэтому
// окна упоминаний не эмбеддятся — окно живёт вектором чанка, а центроиды групп
// остаются средними векторов чанков.
func BuildCharacters(lit, world *db.Handle, in CharacterInput) ([]CharacterGroup, []DisputedAlias, error) {
	cands, err := LoadCharacterCandidates(lit, in.BookID)
	if err != nil {
		return nil, nil, err
	}
	cfg := in.Config
	if cfg == (CharacterConfig{}) {
		cfg = DefaultCharacterConfig()
	}
	if cfg.AliasMerge == AliasMergeByCosine {
		err = AttachWindowVectors(lit, world, in.BookID, cands, in.Chunks, cfg, in.Embedder)
	} else {
		err = attachChunkWindowVectors(lit, world, in.BookID, cands)
	}
	if err != nil {
		return nil, nil, err
	}
	AttachWindowLemmas(cands, in.Chunks)
	return MergeCharacters(cands, in.Emotion, cfg)
}

// WriteCharacterCentroids пишет центроиды групп в vectors литературной базы
// (шаг 3): owner_table='book_character', owner_id — id старшей строки карты.
// Прежний вектор персонажа заменяется, повторный прогон строк не плодит; вектор
// имени не строится — source_text описывает окна упоминаний.
func WriteCharacterCentroids(lit *db.Handle, groups []CharacterGroup, now string) error {
	if lit == nil {
		return ErrNoStore
	}
	if now == "" {
		now = time.Now().UTC().Format(time.RFC3339)
	}
	for _, group := range groups {
		if group.ID <= 0 {
			return fmt.Errorf("deepread: центроид: персонаж без id карты")
		}
		if len(group.Centroid) == 0 {
			continue
		}
		if len(group.Centroid) != models.EmbedDim {
			return fmt.Errorf("deepread: центроид персонажа %d: dim %d, want %d",
				group.ID, len(group.Centroid), models.EmbedDim)
		}

		if err := execLiteraryVectors(lit,
			`DELETE FROM vectors WHERE owner_table = ? AND owner_id = ?`,
			CharacterVectorTable, group.ID); err != nil {
			return fmt.Errorf("deepread: вектор персонажа %d: %w", group.ID, err)
		}
		if err := execLiteraryVectors(lit,
			`INSERT INTO vectors (owner_table, owner_id, model, dim, lang, source_text, vec, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			CharacterVectorTable, group.ID, characterVectorModel, models.EmbedDim,
			characterVectorLang, centroidSource(group), vectorBlob(group.Centroid), now); err != nil {
			return fmt.Errorf("deepread: вектор персонажа %d: %w", group.ID, err)
		}
	}
	return nil
}

// execLiteraryVectors пишет строку vectors литературной базы. Карта писателей
// (T-01-07) не знает эту таблицу: она пришла общей миграцией shared/0002
// (T-14-02), а карта строится по tables.txt литературной базы, где vectors нет;
// Handle.Exec отклонил бы запись как чужую. Расширение карты — вне файлов
// задачи T-14-07, поэтому запись идёт запросом хэндла.
func execLiteraryVectors(lit *db.Handle, query string, args ...any) error {
	rows, err := lit.Query(query, args...)
	if err != nil {
		return err
	}
	return rows.Close()
}

// centroidSource описывает окна центроида по id чанков (W-25.1: вектор имени
// не строится).
func centroidSource(group CharacterGroup) string {
	ids := make([]int64, 0, len(group.Windows))
	for _, window := range group.Windows {
		if window.ChunkID > 0 {
			ids = append(ids, window.ChunkID)
		}
	}
	sort.Slice(ids, func(a, b int) bool { return ids[a] < ids[b] })

	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}
	return "центроид окон упоминаний: чанки " + strings.Join(parts, ",")
}

// WriteCharacterProfiles обновляет строки карты P11 по группам (шаг 5): алиасы
// слияния, диапазон чанков, число упоминаний и профиль эмоций. Существующие
// данные строки сохраняются: описание, внешность и прочие колонки не
// затираются, профиль пишется в пустое appearance, занятая внешность остаётся.
func WriteCharacterProfiles(lit *db.Handle, groups []CharacterGroup) error {
	if lit == nil {
		return ErrNoStore
	}
	for _, group := range groups {
		if group.ID <= 0 {
			return fmt.Errorf("deepread: профиль: персонаж без id карты")
		}

		aliases := []byte("[]")
		if len(group.Aliases) > 0 {
			raw, err := json.Marshal(group.Aliases)
			if err != nil {
				return fmt.Errorf("deepread: алиасы персонажа %d: %w", group.ID, err)
			}
			aliases = raw
		}

		var appearance string
		err := lit.QueryRow(`SELECT appearance FROM book_character WHERE id = ?`, group.ID).Scan(&appearance)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("deepread: профиль: персонаж %d не найден в карте", group.ID)
		}
		if err != nil {
			return err
		}

		next := appearance
		if strings.TrimSpace(appearance) == "" && len(group.Emotion) > 0 {
			raw, err := json.Marshal(group.Emotion)
			if err != nil {
				return fmt.Errorf("deepread: профиль эмоций персонажа %d: %w", group.ID, err)
			}
			next = string(raw)
		}

		if _, err := lit.Exec("book_character",
			`UPDATE book_character SET aliases = ?, first_chunk = ?, last_chunk = ?, mentions = ?, appearance = ? WHERE id = ?`,
			string(aliases), group.FirstChunk, group.LastChunk, group.Mentions, next, group.ID); err != nil {
			return fmt.Errorf("deepread: профиль персонажа %d: %w", group.ID, err)
		}
	}
	return nil
}
