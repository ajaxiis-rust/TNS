# Источники — internal/selector

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/selector.
Дерево: ebc65ae digest/ledger: P26 закрыта — реестр обнулён (D-092…D-094/D-098/D-100/D-101), гейт пустой открытой секции

## Комментарии кода

### internal/selector/saw.go

```go
// Package selector — выбор пути хода: Пила оценивает глубину момента и советует
// путь, Селектор решает (LT-05, LT-09). Здесь же живёт датчик границы сцены и
// отдельный сигнал арки сцены. Пила предлагает, Селектор решает.
→ package selector

// Имена метрик психотипа, из которых Пила вычисляет наклон нагнетания (шаг 2).
→ const (

// Profile — юнгианский профиль (14 метрик) из карточки NPC. Пила берёт его
// готовым и не пересчитывает: профилировщик не вызывается (LT-09.2).
→ type Profile map[string]float64

// K — коэффициент наклона нагнетания: среднее метрик экстраверсии и рациональности,
// нормированное в [0,1]. Значения профиля лежат в [−1,1]; отсутствующие метрики
// считаются нулём.
→ func K(p Profile) float64 {

// SawConfig — параметры сигнала Пилы из config.yaml (секция saw, шаг 2).
→ type SawConfig struct {

// DefaultSawConfig возвращает параметры, совпадающие со значениями config.yaml.
→ func DefaultSawConfig() SawConfig {

// LoadSawConfig читает секцию saw из файла конфигурации.
→ func LoadSawConfig(path string) (SawConfig, error) {

// parseSawSection разбирает топ-ключ `saw:` со скалярными полями rise_min,
// rise_max, peak, fall, flat.
→ func parseSawSection(data string) (SawConfig, error) {

// MoodLink — связь настроения реплики с психотипом (LT-09.9): эхо или контрапункт.
// Тип задаёт психотип; Пила получает его готовым и применяет множитель наклона.
→ type MoodLink int

// Recommendation — рекомендация Пилы на ход. Статус Пилы — советник, не судья:
// окончательное решение пути принимает Селектор (T-03-09).
→ type Recommendation string

// Saw — Пила: пилообразная переменная нагнетания, ведущаяся по нитям отношений.
// Отдельная переменная на каждую нить; общая — сумма с насыщением при 1 (шаг 1).
→ type Saw struct {

// NewSaw создаёт Пилу над профилем profile для героя charID. db и logger
// опциональны: без них Пила живёт только в памяти.
→ func NewSaw(profile Profile, cfg SawConfig, charID int64, h *db.Handle, logger *journal.Logger) *Saw {

// Step — один ход на нити отношения threadID: нагнетание s += rise (с эхом или
// контрапунктом по link), разрядка при достижении пика и рекомендация пути.
// Записывает новое значение нити в saw_state, если Пиле передан писатель.
→ func (s *Saw) Step(threadID int64, link MoodLink) (Recommendation, error) {

	// Разрядка резкая (шаг 2): при достижении пика s := s · fall.
→ 	if v >= s.cfg.Peak {

// ThreadValue — переменная Пилы нити отношения threadID (шаг 1).
→ func (s *Saw) ThreadValue(threadID int64) float64 {

// Total — суммарное значение Пилы с насыщением при 1 (шаг 1).
→ func (s *Saw) Total() float64 {

// PhaseBreak — сбой фазы событием мира извне (шаг 3): s := s·0.5 на всех нитях
// и событие saw.phase_break в журнале.
→ func (s *Saw) PhaseBreak() {

// recommend — рекомендация по суммарному значению (шаг 3): s ≥ peak — Ткач,
// s < flat — банк, между — без рекомендации.
→ func (s *Saw) recommend() Recommendation {

// persist пишет значение нити в saw_state одной строкой (character_id, thread_id,
// value, updated_at); без писателя — ничего.
→ func (s *Saw) persist(threadID int64) error {

// clamp01 ограничивает значение отрезком [0,1].
→ func clamp01(v float64) float64 {
```

### internal/selector/sceneboundary.go

