package cast

import (
	"bufio"
	"os"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"tns65/internal/lemmarpc"
)

// Lemmatizer — минимальный контракт лемматизатора (T-01-09), как в censor и
// turn: текст → токены с леммой. В проде — lemmarpc.Client, в тестах подменяется.
type Lemmatizer interface {
	Lemmatize(text string) ([]lemmarpc.Token, error)
}

// Chunk — кусок книги для скана: номер куска, глава и текст (P12 §5.9).
type Chunk struct {
	Ord     int64
	Chapter string
	Text    string
}

// Candidate — кандидат в действующие лица карты книги (P12 §5.9, шаг 1):
// имя, слитое по лемме, с картой упоминаний first/last.
type Candidate struct {
	// Name — каноническая форма для записи (лемма с заглавной).
	Name string
	// Lemma — лемма, по которой сливались словоформы.
	Lemma string
	// Aliases — встреченные словоформы (без повторов, в порядке появления).
	Aliases []string
	// FirstChunk — ord первого упоминания; 0 — упоминаний в тексте нет.
	FirstChunk int64
	// LastChunk — ord последнего упоминания.
	LastChunk int64
	// Mentions — общее число упоминаний.
	Mentions int64
	// ByChunk — карта упоминаний: ord куска → счётчик.
	ByChunk map[int64]int64
	// Speech — число упоминаний с атрибуцией реплики рядом (глагол речи).
	Speech int64
	// Gender — пол из граммем лемматизатора («masc»/«femn»); пусто — пол не
	// размечен. Склейка словоформ разного пола запрещена: «Иванов» и «Иванова»
	// — отец и дочь, а не формы одного имени (T-14-27).
	Gender string
	// Imported — имя пришло из готового списка, а не из текста.
	Imported bool
}

// ScanOptions — параметры скана кандидатов.
type ScanOptions struct {
	// Lemmatizer — клиент лемматизации; nil — скан без лемм, по заглавным.
	Lemmatizer Lemmatizer
	// Profile — профиль языка со стоп-листами и маркерами речи.
	Profile LangProfile
	// Names — готовый список имён, импортируемый до скана (необязательно).
	Names []string
	// NameFamilies — словарь семей имён пака (T-14-28): форма → канон. Пусто —
	// скан работает без словаря, склейка только по стемам.
	NameFamilies NameFamilies
	// SpeechWindow — окно токенов вокруг кандидата для атрибуции реплики;
	// 0 — дефолт defaultSpeechWindow.
	SpeechWindow int
}

// defaultSpeechWindow — окно атрибуции реплики по умолчанию (±N токенов).
const defaultSpeechWindow = 3

// minNameRunes — кандидат и словоформа имени короче этого числа рун не
// считаются именем (T-14-21): инициалы «Д», «М» и двухрунный шум занимали
// слоты карты (потолок 64) и портили роли и сцены.
const minNameRunes = 3

// minFullNamePairs — сколько раз пара соседних кандидатов должна встретиться
// рядом, чтобы стать одной карточкой «Имя Фамилия» (T-14-23): одиночное
// соседство — случайность текста, а не полное имя героя.
const minFullNamePairs = 2

// namePair — пара лемм соседних кандидатов в порядке текста: «зеб» + «стумп».
type namePair struct {
	first  string
	second string
}

// minCommonLower — сколько строчных вхождений леммы в книге нужно цензу
// нарицательных (T-14-26): одно-два «надежды» в тексте — случайность языка,
// а не признак нарицательного.
const minCommonLower = 3

// minCommonRatio — во сколько раз заглавных вхождений должно быть больше
// строчных, чтобы карточка осталась (T-14-26): «Собор» с сотнями «собора» —
// нарицательное, «Надежда» при редких «надежды» — имя.
const minCommonRatio = 5

// acc — накопитель кандидата по лемме во время скана.
type acc struct {
	cand Candidate
	seen map[string]struct{}
}

// census — счёт вхождений каждой леммы книги по регистру формы (T-14-26):
// строчные вхождения отличают нарицательное от имени, заглавные — имя.
type census struct {
	upper map[string]int64
	lower map[string]int64
}

func newCensus() *census {
	return &census{upper: map[string]int64{}, lower: map[string]int64{}}
}

