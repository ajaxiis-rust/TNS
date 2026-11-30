# Источники — internal/sediment

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/sediment.

## Комментарии кода

### internal/sediment/autocritic.go

```go
// Slot — слот генерации мастерской: авто-критик вызывает его для ревью
// очищенной формы (T-04-03, шаг 2). В тестах подменяется testkit.FakeSlot.
→ type Slot interface {

// Вердикты авто-критика (строгий набор, W-03.3): clean и issues возвращает
// модель, degraded ставит код после исчерпания повторов.
→ const (

// Роль слота мастерской для авто-критика (T-04-03, шаг 2).
→ const autocriticRole = "autocritic"

// maxAutocriticRetries — мусорный ответ повторяется не более двух раз
// (00-INDEX «Сквозные гейты»: отказы модельных шагов).
→ const maxAutocriticRetries = 2

// Пометка невырезаемого: флаг needs_review вокруг фрагмента, не удаляя его.
→ const (

// noncutTerms — невырезаемое для очистки (W-03.3): местоимения и пересказ.
// Перечень закрыт, пополняется только правкой этого списка. Многословные
// фразы идут раньше одиночных слов: «тот человек» помечается целиком, а не
// как отдельное «тот».
→ var noncutTerms = []string{

	// Пересказ — демонстратив с категорийным словом.
→ 	"тот человек", "этот человек", "тот мужчина", "этот мужчина",

	// Местоимения.
→ 	"собой", "собою",

// autocriticVerdict — строгий JSON-контракт выхода авто-критика (шаг 2).
→ type autocriticVerdict struct {

// MarkNeedsReview помечает невырезаемое (местоимения, пересказ) флагом
// needs_review, не удаляя сам фрагмент. Возвращает очищенную форму с пометками —
// вход авто-критика.
→ func MarkNeedsReview(text string) string {

// matchNoncut ищет первый подходящий термин невырезаемого в runes начиная с
// позиции i; возвращает исходный текст термина и его длину в рунах (0 — нет).
→ func matchNoncut(runes []rune, i int) (string, int) {

		// Границы: слева и справа от термина не должно быть буквы.
→ 		if i > 0 && unicode.IsLetter(runes[i-1]) {

// Autocritic помечает невырезаемое, вызывает авто-критика через слот мастерской
// и записывает вердикт в поле Verdict записи (T-04-03). Модель не имеет права
// менять CleanedText: на выходе он равен входному — строгий парсер отвергает
// любые лишние поля ответа, а код не пишет в CleanedText. Мусорный ответ
// повторяется не более двух раз, затем Verdict=degraded — конвейер не ломается.
→ func Autocritic(ctx context.Context, slot Slot, logger *journal.Logger, rec SedimentRecord) SedimentRecord {

// defaultAutocriticPrompt — дефолт промпта авто-критика (без файла пакета):
// очищенная форма с пометками невырезаемого.
→ const defaultAutocriticPrompt = "Очищенная сцена с пометками невырезаемого. Фрагменты в <needs_review> не вырезать. Ответь строго одним JSON: {\"verdict\":\"clean\"|\"issues\",\"issues\":[\"…\"]}.\n\n{marked}"

// buildAutocriticPrompt собирает промпт авто-критика из очищенной формы с пометками.
→ func buildAutocriticPrompt(marked string) string {

// askAutocritic вызывает слот до maxAutocriticRetries повторов при мусорном
// ответе или отказе слота и возвращает разобранный вердикт.
→ func askAutocritic(ctx context.Context, slot Slot, prompt string) (string, []string, error) {

// parseVerdict разбирает строгий JSON-ответ авто-критика: неизвестные поля
// (включая попытку модели вернуть свой cleaned_text) и лишний хвост отвергаются.
→ func parseVerdict(raw string) (string, []string, error) {
```

### internal/sediment/clean.go

