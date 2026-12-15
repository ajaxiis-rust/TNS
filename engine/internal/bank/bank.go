// Package bank — Челнок: банк рутины литературной базы. Выбор записи из
// bank_pool по тегам сцены идёт детерминированным кодом, без вызова слота
// генерации (LT-08.3); банк хранит форму, мир подставляет факты (LT-08.5).
package bank

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"tns65/internal/db"
)

// Slot — слот генерации прозы (T-02-14). Челнок его не вызывает: выбор идёт
// кодом, без дрейфа модели; ссылка хранится, чтобы проверять «ноль вызовов».
type Slot interface {
	Generate(ctx context.Context, role, prompt string) (string, error)
}

// Clock — источник времени бюджета выборки; testkit.Clock удовлетворяет контракту.
type Clock interface {
	Now() time.Time
}

// Binder — подстановка фактов мира в форму записи банка (LT-08.5): банк хранит
// форму с токенами-заменителями, мир — факты (имена, цены, места).
type Binder interface {
	Bind(text string) string
}

// Budget — бюджет выборки записи банка (T-03-07, шаг 1): Челнок отвечает быстро,
// в отличие от Ткача.
const Budget = 100 * time.Millisecond

// recentWindow — сколько последних наборов тегов помнит банк для «повторяемого»
// (T-03-07, шаг 1): тот же набор тегов в пределах окна выдаёт ту же запись.
const recentWindow = 3

// DefaultPatternLimit — предел записей кэша узоров (D-115): общий на процесс
// кэш не копит ключи сцен без конца.
const DefaultPatternLimit = 256

// Ошибки Челнока.
var (
	// ErrNoRecord — в банке нет записи, подходящей тегам сцены.
	ErrNoRecord = errors.New("bank: нет записи под теги сцены")
	// ErrNoReader — читатель литературной базы не задан.
	ErrNoReader = errors.New("bank: читатель литературной базы не задан")
	// ErrEmptyPattern — у узора сцены нет структуры: пусты участники, локация и тип.
	ErrEmptyPattern = errors.New("bank: пустой узор сцены")
	// ErrBudget — выборка не уложилась в Budget: вызывающий уходит на заглушку.
	ErrBudget = errors.New("bank: выборка превысила бюджет")
)

// ScenePattern — структурный ключ сцены-узора (T-19-12): состав участников,
// локация и тип сцены из оседания. Одинаковый ключ описывает ту же сцену-узор.
type ScenePattern struct {
	Participants []string // состав участников; порядок и регистр не важны.
	Location     string   // локация сцены.
	SceneType    string   // тип сцены (намерение из оседания).
	// SceneTags — прочие теги сцены (словарные категории, настроение, композиция):
	// в ключ узора не входят, в выборку записи входят.
	SceneTags []string
}

// Key — каноническая форма узора: участники без повторов в нижнем регистре по
// алфавиту, затем локация и тип сцены. Пустой ключ — узор без структуры.
func (p ScenePattern) Key() string {
	people := sortedKeys(tagSet(p.Participants))
	loc := normalizeField(p.Location)
	kind := normalizeField(p.SceneType)
	if len(people) == 0 && loc == "" && kind == "" {
		return ""
	}
	return strings.Join(people, "+") + "|" + loc + "|" + kind
}

// Теги справочника эпохи и стилизованных заготовок (D-202): входят в выбор
// сцены, чтобы записи bank_pool с этими тегами были доступны варке и Пиле.
const (
	sceneTagEpoch = "epoch"
	sceneTagStyle = "style"
)

// Tags — теги сцены для обычного выбора из bank_pool (T-03-07): участники,
// локация и тип сцены узора, затем прочие теги сцены и теги epoch/style (D-202).
func (p ScenePattern) Tags() []string {
	tags := make([]string, 0, len(p.Participants)+len(p.SceneTags)+4)
	tags = append(tags, p.Participants...)
	tags = append(tags, p.Location, p.SceneType)
	tags = append(tags, p.SceneTags...)
	tags = append(tags, sceneTagEpoch, sceneTagStyle)
	return sortedKeys(tagSet(tags))
}

// Record — запись пула банка bank_pool литературной базы.
type Record struct {
	ID   int64
	Kind string
	Text string
	Tags string
}

// recentPick — запомненный выбор по набору тегов для «повторяемого».
type recentPick struct {
	key string
	rec Record
}