// add учитывает токен книги по лемме: форма с заглавной идёт в заглавные, иначе
// в строчные. Лемма нормализуется так же, как в candidateLemma, иначе карточка
// и счёт ценза разойдутся по ключу.
func (c *census) add(tok lemmarpc.Token) {
	lemma := strings.ToLower(cleanForm(tok.Lemma))
	if lemma == "" {
		lemma = strings.ToLower(cleanForm(tok.Form))
	}
	if lemma == "" {
		return
	}
	if isCapitalized(cleanForm(tok.Form)) {
		c.upper[lemma]++
		return
	}
	c.lower[lemma]++
}

// drops сообщает, нарицательное ли лемма по цензу (T-14-26): строчных вхождений
// не меньше minCommonLower, а заглавных меньше, чем в minCommonRatio раз больше
// строчных. Имя, которое в языке нарицательное, пишут с заглавной почти всегда —
// редкие строчные «надежды» его не отбирают.
func (c *census) drops(lemma string) bool {
	key := strings.ToLower(strings.TrimSpace(lemma))
	if key == "" {
		return false
	}
	low := c.lower[key]
	if low < minCommonLower {
		return false
	}
	return c.upper[key] < minCommonRatio*low
}

// Scan находит кандидатов в действующие лица в кусках книги (quick, без слота).
// Скан по заглавным и по леммам: кандидат — слово с заглавной буквы либо
// собственное имя по разбору лемматизатора; словоформы сливаются по лемме.
// Стоп-листы отсеивают служебные слова, топонимы и нарицательные; рядом с
// глаголом речи упоминание помечается атрибуцией. Готовый список имён
// импортируется и подтверждает найденных кандидатов; словоформы одного имени
// вне словаря склеиваются по стему (FoldNameForms).
func Scan(chunks []Chunk, opts ScanOptions) ([]Candidate, error) {
	set := opts.Profile.build()
	if opts.SpeechWindow <= 0 {
		opts.SpeechWindow = defaultSpeechWindow
	}

	byLemma := map[string]*acc{}
	var order []string
	index := map[string]int{}
	pairs := map[namePair]int64{}
	// Ценз нарицательных (T-14-26) считает все токены книги по регистру: проход
	// по чанкам уже идёт, второго вызова лемматизатора не нужно.
	cens := newCensus()

	touch := func(lemma string) {
		if _, ok := index[lemma]; !ok {
			index[lemma] = len(order)
			order = append(order, lemma)
		}
	}
	newAcc := func(lemma, name string) *acc {
		return &acc{
			cand: Candidate{Name: name, Lemma: lemma, ByChunk: map[int64]int64{}},
			seen: map[string]struct{}{},
		}
	}
	ensure := func(lemma string) *acc {
		if a, ok := byLemma[lemma]; ok {
			return a
		}
		a := newAcc(lemma, titleWord(lemma))
		byLemma[lemma] = a
		return a
	}
	addAlias := func(a *acc, form string) {
		if form == "" {
			return
		}
		if _, dup := a.seen[form]; dup {
			return
		}
		a.seen[form] = struct{}{}
		a.cand.Aliases = append(a.cand.Aliases, form)
	}
	// Встреченная словоформа без коротких обрывков: «Д» и двухрунные формы в
	// алиасы не идут (T-14-21). Импорт списка имён этой проверке не подлежит.
	addWordForm := func(a *acc, form string) {
		if utf8.RuneCountInString(form) < minNameRunes {
			return
		}
		addAlias(a, form)
	}

	for _, ch := range chunks {
		tokens, err := scanTokens(opts.Lemmatizer, ch.Text)
		if err != nil {
			return nil, err
		}
		prevLemma, prevOK, prevName := "", false, false
		for i, tok := range tokens {
			cens.add(tok)
			atStart := sentenceStart(tokens, i)
			lemma, ok := candidateLemma(tok, set, atStart, opts.Lemmatizer != nil && opts.Profile.Lang == "ru")
			if !ok {
				prevOK, prevName = false, false
				continue
			}
			// Отчество не открывает карточку (T-14-25): при соседнем слева имени
			// оно приписывается ему формой, без имени — идёт как раньше
			// (обращение по отчеству). Предыдущий кандидат остаётся именем,
			// поэтому «Имя Отчество Фамилия» даёт пару «Имя Фамилия» (T-14-23).
			if hasTag(tok.Tags, "Patr") && prevOK && prevName && !atStart {
				if a, ok := byLemma[prevLemma]; ok {
					addWordForm(a, cleanForm(tok.Form))
				}
				continue
			}
			if prevOK && !atStart {
				// Соседние кандидаты — заявка на «Имя Фамилия» (T-14-23); оба не
				// короче minNameRunes, это уже проверил candidateLemma. Через
				// границу предложения пара не засчитывается.
				pairs[namePair{prevLemma, lemma}]++
			}
			prevLemma, prevOK = lemma, true
			prevName = hasTag(tok.Tags, "Name") && !hasTag(tok.Tags, "Patr")
			touch(lemma)
			a := ensure(lemma)
			// Пол — с первого размеченного упоминания и только у слова с тегом
			// имени собственного: у нарицательного лемматизатор даёт пол слова
			// («роба» — femn), а не человека, и склейка «Роб»/«Роба» сорвалась бы
			// (T-14-27).
			if a.cand.Gender == "" && hasNameTag(tok.Tags) && !hasTag(tok.Tags, "Patr") {
				a.cand.Gender = tokenGender(tok.Tags)
			}
			a.cand.Mentions++
			a.cand.ByChunk[ch.Ord]++
			if a.cand.FirstChunk == 0 || ch.Ord < a.cand.FirstChunk {
				a.cand.FirstChunk = ch.Ord
			}
			if ch.Ord > a.cand.LastChunk {
				a.cand.LastChunk = ch.Ord
			}
			addWordForm(a, cleanForm(tok.Form))
			if speechNear(tokens, i, opts.SpeechWindow, set.speech) {
				a.cand.Speech++
			}
		}
	}

	// Готовый список имён файлом: добавляет пропущенных кандидатов и
	// подтверждает найденных (известный фандом быстрее автопоиска).
	for _, name := range opts.Names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if a, ok := byLemma[key]; ok {
			a.cand.Imported = true
			continue
		}
		touch(key)
		a := newAcc(key, name)
		byLemma[key] = a
		a.cand.Imported = true
		addAlias(a, name)
	}

	// Составные карточки «Имя Фамилия» (T-14-23): пара, встреченная рядом не
	// меньше minFullNamePairs раз, — один герой. Одиночные упоминания обоих
	// уходят в неё, а обе формы остаются в алиасах. Карточка встаёт на место
	// первого появления пары. Лемма карточки — лемма первого слова пары: по ней
	// Describe и роли ищут упоминания в тексте (поиск идёт по одному токену, а
	// не по строке «имя фамилия»).
	cards, member := fullNameCards(pairs)
	composites := make(map[string]*acc, len(cards))
	for _, p := range cards {
		a := newAcc(p.first, titleWord(p.first)+" "+titleWord(p.second))
		addAlias(a, a.cand.Name)
		mergeAcc(a, byLemma[p.first])
		mergeAcc(a, byLemma[p.second])
		composites[p.first+" "+p.second] = a
	}
	out := make([]Candidate, 0, len(order))
	placed := map[string]struct{}{}
	for _, lemma := range order {
		key, isMember := member[lemma]
		if !isMember {
			out = append(out, byLemma[lemma].cand)
			continue
		}
		if _, done := placed[key]; done {
			continue
		}
		placed[key] = struct{}{}
		out = append(out, composites[key].cand)
	}
	// Склейка словоформ до потолка карты: Build режет по упоминаниям уже
	// склеенные записи, а не обломки форм одного имени (T-14-16).
	folded := FoldNameFamilies(out, opts.NameFamilies)
	// Ценз нарицательных (T-14-26): «Собор» и «Богоматери» — названия, а не
	// герои; тег Name их не отсекает, а у имён «Надежда» и «Вера» тега тоже нет,
	// поэтому решает соотношение строчных и заглавных вхождений в книге.
	kept := make([]Candidate, 0, len(folded))
	for _, c := range folded {
		if cens.drops(c.Lemma) {
			continue
		}
		kept = append(kept, c)
	}
	return kept, nil
}

