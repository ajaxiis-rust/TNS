# Источники — internal/models

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/models.

## Комментарии кода

### internal/models/doc.go

```go
// Package models — слоты моделей станка — эмбеддинги :5002, генерация :5001 и внешний провайдер.
→ package models
```

### internal/models/embed.go

```go
// EmbedDim — размерность вектора смысла (MD-03.2, D-16.2).
→ const EmbedDim = 1024

// DefaultEmbedModel — имя эмбеддинг-модели llama-server по умолчанию
// (bge-m3, 1024 измерения — TUN-3); берётся, когда llm.embed_model пуст.
→ const DefaultEmbedModel = "bge-m3"

// Embedder — клиент эмбеддингов: текст → вектор смысла.
→ type Embedder interface {

// Client — HTTP-клиент эмбеддингов :5002 напрямую к llama-server с контрактом
// OpenAI /v1/embeddings (TUN-3): POST {"input":[текст],"model":"bge-m3"}, ответ
// {"data":[{"embedding":[1024 чисел]}]}. Вектор L2-нормализуется; ошибки — embed.fail.
→ type Client struct {

// NewClient создаёт клиент эмбеддингов по адресу embedURL (loopback, netgate.Local).
// model — имя эмбеддинг-модели (llm.embed_model из config.yaml); пусто/без аргумента
// — DefaultEmbedModel (bge-m3, 1024 измерения, TUN-3).
→ func NewClient(embedURL string, logger *journal.Logger, model ...string) (*Client, error) {

// NewClientTimeout — как NewClient, с тайм-аутом всего запроса (llm.embed_timeout):
// зависший эмбеддер обрывается по тайм-ауту, а не ждётся бесконечно.
→ func NewClientTimeout(embedURL string, logger *journal.Logger, timeout time.Duration, model ...string) (*Client, error) {

// Embed возвращает L2-нормированный вектор смысла текста размерности EmbedDim.
→ func (c *Client) Embed(ctx context.Context, text string) ([]float32, error) {

// fail пишет ошибку в журнал event=embed.fail и возвращает её.
→ func (c *Client) fail(err error) error {

// l2Normalize приводит вектор к единичной L2-норме; нулевой вектор — ось x.
→ func l2Normalize(v []float64) []float32 {
```

### internal/models/fetch.go