// patternEntry — запись кэша узоров: форма записи банка, счётчик попаданий и
// порядок записи (вытеснение при равенстве попаданий, D-115).
type patternEntry struct {
	rec  Record
	hits int
	seq  uint64
}

// PatternCache — кэш сцен-узоров Челнока (T-19-12): структурный ключ узора →
// форма записи банка. Кэш общий на процесс: Банк собирается на ход, а сцена-узор
// переживает ходы, поэтому повторный запрос отдаётся без слота генерации.
// Хранится форма без фактов мира — биндер подставляет их при каждой отдаче (LT-08.5).
type PatternCache struct {
	mu      sync.Mutex
	entries map[string]*patternEntry
	limit   int
	seq     uint64
	evicted int
}

// NewPatternCache — пустой кэш узоров с пределом записей по умолчанию.
func NewPatternCache() *PatternCache {
	return NewPatternCacheLimit(DefaultPatternLimit)
}

// NewPatternCacheLimit — пустой кэш узоров с пределом записей limit; предел
// неположителен — предел по умолчанию.
func NewPatternCacheLimit(limit int) *PatternCache {
	if limit <= 0 {
		limit = DefaultPatternLimit
	}
	return &PatternCache{entries: make(map[string]*patternEntry), limit: limit}
}

// Limit — предел числа записей кэша.
func (c *PatternCache) Limit() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.limit
}

// Evicted — сколько записей вытеснено пределом кэша.
func (c *PatternCache) Evicted() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.evicted
}

// defaultPatternCache — кэш узоров для Банков, собранных без своего.
var defaultPatternCache = NewPatternCache()

// DefaultPatternCache — общий на процесс кэш сцен-узоров.
func DefaultPatternCache() *PatternCache { return defaultPatternCache }

// Lookup отдаёт форму записи узора; попадание растит счётчик узора.
func (c *PatternCache) Lookup(key string) (Record, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok {
		return Record{}, false
	}
	e.hits++
	return e.rec, true
}

// Remember записывает новый узор; знакомому ключу обновляет форму, счётчик хранит.
// Место кончилось — уходит запись с наименьшим числом попаданий, при равенстве —
// записанная раньше (D-115).
func (c *PatternCache) Remember(key string, rec Record) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.entries[key]; ok {
		e.rec = rec
		return
	}
	if len(c.entries) >= c.limit {
		c.evictLocked()
	}
	c.seq++
	c.entries[key] = &patternEntry{rec: rec, seq: c.seq}
}

// evictLocked освобождает место под новый узор: вытесняется запись с наименьшим
// счётчиком попаданий, при равенстве — с меньшим порядком записи.
func (c *PatternCache) evictLocked() {
	var victim string
	var worst *patternEntry
	for k, e := range c.entries {
		if worst == nil || e.hits < worst.hits || (e.hits == worst.hits && e.seq < worst.seq) {
			victim, worst = k, e
		}
	}
	if worst != nil {
		delete(c.entries, victim)
		c.evicted++
	}
}

// Known — есть ли узор в кэше, без роста счётчика: вход расширения RuleRepeatable.
func (c *PatternCache) Known(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.entries[key]
	return ok
}

// Hits — счётчик попаданий узора для Селектора (T-19-12).
func (c *PatternCache) Hits(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.entries[key]; ok {
		return e.hits
	}
	return 0
}

// Len — число узоров в кэше.
func (c *PatternCache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// Recent — окно повторяемости, общее на процесс (D-114): банк собирается заново
// на каждый ход, поэтому обещанное «тот же набор тегов в пределах трёх ходов»
// держится рядом с кэшем узоров, а не в поле одного банка.
type Recent struct {
	mu    sync.Mutex
	picks []recentPick
}

// NewRecent — пустое окно повторяемости.
func NewRecent() *Recent { return &Recent{} }

// lookup — форма прошлого выбора по каноническому ключу набора тегов.
func (r *Recent) lookup(key string) (Record, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := len(r.picks) - 1; i >= 0; i-- {
		if r.picks[i].key == key {
			return r.picks[i].rec, true
		}
	}
	return Record{}, false
}

// remember кладёт выбор в окно и держит его длиной не более recentWindow.
func (r *Recent) remember(key string, rec Record) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.picks = append(r.picks, recentPick{key: key, rec: rec})
	if n := len(r.picks); n > recentWindow {
		r.picks = r.picks[n-recentWindow:]
	}
}