// FoldNameForms склеивает кандидатов, чьи леммы — словоформы одного имени вне
// словаря (T-14-16): «Смок», «Смока», «Смоку» — одна запись. Условие склейки —
// равный стем от 4 рун: общий кусок упоминаний не нужен, иначе падежные формы
// из разных глав остаются разными героями, а одинаковые леммы тёзок всё равно
// сливает byLemma (T-14-18). Стем короче 4 рун склеивает только пару с общим
// куском упоминаний, а разный пол запрещает склейку вовсе: «Роб»/«Роба» — один
// человек, «Джо»/«Джон» и «Иванов»/«Иванова» — нет (T-14-27). Имя — форма с
// наибольшим числом упоминаний, все встреченные формы идут в алиасы, порядок —
// по первому появлению. Стемы считаются по русским окончаниям: латинские имена
// не задевает.
func FoldNameForms(cands []Candidate) []Candidate {
	return FoldNameFamilies(cands, nil)
}

// FoldNameFamilies — склейка словоформ с словарём семей имён пака (T-14-28):
// «Пётр» и «Петя» — один герой, даже когда стемы расходятся. Семья расширяет
// склейку, но не отменяет полосы стемов; разный пол внутри семьи не склеивается,
// как и в FoldNameForms. Пустой словарь — поведение FoldNameForms.
func FoldNameFamilies(cands []Candidate, families NameFamilies) []Candidate {
	if len(cands) < 2 {
		return cands
	}
	parent := make([]int, len(cands))
	for i := range parent {
		parent[i] = i
	}
	// groupGender — пол корня склейки: пусто там, где пол не размечен.
	groupGender := make([]string, len(cands))
	for i := range groupGender {
		groupGender[i] = cands[i].Gender
	}
	var root func(int) int
	root = func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	link := func(a, b int) {
		ra, rb := root(a), root(b)
		if ra == rb {
			return
		}
		// Разный пол — это не словоформы одного имени: «Иванов» и «Иванова»
		// остаются разными записями (T-14-27).
		ga, gb := groupGender[ra], groupGender[rb]
		if ga != "" && gb != "" && ga != gb {
			return
		}
		if ra > rb {
			ra, rb = rb, ra
			ga, gb = gb, ga
		}
		if ga == "" {
			ga = gb
		}
		parent[rb] = ra
		groupGender[ra] = ga
	}

	// Семьи имён пака (T-14-28): леммы одного канона — один герой. Стем у
	// «пётр» и «петя» расходится, поэтому союз идёт отдельно от полосы стемов;
	// пол размечает link. Порядок семей — по первому появлению в книге.
	var canons []string
	byCanon := map[string][]int{}
	for i := range cands {
		canon, ok := families[cands[i].Lemma]
		if !ok {
			continue
		}
		if _, seen := byCanon[canon]; !seen {
			canons = append(canons, canon)
		}
		byCanon[canon] = append(byCanon[canon], i)
	}
	for _, canon := range canons {
		idxs := byCanon[canon]
		for a := 1; a < len(idxs); a++ {
			link(idxs[0], idxs[a])
		}
	}

	// Кандидаты одного стема от 4 рун сливаются целиком: общий кусок упоминаний
	// не нужен, иначе падежные формы из разных глав остаются разными героями
	// (T-14-18). Порядок стемов — по появлению.
	var stems []string
	buckets := map[string][]int{}
	for i := range cands {
		stem := NameStem(cands[i].Lemma, "ru")
		if utf8.RuneCountInString(stem) < minNameStemRunes {
			continue
		}
		if _, ok := buckets[stem]; !ok {
			stems = append(stems, stem)
		}
		buckets[stem] = append(buckets[stem], i)
	}
	for _, stem := range stems {
		idxs := buckets[stem]
		for a := 1; a < len(idxs); a++ {
			link(idxs[0], idxs[a])
		}
	}

	// Короткий стем в 3 руны («Роб»/«Роба») склеивает только пару с общим
	// куском упоминаний: иначе короткое имя слиплось бы с чужим (T-14-27).
	var shortStems []string
	shortBuckets := map[string][]int{}
	for i := range cands {
		stem := NameStemShort(cands[i].Lemma, "ru")
		if stem == "" {
			continue
		}
		if _, ok := shortBuckets[stem]; !ok {
			shortStems = append(shortStems, stem)
		}
		shortBuckets[stem] = append(shortBuckets[stem], i)
	}
	for _, stem := range shortStems {
		idxs := shortBuckets[stem]
		for a := 0; a < len(idxs); a++ {
			for b := a + 1; b < len(idxs); b++ {
				if !shareChunk(cands[idxs[a]], cands[idxs[b]]) {
					continue
				}
				link(idxs[a], idxs[b])
			}
		}
	}

	out := make([]Candidate, 0, len(cands))
	pos := map[int]int{}
	var groups [][]int
	for i := range cands {
		r := root(i)
		if p, ok := pos[r]; ok {
			groups[p] = append(groups[p], i)
			continue
		}
		pos[r] = len(groups)
		groups = append(groups, []int{i})
	}
	for _, idxs := range groups {
		if len(idxs) == 1 {
			out = append(out, cands[idxs[0]])
			continue
		}
		out = append(out, foldForms(cands, idxs))
	}
	return out
}