```go
// События журнала загрузчика моделей (MD-09, MD-08.2). Имена заданы здесь,
// потому что общий реестр journal/events.go задаче T-13-01 не принадлежит.
→ const (

	// defaultWorkers — число параллельных Range-отрезков по умолчанию.
→ 	defaultWorkers = 4

	// maxWorkers — потолок отрезков: 4–8 соединений к CDN (решение владельца 2026-11-03).
→ 	maxWorkers = 8

	// downloadAttempts — попыток на отрезок, включая первую.
→ 	downloadAttempts = 3

	// defaultRetryPause — пауза перед первым повтором; далее удваивается (1/2/4 с).
→ 	defaultRetryPause = time.Second

	// progressInterval — не чаще четырёх колбэков прогресса в секунду.
→ 	progressInterval = 250 * time.Millisecond

// DownloadSpec — задание загрузчика: что качать и куда писать.
// Dest — итоговый файл; частичные отрезки живут рядом в каталоге Dest+".part".
// Client пуст — наружный клиент netgate по хосту URL; в тестах — netgate.Local.
// RetryPause пуст — 1 с; тесты уменьшают паузу.
→ type DownloadSpec struct {

// DownloadProgress — снимок прогресса для UI: сколько байт скачано из всего
// и текущая скорость, МБ/с.
→ type DownloadProgress struct {

// DownloadResult — итог загрузки: путь, размер, sha256 и служебные числа.
→ type DownloadResult struct {

// segment — отрезок файла в байтах, end включительный; end < 0 — размер
// неизвестен (сервер не дал ни Range, ни Content-Length), качаем потоком.
→ type segment struct {

// probe — итог пробы докачки: размер файла и поддержка Range.
→ type probe struct {

// fatalErr — ошибка, которую повторять бессмысленно (4xx, сервер игнорирует
// Range): отрезок сразу сдаётся вместо трёх попыток.
→ type fatalErr struct{ err error }

// DownloadFile скачивает URL в Dest параллельными Range-отрезками (MD-09,
// T-13-01): проба Range, отрезки по файлам Dest+".part/<i>", докачка от размера
// частичного файла, слияние с потоковым sha256, ретраи 3 попытки на отрезок и
// события model.download.start|done|fail. RAM не копится: байты идут в файлы.
→ func DownloadFile(ctx context.Context, spec DownloadSpec) (DownloadResult, error) {

// probeDownload пробует докачку запросом Range: bytes=0-0 и разбирает
// Accept-Ranges/Content-Range; без Range размер берётся из Content-Length.
→ func probeDownload(ctx context.Context, client *http.Client, rawURL string) (probe, error) {

// parseContentRange разбирает "bytes start-end/total"; total < 0 — "*".
→ func parseContentRange(v string) (start, end, total int64, err error) {

// splitSegments делит файл на workers отрезков; размер неизвестен — один поток.
→ func splitSegments(total int64, workers int) []segment {

// downloader — состояние одной загрузки: клиент, каталог отрезков, прогресс.
→ type downloader struct {

// segment качает один отрезок в свой частичный файл. Докачка идёт от текущего
// размера частичного файла (только при поддержке Range), всего 3 попытки с
// паузой 1/2/4 с, после исчерпания — ошибка.
→ func (d *downloader) segment(ctx context.Context, seg segment) error {

// syncFile ставит файл на позицию продолжения: при поддержке Range — размер
// частичного файла, иначе отрезок начинается заново (докачки нет).
→ func (d *downloader) syncFile(f *os.File, seg segment) (int64, error) {

// attempt — одна попытка отрезка: GET с Range от offset, потоковая запись.
→ func (d *downloader) attempt(ctx context.Context, f *os.File, seg segment, offset int64) error {

// countWriter пишет байты в файл и двигает общий атомарный счётчик прогресса.
→ type countWriter struct {

// progressTracker — атомарный счётчик байт и колбэк не чаще четырёх раз в секунду.
→ type progressTracker struct {

// rate — средняя скорость всей загрузки, МБ/с.
→ func (p *progressTracker) rate() float64 {

// finish — финальный колбэк с полным счётчиком байт.
→ func (p *progressTracker) finish() {

// rateMBps — скорость за прошедшее время, МБ/с.
→ func rateMBps(bytes int64, elapsed time.Duration) float64 {

// mergeParts сливает частичные файлы в Dest одним проходом, считая sha256;
// частичный файл отрезка обязан быть ровно его длины.
→ func mergeParts(dest, partDir string, segs []segment) (string, int64, error) {

// sleepCtx — пауза между попытками с уважением к отмене контекста.
→ func sleepCtx(ctx context.Context, d time.Duration) error {

// emitEvent пишет событие журнала движка, если журнал задан.
→ func emitEvent(l *journal.Logger, event string, fields ...journal.Field) {
```

### internal/models/openai.go

