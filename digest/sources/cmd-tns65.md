# Источники — cmd/tns65

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh cmd/tns65.

## Комментарии кода

### cmd/tns65/hooks_e2e.go

```go
// e2eBirthHooksImpl — реализация хуков world birth (T-09-01): детерминированный
// эмбеддер, счётчик вызовов слота прозы и журнал для пометки принудительного
// якоря. Флаги --fake-* регистрируются только в сборке с тегом e2e.
→ type e2eBirthHooksImpl struct {

// config строит конфигурацию рождения после разбора флагов: подменяет эмбеддер
// и подключает счётчик вызовов слота прозы (гвардия B-04.1). Помётка
// принудительного якоря (B-10) пишется только в журнал рождения — подписываемся
// на событие, файл журнала кладём в корень рабочих данных мира.
→ func (h *e2eBirthHooksImpl) config() birth.Config {

// finish печатает машиночитаемый итог рождения в stdout — его читает e2e-тест.
→ func (h *e2eBirthHooksImpl) finish(w io.Writer) {

// e2eBirthReport — итог рождения с хуками (T-09-01, «Проверка»).
→ type e2eBirthReport struct {

// e2eWebDeps — подмены e2e до сборки Deps: фейковые часы, слот, канал.
→ var e2eWebDeps webapi.Deps

// applyE2EWebDeps переносит e2e-подмены в Deps сервера до webapi.New.
→ func applyE2EWebDeps(d *webapi.Deps) {

// runE2ECore принимает хуки ядра и стартует его штатно. Фейковые часы
// подключаются к серверу хода и контрольному эндпоинту /api/e2e/clock
// (T-09-02): время движется только вызовом эндпоинта, реального ожидания нет.
→ func runE2ECore(args []string) int {

	// D-189: эмбеддер харнесса без станции — детерминированные векторы 1024.
→ 	if *fakeEmbed {
```

### cmd/tns65/hooks_release.go

```go
// В релизной сборке хуков нет: флаги --fake-* не регистрируются, ядро с ними
// не запускается (T-09-01, TestNoE2eHooksInRelease).
→ func addE2EBirthFlags(fs *flag.FlagSet) e2eBirthHooks { return nil }

// applyE2EWebDeps — в релизной сборке e2e-подмен нет.
→ func applyE2EWebDeps(*webapi.Deps) {}
```

### cmd/tns65/main.go

