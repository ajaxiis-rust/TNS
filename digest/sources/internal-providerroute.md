# Источники — internal/providerroute

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/providerroute.

## Комментарии кода

### internal/providerroute/chat_weaver.go

```go
// DefaultChatWeaver собирает слот Ткача по маршруту route_chat: маршруты,
// ключи и модели читаются один раз на старте ядра, изменения применяются
// после перезапуска. Пустой route_chat падает на slots.default. Ошибка чтения
// конфигурации — nil и событие slot.wiring_fail в журнал: чат деградирует до
// статической заготовки, но это видно в журнале.
→ func DefaultChatWeaver(logger *journal.Logger) turn.ProseSlot {

	// корень экземпляра: каталог с go.mod, а в развёрнутой папке без go.mod —
	// рабочий каталог, рядом с которым лежат config.yaml, settings.toml,
	// providers.toml (пути ниже становятся относительными)
→ 	root, _ := enginepath.Root()

// ChatWeaver собирает слот задачи chat по путям конфигурации; пути вынесены
// отдельной функцией для тестов проводки.
→ func ChatWeaver(configPath, settingsPath, providersPath string, logger *journal.Logger) *RoutedProseSlot {

// logSlotWiringFail пишет в журнал, что слот прозы не собрался из маршрута.
→ func logSlotWiringFail(logger *journal.Logger, err error) {
```

### internal/providerroute/chat_weaver_e2e.go

```go
// DefaultChatWeaver в e2e-сборке слот не подключает: подставной слот ставит
// хук --fake-slot заполняет Deps.Weaver до старта ядра, а релизная проводка его не перезаписывает
// уже подключённый слот.
→ func DefaultChatWeaver(_ *journal.Logger) turn.ProseSlot {
```

### internal/providerroute/route.go

```go
// Package providerroute — маршруты провайдеров генерации по задачам:
// упорядоченный список имён на задачу, выбор провайдера на каждый Stream,
// откат на следующего при ошибке до первого чанка. Маршруты, ключи и модели
// читаются один раз на старте ядра; изменение применяется после перезапуска.
→ package providerroute

// Task — задача маршрутизации: у каждой задачи свой список провайдеров.
→ type Task string

// LocalProvider — локальная запаска :5001: ключа не требует, в цепочке идёт
// последней (решение владельца, план PROVIDER-ROUTING §13.1).
→ const LocalProvider = "local"

// Tasks — задачи в порядке интерфейса.
→ func Tasks() []Task {

// Route — упорядоченный список имён провайдеров; порядок задаёт ротацию.
→ type Route []string

// ParseRoute разбирает список имён через запятую: пробелы и кавычки
// отбрасываются, пустые элементы пропускаются, повтор остаётся один раз.
→ func ParseRoute(s string) Route {

// Settings — снимок маршрутизации на старте ядра: маршруты задач, ключи и
// модели провайдеров из settings.toml и запасной провайдер slots.default.
→ type Settings struct {

// LoadSettings читает маршруты и ключи. Маршруты берутся из секции `routes:`
// config.yaml и перекрываются плоскими ключами `route_<задача>` settings.toml
// (их пишет интерфейс маршрутов). Ключи провайдеров и выбранные модели —
// `<имя>` и `<имя>_model` settings.toml. Ошибка чтения config.yaml — ошибка:
// без неё не собрать ни маршруты, ни запасной slots.default.
→ func LoadSettings(configPath, settingsPath string) (Settings, error) {

// routeKey — ключ settings.toml с маршрутом задачи.
→ func routeKey(task Task) string { return "route_" + string(task) }

// RouteFor возвращает маршрут задачи с запасными путями: чат, источники и
// редактор падают на slots.default, карта книги-источника — на route_sources,
// разведка без маршрута выключена. local переставляется в конец цепочки.
→ func (s Settings) RouteFor(task Task) Route {

// normalizeRoute переставляет local в конец цепочки и отбрасывает пустые имена.
→ func normalizeRoute(route Route) Route {

// parseRoutesSection читает топ-ключ `routes:` config.yaml: задача — строка
// через запятую или список в квадратных скобках. Неизвестные задачи
// пропускаются.
→ func parseRoutesSection(path string) (map[Task]Route, error) {

// parseRouteValue разбирает значение строки маршрута: `a,b` или `[a, b]`.
→ func parseRouteValue(v string) Route {

// readSettingsKeys читает settings.toml как top-level строки key = "value";
// файла нет — пустая карта (станок стартует, маршрут деградирует). Сбой чтения
// и строка без знака `=` — ошибка (D-145): иначе битый файл молча оставляет все
// внешние маршруты без ключей.
→ func readSettingsKeys(path string) (map[string]string, error) {
```