// Len — число наборов тегов в окне.
func (r *Recent) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.picks)
}

// TagIndex — кэш тегов пула (D-112): тег → номера записей. Выбор по тегам идёт
// по памяти, а не полным сканом bank_pool; пул сверяется числом записей и
// последним id, поэтому ковка и снятие записи кэш обновляют. Живёт в состоянии
// мира рядом с кэшем узоров, а не глобалом пакета.
type TagIndex struct {
	mu    sync.Mutex
	count int64
	maxID int64
	ids   map[string][]int64 // тег → номера записей по возрастанию id.
	tags  map[int64]string   // номер записи → её теги.
	loads int
}

// NewTagIndex — пустой кэш тегов: строится при первом выборе.
func NewTagIndex() *TagIndex { return &TagIndex{} }

// Loads — сколько раз кэш строился чтением пула.
func (x *TagIndex) Loads() int {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.loads
}

// best выбирает номер записи с наибольшим пересечением тегов: при равенстве —
// меньший id, как и в SQL-выборке. Записи нет — false.
func (x *TagIndex) best(ctx context.Context, h *db.Handle, want []string) (int64, bool, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if err := x.refresh(ctx, h); err != nil {
		return 0, false, err
	}

	wantSet := make(map[string]bool, len(want))
	for _, tag := range want {
		wantSet[tag] = true
	}
	seen := make(map[int64]bool)
	bestID, bestScore := int64(0), 0
	for _, tag := range want {
		for _, id := range x.ids[tag] {
			if seen[id] {
				continue
			}
			seen[id] = true
			score := 0
			for _, have := range strings.Split(x.tags[id], ",") {
				if wantSet[strings.TrimSpace(strings.ToLower(have))] {
					score++
				}
			}
			if score > bestScore || (score == bestScore && score > 0 && id < bestID) {
				bestID, bestScore = id, score
			}
		}
	}
	return bestID, bestScore > 0, nil
}

// refresh строит кэш при первом выборе и обновляет его, когда пул изменился.
func (x *TagIndex) refresh(ctx context.Context, h *db.Handle) error {
	var count, maxID sql.NullInt64
	if err := h.QueryRowContext(ctx,
		`SELECT COUNT(*), MAX(id) FROM bank_pool`).Scan(&count, &maxID); err != nil {
		return err
	}
	if x.tags != nil && count.Int64 == x.count && maxID.Int64 == x.maxID {
		return nil
	}
	return x.load(ctx, h)
}