```go
// Причины границы сцены — по трём признакам (шаг 5).
→ const (

// SceneSign — три признака границы сцены (шаг 5): место, время и участники.
// Смена любого из них фиксирует границу; смена места — это намерение
// «перемещение» из лексикона намерений (глаголы движения) или сдвиг положения
// кодом (T-03-15), смена времени — детектор времени (T-03-12), смена участников —
// новый деятель или глагол смены (глагол состояния границу не даёт).
→ type SceneSign struct {

// Boundary — итог проверки границы: сменился ли хотя бы один признак и какой.
→ type Boundary struct {

// BoundaryDetector — датчик границы сцены: сравнивает признаки с предыдущим
// ходом; смена любого из трёх фиксирует границу (шаг 5). Живёт отдельно от
// глубины Пилы — это датчик, а не переменная нагнетания.
→ type BoundaryDetector struct {

// NewBoundaryDetector возвращает датчик без предыдущего снимка.
→ func NewBoundaryDetector() *BoundaryDetector {

// Check возвращает, сменился ли признак, и запоминает снимок для следующего
// хода. Первый ход — не граница: сравнивать не с чем.
→ func (d *BoundaryDetector) Check(s SceneSign) Boundary {

// sameParticipants сравнивает наборы деятелей без учёта порядка.
→ func sameParticipants(a, b []int64) bool {

// SceneArc — арка сцены: отдельный сигнал той же пилообразной формы, что и Пила.
// Обнуляется на границе сцены и растёт заново; хранится в scene_arc и не
// смешивается с saw_state (шаг 6).
→ type SceneArc struct {

// NewSceneArc создаёт арку сцены sceneID; db опционален.
→ func NewSceneArc(sceneID int64, h *db.Handle) *SceneArc {

// Grow наращивает арку на rise, не выходя из [0,1], и пишет scene_arc.
→ func (a *SceneArc) Grow(rise float64) error {

// Reset обнуляет арку на границе сцены и пишет scene_arc.
→ func (a *SceneArc) Reset() error {

// Value — текущее значение арки сцены.
→ func (a *SceneArc) Value() float64 { return a.value }

// persist пишет значение арки в scene_arc одной строкой (scene_id, value,
// updated_at); без писателя — ничего.
→ func (a *SceneArc) persist() error {
```

### internal/selector/selector.go

```go
// Package selector — выбор пути хода: Пила оценивает глубину момента и советует
// путь, Селектор решает (LT-05, LT-09). Здесь же живёт датчик границы сцены и
// отдельный сигнал арки сцены. Пила предлагает, Селектор решает.
→ package selector

// Path — путь текста, который Селектор выбирает каждый ход (LT-05.1):
// Челнок из банка (рутина) или Ткач (генерация прозы); плюс служебные исходы
// стоп-крана, слеш-команды и страховки.
→ type Path string

// Rule — правило таблицы решений Селектора (T-03-09, шаг 1). Номера совпадают с
// порядком проверки: первое сработавшее правило выигрывает, ниже по списку не
// проверяется.
→ type Rule int

// Name — имя правила для поля turns.selector_decision (T-03-09, шаг 2).
→ func (r Rule) Name() string {

// Decision — решение Селектора: выбранный путь и сработавшее правило.
→ type Decision struct {

// Encode — представление решения для turns.selector_decision: номер сработавшего
// правила и его имя (T-03-09, шаг 2).
→ func (d Decision) Encode() string {

// Input — сигналы хода, которые Селектор сводит в единую таблицу решений.
→ type Input struct {

// Select применяет таблицу решений по порядку (T-03-09, шаг 1): стоп-кран →
// слеш-команда → жёсткое ограничение → повторяемое → эмоция/уникальность →
// рекомендация Пилы → неопределённость. Первое сработавшее правило выигрывает;
// рекомендация Пилы не обязательна к исполнению (LT-05.6) — её опережают
// повторяемое и эмоция.
→ func Select(in Input) Decision {

// RecommendationCode — целочисленный код рекомендации Пилы для поля
// turns.saw_recommendation: 0 — нет рекомендации, 1 — Ткач, 2 — Челнок.
→ func RecommendationCode(r Recommendation) int {
```

## История коммитов (2)

- T-03-09 Селектор — единственный судья
- T-03-06 Пила