### internal/providerroute/router.go

```go
// QuarantineWindow — окно карантина провайдера после 429: круг ротации не
// возвращается к лимитированному провайдеру следующим же запросом.
→ const QuarantineWindow = 10 * time.Minute

// ErrNoProvider — в маршруте задачи нет доступного провайдера: все без ключа
// или в карантине. Ход идёт существующей деградацией (slot.degraded).
→ var ErrNoProvider = errors.New("providerroute: нет доступного провайдера")

// ErrExhausted — все провайдеры маршрута отказали до первого чанка.
→ var ErrExhausted = errors.New("providerroute: все провайдеры отказали")

// ProviderClient — клиент провайдера с метаданными журнала вызовов (FIX-4):
// поток чанков, имя провайдера и остаток лимита из ответа. StreamParams несёт
// параметры генерации (П1). models.Weaver, models.ProviderClient и
// models.OpenAIClient удовлетворяют контракту.
→ type ProviderClient interface {

// ClientFactory строит клиента провайдера. Модель и ключ уже прочитаны на
// старте; клиент кэшируется роутером по имени.
→ type ClientFactory func(name string) (ProviderClient, error)

// Router — маршруты задач, курсоры ротации, карантин и кэш клиентов. Курсоры
// живут в памяти процесса и сбрасываются при перезапуске.
→ type Router struct {

	// endpoints — адрес провайдера для журнала вызовов (D-147): после отката
	// строка журнала несёт адрес фактического клиента, а не первого в маршруте.
→ 	endpoints map[string]string

// NewRouter собирает роутер по снимку настроек: маршруты задач с запасными
// путями и клиенты на startup-значениях ключей и моделей. Имена, которых нет
// в реестре providers.toml, отбрасываются.
→ func NewRouter(cfg Settings, cat providercfg.Config, logger *journal.Logger) *Router {

// Slot возвращает слот прозы задачи: на каждый Stream роутер выбирает
// провайдера по кругу, ошибка до первого чанка уходит следующему.
→ func (r *Router) Slot(task Task) *RoutedProseSlot {

// slotEndpoints — адрес каждого провайдера реестра для журнала вызовов:
// local — запаска :5001, внешние — base_url providers.toml.
→ func slotEndpoints(cat providercfg.Config) map[string]string {

// knownRoute отбрасывает имена, которых нет в реестре providers.toml: проверка
// имён при сохранении — задача API маршрутов, на старте такое имя не должно
// превращаться в клиента.
→ func knownRoute(route Route, cat providercfg.Config) Route {

// BuildRoute собирает маршрут задачи для внешнего сборщика (D-144): запасной
// путь fallback (key_ref разведки) при пустом маршруте, имена вне реестра
// providers.toml отбрасываются, local — последним. ok — в маршруте есть
// доступный провайдер (ключ или local): без него маршрут не подключается.
→ func BuildRoute(settings Settings, task Task, fallback string, cat providercfg.Config) (Route, bool) {

// routeAvailable — в маршруте есть провайдер с ключом (local ключа не требует).
→ func routeAvailable(route Route, keys map[string]string) bool {

// slotClientFactory собирает клиента через turn.ProviderSlot: local — локальная
// запаска :5001, внешние — Gemini generateContent или OpenAI-совместимый вход.
// Модель — выбранная в settings.toml, иначе заводская из providers.toml.
// timeout — llm.gen_timeout: зависшая генерация обрывается, а не ждётся вечно.
→ func slotClientFactory(cat providercfg.Config, keys map[string]string, timeout time.Duration) ClientFactory {

// candidate — попытка вызова: имя провайдера и его место в маршруте.
→ type candidate struct {

// candidates возвращает порядок попыток на один запрос: первый провайдер по
// кругу (calls(task) % len(alive)), затем следующие по списку. Пусто — ни
// одного доступного провайдера.
→ func (r *Router) candidates(task Task) []candidate {

// aliveLocked — провайдер участвует в круге: есть ключ (local — всегда),
// не в карантине и не отверг ключ.
→ func (r *Router) aliveLocked(name string) bool {

// delivered двигает курсор задачи: счётчик растёт только по доставленным
// запросам, неудачная попытка курсор не двигает.
→ func (r *Router) delivered(task Task) {

// markFailure заносит отказ в состояние роутера: 429 — карантин на окно
// отката (Retry-After провайдера главнее окна), отказ ключа и кончившиеся
// средства (402) — выбывание до перезапуска. Сеть и тайм-аут карантина не дают.
→ func (r *Router) markFailure(name string, err error) {

// client отдаёт клиента из кэша или строит нового.
→ func (r *Router) client(name string) (ProviderClient, error) {

// log пишет событие маршрутизации; журнал не подключён — события не пишутся.
→ func (r *Router) log(event string, fields ...journal.Field) {

// logTask пишет событие с полем задачи.
→ func (r *Router) logTask(event string, task Task, fields ...journal.Field) {

// httpStatus достаёт HTTP-статус отказа провайдера из поля типизированной
// ошибки (D-143); 0 — статуса нет.
→ func httpStatus(err error) int {

// retryAfter — окно из поля Retry-After типизированной ошибки (D-142).
→ func retryAfter(err error) time.Duration {

// failoverAllowed решает, уходит ли запрос следующему провайдеру: сеть,
// тайм-аут, 429, 5xx, отказ ключа, кончившиеся средства (402) и запрет хоста.
// 400 и прочие 4xx не откатываются — повтор другому провайдеру дал бы второй
// платный запрос; 402 исключение: он говорит, что платить нечем вовсе, и
// повтор следующему провайдеру как раз и нужен.
→ func failoverAllowed(err error) bool {
```