```go
// SceneStatusClosed — статус полной завершённой сцены: только такие сцены идут
// в очистку (W-03.1). Незавершённая сцена в оседание не поступает.
→ const SceneStatusClosed = "closed"

// ErrNotFullScene — сцена не полная или не завершена (W-03.1).
→ var ErrNotFullScene = errors.New("sediment: сцена не завершена")

// Scene — полная завершённая сцена для очистки: проза, статус и факты хода,
// зафиксированные в сцене.
→ type Scene struct {

// Fact — факт хода, зафиксированный в сцене: заменяемое значение и слот-токен
// набора, которым оно замещается.
→ type Fact struct {

// Binding — привязка биндера сцены (token_bindings): токен-заменитель биндера и
// подставленное движком значение.
→ type Binding struct {

// Clean вырезает из прозы подставленные движком значения и ставит на их место
// слот-токены набора. Источник каждого заменяемого значения — только привязки
// биндера и факты хода, зафиксированные в сцене; значение вне этих источников не
// заменяется, структура сцены, действия и реплики остаются. Принимает только
// полную завершённую сцену, иначе ErrNotFullScene.
→ func Clean(scene Scene, bindings []Binding) (SedimentRecord, error) {

	// Сначала длинные значения: вхождение «Иван Иванов» не ломает замену «Иван».
→ 	sort.SliceStable(repls, func(i, j int) bool {

// replaceWord заменяет вхождения value на repl только по границам слова:
// соседние руны не должны быть буквами (D-153), иначе «Роза» вырежется внутри
// «Розалия». Сравнение точное, как у прежней замены по подстроке.
→ func replaceWord(text, value, repl string) (string, bool) {

// slotForBinder возвращает слот-токен оседания для токена-заменителя биндера из
// реестра; для токена вне реестра — false.
→ func slotForBinder(binder string) (Token, bool) {

// knownSlot сообщает, входит ли токен в закрытый набор слот-токенов.
→ func knownSlot(t Token) bool {

// usedSlotStrings — использованные слот-токены в порядке реестра, строкой.
→ func usedSlotStrings(used map[Token]bool) []string {
```

### internal/sediment/dedup.go

```go
// DedupConfig — порог смыслового дедупа из config.yaml (секция sediment).
→ type DedupConfig struct {

// DefaultDedupConfig возвращает порог, совпадающий со значением config.yaml.
→ func DefaultDedupConfig() DedupConfig {

// LoadDedupConfig читает секцию sediment из файла конфигурации: скалярное поле
// dedup_threshold. Нет ключа или нечисловое значение — умолчание.
→ func LoadDedupConfig(path string) (DedupConfig, error) {

// IsDuplicate сообщает, дублирует ли vec смысл какой-либо существующей записи:
// линейный перебор всех векторов, близость не ниже порога — дубль (W-03.4).
// Первая запись без существующих векторов проходит всегда.
→ func IsDuplicate(vec []float32, existing [][]float32, threshold float64) bool {

// cosine — косинусная близость двух векторов; расхождение размерности или
// нулевая норма защищены — дают 0.
→ func cosine(a, b []float32) float64 {
```

### internal/sediment/doc.go

```go
// Package sediment — оседание: очистка, дедуп по смыслу и запись осевших сцен в литературную базу.
→ package sediment
```

### internal/sediment/journal.go

```go
// Source — источник событий журнала оседания (T-04-09, шаг 1).
→ const Source = "sediment"

// Имена событий журнала оседания — единственный источник имён (T-04-09, шаг 1).
// Строковые литералы имён событий в коде запрещены (T-01-03, шаг 2).
→ const (
```

### internal/sediment/pipeline.go

```go
// ErrDuplicate — ступень дедупа: сцена повторяет смысл существующей записи
// (W-03.4), запись не создаётся.
→ var ErrDuplicate = errors.New("sediment: дубль по смыслу")

// Pipeline — конвейер оседания (T-04-05, шаг 1). Ступени в фиксированном порядке:
// префильтр → проверка полноты → очистка → авто-критик → дедуп → Цензор → запись.
→ type Pipeline struct {

// NewPipeline собирает конвейер с порогом дедупа по умолчанию (config.yaml).
// Префильтр по умолчанию — pass-through (без Паганеля конвейер работает,
// T-04-07); реализацию Паганеля (T-06-14) подключает вызывающий, передав её
// последним аргументом вместо pass-through.
→ func NewPipeline(embedder models.Embedder, slot Slot, censor Censor, logger *journal.Logger, prefilters ...Prefilter) *Pipeline {

// WrittenScene — строка sediment_scene, созданная конвейером.
→ type WrittenScene struct {

// Run прогоняет полную сцену через ступени и записывает строку литературной
// базы хэндлом писателя sediment (h). Отказ любой ступени останавливает конвейер:
// строка не создаётся, возвращается причина ступени. События журнала следуют
// контракту исходов (T-04-09, шаг 2): успех — in → clean → autocritic.verdict →
// dedup → write; дубль — dedup → dup_skip; отказ Цензора — censor_reject;
// отсев префильтром — in → prefiltered.
→ func (p *Pipeline) Run(ctx context.Context, h *db.Handle, scene Scene, bindings []Binding) (WrittenScene, error) {

	// Идемпотентность (T-04-10, шаг 2): уже осевшая сцена возвращается без
	// модельного вызова, векторизации и записи — дешёвый повтор.
→ 	if existing, ok, err := findExisting(h, scene.ID); err != nil {

	// Префильтр — первая ступень (W-04.7): отсев останавливает конвейер до очистки.
→ 	if p.Prefilter != nil && !p.Prefilter.Keep(scene) {

	// Полнота — отдельная причина отказа.
→ 	if scene.Status != SceneStatusClosed {

	// Цензор стоит перед записью внутри Write (T-04-05, шаг 2). Вектор,
	// записанный до отказа Цензора, снимается: строки-владельца не будет.
→ 	id, err := Write(h, p.Censor, rec, vectorID, now)

// log пишет событие оседания в журнал станка; nil-журнал — пропуск события.
→ func (p *Pipeline) log(event string, fields ...journal.Field) {

// sedimentVectorModel и sedimentVectorLang — модель и язык векторов оседания:
// вектор строится клиентом эмбеддингов стенда (bge-m3), язык по умолчанию пакета.
→ const (

// writeVector пишет BLOB вектора смысла в vectors литературной базы
// (owner_table='sediment_scene', owner_id — номер исходной сцены) и возвращает
// id строки для sediment_scene.vector_id (D-148).
→ func writeVector(h *db.Handle, rec SedimentRecord, vec []float32, now string) (int64, error) {

// deleteVector снимает вектор, оставшийся без строки sediment_scene: отказ
// Цензора после записи вектора не должен плодить сирот.
→ func deleteVector(h *db.Handle, id int64) {

// loadExistingVectors возвращает векторы существующих записей sediment_scene для
// дедупа. Базы без shared-миграции vectors (легаси) сравнивать не с чем: первая
// запись проходит всегда.
→ func loadExistingVectors(h *db.Handle) ([][]float32, error) {
```