// foldForms сливает группу кандидатов одного имени в одну запись: имя — форма с
// наибольшим числом упоминаний (при равенстве — меньшая лексикографически),
// алиасы — все встреченные формы, упоминания, речь и карта кусков суммируются,
// диапазон кусков — минимум и максимум, импорт — ИЛИ.
func foldForms(cands []Candidate, idxs []int) Candidate {
	head := idxs[0]
	for _, i := range idxs[1:] {
		best, c := cands[head], cands[i]
		if c.Mentions > best.Mentions || (c.Mentions == best.Mentions && c.Name < best.Name) {
			head = i
		}
	}
	merged := cands[head]
	merged.Aliases = nil
	merged.ByChunk = make(map[int64]int64, len(merged.ByChunk))
	merged.FirstChunk, merged.LastChunk = 0, 0
	merged.Mentions, merged.Speech = 0, 0
	merged.Imported = false
	seen := map[string]struct{}{}
	addForm := func(form string) {
		if form == "" {
			return
		}
		if _, dup := seen[form]; dup {
			return
		}
		seen[form] = struct{}{}
		merged.Aliases = append(merged.Aliases, form)
	}
	order := make([]int, 0, len(idxs))
	order = append(order, head)
	for _, i := range idxs {
		if i != head {
			order = append(order, i)
		}
	}
	for _, i := range order {
		c := cands[i]
		if merged.Gender == "" {
			merged.Gender = c.Gender
		}
		addForm(c.Name)
		for _, alias := range c.Aliases {
			addForm(alias)
		}
		merged.Mentions += c.Mentions
		merged.Speech += c.Speech
		for ord, n := range c.ByChunk {
			merged.ByChunk[ord] += n
			if merged.FirstChunk == 0 || ord < merged.FirstChunk {
				merged.FirstChunk = ord
			}
			if ord > merged.LastChunk {
				merged.LastChunk = ord
			}
		}
		if c.Imported {
			merged.Imported = true
		}
	}
	return merged
}

