# Источники — internal/structural

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/structural.

## Комментарии кода

### internal/structural/composition.go

```go
// Composition — основная единица выбора драмы (SCR-§2.2): primary-семья
// обязательна, остальные поля — желательные слагаемые композиции.
→ type Composition struct {

// Techniques возвращает копию канонического закрытого списка техник (SCR-§2.3,
// 10 значений). Значение вне списка — ошибка валидации; маппинга «к ближайшему»
// нет. Копия не даёт вызывающему менять канон пакета (D-118).
→ func Techniques() []string {

// techniques — канонический список техник.
→ var techniques = []string{

// MoralStances возвращает копию канонического закрытого списка моральных позиций
// (SCR-§2.3, 6 значений). Значение вне списка — ошибка валидации.
→ func MoralStances() []string {

// moralStances — канонический список моральных позиций.
→ var moralStances = []string{

// ValidTechnique сообщает, входит ли technique в закрытый список.
→ func ValidTechnique(s string) bool {

// ValidMoralStance сообщает, входит ли moral_stance в закрытый список.
→ func ValidMoralStance(s string) bool {

// Validate проверяет жёсткие правила SCR-§3.2 для одной композиции:
// primary обязателен (правило 1), secondary ≠ primary (правило 2), technique и
// moral_stance — только из закрытых списков.
→ func (c Composition) Validate() error {

// containsStr — вхождение строки в список.
→ func containsStr(list []string, s string) bool {
```

### internal/structural/doc.go

```go
// Package structural — реестр 14 семей структурной композиции (T-10-01).
→ package structural
```

### internal/structural/drift.go

```go
// usageWriter — исполнитель записи family_usage: хэндл `core` вне транзакции или
// транзакция `core`. Оба сверяют вызов с картой писателей (family_usage → core).
→ type usageWriter interface {

// Области счётчиков дрейфа family_usage (SCR-§3.3, §6.2): chapter-счётчики
// сбрасываются на границе главы, book-счётчики живут всю книгу.
→ const (

// DefaultDriftForbidAfter — порог N правила «почти запрещает» (SCR-§3.3):
// при usage_chapter[family] ≥ N семья исключается из кандидатов, если есть
// кандидат другой семьи; иначе берётся наименее используемая (отказ хода
// запрещён). Рекомендуемое значение N = 3–4.
→ const DefaultDriftForbidAfter = 3

// DefaultForceEvery — период правила «периодически обязана» (SCR-§3.3):
// каждые force_every выборов композиция обязана взять кандидата с inversion
// или наименьший usage_book.
→ const DefaultForceEvery = 5

// validScope — допустимая область счётчика (CHECK в 0012_structural_drift.sql).
→ func validScope(scope string) bool {

// BumpUsage увеличивает счётчик семьи в заданной области на единицу (апсерт).
// Запись идёт через переданный исполнитель: хэндл `core` или транзакция `core`;
// чужой хэндл даёт db.ErrForeignWriter по карте писателей (family_usage → core).
// Это единственная запись счётчиков: живой ход зовёт её внутри db.Tx.
→ func BumpUsage(w usageWriter, scope, family string, now string) error {

// Usage читает счётчики всех семей в области scope. Пустая область — пустая
// карта без ошибки.
→ func Usage(h *db.Handle, scope string) (map[string]int, error) {

// ResetScope удаляет все счётчики области scope (граница главы — SCR-§6.2).
// Запись идёт через хэндл `core`; чужой хэндл даёт db.ErrForeignWriter.
→ func ResetScope(h *db.Handle, scope string) error {
```

### internal/structural/family.go

```go
// Family — одно семейство структурной композиции (SCR-§1.2): канонический
// slug, англ. глосса и ключевые слова для сопоставления. Канонический порядок
// — порядок файла archetypes.json.
→ type Family struct {

// FamiliesPath — единая точка пути к реестру archetypes.json относительно
// корня движка. engineRoot — тот же корень, от которого берётся db.BaseRoot
// (T-10-02).
→ func FamiliesPath(engineRoot string) string {

// nameRe — каноническая форма имени семейства (slug из сквозного канона TUN-6).
→ var nameRe = regexp.MustCompile(`^[a-z_]+$`)

// LoadFamilies читает и валидирует реестр семей из JSON-файла. Загрузчик не
// сортирует: канонический порядок равен порядку записей в файле.
→ func LoadFamilies(path string) ([]Family, error) {

// RegistrySHA256 — sha256 канонического JSON реестра семей (T-10-13, шаг 3).
// Канонический JSON — marshal в порядке полей Family и порядке записей файла:
// отпечаток стабилен для одного набора и меняется при смене словаря. Мир
// фиксирует отпечаток в world_meta, чтобы тихая смена набора 14 была видна.
→ func RegistrySHA256(fams []Family) string {
```

### internal/structural/score.go

