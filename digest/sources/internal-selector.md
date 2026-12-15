# Источники — internal/selector

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/selector.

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
// считаются нулём, поэтому пустой профиль даёт середину — 0.5 (D-161).
→ func K(p Profile) float64 {

// SawConfig — параметры сигнала Пилы из config.yaml (секция saw, шаг 2).
→ type SawConfig struct {

// DefaultSawConfig возвращает параметры, совпадающие со значениями config.yaml.
→ func DefaultSawConfig() SawConfig {

// LoadSawConfig читает секцию saw из файла конфигурации: скалярные поля
// rise_min, rise_max, peak, fall, flat. Нет ключа или нечисловое значение —
// умолчание.
→ func LoadSawConfig(path string) (SawConfig, error) {

// MoodLink — связь настроения реплики с психотипом (LT-09.9): эхо или контрапункт.
// Тип задаёт психотип; Пила получает его готовым и применяет множитель наклона.
→ type MoodLink int

// MoodMultiplier — линейная связь веса expressiveness с множителем наклона
// (LT-09.9): mult = 1 + 0.5·(w − 0.5), диапазон [0.75, 1.25]. Вес вне [0,1]
// зажимается: w=1 даёт 1.25, w=0 — 0.75, середина — 1.
→ func MoodMultiplier(weight float64) float64 {

// linkMultiplier — множитель по типу связи: прежние значения 1.25/0.75.
→ func linkMultiplier(link MoodLink) float64 {

// clampMultiplier зажимает множитель наклона к [0.75, 1.25].
→ func clampMultiplier(v float64) float64 {

// Recommendation — рекомендация Пилы на ход. Статус Пилы — советник, не судья:
// окончательное решение пути принимает Селектор (T-03-09).
→ type Recommendation string

// Saw — Пила: пилообразная переменная нагнетания, ведущаяся по нитям отношений.
// Отдельная переменная на каждую нить; общая — сумма с насыщением при 1 (шаг 1).
→ type Saw struct {

// NewSaw создаёт Пилу над профилем profile для героя charID. db и logger
// опциональны: без них Пила живёт только в памяти.
→ func NewSaw(profile Profile, cfg SawConfig, charID int64, h *db.Handle, logger *journal.Logger) *Saw {

// loadThreads поднимает нагнетание нитей из saw_state (D-157): после перезапуска
// Пила продолжает с записанных значений, а не с нуля. База не задана или чтение
// не удалось — нити начинаются с пустой карты: память и saw_state разойдутся
// только до следующей записи.
→ func (s *Saw) loadThreads() {

// Step — один ход на нити отношения threadID: нагнетание s += rise (с множителем
// связи link и необязательным линейным mult), разрядка при достижении пика и
// рекомендация пути. Без mult берутся прежние 1.25/0.75 по типу связи; mult
// зажимается к [0.75, 1.25]. Записывает новое значение нити в saw_state, если
// Пиле передан писатель.
→ func (s *Saw) Step(threadID int64, link MoodLink, mult ...float64) (Recommendation, error) {

	// Разрядка резкая (шаг 2): при достижении пика s := s · fall.
→ 	if v >= s.cfg.Peak {

// ThreadValue — переменная Пилы нити отношения threadID (шаг 1).
→ func (s *Saw) ThreadValue(threadID int64) float64 {

// Total — суммарное значение Пилы с насыщением при 1 (шаг 1).
→ func (s *Saw) Total() float64 {

// PhaseBreak — сбой фазы событием мира извне (шаг 3): s := s·0.5 на всех нитях
// и событие saw.phase_break в журнале. Ошибка записи нити возвращается (D-160):
// иначе сбой не виден, а память и saw_state расходятся молча.
→ func (s *Saw) PhaseBreak() error {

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
// новый деятель или глагол выбытия: смена положения (ушёл, отъехал) или
// выбытие по состоянию (умер, отключился, потерял сознание). Прочий глагол
// состояния границу не даёт.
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

// NewSceneArc создаёт арку сцены sceneID и поднимает записанное значение из
// scene_arc (D-157): сцена после перезапуска продолжается с прежнего значения.
// db опционален; строки нет или чтение не удалось — арка начинается с нуля.
→ func NewSceneArc(sceneID int64, h *db.Handle) *SceneArc {

// load поднимает значение арки из scene_arc; сбой чтения оставляет ноль.
→ func (a *SceneArc) load() {

// Grow наращивает арку на rise, не выходя из [0,1], и пишет scene_arc.
→ func (a *SceneArc) Grow(rise float64) error {

// Reset обнуляет арку на границе сцены и пишет scene_arc.
→ func (a *SceneArc) Reset() error {

// Value — текущее значение арки сцены.
→ func (a *SceneArc) Value() float64 { return a.value }

// Вклад ранних векторов слов в скор момента (T-37-05, D-198): каждый
// непустой вектор слова поддерживает глубину момента на 0.01, сумма не выше
// 0.1 — векторы слов не подменяют арку сцены.
→ const (

// SceneFacts — факты сцены для Селектора (D-192, T-37-05): сигнал границы сцены
// (флаг смены признака), значение арки и ранние векторы слов реплики (скор
// момента). Читатель фактов — Селектор: граница обнуляет повторяемость, пик
// арки и векторы входят в скоринг момента.
→ type SceneFacts struct {

// NewSceneFacts читает сигнал границы и значение арки сцены в факты Селектора;
// nil-арка даёт ноль.
→ func NewSceneFacts(b Boundary, arc *SceneArc) SceneFacts {

// SceneFactsOf собирает факты сцены из значения арки (например, из памяти хода).
→ func SceneFactsOf(b Boundary, arc float64) SceneFacts {

// WithEarlyVectors добавляет ранние векторы слов реплики в факты Селектора
// (T-37-05, D-198): промежуточные векторы кормят скоринг момента.
→ func (f SceneFacts) WithEarlyVectors(vectors [][]float32) SceneFacts {

// Changed — флаг границы сцены: сменился хотя бы один признак.
→ func (f SceneFacts) Changed() bool { return f.Boundary.Changed }

// Score — скор момента по арке сцены и ранним векторам слов в [0,1].
→ func (f SceneFacts) Score() float64 {

// Peak — арка сцены на пике (порог пика — default-конфиг Пилы).
→ func (f SceneFacts) Peak() bool { return f.Score() >= DefaultSawConfig().Peak }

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

	// Preselect — предвыбор предпути (T-37-05, D-198): заготовка банки или Ткача.
	// Читается в неопределённости: заготовленный Ткач уводит ход на генерацию.
→ 	Preselect Path

// Select применяет таблицу решений по порядку (T-03-09, шаг 1): стоп-кран →
// слеш-команда → жёсткое ограничение → повторяемое → эмоция/уникальность →
// рекомендация Пилы → неопределённость (предвыбор Ткача, Челнок или страховка).
// Первое сработавшее правило выигрывает;
// рекомендация Пилы не обязательна к исполнению (LT-05.6) — её опережают
// повторяемое и эмоция.
→ func Select(in Input) Decision {

	// Граница сцены обнуляет повторяемость: новая сцена не повторяется.
→ 	repeatable := in.Repeatable && !in.Scene.Changed()

	// Арка сцены — второй сигнал скоринга момента: пик дуги даёт пик, даже
	// если Пила советует банк.
→ 	saw := in.Saw

// RecommendationCode — целочисленный код рекомендации Пилы для поля
// turns.saw_recommendation: 0 — нет рекомендации, 1 — Ткач, 2 — Челнок.
→ func RecommendationCode(r Recommendation) int {
```

### internal/selector/tools.go

```go
// HeroCharacterID — идентификатор героя в мире (character_id 0): его нити
// Пилы читаются из saw_state и попадают в заказ гороскопа.
→ const HeroCharacterID int64 = 0

// Виды событий мира, сбивающих фазу Пилы извне (D-199): смерть персонажа,
// разрыв связи, неожиданная весть. past_hero и hero_tools — фактические виды
// событий живого мира; death, bond_break, news — канонические имена сбоя.
→ const (

// sawEventsLayer — слой character_layers с курсором обработанных событий:
// LastEventID не даёт повторно сбивать фазу на том же событии мира.
→ const sawEventsLayer = "saw_events"

// sawEventsCursor — содержимое слоя saw_events.
→ type sawEventsCursor struct {

// State — снимок состояния Пилы из saw_state (D-199): значения нитей, сумма с
// насыщением и признак пика. Уходит в payload заказа гороскопа, чтобы
// мастерская готовила сцену к назревающему пику заранее.
→ type State struct {

// LoadState читает текущее состояние Пилы героя charID из saw_state.
→ func LoadState(h *db.Handle, charID int64) (State, error) {

// StateJSON — состояние Пилы одной строкой JSON для payload заказа гороскопа;
// сбой чтения даёт пустую строку и не валит постановку заказа.
→ func StateJSON(h *db.Handle, charID int64) string {

// ApplyWorldEvents детектирует новые события мира после курсора и на каждое
// событие-сбой фазы зовёт PhaseBreak: смерть персонажа (past_hero/death),
// разрыв связи (bond_break или снятие связи событием hero_tools) и
// неожиданную весть (news). Возвращает число сбоев фазы. Курсор хранится
// слоем saw_events; без базы события не читаются.
→ func (s *Saw) ApplyWorldEvents() (int, error) {

// phaseBreakEvent определяет событие-сбой фазы по виду и payload: смерть
// (past_hero/death), разрыв связи (bond_break или снятие bond в hero_tools),
// неожиданная весть (news).
→ func phaseBreakEvent(kind, payload string) bool {

// readSawEventsCursor читает курсор обработанных событий; слоя нет — ноль.
→ func readSawEventsCursor(h *db.Handle, charID int64) (sawEventsCursor, error) {

// writeSawEventsCursor перекрывает слой saw_events курсором lastEventID.
→ func writeSawEventsCursor(h *db.Handle, charID, lastEventID int64) error {
```

## История коммитов (10)

- T-37-05 Потребители векторов слов, предвыбора и вердиктов сарказма/флирта (D-198, остаток)
- Merge branch 'main' into digest-spike
- scene: расширение словаря выбытия — завершённые глаголы положения и выбытие по состоянию
- T-37-06 Пила: сбой фазы событиями и подготовка к пику (D-199)
- T-37-03 Датчик границы сцены по канону п.22 TNS65-PARADIGM.md (D-191, D-192, D-193)
- T-33-02 Психотип: матрица в Пиле и сигнальный дрейф (D-185)
- T-31-05 Пила: подключение, граница сцены, нити, webapi-настройки, ошибки, пустой профиль
- T-30-01 Семь секций config.yaml — на configyaml
- T-03-09 Селектор — единственный судья
- T-03-06 Пила