// fullNameCards выбирает из соседних пар карточки «Имя Фамилия» (T-14-23):
// пара засчитывается при повторе рядом не меньше minFullNamePairs раз. Порядок
// выбора — по числу повторов, затем по леммам, чтобы скан был детерминирован;
// имя, уже попавшее в карточку, во вторую не берётся. Возвращает выбранные пары
// и карту «лемма → ключ карточки» (ключ — «имя фамилия» через пробел).
func fullNameCards(pairs map[namePair]int64) ([]namePair, map[string]string) {
	var keys []namePair
	for p, n := range pairs {
		if n >= minFullNamePairs {
			keys = append(keys, p)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if pairs[keys[i]] != pairs[keys[j]] {
			return pairs[keys[i]] > pairs[keys[j]]
		}
		if keys[i].first != keys[j].first {
			return keys[i].first < keys[j].first
		}
		return keys[i].second < keys[j].second
	})
	member := map[string]string{}
	cards := make([]namePair, 0, len(keys))
	for _, p := range keys {
		if _, used := member[p.first]; used {
			continue
		}
		if _, used := member[p.second]; used {
			continue
		}
		key := p.first + " " + p.second
		member[p.first] = key
		member[p.second] = key
		cards = append(cards, p)
	}
	return cards, member
}