```go
// Config — веса формулы скоринга и параметры жёстких правил SCR-§3.2. Значения
// по умолчанию совпадают с engine/config.yaml (секция composition) и SCR-§3.1.
→ type Config struct {

// AdjacentPairs возвращает копию канонических близких пар семей (SCR-§3.2.5,
// SCR-§7-Этап 4): пара не должна часто выступать primary + secondary друг друга
// без явной причины. Состав пар — часть канона SCR, поэтому он в коде, а не в
// конфиге (T-10-13, шаг 1). Копия не даёт вызывающему менять канон пакета
// (D-118).
→ func AdjacentPairs() [][2]string {

// adjacentPairs — канонический список близких пар семей.
→ var adjacentPairs = [][2]string{

// IsAdjacentPair сообщает, образуют ли primary и secondary близкую пару
// (порядок пары не важен).
→ func IsAdjacentPair(primary, secondary string) bool {

// familyWeightLimit — инвариант SCR-§3.1: вес primary-семьи не выше порога.
→ const familyWeightLimit = 0.30

// DefaultConfig возвращает веса и параметры, совпадающие со значениями
// engine/config.yaml (секция composition).
→ func DefaultConfig() Config {

// LoadCompositionConfig читает секцию composition из config.yaml и проверяет
// инвариант w_family ≤ 0.30; нарушение — ошибка старта.
→ func LoadCompositionConfig(path string) (Config, error) {

// parseCompositionSection разбирает топ-ключ `composition:` со скалярными
// полями весов и параметров жёстких правил SCR-§3.2. Нет ключа или нечисловое
// значение — умолчание.
→ func parseCompositionSection(data string) (Config, error) {

// Candidate — скоринговая карточка записи банка: композиция и числа, из которых
// складываются слагаемые формулы.
→ type Candidate struct {

// Query — запрос живого хода, по которому оценивается кандидат.
→ type Query struct {

// Score — формула SCR-§3.1 и жёсткие правила SCR-§3.2: детерминированная
// сумма без LLM, чистые функции — записи нет. Принадлежность primary/secondary
// и закрытые списки проверяются отдельно через Composition.Validate.
→ func Score(c Candidate, q Query, cfg Config) float64 {

	// SCR-§3.2 правило 3: family-only получает штраф при наличии richer-кандидатов.
→ 	if familyOnly(c) && q.HasRicher {

	// SCR-§3.2 правило 4: слом ожидания повышает приоритет только по флагу.
→ 	if c.Inversion && q.BreakExpectation {

	// SCR-§3.2 правило 5 (T-10-13): близкая пара primary+secondary штрафуется;
	// «явная причина» = слом ожидания — тогда штраф не применяется.
→ 	if IsAdjacentPair(c.FamilyPrimary, c.PatternSecondary) && !q.BreakExpectation {

// withDefaults заполняет нулевые поля значениями SCR-§3.1/§3.2.
→ func withDefaults(cfg Config) Config {

// familyMatch — пересечение ключевых слов запроса с ключевыми словами
// primary-семьи кандидата плюс бонус 0.2, если семья входит в anchor_families
// мира (T-10-06); результат клампится в [0,1].
→ func familyMatch(c Candidate, q Query) float64 {

// keywordOverlap — доля ключевых слов запроса, найденных в ключевых словах
// семьи; пустой запрос даёт 0.
→ func keywordOverlap(query, family []string) float64 {

// secondaryMatch — 1.0 при совпадении secondary с семейным ожиданием запроса,
// 0.25 при наличии корректного secondary (непустого и не равного primary),
// 0 при пустом.
→ func secondaryMatch(c Candidate, q Query) float64 {

// techniqueFit — 1.0, если техника в списке ожиданий запроса; 0.5, если задана;
// 0, если пуста.
→ func techniqueFit(c Candidate, q Query) float64 {

// moralStanceFit — 1.0/0.5/0 по той же таблице, что и techniqueFit.
→ func moralStanceFit(c Candidate, q Query) float64 {

// moodMatch — 1.0 при совпадении с настроением запроса, иначе 0.5.
→ func moodMatch(c Candidate, q Query) float64 {

// quality — trust_level записи банка пополам (0..2 → 0..1).
→ func quality(c Candidate) float64 {

// freshness — свежесть семьи в главе: 1/(1 + family_usage_chapter[family]).
→ func freshness(c Candidate) float64 {

// familyOnly — запись только с primary-семьёй (нет secondary/техники/позиции).
→ func familyOnly(c Candidate) bool {

// clamp01 ограничивает значение отрезком [0,1].
→ func clamp01(v float64) float64 {
```

## История коммитов (13)

- T-37-14 Сохранение главы через Цензор правок (D-210)
- T-31-11 Структура: веса композиции, BumpUsage, ResetScope, загрузка реестра
- T-30-03 Глобальные переменные четырёх пакетов — в зависимости
- T-30-01 Семь секций config.yaml — на configyaml
- fix(structural,docs): user_version 17 и реестр 0017_workshop_queue_drop (хвост T-28-04)
- T-28-01 Схема: key, not_before и частичная уникальность живых строк
- fix(structural): user_version 15 после миграции 0015 (пропуск T-24-01)
- T-22-13 birth/analysis + миграция world 0014_book_claim_kind
- T-17-04 Профиль игрока: психотип и привычки
- T-10-13 Разведение близких пар и фиксация набора 14
- T-10-10 Миграция world 0012: счётчики дрейфа family_usage
- T-10-09 Скоринг композиции: формула, жёсткие правила, конфиг
- T-10-01 Реестр 14 семей: пакет structural, загрузчик archetypes.json
