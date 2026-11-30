# Источники — internal/bank

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/bank.
Дерево: ebc65ae digest/ledger: P26 закрыта — реестр обнулён (D-092…D-094/D-098/D-100/D-101), гейт пустой открытой секции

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

// Ошибки Челнока.
→ var (

	// ErrNoRecord — в банке нет записи, подходящей тегам сцены.
→ 	ErrNoRecord = errors.New("bank: нет записи под теги сцены")

	// ErrNoReader — читатель литературной базы не задан.
→ 	ErrNoReader = errors.New("bank: читатель литературной базы не задан")

	// ErrEmptyPattern — у узора сцены нет структуры: пусты участники, локация и тип.
→ 	ErrEmptyPattern = errors.New("bank: пустой узор сцены")

// ScenePattern — структурный ключ сцены-узора (T-19-12): состав участников,
// локация и тип сцены из оседания. Одинаковый ключ описывает ту же сцену-узор.
→ type ScenePattern struct {

// Key — каноническая форма узора: участники без повторов в нижнем регистре по
// алфавиту, затем локация и тип сцены. Пустой ключ — узор без структуры.
→ func (p ScenePattern) Key() string {

// Tags — теги сцены для обычного выбора из bank_pool (T-03-07): участники,
// локация и тип сцены узора.
→ func (p ScenePattern) Tags() []string {

// Record — запись пула банка bank_pool литературной базы.
→ type Record struct {

// recentPick — запомненный выбор по набору тегов для «повторяемого».
→ type recentPick struct {

// patternEntry — запись кэша узоров: форма записи банка и счётчик попаданий.
→ type patternEntry struct {

// PatternCache — кэш сцен-узоров Челнока (T-19-12): структурный ключ узора →
// форма записи банка. Кэш общий на процесс: Банк собирается на ход, а сцена-узор
// переживает ходы, поэтому повторный запрос отдаётся без слота генерации.
// Хранится форма без фактов мира — биндер подставляет их при каждой отдаче (LT-08.5).
→ type PatternCache struct {

// NewPatternCache — пустой кэш узоров.
→ func NewPatternCache() *PatternCache {

// defaultPatternCache — кэш узоров для Банков, собранных без своего.
→ var defaultPatternCache = NewPatternCache()

// DefaultPatternCache — общий на процесс кэш сцен-узоров.
→ func DefaultPatternCache() *PatternCache { return defaultPatternCache }

// Lookup отдаёт форму записи узора; попадание растит счётчик узора.
→ func (c *PatternCache) Lookup(key string) (Record, bool) {

// Remember записывает новый узор; знакомому ключу обновляет форму, счётчик хранит.
→ func (c *PatternCache) Remember(key string, rec Record) {

// Known — есть ли узор в кэше, без роста счётчика: вход расширения RuleRepeatable.
→ func (c *PatternCache) Known(key string) bool {

// Hits — счётчик попаданий узора для Селектора (T-19-12).
→ func (c *PatternCache) Hits(key string) int {

// Len — число узоров в кэше.
→ func (c *PatternCache) Len() int {

// Bank — Челнок: выбор записи из bank_pool по тегам сцены.
→ type Bank struct {

// Option — настройка Челнока при сборке (T-19-12).
→ type Option func(*Bank)

// WithPatternCache подключает свой кэш узоров вместо общего на процесс.
→ func WithPatternCache(c *PatternCache) Option {

// New собирает Челнок над литературной базой reader (чтение), часами clock,
// слотом генерации slot и биндером фактов binder. clock и binder могут быть nil:
// тогда время берётся реальное, а форма выдаётся без подстановки фактов.
→ func New(reader *db.Handle, clock Clock, slot Slot, binder Binder, opts ...Option) *Bank {

// Pick выбирает запись банка по тегам сцены tags и возвращает её с подставленными
// фактами. Выбор детерминированный, без вызова слота генерации, в бюджете Budget.
// Повторяемое: тот же набор тегов в пределах recentWindow последних ходов выдаёт
// ту же запись.
→ func (b *Bank) Pick(tags []string) (Record, error) {

// pick — выбор с памятью последних ходов: попадание в окно возвращает прошлый
// выбор без нового чтения; иначе — детерминированный выбор и запоминание.
→ func (b *Bank) pick(tags []string) (Record, error) {

// pickForm — выбор формы записи без подстановки фактов мира: в окне последних
// ходов и в кэше узоров хранится форма, факты подставляет биндер при отдаче.
→ func (b *Bank) pickForm(tags []string) (Record, error) {

// PickScene отдаёт заготовку по узору сцены без вызова слота генерации (T-19-12,
// расширение RuleRepeatable): попадание в кэш узоров возвращает ту же форму с
// подставленными фактами и растит счётчик; промах идёт обычным путём выбора и
// записывает новый узор. Бюджет выборки — тот же Budget.
→ func (b *Bank) PickScene(p ScenePattern) (Record, error) {

// PatternKnown — известен ли узор: вход Селектора для RuleRepeatable без слота.
→ func (b *Bank) PatternKnown(p ScenePattern) bool {

// PatternHits — сколько раз узор отдан из кэша: счётчик попаданий для Селектора.
→ func (b *Bank) PatternHits(p ScenePattern) int {

// patterns — кэш узоров Банка; nil — общий на процесс.
→ func (b *Bank) patterns() *PatternCache {

// selectRecord — детерминированный выбор записи: среди записей, чьи теги
// пересекаются с тегами сцены, побеждает запись с наибольшим числом совпадений;
// при равенстве — меньший id. Пересечения нет, но банк непуст — литературная
// запись всё равно отдаётся (selectDefault), иначе Челнок падал бы в заглушку
// на обычных рутинных фразах без словарных категорий.
→ func (b *Bank) selectRecord(tags []string) (Record, error) {

// selectDefault — дефолтная запись для сцены без пересечения тегов: рутина
// (kind='routine') с наименьшим usage_count, при равенстве — меньший id. Рутины
// нет, но банк непуст — берётся любая запись по тому же порядку: заглушка
// fallback остаётся только для пустого банка.
→ func (b *Bank) selectDefault() (Record, error) {

// bind подставляет факты мира в форму записи биндером; без биндера — форма как есть.
→ func (b *Bank) bind(rec Record) Record {

// now — текущее время часов; nil — реальное время.
→ func (b *Bank) now() time.Time {

// recentIndex — номер в окне памяти по каноническому ключу; −1 — нет.
→ func (b *Bank) recentIndex(key string) int {

// remember кладёт выбор в окно памяти и держит его длиной не более recentWindow.
→ func (b *Bank) remember(key string, rec Record) {

// canonicalTags — каноническая форма набора тегов для сравнения «повторяемого».
→ func canonicalTags(tags []string) string {

// normalizeField — поле структурного ключа: нижний регистр без пробелов по краям.
→ func normalizeField(s string) string {

// sortedKeys — ключи набора по алфавиту: канонический порядок тегов и узоров.
→ func sortedKeys(set map[string]bool) []string {

// tagSet — нормализованный набор тегов: без пустых, в нижнем регистре.
→ func tagSet(tags []string) map[string]bool {

// parseTags — теги записи банка: поле tags — список через запятую.
→ func parseTags(s string) map[string]bool {

// overlapScore — число тегов сцены, встретившихся в тегах записи.
→ func overlapScore(want, have map[string]bool) int {
```

## История коммитов (4)

- fix(bank): дефолтная рутина вместо fallback при непустом банке
- fix(bank): теги записей банка из разбора книги + миграция 0008
- T-19-12 Кэш сцен-узоров
- T-03-07 Банк рутины (Челнок)