// load перечитывает пул целиком: одна сверка на всю смену пула, а не на выбор.
func (x *TagIndex) load(ctx context.Context, h *db.Handle) error {
	rows, err := h.QueryContext(ctx, `SELECT id, tags FROM bank_pool ORDER BY id`)
	if err != nil {
		return err
	}
	defer rows.Close()

	ids := make(map[string][]int64)
	tags := make(map[int64]string)
	var count, maxID int64
	for rows.Next() {
		var id int64
		var recordTags string
		if err := rows.Scan(&id, &recordTags); err != nil {
			return err
		}
		count++
		if id > maxID {
			maxID = id
		}
		tags[id] = recordTags
		for tag := range tagSet(strings.Split(recordTags, ",")) {
			ids[tag] = append(ids[tag], id)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	x.count, x.maxID, x.ids, x.tags = count, maxID, ids, tags
	x.loads++
	return nil
}

// общее на процесс окно повторяемости для Банков без состояния мира.
var defaultRecent = NewRecent()

// State — состояние Челнока мира: кэш узоров с пределом, окно повторяемости и
// кэш тегов пула (D-112, D-114, D-115). Сервис держит его на процесс и мир: один
// мир не подменяет форму другому, а общий кэш не растёт без предела.
type State struct {
	patterns *PatternCache
	recent   *Recent
	tags     *TagIndex
}

// NewState — состояние мира с кэшем узоров на предел по умолчанию.
func NewState() *State {
	return &State{patterns: NewPatternCache(), recent: NewRecent(), tags: NewTagIndex()}
}

// Options — настройки Челнока состоянием мира; nil — общие на процесс значения.
func (s *State) Options() []Option {
	if s == nil {
		return nil
	}
	return []Option{
		WithPatternCache(s.patterns),
		WithRecent(s.recent),
		WithTagIndex(s.tags),
	}
}

// TagIndex — кэш тегов пула состояния.
func (s *State) TagIndex() *TagIndex { return s.tags }

// Bank — Челнок: выбор записи из bank_pool по тегам сцены.
type Bank struct {
	reader *db.Handle // литературная база; только чтение (bank_pool пишет forge).
	clock  Clock
	slot   Slot // не вызывается; присутствует для проверки «ноль вызовов слота».
	binder Binder
	recent *Recent       // окно повторяемости (D-114); nil — общее на процесс.
	tags   *TagIndex     // кэш тегов пула (D-112); nil — общий на процесс.
	cache  *PatternCache // кэш узоров (T-19-12); nil — общий на процесс.
	// writer — писатель счётчика выдач bank_pool (D-113): хэндл forge литературной
	// базы; nil — выдача не учитывается в колонке usage_count.
	writer *db.Handle
}

// Option — настройка Челнока при сборке (T-19-12).
type Option func(*Bank)

// WithPatternCache подключает свой кэш узоров вместо общего на процесс.
func WithPatternCache(c *PatternCache) Option {
	return func(b *Bank) { b.cache = c }
}

// WithRecent подключает своё окно повторяемости вместо общего на процесс.
func WithRecent(r *Recent) Option {
	return func(b *Bank) { b.recent = r }
}

// WithTagIndex подключает свой кэш тегов пула вместо общего на процесс.
func WithTagIndex(x *TagIndex) Option {
	return func(b *Bank) { b.tags = x }
}

// WithUsageWriter подключает писателя счётчика выдач bank_pool (D-113): хэндл
// forge литературной базы, потому что bank_pool пишет только ковка.
func WithUsageWriter(h *db.Handle) Option {
	return func(b *Bank) { b.writer = h }
}

// New собирает Челнок над литературной базой reader (чтение), часами clock,
// слотом генерации slot и биндером фактов binder. clock и binder могут быть nil:
// тогда время берётся реальное, а форма выдаётся без подстановки фактов.
func New(reader *db.Handle, clock Clock, slot Slot, binder Binder, opts ...Option) *Bank {
	b := &Bank{reader: reader, clock: clock, slot: slot, binder: binder}
	for _, opt := range opts {
		opt(b)
	}
	return b
}

// Pick выбирает запись банка по тегам сцены tags и возвращает её с подставленными
// фактами. Выбор детерминированный, без вызова слота генерации, в бюджете Budget.
// Повторяемое: тот же набор тегов в пределах recentWindow последних ходов выдаёт
// ту же запись.
func (b *Bank) Pick(tags []string) (Record, error) {
	return b.PickContext(context.Background(), tags)
}

// PickContext — Pick с контекстом вызывающего (D-112): выборка идёт в контексте
// с дедлайном Budget, отмена гасит запрос, не дочитывая пул. Истечение бюджета —
// ErrBudget, вызывающий уходит на заглушку.
func (b *Bank) PickContext(ctx context.Context, tags []string) (Record, error) {
	if b.reader == nil {
		return Record{}, ErrNoReader
	}
	ctx, cancel := context.WithTimeout(ctx, Budget)
	defer cancel()
	start := b.now()

	rec, err := b.pick(ctx, tags)
	if err != nil {
		return Record{}, b.budgetError(ctx, err)
	}
	if err := b.budgetError(ctx, nil); err != nil {
		return Record{}, err
	}
	if elapsed := b.now().Sub(start); elapsed > Budget {
		return Record{}, fmt.Errorf("%w: %v > %v", ErrBudget, elapsed, Budget)
	}
	// Выдача растёт в usage_count bank_pool (D-113): дефолт следующей сцены без
	// пересечения тегов возьмёт менее использованную рутину.
	b.recordUsage(rec.ID)
	return rec, nil
}

// budgetError — бюджетная ошибка, если контекст выборки истёк; иначе исходная.
func (b *Bank) budgetError(ctx context.Context, err error) error {
	if ctx.Err() == nil {
		return err
	}
	if err != nil {
		return fmt.Errorf("%w: %v: %v", ErrBudget, ctx.Err(), err)
	}
	return fmt.Errorf("%w: %v", ErrBudget, ctx.Err())
}

// pick — выбор с памятью последних ходов: попадание в окно возвращает прошлый
// выбор без нового чтения; иначе — детерминированный выбор и запоминание.
func (b *Bank) pick(ctx context.Context, tags []string) (Record, error) {
	rec, err := b.pickForm(ctx, tags)
	if err != nil {
		return Record{}, err
	}
	return b.bind(rec), nil
}

// pickForm — выбор формы записи без подстановки фактов мира: в окне последних
// ходов и в кэше узоров хранится форма, факты подставляет биндер при отдаче.
func (b *Bank) pickForm(ctx context.Context, tags []string) (Record, error) {
	key := canonicalTags(tags)
	if rec, ok := b.window().lookup(key); ok {
		return rec, nil
	}

	rec, err := b.selectRecord(ctx, tags)
	if err != nil {
		return Record{}, err
	}
	b.window().remember(key, rec)
	return rec, nil
}

// PickScene отдаёт заготовку по узору сцены без вызова слота генерации (T-19-12,
// расширение RuleRepeatable): попадание в кэш узоров возвращает ту же форму с
// подставленными фактами и растит счётчик; промах идёт обычным путём выбора и
// записывает новый узор. Бюджет выборки — тот же Budget.
func (b *Bank) PickScene(p ScenePattern) (Record, error) {
	return b.PickSceneContext(context.Background(), p)
}

// PickSceneContext — PickScene с контекстом вызывающего (D-112): бюджет Budget
// ограничивает выборку дедлайном, отмена гасит запрос.
func (b *Bank) PickSceneContext(ctx context.Context, p ScenePattern) (Record, error) {
	if b.reader == nil {
		return Record{}, ErrNoReader
	}
	key := p.Key()
	if key == "" {
		return Record{}, ErrEmptyPattern
	}
	ctx, cancel := context.WithTimeout(ctx, Budget)
	defer cancel()
	start := b.now()
	cache := b.patterns()

	rec, hit := cache.Lookup(key)
	if !hit {
		selected, err := b.pickForm(ctx, p.Tags())
		if err != nil {
			return Record{}, b.budgetError(ctx, err)
		}
		cache.Remember(key, selected)
		rec = selected
	}

	if err := b.budgetError(ctx, nil); err != nil {
		return Record{}, err
	}
	if elapsed := b.now().Sub(start); elapsed > Budget {
		return Record{}, fmt.Errorf("%w: %v > %v", ErrBudget, elapsed, Budget)
	}
	b.recordUsage(rec.ID)
	return b.bind(rec), nil
}

// PatternKnown — известен ли узор: вход Селектора для RuleRepeatable без слота.
func (b *Bank) PatternKnown(p ScenePattern) bool {
	key := p.Key()
	return key != "" && b.patterns().Known(key)
}

// PatternHits — сколько раз узор отдан из кэша: счётчик попаданий для Селектора.
func (b *Bank) PatternHits(p ScenePattern) int {
	key := p.Key()
	if key == "" {
		return 0
	}
	return b.patterns().Hits(key)
}

// patterns — кэш узоров Банка; nil — общий на процесс.
func (b *Bank) patterns() *PatternCache {
	if b.cache != nil {
		return b.cache
	}
	return DefaultPatternCache()
}

// window — окно повторяемости Банка; nil — общее на процесс (D-114).
func (b *Bank) window() *Recent {
	if b.recent != nil {
		return b.recent
	}
	return defaultRecent
}

// recordUsage растит usage_count записи при выдаче (D-113): колонку пишет хэндл
// forge литературной базы, без писателя выдача не учитывается.
func (b *Bank) recordUsage(id int64) {
	if b.writer == nil || id == 0 {
		return
	}
	_, _ = b.writer.Exec("bank_pool",
		`UPDATE bank_pool SET usage_count = usage_count + 1 WHERE id = ?`, id)
}

// selectRecord — детерминированный выбор записи: среди записей, чьи теги
// пересекаются с тегами сцены, побеждает запись с наибольшим числом совпадений;
// при равенстве — меньший id. Кэш тегов пула (D-112) отвечает по памяти, а строка
// записи берётся по первичному ключу; кэша нет — тот же счёт считает SQL.
// Пересечения нет, но банк непуст — литературная запись всё равно отдаётся
// (selectDefault), иначе Челнок падал бы в заглушку на обычных рутинных фразах
// без словарных категорий.
func (b *Bank) selectRecord(ctx context.Context, tags []string) (Record, error) {
	want := sortedKeys(tagSet(tags))
	if len(want) == 0 {
		return b.selectDefault(ctx)
	}
	if b.tags == nil {
		return b.selectRecordSQL(ctx, want)
	}
	// Кэш тегов мира отвечает по памяти; запись читается по первичному ключу.
	id, ok, err := b.tags.best(ctx, b.reader, want)
	if err != nil {
		return Record{}, err
	}
	if !ok {
		return b.selectDefault(ctx)
	}
	rec, err := b.recordByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return b.selectDefault(ctx)
	}
	return rec, err
}

// recordByID читает запись пула по первичному ключу: в пул за выбором не ходим.
func (b *Bank) recordByID(ctx context.Context, id int64) (Record, error) {
	var rec Record
	err := b.reader.QueryRowContext(ctx,
		`SELECT id, kind, text, tags FROM bank_pool WHERE id = ?`, id).
		Scan(&rec.ID, &rec.Kind, &rec.Text, &rec.Tags)
	if err != nil {
		return Record{}, err
	}
	return rec, nil
}

// selectRecordSQL — прежний счёт пересечения тегов силами SQL: запасной путь для
// Банков без состояния мира, где кэша тегов нет.
func (b *Bank) selectRecordSQL(ctx context.Context, tags []string) (Record, error) {
	want := sortedKeys(tagSet(tags))
	// Тег записи — элемент списка через запятую: членство проверяется instr по
	// краям, а не LIKE (тег может содержать подстановочные знаки).
	const member = `instr(',' || replace(replace(lower(tags), ', ', ','), ' ,', ',') || ',', lower(?)) > 0`
	score := make([]string, 0, len(want))
	args := make([]any, 0, 2*len(want))
	for _, tag := range want {
		score = append(score, `CASE WHEN `+member+` THEN 1 ELSE 0 END`)
		args = append(args, ","+tag+",")
	}
	match := append([]string(nil), score...)
	for _, tag := range want {
		args = append(args, ","+tag+",")
	}
	query := `SELECT id, kind, text, tags, ` + strings.Join(score, " + ") + ` AS score
		FROM bank_pool
		WHERE ` + strings.Join(match, " OR ") + `
		ORDER BY score DESC, id ASC
		LIMIT 1`

	var rec Record
	var hits int
	err := b.reader.QueryRowContext(ctx, query, args...).Scan(&rec.ID, &rec.Kind, &rec.Text, &rec.Tags, &hits)
	if errors.Is(err, sql.ErrNoRows) {
		return b.selectDefault(ctx)
	}
	if err != nil {
		return Record{}, err
	}
	return rec, nil
}

// selectDefault — дефолтная запись для сцены без пересечения тегов: рутина
// (kind='routine') с наименьшим usage_count, при равенстве — меньший id. Рутины
// нет, но банк непуст — берётся любая запись по тому же порядку: заглушка
// fallback остаётся только для пустого банка. Таблица выдач процесса (D-113)
// складывается с usage_count: «наименее использованная» меняется после выдачи.
func (b *Bank) selectDefault(ctx context.Context) (Record, error) {
	var rec Record
	err := b.reader.QueryRowContext(ctx,
		`SELECT id, kind, text, tags FROM bank_pool
		 ORDER BY CASE WHEN kind = 'routine' THEN 0 ELSE 1 END, usage_count ASC, id ASC
		 LIMIT 1`).Scan(&rec.ID, &rec.Kind, &rec.Text, &rec.Tags)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, ErrNoRecord
	}
	if err != nil {
		return Record{}, err
	}
	return rec, nil
}

// bind подставляет факты мира в форму записи биндером; без биндера — форма как есть.
func (b *Bank) bind(rec Record) Record {
	if b.binder != nil {
		rec.Text = b.binder.Bind(rec.Text)
	}
	return rec
}

// now — текущее время часов; nil — реальное время.
func (b *Bank) now() time.Time {
	if b.clock != nil {
		return b.clock.Now()
	}
	return time.Now()
}

// canonicalTags — каноническая форма набора тегов для сравнения «повторяемого».
func canonicalTags(tags []string) string {
	return strings.Join(sortedKeys(tagSet(tags)), ",")
}

// normalizeField — поле структурного ключа: нижний регистр без пробелов по краям.
func normalizeField(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// sortedKeys — ключи набора по алфавиту: канонический порядок тегов и узоров.
func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// tagSet — нормализованный набор тегов: без пустых, в нижнем регистре.
func tagSet(tags []string) map[string]bool {
	out := make(map[string]bool)
	for _, t := range tags {
		if t = strings.TrimSpace(strings.ToLower(t)); t != "" {
			out[t] = true
		}
	}
	return out
}