```go
// ErrProviderKeyRejected — провайдер не принял ключ (401/403).
→ var ErrProviderKeyRejected = errors.New("provider key rejected")

// OpenAIClient — клиент OpenAI-совместимого провайдера (/chat/completions).
// Весь трафик идёт через сетевой гейт: хост обязан быть в белом списке.
→ type OpenAIClient struct {

// NewOpenAIClient создаёт клиент OpenAI-совместимого провайдера. baseURL —
// базовый адрес без /chat/completions (например https://api.deepseek.com/v1);
// model — имя модели; apiKey — ключ из settings.toml (Authorization: Bearer).
→ func NewOpenAIClient(baseURL, model, apiKey string) (*OpenAIClient, error) {

// NewOpenAIClientTimeout — клиент с тайм-аутом всего запроса (gen_timeout);
// ноль — без тайм-аута.
→ func NewOpenAIClientTimeout(baseURL, model, apiKey string, timeout time.Duration) (*OpenAIClient, error) {

// SetProvider задаёт имя провайдера для журнала вызовов слота (FIX-4).
→ func (c *OpenAIClient) SetProvider(name string) { c.name = name }

// ProviderName — имя провайдера для журнала вызовов; пусто — не задано.
→ func (c *OpenAIClient) ProviderName() string { return c.name }

// SetReasoningEffort задаёт reasoning_effort провайдера из providers.toml
// (T-23-03): подсказка уходит, пока gen_reasoning не задан.
→ func (c *OpenAIClient) SetReasoningEffort(effort string) {

// LimitRemaining — остаток лимита запросов из заголовков ответа провайдера;
// пусто, если провайдер лимита не отдал.
→ func (c *OpenAIClient) LimitRemaining() string {

// openAIChatRequest — тело запроса /chat/completions со стримингом; nil-поле
// параметров не отправляется (дефолт провайдера).
→ type openAIChatRequest struct {

// openAIStreamChunk — один объект SSE-потока; поддерживаются delta.content
// (стандарт), message.content и text.
→ type openAIStreamChunk struct {

// Stream отправляет промпт без параметров генерации (обратная совместимость):
// пустые params — дефолт провайдера.
→ func (c *OpenAIClient) Stream(ctx context.Context, prompt string) (<-chan string, error) {

// StreamParams отправляет промпт и параметры генерации и возвращает канал
// чанков. Ошибки разделены: ErrProviderKeyRejected (401/403),
// ErrProviderRefused (прочие не-2xx), ErrNetwork (сеть),
// netgate.ErrDeniedHost (хост вне списка).
→ func (c *OpenAIClient) StreamParams(ctx context.Context, prompt string, params GenerateParams) (<-chan string, error) {

// openAIChunkText извлекает текст из одной строки SSE; строка без префикса
// data: тоже принимается (терпимо к подставному провайдеру в тестах).
→ func openAIChunkText(line string) (string, bool) {

// openAIModelsResponse — ответ GET /models.
→ type openAIModelsResponse struct {

// ListOpenAIModels читает список моделей OpenAI-совместимого провайдера
// (GET <base>/models, Authorization: Bearer). Пустые имена отбрасываются.
→ func ListOpenAIModels(ctx context.Context, baseURL, key string) ([]string, error) {
```

### internal/models/params.go

```go
// GenerateParams — параметры запроса генерации (П1 плана LLM-настроек):
// nil-поле в тело запроса не попадает, то есть действует дефолт самой модели.
// Значения заполняет слой настроек (П3); пустые params — прежний запрос.
→ type GenerateParams struct {

// Empty сообщает, что ни один параметр не задан: тело запроса полей генерации
// не несёт (дефолт модели).
→ func (p GenerateParams) Empty() bool {

// reasoningEffort переводит бюджет рассуждений в reasoning_effort OpenAI-маршрута.
// Таблица gen_reasoning (П3): 0 — рассуждения выключены («none»), малый бюджет
// — low, средний — medium, крупный — high.
→ func reasoningEffort(budget int) string {
```

### internal/models/provider.go