### internal/sediment/prefilter.go

```go
// ErrPrefiltered — префильтр отсеял сцену (W-04.7): конвейер останавливается до
// очистки, запись в литературную базу не выполняется.
→ var ErrPrefiltered = errors.New("sediment: сцена отсеяна префильтром")

// Prefilter — префильтр конвейера оседания (T-04-07, шаг 1). Принимает сцену и
// решает, пропустить её дальше (Keep=true) или отсеять до очистки. Реализация
// Паганеля — задача T-06-14; здесь интерфейс и точка вызова.
→ type Prefilter interface {

// passPrefilter — дефолтный префильтр: пропускает любую сцену, конвейер без
// Паганеля работает (T-04-07, шаг 2).
→ type passPrefilter struct{}
```

### internal/sediment/record.go

```go
// SedimentRecord — осевшая запись литературной базы (T-04-01, шаг 2).
// Ссылка на оригинал единственная — SourceSceneID; копии оригинала нет:
// исходная сцена остаётся в scenes.prose.
→ type SedimentRecord struct {
```

### internal/sediment/signal.go

```go
// SignalKind — вид сигнала игрока о сцене (CHECK scene_signals.kind, T-04-06).
→ type SignalKind string

// Виды сигналов игрока: dislike отклоняет сцену; like порядок очереди не меняет
// (D-099), вид остаётся в CHECK scene_signals.kind.
→ const (

// Signal — строка сигнала игрока о сцене из scene_signals.
→ type Signal struct {

// ErrSceneDisliked — дизлайк отклоняет сцену до очистки.
→ var ErrSceneDisliked = errors.New("sediment: сцена отклонена дизлайком")

// SceneSignals читает сигналы сцены из scene_signals оперативной базы мира.
// Оседание сигнал только читает (пишет его core, точка вызова — чат, T-08-15).
→ func SceneSignals(h *db.Handle, sceneID int64) ([]Signal, error) {

// Уровни эскалации дизлайка подряд (W-04.3/4, DOCS/03-LIVE-TURN.md §2.8):
// первый отказ — мягкая регенерация сцены, второй — откат к сырому ходу игрока.
→ const (

// DislikeStreak — число дизлайков подряд по последним сигналам сцен от свежей к
// ранней: серию обрывают лайк и отсутствие сигнала.
→ func DislikeStreak(latest []SignalKind) int {

// Escalation — уровень эскалации по числу дизлайков подряд: выше
// EscalationRollback не растёт — второй отказ останавливает навязчивость.
→ func Escalation(streak int) int {

// SignalGate — отбор сцены по сигналам игрока (T-04-06, шаг 1): dislike
// отклоняет сцену до очистки. Порядок очереди от сигналов не зависит (D-099):
// лайк приоритет больше не поднимает.
→ func SignalGate(signals []Signal) error {
```

### internal/sediment/slots.go