```go
// e2eBirthHooks — хуки world birth (--fake-clock/--fake-embed/--fake-slot),
// доступные только в сборке с тегом e2e. В релизной сборке addE2EBirthFlags
// возвращает nil, и флаги не регистрируются (hooks_release.go).
→ type e2eBirthHooks interface {

// botMu защищает botStop — отмену текущего Telegram-канала. Канал
// перезапускается из Настроек (PUT /api/settings/channel), поэтому ссылка может
// меняться после старта ядра.
→ var (

// startTelegramBot поднимает Telegram-канал из текущих config.yaml/settings.toml,
// гася прежний канал. Ненастроенный канал — не ошибка: бот просто не запускается.
→ func startTelegramBot(svc *webapi.Service, logger *journal.Logger) error {

	// Скрытая точка входа однозадачной задачи роя (T-01-15, T-05-02): задача
	// выполняется тем же бинарником tns65, отдельный бинарник не заводится.
→ 	if len(args) > 0 && args[0] == "swarm-task" {

// run — старт ядра. Порядок: замок одного экземпляра (T-01-14) → порт-гейт
// (T-01-12) → веб-сервер (T-08-02) → надзиратель резидентов (T-01-13). Ядро
// держит резидентов до SIGTERM/SIGINT; замок снимается при выходе из run.
→ func run() int {

	// T-01-14: захват замка до старта детей. Второй запуск — код 4.
→ 	lock, err := supervisor.Acquire("state/tns65.lock")

	// Контекст ядра отменяется падением веб-сервера (D-103): ядро без
	// интерфейса не должно жить с нулевым кодом выхода.
→ 	coreCtx, cancelCore := context.WithCancel(context.Background())

	// T-01-11: белый список наружных хостов — единственный путь внешнего HTTP
	// (провайдер, HF, Telegram). Без загрузки список пуст и любой выход наружу
	// получает netgate.deny.
→ 	if err := netgate.Load("config.yaml"); err != nil {

	// Deps собирается здесь: зависимости конвейера и пути — явные поля сервиса,
	// e2e-хуки записывают свои подмены до webapi.New.
→ 	deps := webapi.Deps{Log: logger}

	// Чат без лемматизатора не строит гипотезу намерения: каждый ход уходит в
	// переспрос и не коммитится. Подключаем лемматизатор пакета по умолчанию.
→ 	deps.Lemmatizer = webapi.DefaultPackLemmatizer(logger)

	// T-03-08/Э1: слот Ткача по маршруту route_chat — маршрут, ключи и модели
	// читаются при сборке слота на старте. Без него путь weaver коммитит
	// статическую заготовку вместо прозы модели. Уже подключённый слот
	// (e2e-хук --fake-slot) сеттер не перезаписывает.
→ 	weaver := providerroute.DefaultChatWeaver(logger)

	// T-20-01: эмбеддер рождения мира — адрес, модель и тайм-аут из llm:
	// config.yaml. Пустой embed_addr даёт nil: рождение деградирует без падения.
→ 	emb, err := llmparams.EmbedClient(llmparams.LoadSettings("config.yaml"), logger)

	// T-20-02: тот же клиент — чатовому конвейеру: резка векторизует реплику,
	// сегменты и ранние слова, подтверждение получает векторный голос.
	// Уже подключённый эмбеддер (e2e-хук --fake-embed) не перетирается.
→ 	if deps.Embedder == nil {

	// Э3: слот мастерской по маршруту sources. Нет слота Ткача (e2e-сборка,
	// нечитаемый конфиг) — маршруты не собраны, мастерская остаётся без слота.
→ 	var workshopSlot workshop.Slot

	// D-105: триггер колец подключается только при собранной ковке — без слота
	// кольца не ставятся в очередь, отказ виден событием журнала.
→ 	wireRingHook(logger, workshopSlot)

	// T-08-02: веб-сервер на loopback — статика из embed и JSON/WS-эндпоинты.
→ 	webCfg, err := webapi.LoadConfig("config.yaml")

	// D-103: неожиданная ошибка веб-сервера останавливает ядро — контекст
	// отменяется, код выхода ненулевой; строка отказа идёт в журнал и stderr.
→ 	serveErr := make(chan error, 1)

	// T-08-03/F-04.4: Telegram-бот стартует только когда канал настроен (есть
	// токен и chat_id). Без настройки старт не блокируется и не падает. Хуки
	// перезапуска выставляются после первого старта — их вызывает PUT /api/settings/channel.
→ 	if err := startTelegramBot(svc, logger); err != nil {

	// T-01-13: ядро-надзиратель запускает, лечит и останавливает резидентов.
→ 	children, err := supervisor.Load("config.yaml")

	// T-13-07, шаг 1: дети станции по установленным моделям добавляются до
	// supervisor.New; их bin — решённый обнаружением путь llama-server.
→ 	children = appendModelChildren(children, webapi.ModelChildren(svc))

	// D-135: повтор гейта после старта слушателей — веб-сервер уже слушает,
	// дети надзирателя запущены. Проверка до Listen видела пустой набор, и
	// белый список ничего не ограничивал.
→ 	if code := portgate.Run(wl, logger); code != 0 {

	// T-20-04: воркер мастерской — очередь разбирается в живом ходе, а не только
	// в тестах: раз в минуту он берёт активный мир и отдаёт очередь планировщику.
→ 	go (&workshopWorker{svc: svc, slot: workshopSlot, forgeSlot: workshopSlot, embedder: emb, logger: logger}).run(coreCtx)

	// T-01-13, шаг 4: по SIGTERM и SIGINT дети гасятся в обратном порядке.
→ 	sig := make(chan os.Signal, 1)

// awaitCoreStop ждёт сигнал остановки или неожиданную ошибку веб-сервера.
// Ошибка сервера гасит контекст ядра и даёт ненулевой код (D-103); сигнал —
// штатный нулевой код.
→ func awaitCoreStop(cancel context.CancelFunc, sig <-chan os.Signal, serveErr <-chan error) (int, error) {

// appendModelChildren добавляет детей по манифестам моделей, не дублируя
// совпадающие по имени дети из config.yaml (T-13-07, шаг 1).
→ func appendModelChildren(children, model []supervisor.Config) []supervisor.Config {

// childIn сообщает, что в списке уже есть ребёнок с таким именем.
→ func childIn(specs []supervisor.Config, name string) bool {

// childRunner — надзиратель детей станции: основной плюс одиночные надзиратели
// для моделей, установленных после старта ядра (T-13-07, шаг 2). Смена модели
// идёт через SwitchModel: стоп → старт → health с откатом.
→ type childRunner struct {

// switchModel переключает ребёнка роли; если ребёнка ещё нет — поднимает его
// одиночным надзирателем, не перезапуская ядро. Проверка и создание идут под
// одной блокировкой (D-108): два одновременных переключения не поднимут двух
// надзирателей на одну роль.
→ func (r *childRunner) switchModel(spec supervisor.Config) error {

// stopChildByName гасит одного ребёнка по имени (удаление модели, T-13-03):
// в основном надзирателе — StopChild; одиночный надзиратель — Stop целиком,
// он и есть этот ребёнок. Отсутствие ребёнка — no-op.
→ func (r *childRunner) stopChildByName(name string) error {

// status — снимок детей основного и одиночных надзирателей.
→ func (r *childRunner) status() []supervisor.ChildStatus {

// stop гасит одиночные надзиратели в обратном порядке запуска.
→ func (r *childRunner) stop() {

// supervisorHasChild сообщает, есть ли у надзирателя ребёнок с таким именем.
→ func supervisorHasChild(s *supervisor.Supervisor, name string) bool {

// langPackDir — каталог пакета по флагу --pack; пусто — пакет поставки у
// корня движка (D-125), корень не найден — от рабочего каталога.
→ func langPackDir(pack string) string {

// poolLines режет текст пула на строки без хвостовой пустой строки.
→ func poolLines(text string) []string {

// runLangBuild — подкоманда lang build: собрать версию пакета из текстовых
// пулов (D-120). Слот перевода в CLI не подключён: сборка идёт passthrough и
// пишет об этом в журнал сборки.
→ func runLangBuild(args []string) error {

// runLangRollback — подкоманда lang rollback: откат на предыдущую версию с
// проверкой её сумм (D-120).
→ func runLangRollback(args []string) error {

// runLangPin — подкоманда lang pin: пересчёт sha256-пинов манифеста через
// Manifest взамен bash-скрипта (D-124).
→ func runLangPin(args []string) error {

// listPacks печатает пакеты, версии и текущую (T-01-08, шаг 5).
→ func listPacks() error {

// runWorldList — подкоманда world list: таблица «слаг — заголовок — дата», по
// строке на готовый мир (T-02-10).
→ func runWorldList() error {

// sharedLiteraryPath — общая литературная база инстанса (МК-6): одна на все
// миры, слаг в пути не участвует.
→ func sharedLiteraryPath(worldsRoot string) string {

// runNamePool — команды общего пула имён героев книг (МК-5): backfill pool_names
// в общей литературной базе инстанса.
→ func runNamePool(args []string) error {

// runNamePoolFill — подкоманда namepool fill --world <слаг>: сбор имён всех книг
// инстанса в pool_names (МК-5). Печатает число имён в пуле. Литературная база
// общая на инстанс (МК-6), --world остаётся для совместимости вызовов.
→ func runNamePoolFill(args []string) error {

	// Мир, рождённый до 0009, получает таблицу пула без перерождения (IMP-13).
→ 	if err := lit.EnsureMigrated(); err != nil {

// runBook — команды книги (IMP-6): пере-экспорт опубликованных глав в ready/.
→ func runBook(args []string) error {

// runBookExport — подкоманда book export --world <слаг>: полный пере-экспорт
// опубликованных глав мира в ready/ (backfill, IMP-6). Печатает путь каждого
// записанного файла.
→ func runBookExport(args []string) error {

// runWorldBirth — подкоманда world birth --ancketa <файл>: рождение мира по
// анкете без интерфейса (T-02-03). Код выхода: 2 — невалидная анкета,
// 6 — слаг уже существует.
→ func runWorldBirth(args []string) error {

	// Глубокая разведка при рождении (DEC-4, B-14.4) — маршрутом режима походов
	// анкеты (D-141); выключена флагом или без ключа — nil (D-009).
→ 	if scout := paganel.LoadRoutedScout("config.yaml", "providers.toml", "settings.toml",

	// Лемматизатор синопсиса (шаг 2) — клиент языкового пакета по умолчанию:
	// леммы участвуют в подборе якоря. Пакета нет — nil, якорь по косинусу.
→ 	cfg.Lemmatizer = webapi.DefaultPackLemmatizer(cfg.Logger)

// runTunnel — подкоманда tunnel (T-08-03): читает и проверяет конфигурацию
// исходящего туннеля cloudflared. Без флага --run печатает команду запуска; с
// флагом --run запускает scripts/tunnel.sh, пробрасывая stdout/stderr и
// пересылая SIGINT/SIGTERM дочернему cloudflared. Внешний слушающий адрес
// отвергается (F-04.3).
→ func runTunnel(args []string) error {

// runTunnelScript запускает scripts/tunnel.sh через os/exec: stdout/stderr
// пробрасываются в терминал, SIGINT/SIGTERM пересылаются дочернему процессу
// (после exec это cloudflared). Возврат по завершении скрипта или по сигналу.
→ func runTunnelScript() error {

// runSwarm — операторская точка запуска однозадачных задач роя (T-01-15,
// T-05-02, D-107): tns65 swarm <task> зовётся только из CLI. Отдельный
// бинарник для задач не заводится — задача выполняется тем же бинарником tns65
// перезапуском со скрытой подкомандой swarm-task; ядро сверяет версию по
// рукопожатию (swarm.Launch).
→ func runSwarm(args []string) error {

// swarmLogPath — журнал роя: дочерние задачи пишут сюда, а не в журнал ядра
// (D-104). Два процесса на одном engine.log режут строки друг друга при
// ротации, а отказы ребёнка теряются.
→ const swarmLogPath = "state/journal/swarm.log"

// launchSwarmTask запускает однозадачный прогон роя: аргументы задачи —
// литературная база мира и payload заказа; имя задачи задаёт подкоманду
// swarm-task.
→ func launchSwarmTask(name string, args []string) error {

// wireRingHook подключает триггеры колец Паганеля к коммиту хода (T-26-01),
// только когда ковка собрана. Без слота хук снимается: очередь rings не растёт
// без потребителя, причина видна событием журнала (D-105).
→ func wireRingHook(logger *journal.Logger, slot workshop.Slot) bool {

// wireWorkshopSlot подключает слот мастерской по маршрутам источников и
// литературной обработки главы (Э3, Э4): разбор и варка книги-источника идут
// списком провайдеров route_sources, правка главы, дайджест и стилизация —
// списком route_editor; один кусок — одной моделью за один запрос. Маршруты,
// ключи и модели читаются здесь один раз, на старте процесса. Конфиг не
// прочитался — слот не подключён, ковка идёт существующей деградацией, а отказ
// виден событием slot.wiring_fail. Собранный слот возвращается вызывающему: его
// же получает планировщик мастерской (T-20-04). Возврат — обёртка-счётчик
// (T-22-04): задача роя отдаёт её данные в карточку MCP, ядру нужен только слот.
→ func wireWorkshopSlot(logger *journal.Logger) *workshop.SlotRecorder {

// slotErrorStats отдаёт счётчики слота; слот не подключён — нули.
→ func slotErrorStats(r *workshop.SlotRecorder) workshop.SlotStats {

// workshopWorkerTick — шаг воркера мастерской (T-20-04): раз в минуту очередь
// перечитывается, допустимые по простою заказы исполняются по одному.
→ const workshopWorkerTick = time.Minute

// workshopWorker — живой разбор очереди мастерской (T-20-04). Мир и его хэндлы
// открываются на первом тике и меняются при смене активного мира; планировщик
// держит простой мира, чат сообщает ему активность игрока (webapi).
→ type workshopWorker struct {

	// forgeSlot — слот ковки кольца Паганеля (T-26-01): интерфейс совпадает со
	// слотом мастерской; nil — ковка не подключена (e2e-сборка без слота).
→ 	forgeSlot paganel.Slot

	// ringWarned — событие о несобранной ковке пишется один раз: иначе тик
	// каждую минуту засорял бы журнал (D-105).
→ 	ringWarned bool

// run гоняет тикер воркера до отмены контекста (SIGTERM ядра).
→ func (w *workshopWorker) run(ctx context.Context) {

// tick — один прогон: активный мир не выбран или не открылся — пропуск, воркер
// остаётся жив. Простой и состояние главы перечитываются каждый тик: они
// задают ночное и тяжёлое окна (D-095).
→ func (w *workshopWorker) tick(ctx context.Context) {

	// План ковки по релевантности пути (T-21-12): до разбора очереди воркер
	// снимает заготовки вне окна плана, сверх суточной нормы и дальние при
	// занятой очереди — исполняется только релевантное текущему пути. Сбой не
	// валит воркер.
→ 	if _, err := workshop.ApplyForgePlan(w.world, night, time.Now()); err != nil {

	// Уборка закрытых строк очереди (D-096): done/failed старше срока хранения
	// удаляются, живые и снятые остаются. Сбой не валит воркер.
→ 	if err := w.sched.Prune(ctx); err != nil {

	// Заявка книги (D-021): после трёх сессий воркер ставит предложение заявки
	// ночной ковкой; повторный тик возвращает действующую или ждущую решения
	// заявку, не порождая новую. Сбой не валит воркер.
→ 	if w.slot != nil && w.embedder != nil {

	// Доковка персонажей пачки в тяжёлом окне (T-21-10): по реестру арок
	// воркер ставит заказ complement, если под арку нет карточки. Сбой чтения
	// реестра не валит воркер.
→ 	if err := ensureComplementDemand(w.world, heavy); err != nil {

	// Ночное окно — заказ Пифии за прошедший день книги (T-21-06, D-195);
	// повтор тика в тот же день заказ не дублирует. Сбой постановки не валит воркер.
→ 	if _, err := workshop.EnsurePythiaDemand(w.world, night); err != nil {

	// Рост карты (T-26-01, D-001): один шаг ковки кольца за тик — очередь
	// rings переходит queued → running → done между ходами; модельный вызов не
	// держит тик сверх одного шага. Сбой шага не валит воркер.
→ 	if err := w.ringStep(); err != nil {

	// Спрос на справочник эпохи и фоновую стилизацию (D-071): заказы ставятся
	// один раз на мир, повтор тика дублей не создаёт. Сбой не валит воркер.
→ 	if _, err := workshop.EnsureEpochDemand(w.world); err != nil {

// ringStep — постановка заказа ковки кольца Паганеля (T-26-01, D-195):
// готовое к ковке кольцо ставится в очередь мастерской заказом KindRing, шаг
// ковки исполняет зарегистрированный обработчик. Слот, мир или хэндл forge не
// подключены — шаг пропускается; несобранная ковка видна событием (D-105).
→ func (w *workshopWorker) ringStep() error {

// runRingOrder — исполнитель заказа ring в мастерской (D-195): один шаг ковки
// кольца Паганеля между ходами (T-26-01, D-001): queued → running → Forge →
// Promote → счётчики → done. Сбой шага возвращает кольцо в очередь, чтобы отказ
// модели не застревал на одном кольце; чекпойнт — id скованного кольца.
→ func runRingOrder(_ context.Context, deps workshop.RunnerDeps, _ *workshop.Order) (string, error) {

// warnRingUnwired пишет одно событие о пропущенном шаге кольца: ковка не
// подключена, очередь колец потребителя не получит (D-105).
→ func (w *workshopWorker) warnRingUnwired() {

// ensureComplementDemand ставит заказы доукомплектации пачки по реестру арок
// (T-21-10): реестр читается из файла пакета, тяжёлое окно решает, идёт ли
// доковка.
→ func ensureComplementDemand(world *db.Handle, heavy bool) error {

// openWorld открывает оперативную и литературную базы активного мира и собирает
// планировщик с конвейером оседания (T-05-16) на слоте мастерской. Хэндлы
// прежнего мира закрываются: смена мира не оставляет открытых баз.
→ func (w *workshopWorker) openWorld(slug string) error {

	// Хэндл forge пишет world_meta (D-09.7): заказы рождения кладут ответ
	// analysis/forge_plan ключами world_meta (T-22-14).
→ 	forge, err := db.OpenWriterAs(db.WorldDBPath(db.WorldsRoot, slug),

	// nil-часы планировщика — системные (workshop.realPauseClock); эмбеддер —
	// клиент T-20-01, без него оседание деградирует, заказ закрывается отказом.
→ 	sched := workshop.NewScheduler(world, nil, w.slot, w.logger)

	// Пауза набегает от последней активности мира, а не от запуска ядра
	// (T-21-05): до первой реплики игрока простой уже соответствует прошлому.
→ 	sched.SetLastActive(w.lastWorldActive(slug, world))

	// Заказ edit ведёт book.RunEditOrder: редактура, затем гейт публикации
	// (T-26-08). Эмбеддер нужен публикации — без него заказ закрывается без неё.
→ 	runners := workshop.NewOrderRunners()

		// Анализ после исполнителя доходит до профиля и банка (D-008):
		// разбор нужен хуку только ошибкой, Analysis отбрасывается.
→ 		StoreAnalysis: func(world, forge *db.Handle, raw string) error {

	// Префильтр Паганеля отсеивает сцены вне географии мира (D-149); отказ
	// сборки не валит конвейер — остаётся пропуск по умолчанию.
→ 	prefilter, err := buildWorldPrefilter(world)

// closeWorld закрывает хэндлы мира и отвязывает планировщик от чата.
→ func (w *workshopWorker) closeWorld() {

// event пишет отказ воркера в журнал станка; отказ не валит ядро.
→ func (w *workshopWorker) event(event string, err error) {

// lastWorldActive возвращает момент последней активности мира для таймера паузы
// (T-21-05): последняя реплика игрока, известная чату этого процесса, иначе старт
// последней сессии мира — у turns колонки created_at нет, а сессия заводится на
// каждый заход игрока. Нулевое время — активности нет, отсчёт от текущего момента.
→ func (w *workshopWorker) lastWorldActive(slug string, world *db.Handle) time.Time {

// chapterClosed сообщает, что открытой главы у мира нет: только тогда молчание
// дольше 8 часов открывает ночное окно (T-05-01, шаг 2). Сбой чтения — глава
// считается открытой.
→ func chapterClosed(world *db.Handle) bool {

// worldLang читает язык мира из world_meta.lang (T-02-03); нет записи — пакет ru.
→ func worldLang(world *db.Handle) string {

// packDir — каталог языкового пакета языка мира (D-102): корень движка не
// найден — пакет ищется от рабочего каталога, как прежде.
→ func packDir(lang string) string {

// activeWorldLang — язык активного мира (state/active_world) для выбора
// языкового пакета (D-102): мира нет или запись не читается — пакет поставки.
→ func activeWorldLang() string {

// packCensor — Цензор оседания по словарю пакета языка мира (T-04-11): чекер
// пакета кэшируется на процесс, отказ сборки — отказ ступени.
→ type packCensor struct{ lang string }

// wireBookSettings подключает секции книги (D-026): таймер пробуждения и порог
// разбора читаются из config.yaml один раз при старте, битый файл оставляет
// дефолты. Загрузчик пишет действующие значения пакета book.
→ func wireBookSettings() {

// buildWorldPrefilter строит префильтр Паганеля по географии мира (D-149).
// nil-ошибка и непустой префильтр — ступень подключена; ошибка оставляет
// конвейеру пропуск по умолчанию.
→ func buildWorldPrefilter(world *db.Handle) (sediment.Prefilter, error) {

// wireSedimentSettings подключает секцию sediment конфигурации (D-150): порог
// дедупа читается один раз при сборке мира, битый файл оставляет умолчание.
→ func wireSedimentSettings(p *sediment.Pipeline) {

// wireLLMParams передаёт слою параметров генерации станковые значения
// (config.yaml llm:) и состав ролей активного мира (state/active_world), чтобы
// тело запроса модели несло temperature/max_tokens/top_p/top_k/reasoning.
// Нет активного мира — остаются станковые значения.
→ func wireLLMParams() {

	// Промпты языкового пакета языка активного мира: файл читается при старте,
	// правка packs/<lang>/prompts.json доезжает до запроса модели без пересборки
	// движка. Файла нет — работают дефолты Go.
→ 	_ = prompts.Load(packDir(activeWorldLang()))

// readActiveWorldSlug читает выбор игрока, записанный webapi (state/active_world);
// пусто — мир не выбран.
→ func readActiveWorldSlug() string {

// defaultSwarmTaskTimeout — общий бюджет задачи роя, когда swarm.task_timeout
// не задан: зависший вызов не держит прогон дольше четырёх часов (D-109).
→ const defaultSwarmTaskTimeout = 4 * time.Hour

// swarmTaskContext — контекст задачи роя с общим дедлайном из настроек задачи
// (config.yaml, секция swarm: task_timeout). Ключа нет — дефолт; 0 — без
// общего дедлайна (D-109).
→ func swarmTaskContext(parent context.Context) (context.Context, context.CancelFunc) {

// loadSwarmTaskTimeout читает swarm.task_timeout; отсутствие секции или ключа
// и неразбираемое значение оставляют дефолт — настройка задачи не валит запуск.
→ func loadSwarmTaskTimeout(path string) time.Duration {

// runSwarmTask — скрытая точка входа однозадачной задачи роя: первой строкой
// stdout печатает рукопожатие, затем выполняет работу и печатает результат.
// forge-card, deepread получают три аргумента (задача, литературная база,
// payload); forge-book — два (задача, payload), базы открывает сам по слагу мира.
→ func runSwarmTask(args []string) int {

// runForgeCardTask выполняет задачу ковки карточки роя (T-05-02): литературная
// база мира и payload заказа complement.
→ func runForgeCardTask(literaryPath, payloadJSON string) int {

	// D-109: задача получает общий бюджет времени из настроек задачи.
→ 	ctx, cancel := swarmTaskContext(context.Background())

// runForgeBookTask выполняет задачу ковки книги (P11 §5.6): открывает базы мира
// по слагу, загружает реестр семей и куёт книгу с прогрессом во вкладку MCP.
→ func runForgeBookTask(payloadJSON string) int {

	// IMP-13: ребёнок-форжер доносит миграции схемы до баз мира до работы —
	// существующий мир получает таблицы новых волн без перерождения.
→ 	if err := world.EnsureMigrated(); err != nil {

	// D-104: ребёнок пишет в журнал роя, а не в журнал ядра — engine.log
	// остаётся с одним писателем (ядро). Журнал открывается до проверок
	// реестра — отказ ребёнка не теряется.
→ 	forgeLogger, _ := journal.New(swarmLogPath)

	// D-172: порча реестра семей не выключает композицию молча — ковка книги
	// отказывает явным сообщением, а не куёт без семей.
→ 	fams, err := structural.LoadFamilies(filepath.Join(db.BaseRoot, "archetypes.json"))

	// Э3: ковка чанков книги идёт по маршруту sources этого процесса —
	// отдельный запуск роя собирает слот сам, слот ядра сюда не переходит.
→ 	recorder := wireWorkshopSlot(forgeLogger)

	// T-20-03: ребёнок ковки поднимает клиент эмбеддингов сам — векторы чанков
	// (writeBankVector) и векторный счёт смыслов разбора живут в этом процессе.
→ 	emb, err := llmparams.EmbedClient(llmparams.LoadSettings("config.yaml"), forgeLogger)

	// T-22-04: счётчики слота пишутся в карточку книги на каждом шаге — отказ
	// модели виден на месте, а не только в журнале станка.
→ 	reportSlot := func() {

	// D-109: ковка книги идёт под общим бюджетом времени задачи из настроек
	// задачи; зависший вызов отпускает прогон по дедлайну.
→ 	ctx, cancel := swarmTaskContext(context.Background())

		// D-063: фаза ковки пишется в карточку книги на каждом шаге, иначе
		// дашборд не показывает, на каком этапе стоит книга.
→ 		Stage: func(phase string) { _ = webapi.SetForgeStage(db.WorldsRoot, nil, slug, name, phase) },

// runDeepreadTask выполняет задачу роя deepread (T-14-13): по ключу пересчёта
// прогоняет разбор книги — литературная база приходит аргументом, оперативная
// открывается по слагу мира; чанки режет разбор входа ковки. Сводка прогона
// пишется в forge_log kind='deepread'.
→ func runDeepreadTask(literaryPath, payloadJSON string) int {

	// Слаг мира приходит в payload: общая литературная база инстанса (МК-6) пути
	// мира не содержит, угадать его по каталогу базы нельзя.
→ 	slug := payload.WorldSlug

	// Спорные случаи разбора адресуются слоту роя тем же маршрутом источников,
	// что и ковка: слот ядра сюда не переходит.
	// D-104: разбор-ребёнок пишет в журнал роя, а не в журнал ядра.
→ 	deepLogger, _ := journal.New(swarmLogPath)

	// T-20-03: клиент эмбеддингов разбора — векторный счёт смыслов книги.
→ 	emb, err := llmparams.EmbedClient(llmparams.LoadSettings("config.yaml"), deepLogger)

	// D-109: разбор и карта книги идут под общим бюджетом времени задачи.
→ 	ctx, cancel := swarmTaskContext(context.Background())

	// Э6: карта книги-источника строится отдельным проходом картографа по
	// местам и временам разбора (book_place/book_scene) под маршрутом
	// sources_map; проза повторно не читается. Пропуск прохода (нет режима
	// походов, пустые выписки, нет ключей) не отменяет завершённый разбор.
→ 	if bm, err := buildBookMap(ctx, world, lit, bookID, deepLogger); err == nil {

// buildBookMap собирает проход картографа (Э6, PROVIDER-ROUTING-PLAN §6.5):
// режим походов мира выбирает роль, провайдера — маршрут sources_map с
// каскадом на sources и slots.default. Слот собирается здесь же: запуск роя
// не наследует слот ядра.
→ func buildBookMap(ctx context.Context, world, lit *db.Handle, bookID int64, logger *journal.Logger) (*deepread.BookMap, error) {

	// Значения deepread.MapMode совпадают с paganel.TravelMode: пакет разбора
	// не берёт тип атласа, иначе цикл импортов paganel → workshop → deepread.
→ 	slot := workshop.NewRoutedWorkshopSlot(router.Slot(providerroute.TaskSourcesMap))
```