```go
// Provider — имя провайдера генерации из заводского реестра (T-02-11, шаг 3).
→ type Provider string

// DefaultProvider — пресет по умолчанию: локальная запаска local.
→ const DefaultProvider = ProviderLocal

// PathFallback — путь, которым помечается ход при отказе провайдера (шаг 4).
→ const PathFallback = "fallback"

// ErrProviderRefused — отказ провайдера (не сеть): статус не 2xx.
→ var ErrProviderRefused = errors.New("models: отказ провайдера")

// ErrProviderOutOfCredit — у провайдера кончились средства (402 Payment
// Required): ключ верный, но запросы не оплачены. Состояние не меняется до
// пополнения, поэтому повтор и откат на другого провайдера маршрут делает без
// этого провайдера до перезапуска.
→ var ErrProviderOutOfCredit = errors.New("provider out of credit")

// ErrNetwork — отказ сети: соединение не установлено.
→ var ErrNetwork = errors.New("models: отказ сети")

// ProviderPresets — заводской реестр пресетов (шаг 3): local, gemini-flash,
// gemini-pro. Сброс всегда возвращает local (ResetProvider).
→ func ProviderPresets() []Provider {

// ResetProvider — сброс пресета: возвращает локальный пресет (шаг 3).
→ func ResetProvider() Provider { return ProviderLocal }

// ProviderByName приводит имя к пресету: пустое — local, остальные имена
// сохраняются как есть (реестр провайдеров — внешний providers.toml, поэтому
// список имён в коде не фиксируется).
→ func ProviderByName(name string) Provider {

// DefaultGeminiModel — имя модели Gemini по умолчанию (B-4: flash по умолчанию).
// Заводское значение перекрывается providers.toml ([defaults]), а выбор
// владельца — settings.toml; эта константа — запасной путь, когда файлов нет.
→ const DefaultGeminiModel = "gemini-3.8-flash"

// DefaultGeminiProModel — модель пресета pro; см. DefaultGeminiModel.
→ const DefaultGeminiProModel = "gemini-3.1-pro-preview"

// ModelFor возвращает запасное имя модели Gemini для пресета (B-4: flash по
// умолчанию, pro опцией). Рабочие значения живут в providers.toml ([defaults]),
// пользовательский выбор — в settings.toml под ключом ModelSettingsKey.
→ func ModelFor(p Provider) string {

// ModelSettingsKey — ключ settings.toml с выбранной моделью провайдера.
→ func ModelSettingsKey(p Provider) string {

// SlotsConfig — настройки слотов генерации из config.yaml (секция slots).
→ type SlotsConfig struct {

// DefaultSlotsConfig возвращает значения, совпадающие с engine/config.yaml.
→ func DefaultSlotsConfig() SlotsConfig {

// LoadSlotsConfig читает секцию slots из файла конфигурации: скалярные поля
// default и gemini_host.
→ func LoadSlotsConfig(path string) (SlotsConfig, error) {

// Chat — контракт провайдера генерации (шаг 1): чат со стримингом чанков и
// отменой по контексту. Реализации: ProviderClient (внешний провайдер), Weaver
// (локальная запаска :5001); тесты подменяют фейком.
→ type Chat interface {

// Usage — счётчики вызовов, токенов и денег слота (шаг 4). В базы не пишутся:
// счётчики уходят в engine/state/usage.jsonl (мониторинг и счётчики T-08-13).
→ type Usage struct {

// AddCall увеличивает счётчик вызовов.
→ func (u *Usage) AddCall(n int64) { u.Calls += n }

// AddTokens увеличивает счётчик токенов.
→ func (u *Usage) AddTokens(n int64) { u.Tokens += n }

// AddCost увеличивает счётчик денег (милли).
→ func (u *Usage) AddCost(n int64) { u.Cost += n }

// ProviderClient — клиент внешнего провайдера генерации. Весь трафик идёт только
// через сетевой гейт (netgate.Client): адрес провайдера в белом списке, иных
// адресов нет (F-05). Ключ провайдера вводится в UI (T-08-09) и хранится в
// settings.toml вне world_db/; живой контур settings.toml не читает (F-03.4) —
// ключ передаётся сюда владельцем настроек.
→ type ProviderClient struct {

// NewProviderClient создаёт клиент внешнего провайдера. baseURL — https-адрес
// провайдера (host в белом списке netgate); model — имя модели Gemini; пусто —
// DefaultGeminiModel; apiKey — ключ из settings.toml.
→ func NewProviderClient(baseURL, model, apiKey string) (*ProviderClient, error) {

// NewProviderClientTimeout — клиент Gemini с тайм-аутом всего запроса
// (gen_timeout); ноль — без тайм-аута.
→ func NewProviderClientTimeout(baseURL, model, apiKey string, timeout time.Duration) (*ProviderClient, error) {

// SetProvider задаёт имя провайдера для журнала вызовов слота (FIX-4).
→ func (c *ProviderClient) SetProvider(name string) { c.name = name }

// ProviderName — имя провайдера для журнала вызовов; пусто — не задано.
→ func (c *ProviderClient) ProviderName() string { return c.name }

// LimitRemaining — остаток лимита запросов из заголовков ответа провайдера;
// пусто, если провайдер лимита не отдал.
→ func (c *ProviderClient) LimitRemaining() string {

// limitRemaining читает остаток лимита запросов из заголовков ответа
// провайдера. Пусто — провайдер лимит не отдал (значение не выдумывается).
→ func limitRemaining(h http.Header) string {

// geminiGenerateRequest — тело запроса Gemini generateContent (стриминг).
→ type geminiGenerateRequest struct {

// geminiGenerationConfig — параметры генерации Gemini; nil-поле не отправляется.
→ type geminiGenerationConfig struct {

// geminiThinkingConfig — бюджет рассуждений thinking-модели; ноль выключает
// рассуждения, nil — дефолт модели.
→ type geminiThinkingConfig struct {

// geminiConfig переводит параметры генерации в generationConfig; пустые params
// дают nil — поле в тело запроса не попадает.
→ func geminiConfig(params GenerateParams) *geminiGenerationConfig {

// Stream отправляет промпт без параметров генерации (обратная совместимость):
// пустые params — дефолт модели.
→ func (c *ProviderClient) Stream(ctx context.Context, prompt string) (<-chan string, error) {

// StreamParams отправляет промпт и параметры генерации провайдеру и возвращает
// канал чанков текста. Отмена ctx немедленно гасит чтение. Ошибки разделены
// (шаг 1): ErrProviderRefused (статус не 2xx), ErrProviderOutOfCredit (402,
// средства кончились), ErrNetwork (сеть), netgate.ErrDeniedHost (хост вне
// списка).
→ func (c *ProviderClient) StreamParams(ctx context.Context, prompt string, params GenerateParams) (<-chan string, error) {

// classifyDoErr разделяет ошибку соединения и отказ сети (шаг 1): хост вне
// белого списка возвращается как есть (netgate.ErrDeniedHost), остальное —
// ErrNetwork.
→ func classifyDoErr(err error) error {

// geminiDataReader убирает SSE-префикс "data:" в начале строк потока: декодер
// видит чистый JSON.
→ type geminiDataReader struct {

// geminiStreamIsJSON определяет формат потока по первому значимому байту:
// streamGenerateContent отдаёт JSON, подставной провайдер в тестах — текст.
// Поток с префиксом "data:" тоже считается JSON.
→ func geminiStreamIsJSON(br *bufio.Reader) bool {

// emitGeminiJSON разбирает поток Gemini до конца: каждый верхнеуровневый
// JSON-массив/объект декодируется целиком (декодер сам съедает переносы
// строк), текстовые части уходят в канал по порядку.
→ func emitGeminiJSON(ctx context.Context, r io.Reader, ch chan<- string) {

// emitRawLines отдаёт строки не-JSON потока в канал по одной.
→ func emitRawLines(ctx context.Context, r io.Reader, ch chan<- string) {

// geminiStreamTexts разбирает один верхнеуровневый фрагмент потока Gemini
// (массив ответов или одиночный объект) и возвращает тексты в порядке
// следования candidates[].content.parts[].text.
→ func geminiStreamTexts(raw json.RawMessage) []string {

// texts — все текстовые части ответа Gemini в порядке следования.
→ func (r geminiGenerateResponse) texts() []string {

// DefaultWeaverURL — адрес локальной запаски :5001 (MD-07): при отказе внешнего
// провайдера ответ генерируется на этом станке.
→ const DefaultWeaverURL = "http://127.0.0.1:5001"

// DefaultCallJournalPath — заводской журнал вызовов станка
// (engine/state/usage.jsonl) относительно рабочей папки ядра.
→ const DefaultCallJournalPath = "state/usage.jsonl"

// ProviderConfig — настройки провайдеров генерации, общие для слотов: журнал
// вызовов и фабрика локальной запаски (MD-07). Нулевые поля означают заводские
// значения; экземпляр передаётся зависимостью, поэтому две конфигурации в
// одном процессе не делят состояние.
→ type ProviderConfig struct {

// DefaultProviderConfig — заводские настройки провайдеров: журнал
// state/usage.jsonl и локальная запаска на DefaultWeaverURL.
→ func DefaultProviderConfig() ProviderConfig {

// CallJournal — путь журнала вызовов: пустое поле — заводской путь.
→ func (c ProviderConfig) CallJournal() string {

// fallback — фабрика локальной запаски: nil — заводская :5001.
→ func (c ProviderConfig) fallback() func() (Chat, error) {

// CallRecord — одна JSON-строка журнала вызовов слота (FIX-4, шаг 4): роль и
// провайдер слота, время вызова, длительность, ошибка и остаток лимита из
// ответа провайдера. Calls/Tokens/Cost — счётчики слота (T-03-18).
→ type CallRecord struct {

// AppendUsage дописывает счётчики слота role одной JSON-строкой в журнал вызовов
// path (engine/state/usage.jsonl). Каталог создаётся; пустой path — запись
// пропускается.
→ func AppendUsage(path, role string, u Usage) error {

// AppendCall дописывает строку вызова слота в журнал вызовов path. Каталог
// создаётся; пустой path — запись пропускается.
→ func AppendCall(path string, rec CallRecord) error {

// ReadCalls читает журнал вызовов path. Нет файла — пустой срез; битые строки и
// строки без роли пропускаются: журнал — снимок, не источник истины.
→ func ReadCalls(path string) []CallRecord {

// CompleteChat — один чат-вызов провайдера с деградацией на локальную запаску
// (шаг 4, MD-07): при отказе провайдера, отказе сети или пустом ответе ответ
// генерируется на локальной запаске :5001 (models.NewWeaver) и доставляется с
// путём PathFallback — ход не прерван. Деградация пишется событием slot.degraded;
// вызов учитывается в usage и дописывается в журнал вызовов usagePath (роль path).
// Пустые logger/usagePath — событие и запись пропускаются.
→ func (c ProviderConfig) CompleteChat(ctx context.Context, chat Chat, prompt, path string, usage *Usage, logger *journal.Logger, usagePath string) (text string, outPath string) {

// collectStream собирает весь текст стрима слота. empty — стрим закрылся без
// чанков (пустой ответ); nil-канал тоже считается пустым ответом.
→ func collectStream(ctx context.Context, chat Chat, prompt string) (text string, empty bool, err error) {

// degradeChat — деградация на локальную запаску :5001 (MD-07): событие
// slot.degraded в журнал, затем генерация ответа запаской. Запасной вызов слота
// local тоже дописывается в журнал вызовов.
→ func (c ProviderConfig) degradeChat(ctx context.Context, prompt, role string, logger *journal.Logger, usagePath string) (string, string) {
```

