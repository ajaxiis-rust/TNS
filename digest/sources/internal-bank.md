# Источники — internal/bank

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/bank.

## Комментарии кода

### internal/bank/bank.go

```go
// Package bank — Челнок: банк рутины литературной базы. Выбор записи из
// bank_pool по тегам сцены идёт детерминированным кодом, без вызова слота
// генерации (LT-08.3); банк хранит форму, мир подставляет факты (LT-08.5).
→ package bank

// Slot — слот генерации прозы (T-02-14). Челнок его не вызывает: выбор идёт
// кодом, без дрейфа модели; ссылка хранится, чтобы проверять «ноль вызовов».
→ type Slot interface {

// Clock — источник времени бюджета выборки; testkit.Clock удовлетворяет контракту.
→ type Clock interface {

// Binder — подстановка фактов мира в форму записи банка (LT-08.5): банк хранит
// форму с токенами-заменителями, мир — факты (имена, цены, места).
→ type Binder interface {

// Budget — бюджет выборки записи банка (T-03-07, шаг 1): Челнок отвечает быстро,
// в отличие от Ткача.
→ const Budget = 100 * time.Millisecond

// recentWindow — сколько последних наборов тегов помнит банк для «повторяемого»
// (T-03-07, шаг 1): тот же набор тегов в пределах окна выдаёт ту же запись.
→ const recentWindow = 3

// DefaultPatternLimit — предел записей кэша узоров (D-115): общий на процесс
// кэш не копит ключи сцен без конца.
→ const DefaultPatternLimit = 256

// Ошибки Челнока.
→ var (

	// ErrNoRecord — в банке нет записи, подходящей тегам сцены.
→ 	ErrNoRecord = errors.New("bank: нет записи под теги сцены")

	// ErrNoReader — читатель литературной базы не задан.
→ 	ErrNoReader = errors.New("bank: читатель литературной базы не задан")

	// ErrEmptyPattern — у узора сцены нет структуры: пусты участники, локация и тип.
→ 	ErrEmptyPattern = errors.New("bank: пустой узор сцены")

	// ErrBudget — выборка не уложилась в Budget: вызывающий уходит на заглушку.
→ 	ErrBudget = errors.New("bank: выборка превысила бюджет")

// ScenePattern — структурный ключ сцены-узора (T-19-12): состав участников,
// локация и тип сцены из оседания. Одинаковый ключ описывает ту же сцену-узор.
→ type ScenePattern struct {

	// SceneTags — прочие теги сцены (словарные категории, настроение, композиция):
	// в ключ узора не входят, в выборку записи входят.
→ 	SceneTags []string

// Key — каноническая форма узора: участники без повторов в нижнем регистре по
// алфавиту, затем локация и тип сцены. Пустой ключ — узор без структуры.
→ func (p ScenePattern) Key() string {

// Теги справочника эпохи и стилизованных заготовок (D-202): входят в выбор
// сцены, чтобы записи bank_pool с этими тегами были доступны варке и Пиле.
→ const (

// Tags — теги сцены для обычного выбора из bank_pool (T-03-07): участники,
// локация и тип сцены узора, затем прочие теги сцены и теги epoch/style (D-202).
→ func (p ScenePattern) Tags() []string {

// Record — запись пула банка bank_pool литературной базы.
→ type Record struct {

// recentPick — запомненный выбор по набору тегов для «повторяемого».
→ type recentPick struct {

// patternEntry — запись кэша узоров: форма записи банка, счётчик попаданий и
// порядок записи (вытеснение при равенстве попаданий, D-115).
→ type patternEntry struct {

// PatternCache — кэш сцен-узоров Челнока (T-19-12): структурный ключ узора →
// форма записи банка. Кэш общий на процесс: Банк собирается на ход, а сцена-узор
// переживает ходы, поэтому повторный запрос отдаётся без слота генерации.
// Хранится форма без фактов мира — биндер подставляет их при каждой отдаче (LT-08.5).
→ type PatternCache struct {

// NewPatternCache — пустой кэш узоров с пределом записей по умолчанию.
→ func NewPatternCache() *PatternCache {

// NewPatternCacheLimit — пустой кэш узоров с пределом записей limit; предел
// неположителен — предел по умолчанию.
→ func NewPatternCacheLimit(limit int) *PatternCache {

// Limit — предел числа записей кэша.
→ func (c *PatternCache) Limit() int {

// Evicted — сколько записей вытеснено пределом кэша.
→ func (c *PatternCache) Evicted() int {

// defaultPatternCache — кэш узоров для Банков, собранных без своего.
→ var defaultPatternCache = NewPatternCache()

// DefaultPatternCache — общий на процесс кэш сцен-узоров.
→ func DefaultPatternCache() *PatternCache { return defaultPatternCache }

// Lookup отдаёт форму записи узора; попадание растит счётчик узора.
→ func (c *PatternCache) Lookup(key string) (Record, bool) {

// Remember записывает новый узор; знакомому ключу обновляет форму, счётчик хранит.
// Место кончилось — уходит запись с наименьшим числом попаданий, при равенстве —
// записанная раньше (D-115).
→ func (c *PatternCache) Remember(key string, rec Record) {

// evictLocked освобождает место под новый узор: вытесняется запись с наименьшим
// счётчиком попаданий, при равенстве — с меньшим порядком записи.
→ func (c *PatternCache) evictLocked() {

// Known — есть ли узор в кэше, без роста счётчика: вход расширения RuleRepeatable.
→ func (c *PatternCache) Known(key string) bool {

// Hits — счётчик попаданий узора для Селектора (T-19-12).
→ func (c *PatternCache) Hits(key string) int {

// Len — число узоров в кэше.
→ func (c *PatternCache) Len() int {

// Recent — окно повторяемости, общее на процесс (D-114): банк собирается заново
// на каждый ход, поэтому обещанное «тот же набор тегов в пределах трёх ходов»
// держится рядом с кэшем узоров, а не в поле одного банка.
→ type Recent struct {

// NewRecent — пустое окно повторяемости.
→ func NewRecent() *Recent { return &Recent{} }

// lookup — форма прошлого выбора по каноническому ключу набора тегов.
→ func (r *Recent) lookup(key string) (Record, bool) {

// remember кладёт выбор в окно и держит его длиной не более recentWindow.
→ func (r *Recent) remember(key string, rec Record) {

// Len — число наборов тегов в окне.
→ func (r *Recent) Len() int {

// TagIndex — кэш тегов пула (D-112): тег → номера записей. Выбор по тегам идёт
// по памяти, а не полным сканом bank_pool; пул сверяется числом записей и
// последним id, поэтому ковка и снятие записи кэш обновляют. Живёт в состоянии
// мира рядом с кэшем узоров, а не глобалом пакета.
→ type TagIndex struct {

// NewTagIndex — пустой кэш тегов: строится при первом выборе.
→ func NewTagIndex() *TagIndex { return &TagIndex{} }

// Loads — сколько раз кэш строился чтением пула.
→ func (x *TagIndex) Loads() int {

// best выбирает номер записи с наибольшим пересечением тегов: при равенстве —
// меньший id, как и в SQL-выборке. Записи нет — false.
→ func (x *TagIndex) best(ctx context.Context, h *db.Handle, want []string) (int64, bool, error) {

// refresh строит кэш при первом выборе и обновляет его, когда пул изменился.
→ func (x *TagIndex) refresh(ctx context.Context, h *db.Handle) error {

// load перечитывает пул целиком: одна сверка на всю смену пула, а не на выбор.
→ func (x *TagIndex) load(ctx context.Context, h *db.Handle) error {

// общее на процесс окно повторяемости для Банков без состояния мира.
→ var defaultRecent = NewRecent()

// State — состояние Челнока мира: кэш узоров с пределом, окно повторяемости и
// кэш тегов пула (D-112, D-114, D-115). Сервис держит его на процесс и мир: один
// мир не подменяет форму другому, а общий кэш не растёт без предела.
→ type State struct {

// NewState — состояние мира с кэшем узоров на предел по умолчанию.
→ func NewState() *State {

// Options — настройки Челнока состоянием мира; nil — общие на процесс значения.
→ func (s *State) Options() []Option {

// TagIndex — кэш тегов пула состояния.
→ func (s *State) TagIndex() *TagIndex { return s.tags }

// Bank — Челнок: выбор записи из bank_pool по тегам сцены.
→ type Bank struct {

	// writer — писатель счётчика выдач bank_pool (D-113): хэндл forge литературной
	// базы; nil — выдача не учитывается в колонке usage_count.
→ 	writer *db.Handle

// Option — настройка Челнока при сборке (T-19-12).
→ type Option func(*Bank)

// WithPatternCache подключает свой кэш узоров вместо общего на процесс.
→ func WithPatternCache(c *PatternCache) Option {

// WithRecent подключает своё окно повторяемости вместо общего на процесс.
→ func WithRecent(r *Recent) Option {

// WithTagIndex подключает свой кэш тегов пула вместо общего на процесс.
→ func WithTagIndex(x *TagIndex) Option {

// WithUsageWriter подключает писателя счётчика выдач bank_pool (D-113): хэндл
// forge литературной базы, потому что bank_pool пишет только ковка.
→ func WithUsageWriter(h *db.Handle) Option {

// New собирает Челнок над литературной базой reader (чтение), часами clock,
// слотом генерации slot и биндером фактов binder. clock и binder могут быть nil:
// тогда время берётся реальное, а форма выдаётся без подстановки фактов.
→ func New(reader *db.Handle, clock Clock, slot Slot, binder Binder, opts ...Option) *Bank {

// Pick выбирает запись банка по тегам сцены tags и возвращает её с подставленными
// фактами. Выбор детерминированный, без вызова слота генерации, в бюджете Budget.
// Повторяемое: тот же набор тегов в пределах recentWindow последних ходов выдаёт
// ту же запись.
→ func (b *Bank) Pick(tags []string) (Record, error) {

// PickContext — Pick с контекстом вызывающего (D-112): выборка идёт в контексте
// с дедлайном Budget, отмена гасит запрос, не дочитывая пул. Истечение бюджета —
// ErrBudget, вызывающий уходит на заглушку.
→ func (b *Bank) PickContext(ctx context.Context, tags []string) (Record, error) {

	// Выдача растёт в usage_count bank_pool (D-113): дефолт следующей сцены без
	// пересечения тегов возьмёт менее использованную рутину.
→ 	b.recordUsage(rec.ID)

// budgetError — бюджетная ошибка, если контекст выборки истёк; иначе исходная.
→ func (b *Bank) budgetError(ctx context.Context, err error) error {

// pick — выбор с памятью последних ходов: попадание в окно возвращает прошлый
// выбор без нового чтения; иначе — детерминированный выбор и запоминание.
→ func (b *Bank) pick(ctx context.Context, tags []string) (Record, error) {

// pickForm — выбор формы записи без подстановки фактов мира: в окне последних
// ходов и в кэше узоров хранится форма, факты подставляет биндер при отдаче.
→ func (b *Bank) pickForm(ctx context.Context, tags []string) (Record, error) {

// PickScene отдаёт заготовку по узору сцены без вызова слота генерации (T-19-12,
// расширение RuleRepeatable): попадание в кэш узоров возвращает ту же форму с
// подставленными фактами и растит счётчик; промах идёт обычным путём выбора и
// записывает новый узор. Бюджет выборки — тот же Budget.
→ func (b *Bank) PickScene(p ScenePattern) (Record, error) {

// PickSceneContext — PickScene с контекстом вызывающего (D-112): бюджет Budget
// ограничивает выборку дедлайном, отмена гасит запрос.
→ func (b *Bank) PickSceneContext(ctx context.Context, p ScenePattern) (Record, error) {

// PatternKnown — известен ли узор: вход Селектора для RuleRepeatable без слота.
→ func (b *Bank) PatternKnown(p ScenePattern) bool {

// PatternHits — сколько раз узор отдан из кэша: счётчик попаданий для Селектора.
→ func (b *Bank) PatternHits(p ScenePattern) int {

// patterns — кэш узоров Банка; nil — общий на процесс.
→ func (b *Bank) patterns() *PatternCache {

// window — окно повторяемости Банка; nil — общее на процесс (D-114).
→ func (b *Bank) window() *Recent {

// recordUsage растит usage_count записи при выдаче (D-113): колонку пишет хэндл
// forge литературной базы, без писателя выдача не учитывается.
→ func (b *Bank) recordUsage(id int64) {

// selectRecord — детерминированный выбор записи: среди записей, чьи теги
// пересекаются с тегами сцены, побеждает запись с наибольшим числом совпадений;
// при равенстве — меньший id. Кэш тегов пула (D-112) отвечает по памяти, а строка
// записи берётся по первичному ключу; кэша нет — тот же счёт считает SQL.
// Пересечения нет, но банк непуст — литературная запись всё равно отдаётся
// (selectDefault), иначе Челнок падал бы в заглушку на обычных рутинных фразах
// без словарных категорий.
→ func (b *Bank) selectRecord(ctx context.Context, tags []string) (Record, error) {

	// Кэш тегов мира отвечает по памяти; запись читается по первичному ключу.
→ 	id, ok, err := b.tags.best(ctx, b.reader, want)

// recordByID читает запись пула по первичному ключу: в пул за выбором не ходим.
→ func (b *Bank) recordByID(ctx context.Context, id int64) (Record, error) {

// selectRecordSQL — прежний счёт пересечения тегов силами SQL: запасной путь для
// Банков без состояния мира, где кэша тегов нет.
→ func (b *Bank) selectRecordSQL(ctx context.Context, tags []string) (Record, error) {

	// Тег записи — элемент списка через запятую: членство проверяется instr по
	// краям, а не LIKE (тег может содержать подстановочные знаки).
→ 	const member = `instr(',' || replace(replace(lower(tags), ', ', ','), ' ,', ',') || ',', lower(?)) > 0`

// selectDefault — дефолтная запись для сцены без пересечения тегов: рутина
// (kind='routine') с наименьшим usage_count, при равенстве — меньший id. Рутины
// нет, но банк непуст — берётся любая запись по тому же порядку: заглушка
// fallback остаётся только для пустого банка. Таблица выдач процесса (D-113)
// складывается с usage_count: «наименее использованная» меняется после выдачи.
→ func (b *Bank) selectDefault(ctx context.Context) (Record, error) {

// bind подставляет факты мира в форму записи биндером; без биндера — форма как есть.
→ func (b *Bank) bind(rec Record) Record {

// now — текущее время часов; nil — реальное время.
→ func (b *Bank) now() time.Time {

// canonicalTags — каноническая форма набора тегов для сравнения «повторяемого».
→ func canonicalTags(tags []string) string {

// normalizeField — поле структурного ключа: нижний регистр без пробелов по краям.
→ func normalizeField(s string) string {

// sortedKeys — ключи набора по алфавиту: канонический порядок тегов и узоров.
→ func sortedKeys(set map[string]bool) []string {

// tagSet — нормализованный набор тегов: без пустых, в нижнем регистре.
→ func tagSet(tags []string) map[string]bool {
```

## История коммитов (6)

- T-37-10 План варки в постановку заказов, epoch/style в выбор банка (D-202)
- T-31-08 Банк: кэш узоров, биндер фактов, выборка, счётчик, окно, вытеснение
- fix(bank): дефолтная рутина вместо fallback при непустом банке
- fix(bank): теги записей банка из разбора книги + миграция 0008
- T-19-12 Кэш сцен-узоров
- T-03-07 Банк рутины (Челнок)