## История коммитов (74)

- T-37-09 Очередь: Пифия и кольца заказами, приоритеты, чекпойнт (D-195, D-201)
- T-36-01 Верна без станции: --fake-embed в serve-режиме и гвардия Embedder (D-189)
- стыки после слива: журнал роя ребёнка открывается до отказа реестра (D-104/D-172)
- T-31-11 Структура: веса композиции, BumpUsage, ResetScope, загрузка реестра
- T-31-07 Запуск ядра: ошибки сервера, журнал ребёнка, ковка, пути, задачи, гонка, бюджеты
- T-31-04 Осаждение: вектор дедупа, префильтр, порог, имена событий, границы слов, slots
- T-31-03 Роутер провайдеров + типизированные ошибки провайдера
- T-31-02 Порт-гейт: повторная проверка, причины отказа, белый список, Windows, UDP
- T-31-01 Языковой пакет: build/rollback, поля манифеста, батчинг, pin, cwd, тест-сторож
- T-30-05 Языковой пакет из конфигурации во всех шести местах
- T-30-03 Глобальные переменные четырёх пакетов — в зависимости
- T-28-04 Финал: удаление priority/step, единая постановка и чистка тестов
- T-28-03 Планировщик: min_idle/not_before вместо ступеней и priority
- T-27-03 WebAPI: сервис с явными зависимостями
- T-26-08 Публикация глав в продакшне
- T-26-07 Пробуждение: глава и ковка в реплике
- T-26-05 Мастерская: карточка, постановка, дедлайны
- T-26-02 Рождение: анализ до профиля и банка
- T-26-01 Паганель: кольца в живом контуре
- T-25-10 WebAPI: тайм-ауты сервера, фаза ковки, один разбор секций конфигурации
- T-25-09 Мастерская: приоритет оседания, спрос эпохи/стиля, удача, исход заказа, DI глобалов
- T-25-04 Книга: заявка и дрейф, проверка дайджеста, один разбор секций, окно, тайм-ауты
- T-25-02 Рождение: отчёт разведки, метка состояния, arcs.json, пути, лемматизатор веба
- T-23-07 Лемматизация синопсиса для выбора нарратива
- T-22-14 workshop/birth_orders: исполнитель заказов рождения
- T-22-07 Проводка пула: ковка заполняет, труппа выбирает
- T-22-04 workshop/recorder: телеметрия слота и карточка MCP
- T-22-01 version.String(): строка сборки в бинарнике
- T-22-00 МК-6: код к канону — world_db/literary.db
- T-21-12 План ковки по релевантности пути (W-02)
- T-21-10 Доковка персонажей пачки на тяжёлой ступени
- T-21-06 Ночной прогон RunPythia из воркера
- T-21-05 Пауза набегает от последней активности, а не от старта ядра
- T-21-04 Диспетчер видов: исполнитель по Kind вместо общего slot.Generate
- T-20-04 Воркер мастерской и оседание
- T-20-03 Варка и разбор книг
- T-20-02 Чат (turn): векторы реплики и векторный голос
- T-20-01 Конфиг и клиент эмбеддера
- feat(pack): внешний файл промптов packs/ru/prompts.json
- fix(llm): gen_timeout в HTTP-клиентах слота + новые ключи llm:
- fix(birth): не передавать типизированный nil разведки в рождение
- IMP-13 Ковка книги: свап deepread, цензор без фатала, рейтинг 21+, миграции на открытии
- Э6 Карта книги-источника — проход картографа под sources_map
- T-14-13 Связка с варкой и сводка прогона
- Э4 Литературная обработка главы через маршрут editor
- Э3 Обработка источников через маршрут (RoutedWorkshopSlot + проводка мастерской)
- Э1 Роутер провайдеров + чат (RoutedProseSlot, DefaultChatWeaver)
- IMP-6 Экспорт опубликованных глав в Markdown, папка ready/
- DEC-4 Глубокая разведка Паганеля при рождении — живой прогон + обязательное логирование
- fix: Ткач подключён в релизной сборке (ProviderSlotFromConfig, тег-сплит по образцу лемматизатора, slot.wiring_fail); lemmarpc responseTimeout 2с (живой lemma.fail под нагрузкой)
- fix: e2e-INT3 — лемматизатор по build-тегу (прод не тронут); сценарии int10 модели (страж T-13-11) и int11 Telegram-канал; 11/11 зелёные
- fix: P0-волна линта — 31 находка: 22 правки + 9 осознанных nolint (bodyclose/nilerr/errcheck/errorlint/rowserrcheck/ineffassign/staticcheck/gocritic/govet); build/vet/test зелёные
- fix: подключить лемматизатор к чату и сделать Telegram-опрос живучим
- T-13-03 хвост: StopChild в надзирателе + проводка остановки ребёнка роли при удалении
- T-13-07 Автозапуск детей по установленным моделям
- T-13-02 хвост: подключить modelLogger к журналу движка
- T-12-11 Задача `forge-book`
- netgate: поддомены, кавычки и загрузка гейта при старте
- telegram: ответ мира в чат, команды /world /stats /model, защита chat_id, перезапуск бота из настроек
- T-08-03 telegram: реплика в активный мир, токен из settings.toml в tns65 tunnel
- settings: канал Telegram/туннель, парсер конфига, рантайм-бот, пробелы UI
- T-09-03 INT-3. Смерть внешнего слота
- T-09-02 INT-2. Пауза не морозит мир
- T-09-01 INT-1. Рождение мира целиком
- T-08-03 Исходящий туннель и Telegram-канал
- T-08-02 Веб-сервер на loopback и раздача статики
- T-05-02 Доукомплектация: заказ и ковка карточки
- T-02-10 Список миров и правила слага
- T-02-03 Рождение: папка мира и две базы
- T-01-14 Один экземпляр ядра
- T-01-13 Ядро-надзиратель: запуск, лечение, остановка резидентов
- T-01-12 Порт-гейт при старте
- T-01-08 Языковой пакет: манифест, версии, откат, сборка
- T-01-01: engine module, static binaries, quality gates (F-11.1, F-11.2, F-11.4)