### internal/models/weaver.go

```go
// Weaver — клиент слота прозы (генерации) на локальной запаске :5001 (T-03-08):
// эндпоинт /completion, стриминг чанков построчно. Весь HTTP идёт только через
// netgate.Local (loopback); интеграция внешнего провайдера Gemini — T-03-18, до
// неё внешний провайдер не подключён.
→ type Weaver struct {

// SetProvider задаёт имя провайдера для журнала вызовов слота (FIX-4).
→ func (w *Weaver) SetProvider(name string) { w.name = name }

// ProviderName — имя провайдера для журнала вызовов; пусто — не задано.
→ func (w *Weaver) ProviderName() string { return w.name }

// LimitRemaining — локальная запаска лимита не отдаёт.
→ func (w *Weaver) LimitRemaining() string { return "" }

// NewWeaver создаёт клиент слота прозы по адресу weaverURL (loopback,
// netgate.Local — все вызовы слота только через сетевой гейт).
→ func NewWeaver(weaverURL string) (*Weaver, error) {

// NewWeaverTimeout — клиент слота прозы с тайм-аутом всего запроса (gen_timeout):
// зависшая генерация обрывается по http.Client.Timeout. Ноль — без тайм-аута.
→ func NewWeaverTimeout(weaverURL string, timeout time.Duration) (*Weaver, error) {

// WeaverInstruction — инструкция движка слоту прозы: мир считает код, модель
// проговаривает (T-03-08, шаг 1). Внутренние роли движка (Ткач, Челнок, Пила,
// Гефест, Паганель) в промпт не попадают: модель принимала имя роли за образ
// рассказчика и начинала прозу словами «Я — Ткач мира».
→ const WeaverInstruction = "Опиши сцену прозой от второго лица, строго по фактам сцены, ничего не добавляя от себя. Не представляйся и не говори о себе."

// BuildPrompt собирает промпт Ткача из фактов сцены и инструкции движка. Факты
// уже закрыты биндером — без токенов-заменителей (T-03-03, шаг 2).
→ func BuildPrompt(facts, instruction string) string {

// HasReplacementTokens — остался ли в тексте токен-заменитель вида [Имя].
→ func HasReplacementTokens(text string) bool {

// completionRequest — тело запроса /completion: промпт, уже без токенов, и
// параметры генерации (nil-поле не отправляется — дефолт модели).
→ type completionRequest struct {

// Stream отправляет промпт слоту без параметров генерации (обратная
// совместимость): пустые params — дефолт модели.
→ func (w *Weaver) Stream(ctx context.Context, prompt string) (<-chan string, error) {

// StreamParams отправляет промпт и параметры генерации слоту на /completion и
// возвращает канал чанков текста. Каждый чанк — непустая строка тела ответа
// (стриминг построчно); канал закрывается по концу тела. Отмена ctx немедленно
// гасит чтение (T-03-08, шаг 2).
→ func (w *Weaver) StreamParams(ctx context.Context, prompt string, params GenerateParams) (<-chan string, error) {
```