### internal/providerroute/slot.go

```go
// RoutedProseSlot — слот прозы задачи: на каждый Stream роутер выбирает
// провайдера по кругу, ошибка до первого чанка уходит следующему провайдеру
// маршрута. После первого чанка повтор невозможен: поток уже отдаётся ходу.
→ type RoutedProseSlot struct {

// Stream выбирает провайдера и стримит его поток чанков без параметров
// генерации (обратная совместимость); StreamParams — с параметрами П1.
// Пустой маршрут или все провайдеры без ключа — ErrNoProvider; отказ всех до
// первого чанка — ErrExhausted. Оба случая ведут существующей деградацией
// (slot.degraded).
→ func (s *RoutedProseSlot) Stream(ctx context.Context, prompt string) (<-chan string, error) {

// StreamParams выбирает провайдера и стримит его поток чанков с параметрами
// генерации; параметры уходят клиенту выбранного провайдера.
→ func (s *RoutedProseSlot) StreamParams(ctx context.Context, prompt string, params models.GenerateParams) (<-chan string, error) {

				// 400 и отказ по содержанию: повтор другому провайдеру дал бы
				// второй платный запрос — ход идёт существующей деградацией.
→ 				return nil, err

		// Несобранный клиент (адрес провайдера не разобрался) — тоже отказ
		// попытки: запрос уходит следующему провайдеру маршрута.
→ 		lastErr = err

// ProviderName — провайдер последнего вызова для журнала вызовов (FIX-4):
// usage.jsonl пишет поле provider, строки без него читаются как раньше.
→ func (s *RoutedProseSlot) ProviderName() string {

// LimitRemaining — остаток лимита из ответа последнего вызова; пусто —
// провайдер лимита не отдал.
→ func (s *RoutedProseSlot) LimitRemaining() string {

// Endpoint — адрес провайдера последнего вызова для журнала вызовов (D-147):
// после отката адрес и имя в строке журнала принадлежат одному клиенту.
→ func (s *RoutedProseSlot) Endpoint() string {
```

## История коммитов (9)

- T-31-03 Роутер провайдеров + типизированные ошибки провайдера
- T-30-04 Один подъём к корню go.mod
- T-30-01 Семь секций config.yaml — на configyaml
- T-27-03 WebAPI: сервис с явными зависимостями
- T-23-01 402 выводит провайдера из маршрута
- fix(llm): gen_timeout в HTTP-клиентах слота + новые ключи llm:
- fix(llm): параметры запроса генерации — temperature/reasoning/max_tokens/top_p/top_k
- DOC-6 Чистка PROVIDER-ROUTING-PLAN после Э1–Э6 и P13
- Э1 Роутер провайдеров + чат (RoutedProseSlot, DefaultChatWeaver)