// mergeAcc переносит упоминания, речь, карту кусков и формы кандидата в
// составную карточку «Имя Фамилия».
func mergeAcc(dst, src *acc) {
	if src == nil {
		return
	}
	if dst.cand.Gender == "" {
		dst.cand.Gender = src.cand.Gender
	}
	dst.cand.Mentions += src.cand.Mentions
	dst.cand.Speech += src.cand.Speech
	for ord, n := range src.cand.ByChunk {
		dst.cand.ByChunk[ord] += n
		if dst.cand.FirstChunk == 0 || ord < dst.cand.FirstChunk {
			dst.cand.FirstChunk = ord
		}
		if ord > dst.cand.LastChunk {
			dst.cand.LastChunk = ord
		}
	}
	if src.cand.Imported {
		dst.cand.Imported = true
	}
	for _, form := range append([]string{src.cand.Name}, src.cand.Aliases...) {
		if _, dup := dst.seen[form]; dup {
			continue
		}
		dst.seen[form] = struct{}{}
		dst.cand.Aliases = append(dst.cand.Aliases, form)
	}
}

// LoadNames читает готовый список имён файлом: по имени в строке, пустые строки
// и комментарии (#) пропускаются. Имена возвращаются в порядке файла.
func LoadNames(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// NameFamilies — словарь семей имён пака: форма в нижнем регистре → канон
// семьи. Семья склеивает «Пётр» и «Петя» в одну карточку (T-14-28).
type NameFamilies map[string]string

// LoadNameFamilies читает словарь семей имён пака: строка «Канон: форма, форма»
// (T-14-28). Ключи и значения приводятся к нижнему регистру, падежные формы не
// нужны — их даёт лемматизатор. Форма, стоящая в нескольких семьях («Саша»,
// «Женя», «Слава»), в словарь не попадает: без пола кандидата такая склейка
// неоднозначна. Отсутствие файла — не ошибка: словарь пуст, скан работает без
// него; прочие отказы чтения — ошибка.
func LoadNameFamilies(path string) (NameFamilies, error) {
	fams := NameFamilies{}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fams, nil
		}
		return nil, err
	}
	defer f.Close()

	ambiguous := map[string]struct{}{}
	add := func(form, canon string) {
		form = strings.ToLower(strings.TrimSpace(form))
		if form == "" {
			return
		}
		if _, bad := ambiguous[form]; bad {
			return
		}
		if prev, ok := fams[form]; ok && prev != canon {
			delete(fams, form)
			ambiguous[form] = struct{}{}
			return
		}
		fams[form] = canon
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		canon, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		canon = strings.ToLower(strings.TrimSpace(canon))
		if canon == "" {
			continue
		}
		add(canon, canon)
		for _, form := range strings.Split(rest, ",") {
			add(form, canon)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return fams, nil
}

// scanTokens разбирает текст на токены лемматизатором; nil — деградация без
// лемм: токены по словам с леммой-формой в нижнем регистре (скан по заглавным).
func scanTokens(l Lemmatizer, text string) ([]lemmarpc.Token, error) {
	if l != nil {
		return l.Lemmatize(text)
	}
	words := strings.Fields(text)
	toks := make([]lemmarpc.Token, 0, len(words))
	for _, w := range words {
		toks = append(toks, lemmarpc.Token{Form: w, Lemma: strings.ToLower(w), Pos: "NOUN"})
	}
	return toks, nil
}

// candidateLemma возвращает ключ-лемму токена и признак кандидата. Отсеиваются
// служебные слова, топонимы и нарицательные (по лемме); кандидат — собственное
// имя по тегам лемматизатора либо слово с заглавной буквы. Для русского пакета
// заглавная буква в начале предложения именем не считается: лемматизатор даёт
// имена тегом Name/Surn/Patr, а «Однако», «Затем», «Ну» с заглавной — обычные
// служебные слова, которых иначе скан набирает сотнями. Там же отсеиваются
// кандидаты короче 3 рун (инициалы «Д», «М») и латиница без тега Name — в
// русском тексте это английские нарицательные вроде «Woman», «Wonder» (T-14-21).
func candidateLemma(tok lemmarpc.Token, set profileSet, atSentenceStart, namesByTag bool) (string, bool) {
	lemma := strings.ToLower(cleanForm(tok.Lemma))
	if lemma == "" {
		lemma = strings.ToLower(cleanForm(tok.Form))
	}
	if utf8.RuneCountInString(lemma) < minNameRunes {
		return "", false
	}
	if _, bad := set.function[lemma]; bad {
		return "", false
	}
	if _, bad := set.toponym[lemma]; bad {
		return "", false
	}
	if _, bad := set.common[lemma]; bad {
		return "", false
	}
	if hasNameTag(tok.Tags) {
		return lemma, true
	}
	if namesByTag && isLatinWord(cleanForm(tok.Form)) {
		return "", false
	}
	if !isCapitalized(cleanForm(tok.Form)) {
		return "", false
	}
	if atSentenceStart && namesByTag {
		return "", false
	}
	if namesByTag && !nameLikePos(tok.Pos) {
		return "", false
	}
	return lemma, true
}

// isLatinWord сообщает, состоит ли слово из латинских букв: в русском паке
// такое слово — кандидат только с тегом Name (T-14-21).
func isLatinWord(s string) bool {
	latin := false
	for _, r := range s {
		if !unicode.IsLetter(r) {
			continue
		}
		if !unicode.Is(unicode.Latin, r) {
			return false
		}
		latin = true
	}
	return latin
}

// nameLikePos сообщает, может ли часть речи быть именем при опоре на заглавную
// букву: существительное или краткое прилагательное (лемматизатор отдаёт ADJS
// для имён на -ус/-ос вроде «Сайрус»). Полные прилагательные, глаголы,
// местоимения, частицы и наречия без тега Name именем не считаются.
func nameLikePos(pos string) bool {
	switch pos {
	case "", "UNKN", "NOUN", "ADJS":
		return true
	}
	return false
}

// sentenceStart сообщает, открывает ли токен предложение: первый в куске или
// стоит после точки, многоточия, вопросительного/восклицательного знака либо
// тире реплики. Закрывающие кавычки и скобки перед границей не мешают.
func sentenceStart(tokens []lemmarpc.Token, i int) bool {
	if i == 0 {
		return true
	}
	prev := strings.TrimSpace(tokens[i-1].Form)
	prev = strings.TrimRight(prev, "»\"'”)")
	if prev == "" {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(prev)
	switch r {
	case '.', '!', '?', '…', '—', '–', '-':
		return true
	}
	return false
}

// speechNear сообщает, есть ли глагол речи в окне window токенов вокруг i.
func speechNear(tokens []lemmarpc.Token, i, window int, speech map[string]struct{}) bool {
	lo := i - window
	if lo < 0 {
		lo = 0
	}
	hi := i + window
	if hi >= len(tokens) {
		hi = len(tokens) - 1
	}
	for j := lo; j <= hi; j++ {
		if j == i {
			continue
		}
		if _, ok := speech[strings.ToLower(cleanForm(tokens[j].Lemma))]; ok {
			return true
		}
	}
	return false
}

// hasTag сообщает, есть ли среди тегов лемматизатора граммема want: отчество
// приходит тегом Patr без Name, имя — тегом Name (T-14-25).
func hasTag(tags []string, want string) bool {
	for _, t := range tags {
		if t == want {
			return true
		}
	}
	return false
}

// tokenGender возвращает пол из граммем лемматизатора: «femn» или «masc»;
// пустая строка — пол не размечен (T-14-27).
func tokenGender(tags []string) string {
	if hasTag(tags, "femn") {
		return "femn"
	}
	if hasTag(tags, "masc") {
		return "masc"
	}
	return ""
}

// shareChunk сообщает, есть ли у двух кандидатов общий кусок текста: короткий
// стем склеивает только встреченных рядом (T-14-27).
func shareChunk(a, b Candidate) bool {
	if len(a.ByChunk) > len(b.ByChunk) {
		a, b = b, a
	}
	for ord, n := range a.ByChunk {
		if n > 0 && b.ByChunk[ord] > 0 {
			return true
		}
	}
	return false
}

// hasNameTag сообщает, помечено ли слово лемматизатором как имя собственное
// (те же теги OpenCorpora, что в editcensor.hasNameTag).
func hasNameTag(tags []string) bool {
	for _, t := range tags {
		switch t {
		case "Name", "Surn", "Patr", "Geox", "Orgn", "Init":
			return true
		}
	}
	return false
}

// isCapitalized сообщает, начинается ли слово с заглавной буквы.
func isCapitalized(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsUpper(r)
}

// cleanForm снимает с формы ведущую и хвостовую пунктуацию, чтобы алиасы не
// хранили «Снейп,».
func cleanForm(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// titleWord приводит лемму к канонической форме: первая буква заглавная,
// остальные строчные.
func titleWord(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + strings.ToLower(s[size:])
}
