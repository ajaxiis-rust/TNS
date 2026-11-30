# Источники — internal/senses

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/senses.

## Комментарии кода

### internal/senses/senses.go

```go
// Package senses — смыслы слов-омонимов (T-15-01): словарь смыслов языкового
// пакета и триггерный матчер. Разбор живёт в памяти прогона, в базу ничего не
// пишется.
→ package senses

// Пороги смысла (шаг 4): лучший вес не ниже MinScore, отрыв от второго места не
// ниже MinMargin — иначе смысл не решён и тег остаётся консервативным.
→ const (

// WindowRadius — окно контекста омонима в токенах (шаг 4): ±12 в пределах
// абзаца.
→ const WindowRadius = 12

// Границы веса триггера и минимум триггеров у смысла (шаг 2).
→ const (

// floatEps — допуск сравнения дробных весов: 1.2-0.7 в float64 даёт
// 0.4999999999999999.
→ const floatEps = 1e-9

// Categories возвращает копию ключей словаря разбора (шаг 1), допустимых в поле
// category; пустая строка — смысл вне категорий. Копия не даёт вызывающему
// менять канон пакета (D-118).
→ func Categories() []string {

// categories — канонический список ключей словаря разбора.
→ var categories = []string{

// Token — токен разбора: форма, лемма (нижний регистр), часть речи и позиция.
// Line — номер абзаца с 1, Index — позиция токена в строке с 0.
→ type Token struct {

// Trigger — слово-признак смысла: лемма и вес в счёте смысла.
→ type Trigger struct {

// Sense — смысл омонима: лемма и часть речи омонима, имя смысла, ключ словаря
// разбора (пусто — смысл в категорию не попадает) и триггеры контекста.
→ type Sense struct {

// Decision — решение по токену-омониму: Index — позиция токена в срезе,
// переданном в Resolve; Evidence — сработавшие триггеры лучшего смысла. У
// нерешённого смысла Sense и Category пусты.
→ type Decision struct {

// Dictionary — словарь смыслов пака: смыслы, сгруппированные по ключу
// (лемма, часть речи) омонима.
→ type Dictionary struct {

// sensesFile — схема senses.json (шаг 1).
→ type sensesFile struct {

// Load читает и валидирует senses.json пака. Ошибка — файл не разобрался, у
// смысла пустое обязательное поле, категория вне канона Categories, вес триггера
// вне 0.5–1.5, триггеров меньше трёх или ключ (lemma, pos, sense) повторяется.
→ func Load(path string) (*Dictionary, error) {

// Resolve разбирает токены и выдаёт решение только по омонимам — токенам, у
// которых (лемма, часть речи) имеет два и более смысла. Окно контекста —
// ±WindowRadius токенов в пределах абзаца (Line); триггер считается один раз
// независимо от числа вхождений, сам токен-омоним триггером не бывает.
→ func (d *Dictionary) Resolve(tokens []Token) []Decision {

// resolve — общий путь Resolve и ResolveWithVectors (T-15-03): к триггерному
// счёту смысла прибавляется векторный вклад слоя layer, text — текст чанка для
// сборки окна эмбеддинга.
→ func (d *Dictionary) resolve(tokens []Token, text string, layer *VectorLayer) []Decision {

// window — леммы абзаца в окне омонима tokens[at], без самого омонима.
→ func window(tokens []Token, at int) map[string]struct{} {

// decide считает смыслы по сработавшим триггерам окна и решает лучший; bonus —
// векторный вклад смыслов (T-15-03), прибавляется к триггерному счёту.
→ func decide(index int, entries []Sense, window map[string]struct{}, bonus []float64) Decision {

// groupKey — ключ группы смыслов: лемма и часть речи омонима.
→ func groupKey(lemma, pos string) string {

// normalizeLemma приводит лемму к виду словаря: нижний регистр без пробелов.
→ func normalizeLemma(lemma string) string {

// validCategory сообщает, что key — ключ словаря разбора из канона.
→ func validCategory(key string) bool {
```

### internal/senses/vectors.go