```go
// Token — слот-токен оседания (GLO-1): placeholder в записи банка в фигурных скобках.
→ type Token string

// Закрытый набор слот-токенов оседания (T-04-01, шаг 3).
→ const (

// slotBinding — строка реестра соответствия: слот-токен ↔ токен-заменитель биндера.
→ type slotBinding struct {

// slotBindings — единый реестр соответствия слот-токенов оседания токенам-заменителям
// биндера (T-04-01, шаг 3; GLO-1). Пополнение — только правкой этого перечня:
// новый слот-токен добавляется сюда, а не конструктором.
→ var slotBindings = []slotBinding{

// ErrUnknownSlotToken — токен вне закрытого набора слот-токенов.
→ var ErrUnknownSlotToken = errors.New("sediment: слот-токен вне набора")

// ParseToken принимает токен только из закрытого набора; иначе ErrUnknownSlotToken.
→ func ParseToken(s string) (Token, error) {

// SlotTokens — слот-токены закрытого набора в порядке реестра.
→ func SlotTokens() []Token {

// BinderToken возвращает токен-заменитель биндера для слот-токена из реестра.
// Для токена вне набора возвращает пустую строку.
→ func BinderToken(t Token) string {
```

### internal/sediment/vector.go

```go
// Vectorize вычисляет вектор смысла очищенной записи через клиент эмбеддингов
// (в тестах — testkit.FakeEmbed). Вектор — ключ дедупа; его BLOB-форма и ссылка
// vector_id пишутся строкой таблицы vectors (T-04-04, шаг 1).
→ func Vectorize(ctx context.Context, embedder models.Embedder, cleanedText string) ([]float32, error) {

// VectorBlob кодирует вектор смысла в BLOB Float32 little-endian (D-17.2).
→ func VectorBlob(vec []float32) ([]byte, error) {

// VectorFromBlob разбирает BLOB Float32 little-endian в вектор смысла (D-17.2).
→ func VectorFromBlob(blob []byte) ([]float32, error) {
```

### internal/sediment/write.go

```go
// Шкала доверия литературной базы (T-01-05, комментарий DDL): 0 снятый,
// 1 непроверенный (оседание), 2 проверенный (сид и подъём Гефестом).
→ const (

// ErrCensorReject — Цензор не пропустил cleaned_text, строка не создаётся.
→ var ErrCensorReject = errors.New("sediment: цензор не пропустил запись")

// ErrTrustEscalation — писатель оседания не может выставить trust_level=2:
// до проверенного поднимает Гефест при переплавке (T-05-07).
→ var ErrTrustEscalation = errors.New("sediment: trust_level=2 выставляет только Гефест")

// Censor — словарный фильтр пакета (T-04-11); в проде censor.Checker, в тестах
// подменяется.
→ type Censor interface {

// Write записывает осевшую сцену в литературную базу (T-04-05, шаги 2–4). Перед
// записью прогоняет cleaned_text через Цензор: непрошедшее — отказ, строка не
// создаётся. Писатель оседания пишет trust_level=1; trust_level=2 он выставить не
// может (ErrTrustEscalation). Строка связывается с vector_id и source_scene_id,
// список использованных заполнителей пишется JSON-массивом в slots (D-154);
// vectorID==0 — ссылки на вектор нет.
→ func Write(h *db.Handle, cen Censor, rec SedimentRecord, vectorID int64, now string) (int64, error) {

// findExisting возвращает уже осевшую строку sediment_scene по source_scene_id
// (T-04-10, шаг 2). Повторная сцена не переписывается: конвейер возвращает
// существующую запись без вызова слота, эмбеддера и записи — дешёвый повтор.
→ func findExisting(h *db.Handle, sourceSceneID int64) (WrittenScene, bool, error) {
```

## История коммитов (17)

- T-31-04 Осаждение: вектор дедупа, префильтр, порог, имена событий, границы слов, slots
- T-30-01 Семь секций config.yaml — на configyaml
- T-28-04 Финал: удаление priority/step, единая постановка и чистка тестов
- T-25-09 Мастерская: приоритет оседания, спрос эпохи/стиля, удача, исход заказа, DI глобалов
- feat(pack): внешний файл промптов packs/ru/prompts.json
- IMP-3 Регенерация при дизлайке подряд (W-04.3/4)
- T-06-14 Префильтр Паганеля для оседания
- T-04-10 Идемпотентность повторного оседания
- T-04-09 Журнал оседания и сквозной golden-прогон
- T-04-07 Префильтр Паганеля в конвейере оседания
- T-04-05 Запись в литературную базу через Цензор
- T-04-08 Golden-тест очистки и дедупа
- T-04-06 Сигналы лайк/дизлайк и отбор сцены
- T-04-04 Вектор смысла и дедуп по смыслу
- T-04-03 Очистка моделью: авто-критик и вердикт доверия
- T-04-02 Очистка сцены от фактов кодом
- T-04-01 Пакет оседания и модель записи