## История коммитов (21)

- T-30-03 Глобальные переменные четырёх пакетов — в зависимости
- T-30-01 Семь секций config.yaml — на configyaml
- T-23-03 Кнопка стопа ковки и reasoning_effort
- T-23-02 Разбор JSON-потока Gemini
- T-23-01 402 выводит провайдера из маршрута
- T-20-01 Конфиг и клиент эмбеддера
- fix(llm): gen_timeout в HTTP-клиентах слота + новые ключи llm:
- fix(llm): параметры запроса генерации — temperature/reasoning/max_tokens/top_p/top_k
- fix(models): промпт прозы без внутренних ролей движка
- DEC-4 Глубокая разведка Паганеля при рождении — живой прогон + обязательное логирование
- FIX-4 Мониторинг: limit_remaining и «Роли» не заполняются
- feat(providers): OpenAI-совместимые провайдеры — реестр в providers.toml, клиент /chat/completions
- feat(providers): заводские модели и цены — во внешнем providers.toml без пересборки ядра
- feat(providers): выбор модели и справочные цены — список моделей по ключу, запись в settings.toml
- fix: P0-волна линта — 31 находка: 22 правки + 9 осознанных nolint (bodyclose/nilerr/errcheck/errorlint/rowserrcheck/ineffassign/staticcheck/gocritic/govet); build/vet/test зелёные
- T-13-01 Загрузчик моделей Range-чанками в файл
- T-03-18 Интеграция внешнего провайдера Gemini в слот Ткача
- T-10-05 Клиент эмбеддера /v1/embeddings (TUN-3)
- T-03-08 Путь Ткача, слот и порог тишины
- T-02-07 Якорь сценарной рамки по векторам
- T-01-02: package layout, import direction, ARCHITECTURE.md contracts (F-12.1, F-12.6)