```go
// vectors.go — слой эмбеддингов смыслов (T-15-03): контексты смыслов пака,
// центроиды смыслов и слияние триггерного и векторного счёта. Центроиды
// считаются лениво и живут в памяти прогона, кэш в базу не заводится.

// Границы числа контекстов смысла (шаг 1).
→ const (

// DefaultEmbedWeight — вес векторного счёта смысла по умолчанию
// (deepread.senses_embed_weight, шаг 3); 0 — только триггерный счёт (T-15-02).
→ const DefaultEmbedWeight = 3.0

// SenseContexts — контексты одного смысла (шаг 1): одно-два предложения с
// триггерами смысла, без имён собственных.
→ type SenseContexts struct {

// contextsFile — схема senses_contexts.json (шаг 1).
→ type contextsFile struct {

// Contexts — контексты смыслов пака по ключу (лемма, часть речи, смысл).
→ type Contexts struct {

// LoadContexts читает и валидирует senses_contexts.json пака (шаг 1): файл не
// разобрался, версия схемы не 1, смысла нет в словаре, контекстов меньше пяти
// или больше десяти, контекст пуст, повторяется или содержит имя собственное,
// контекстов смысла словаря нет.
→ func LoadContexts(path string, dict *Dictionary) (*Contexts, error) {

// hasSense сообщает, что смысл есть в группе (лемма, часть речи) словаря.
→ func (d *Dictionary) hasSense(lemma, pos, sense string) bool {

// senseKeyOf — ключ смысла: группа (лемма, часть речи) и имя смысла.
→ func senseKeyOf(lemma, pos, sense string) string {

// hasProperNoun сообщает, что в тексте есть слово с заглавной буквы не в начале
// предложения: имена собственные в контекстах смыслов запрещены (шаг 1).
→ func hasProperNoun(text string) bool {

// VectorLayer — слой эмбеддингов прогона (шаг 2–3): эмбеддер, вес
// deepread.senses_embed_weight и центроиды смыслов. Центроид смысла считается
// лениво при первом его омониме и переиспользуется всеми чанками книги; ошибка
// эмбеддера отключает слой до конца прогона, счёт остаётся триггерным.
→ type VectorLayer struct {

// NewVectorLayer собирает слой векторов прогона; nil — нет словаря, контекстов
// или эмбеддера либо вес не положителен: счёт остаётся триггерным (T-15-02).
→ func NewVectorLayer(dict *Dictionary, contexts *Contexts, embed models.Embedder, weight float64) *VectorLayer {

// Weight — вес векторного счёта слоя.
→ func (l *VectorLayer) Weight() float64 {

// ResolveWithVectors — Resolve со смысловым вектором (шаг 3): итоговый счёт
// смысла — trigger_score + weight × cosine(окно, центроид). Недоступный
// эмбеддер оставляет только триггерный счёт, прогон не падает; nil-слой —
// поведение T-15-02.
→ func (d *Dictionary) ResolveWithVectors(tokens []Token, text string, layer *VectorLayer) []Decision {

// scores возвращает векторный вклад смыслов группы: вес × близость окна к
// центроиду смысла. nil — окно не собралось, векторы недоступны или слой
// отключён: счёт остаётся триггерным.
→ func (l *VectorLayer) scores(entries []Sense, windowText string) []float64 {

// centroidOf — центроид смысла (шаг 2): среднее нормализованных векторов его
// контекстов, посчитанное один раз на прогон.
→ func (l *VectorLayer) centroidOf(s Sense) []float32 {

// embedText возвращает нормализованный вектор текста; ошибка эмбеддера
// отключает слой до конца прогона.
→ func (l *VectorLayer) embedText(text string) []float32 {

// fail отключает слой: дальше счёт остаётся триггерным.
→ func (l *VectorLayer) fail() {

// normalize приводит вектор к единичной L2-норме; нулевой вектор — nil.
→ func normalize(v []float64) []float32 {

// cosine — косинус угла между векторами; нулевая длина или разная размерность
// дают 0.
→ func cosine(a, b []float32) float64 {

// WindowText собирает текст окна омонима tokens[at] (шаг 4) из текста чанка:
// слова строки абзаца (Line с 1) в ±WindowRadius от позиции токена (Index с 0),
// без самого омонима — как в триггерном окне. Пусто — окно не собралось.
→ func WindowText(text string, tokens []Token, at int) string {
```

## История коммитов (3)

- T-30-03 Глобальные переменные четырёх пакетов — в зависимости
- T-15-03 Центроиды смыслов: слой эмбеддингов
- T-15-01 senses.json и триггерный матчер
