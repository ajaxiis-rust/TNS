package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"tns65/internal/birth"
	"tns65/internal/book"
	"tns65/internal/censor"
	"tns65/internal/configyaml"
	"tns65/internal/db"
	"tns65/internal/deepread"
	"tns65/internal/enginepath"
	"tns65/internal/journal"
	"tns65/internal/langpack"
	"tns65/internal/llmparams"
	"tns65/internal/models"
	"tns65/internal/namepool"
	"tns65/internal/netgate"
	"tns65/internal/paganel"
	"tns65/internal/portgate"
	"tns65/internal/prompts"
	"tns65/internal/providercfg"
	"tns65/internal/providerroute"
	"tns65/internal/sediment"
	"tns65/internal/structural"
	"tns65/internal/supervisor"
	"tns65/internal/swarm"
	"tns65/internal/turn"
	"tns65/internal/version"
	"tns65/internal/webapi"
	"tns65/internal/workshop"
)

// e2eBirthHooks — хуки world birth (--fake-clock/--fake-embed/--fake-slot),
// доступные только в сборке с тегом e2e. В релизной сборке addE2EBirthFlags
// возвращает nil, и флаги не регистрируются (hooks_release.go).
type e2eBirthHooks interface {
	config() birth.Config
	finish(io.Writer)
}

// botMu защищает botStop — отмену текущего Telegram-канала. Канал
// перезапускается из Настроек (PUT /api/settings/channel), поэтому ссылка может
// меняться после старта ядра.
var (
	botMu   sync.Mutex
	botStop context.CancelFunc
)

// startTelegramBot поднимает Telegram-канал из текущих config.yaml/settings.toml,
// гася прежний канал. Ненастроенный канал — не ошибка: бот просто не запускается.
func startTelegramBot(svc *webapi.Service, logger *journal.Logger) error {
	cfg, err := webapi.LoadBotConfig("config.yaml", "settings.toml")
	if err != nil {
		return err
	}
	ctx, stop := context.WithCancel(context.Background())
	botMu.Lock()
	if botStop != nil {
		botStop()
	}
	botStop = stop
	botMu.Unlock()

	if err := svc.StartTelegram(ctx, cfg, logger); err != nil && !errors.Is(err, webapi.ErrTelegramNotConfigured) {
		return err
	}
	return nil
}

func main() {
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "-version" || args[0] == "--version") {
		fmt.Println(version.String())
		return
	}
	// Скрытая точка входа однозадачной задачи роя (T-01-15, T-05-02): задача
	// выполняется тем же бинарником tns65, отдельный бинарник не заводится.
	if len(args) > 0 && args[0] == "swarm-task" {
		os.Exit(runSwarmTask(args[1:]))
	}
	if len(args) == 0 {
		os.Exit(run())
	}
	if isE2ECoreFlag(args[0]) {
		os.Exit(runE2ECore(args))
	}

	switch args[0] {
	case "lang":
		if err := runLang(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "world":
		if err := runWorld(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			var ee *birth.ExitError
			if errors.As(err, &ee) {
				os.Exit(ee.Code)
			}
			os.Exit(1)
		}
	case "book":
		if err := runBook(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "namepool":
		if err := runNamePool(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "swarm":
		if err := runSwarm(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "tunnel":
		if err := runTunnel(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "tns65: unknown command %q\n", args[0])
		os.Exit(2)
	}
}

// run — старт ядра. Порядок: замок одного экземпляра (T-01-14) → порт-гейт
// (T-01-12) → веб-сервер (T-08-02) → надзиратель резидентов (T-01-13). Ядро
// держит резидентов до SIGTERM/SIGINT; замок снимается при выходе из run.
func run() int {
	// T-01-14: захват замка до старта детей. Второй запуск — код 4.
	lock, err := supervisor.Acquire("state/tns65.lock")
	if err != nil {
		if errors.Is(err, supervisor.ErrAlreadyRunning) {
			fmt.Fprintln(os.Stderr, "tns65: core is already running")
			return 4
		}
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() { _ = lock.Release() }()

	logger, err := journal.New("state/journal/engine.log")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	// Контекст ядра отменяется падением веб-сервера (D-103): ядро без
	// интерфейса не должно жить с нулевым кодом выхода.
	coreCtx, cancelCore := context.WithCancel(context.Background())
	defer cancelCore()

	// T-01-11: белый список наружных хостов — единственный путь внешнего HTTP
	// (провайдер, HF, Telegram). Без загрузки список пуст и любой выход наружу
	// получает netgate.deny.
	if err := netgate.Load("config.yaml"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	netgate.SetLogger(logger)
	// Deps собирается здесь: зависимости конвейера и пути — явные поля сервиса,
	// e2e-хуки записывают свои подмены до webapi.New.
	deps := webapi.Deps{Log: logger}
	applyE2EWebDeps(&deps)
	// Чат без лемматизатора не строит гипотезу намерения: каждый ход уходит в
	// переспрос и не коммитится. Подключаем лемматизатор пакета по умолчанию.
	deps.Lemmatizer = webapi.DefaultPackLemmatizer(logger)
	// T-03-08/Э1: слот Ткача по маршруту route_chat — маршрут, ключи и модели
	// читаются при сборке слота на старте. Без него путь weaver коммитит
	// статическую заготовку вместо прозы модели. Уже подключённый слот
	// (e2e-хук --fake-slot) сеттер не перезаписывает.
	weaver := providerroute.DefaultChatWeaver(logger)
	if deps.Weaver == nil {
		deps.Weaver = weaver
	}
	// T-20-01: эмбеддер рождения мира — адрес, модель и тайм-аут из llm:
	// config.yaml. Пустой embed_addr даёт nil: рождение деградирует без падения.
	emb, err := llmparams.EmbedClient(llmparams.LoadSettings("config.yaml"), logger)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	deps.AtlasEmbed = emb
	// T-20-02: тот же клиент — чатовому конвейеру: резка векторизует реплику,
	// сегменты и ранние слова, подтверждение получает векторный голос.
	// Уже подключённый эмбеддер (e2e-хук --fake-embed) не перетирается.
	if deps.Embedder == nil {
		deps.Embedder = emb
	}
	// Э3: слот мастерской по маршруту sources. Нет слота Ткача (e2e-сборка,
	// нечитаемый конфиг) — маршруты не собраны, мастерская остаётся без слота.
	var workshopSlot workshop.Slot
	if weaver != nil {
		if rec := wireWorkshopSlot(logger); rec != nil {
			workshopSlot = rec
		}
	}
	// D-105: триггер колец подключается только при собранной ковке — без слота
	// кольца не ставятся в очередь, отказ виден событием журнала.
	wireRingHook(logger, workshopSlot)

	wl, err := portgate.LoadWhitelist("config.yaml")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if code := portgate.Run(wl, logger); code != 0 {
		return code
	}

	// T-08-02: веб-сервер на loopback — статика из embed и JSON/WS-эндпоинты.
	webCfg, err := webapi.LoadConfig("config.yaml")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	webCfg.Logger = logger
	webSrv := webapi.New(webCfg, deps)
	svc := webSrv.Service()
	if err := webSrv.Listen(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	// D-103: неожиданная ошибка веб-сервера останавливает ядро — контекст
	// отменяется, код выхода ненулевой; строка отказа идёт в журнал и stderr.
	serveErr := make(chan error, 1)
	go func() {
		if err := webSrv.Serve(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			_ = logger.Event("core", "core.web_server_failed",
				journal.Field{Key: "error", Value: err.Error()})
			serveErr <- err
		}
	}()

	// T-08-03/F-04.4: Telegram-бот стартует только когда канал настроен (есть
	// токен и chat_id). Без настройки старт не блокируется и не падает. Хуки
	// перезапуска выставляются после первого старта — их вызывает PUT /api/settings/channel.
	if err := startTelegramBot(svc, logger); err != nil {
		fmt.Fprintf(os.Stderr, "tns65: telegram: %v\n", err)
	}
	svc.StopTelegram = func() {
		botMu.Lock()
		defer botMu.Unlock()
		if botStop != nil {
			botStop()
			botStop = nil
		}
	}
	svc.TelegramRestart = func(_ context.Context) error {
		return startTelegramBot(svc, logger)
	}

	// T-01-13: ядро-надзиратель запускает, лечит и останавливает резидентов.
	children, err := supervisor.Load("config.yaml")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		svc.StopTelegram()
		return 1
	}
	// T-13-07, шаг 1: дети станции по установленным моделям добавляются до
	// supervisor.New; их bin — решённый обнаружением путь llama-server.
	children = appendModelChildren(children, webapi.ModelChildren(svc))
	sup := supervisor.New(logger, children)
	runner := &childRunner{logger: logger, main: sup}
	svc.SupervisorStatus = runner.status
	svc.ModelChildSwitch = runner.switchModel
	svc.ModelChildStop = runner.stopChildByName
	sup.Run()

	// D-135: повтор гейта после старта слушателей — веб-сервер уже слушает,
	// дети надзирателя запущены. Проверка до Listen видела пустой набор, и
	// белый список ничего не ограничивал.
	if code := portgate.Run(wl, logger); code != 0 {
		webSrv.Close()
		runner.stop()
		sup.Stop()
		return code
	}

	// T-20-04: воркер мастерской — очередь разбирается в живом ходе, а не только
	// в тестах: раз в минуту он берёт активный мир и отдаёт очередь планировщику.
	go (&workshopWorker{svc: svc, slot: workshopSlot, forgeSlot: workshopSlot, embedder: emb, logger: logger}).run(coreCtx)

	// T-01-13, шаг 4: по SIGTERM и SIGINT дети гасятся в обратном порядке.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	code, serveFailure := awaitCoreStop(cancelCore, sig, serveErr)
	if serveFailure != nil {
		fmt.Fprintf(os.Stderr, "tns65: web server: %v\n", serveFailure)
	}
	svc.StopTelegram()
	webSrv.Close()
	cancelCore()
	runner.stop()
	sup.Stop()
	return code
}

// awaitCoreStop ждёт сигнал остановки или неожиданную ошибку веб-сервера.
// Ошибка сервера гасит контекст ядра и даёт ненулевой код (D-103); сигнал —
// штатный нулевой код.
func awaitCoreStop(cancel context.CancelFunc, sig <-chan os.Signal, serveErr <-chan error) (int, error) {
	select {
	case <-sig:
		return 0, nil
	case err := <-serveErr:
		cancel()
		return 1, err
	}
}

// appendModelChildren добавляет детей по манифестам моделей, не дублируя
// совпадающие по имени дети из config.yaml (T-13-07, шаг 1).
func appendModelChildren(children, model []supervisor.Config) []supervisor.Config {
	for _, spec := range model {
		if childIn(children, spec.Name) {
			continue
		}
		children = append(children, spec)
	}
	return children
}

// childIn сообщает, что в списке уже есть ребёнок с таким именем.
func childIn(specs []supervisor.Config, name string) bool {
	for _, spec := range specs {
		if spec.Name == name {
			return true
		}
	}
	return false
}

// childRunner — надзиратель детей станции: основной плюс одиночные надзиратели
// для моделей, установленных после старта ядра (T-13-07, шаг 2). Смена модели
// идёт через SwitchModel: стоп → старт → health с откатом.
type childRunner struct {
	logger *journal.Logger
	main   *supervisor.Supervisor

	mu    sync.Mutex
	extra []*supervisor.Supervisor
}

// switchModel переключает ребёнка роли; если ребёнка ещё нет — поднимает его
// одиночным надзирателем, не перезапуская ядро. Проверка и создание идут под
// одной блокировкой (D-108): два одновременных переключения не поднимут двух
// надзирателей на одну роль.
func (r *childRunner) switchModel(spec supervisor.Config) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if supervisorHasChild(r.main, spec.Name) {
		return r.main.SwitchModel(spec.Name, spec.Args)
	}
	for _, extra := range r.extra {
		if supervisorHasChild(extra, spec.Name) {
			return extra.SwitchModel(spec.Name, spec.Args)
		}
	}
	extra := supervisor.New(r.logger, []supervisor.Config{spec})
	extra.Run()
	r.extra = append(r.extra, extra)
	return nil
}

// stopChildByName гасит одного ребёнка по имени (удаление модели, T-13-03):
// в основном надзирателе — StopChild; одиночный надзиратель — Stop целиком,
// он и есть этот ребёнок. Отсутствие ребёнка — no-op.
func (r *childRunner) stopChildByName(name string) error {
	if supervisorHasChild(r.main, name) {
		return r.main.StopChild(name)
	}
	r.mu.Lock()
	for i, extra := range r.extra {
		if supervisorHasChild(extra, name) {
			r.extra = append(r.extra[:i:i], r.extra[i+1:]...)
			r.mu.Unlock()
			extra.Stop()
			return nil
		}
	}
	r.mu.Unlock()
	return nil
}

// status — снимок детей основного и одиночных надзирателей.
func (r *childRunner) status() []supervisor.ChildStatus {
	out := r.main.Status()
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, extra := range r.extra {
		out = append(out, extra.Status()...)
	}
	return out
}

// stop гасит одиночные надзиратели в обратном порядке запуска.
func (r *childRunner) stop() {
	r.mu.Lock()
	extra := append([]*supervisor.Supervisor(nil), r.extra...)
	r.mu.Unlock()
	for i := len(extra) - 1; i >= 0; i-- {
		extra[i].Stop()
	}
}

// supervisorHasChild сообщает, есть ли у надзирателя ребёнок с таким именем.
func supervisorHasChild(s *supervisor.Supervisor, name string) bool {
	for _, st := range s.Status() {
		if st.Name == name {
			return true
		}
	}
	return false
}

func runLang(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("tns65 lang: missing command (list, build, rollback, pin)")
	}
	switch args[0] {
	case "list":
		if len(args) != 1 {
			return fmt.Errorf("tns65 lang list: no arguments expected")
		}
		return listPacks()
	case "build":
		return runLangBuild(args[1:])
	case "rollback":
		return runLangRollback(args[1:])
	case "pin":
		return runLangPin(args[1:])
	default:
		return fmt.Errorf("tns65 lang: unknown command %q", args[0])
	}
}

// langPackDir — каталог пакета по флагу --pack; пусто — пакет поставки у
// корня движка (D-125), корень не найден — от рабочего каталога.
func langPackDir(pack string) string {
	if pack != "" {
		return pack
	}
	root, err := enginepath.Root()
	if err != nil {
		root, _ = os.Getwd()
	}
	return langpack.Dir(root, langpack.DefaultLang)
}

// poolLines режет текст пула на строки без хвостовой пустой строки.
func poolLines(text string) []string {
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// runLangBuild — подкоманда lang build: собрать версию пакета из текстовых
// пулов (D-120). Слот перевода в CLI не подключён: сборка идёт passthrough и
// пишет об этом в журнал сборки.
func runLangBuild(args []string) error {
	fs := flag.NewFlagSet("lang build", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	pack := fs.String("pack", "", "каталог пакета")
	batch := fs.Int("batch", 0, "строк в одном вызове слота перевода")
	timeout := fs.Duration("timeout", 0, "срок сборки")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) == 0 {
		return fmt.Errorf("tns65 lang build: нужна версия MAJOR.MINOR.PATCH")
	}
	version := rest[0]
	if len(rest) == 1 {
		return fmt.Errorf("tns65 lang build: нужны файлы-пулы")
	}
	dir := langPackDir(*pack)
	pools := make([]langpack.Pool, 0, len(rest)-1)
	for _, name := range rest[1:] {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			return err
		}
		pools = append(pools, langpack.Pool{Name: name, Text: poolLines(string(b))})
	}
	opts := langpack.BuildOptions{BatchSize: *batch, Timeout: *timeout, Log: os.Stderr}
	if err := langpack.Build(context.Background(), dir, version, pools, opts); err != nil {
		return err
	}
	fmt.Printf("%s\n", version)
	return nil
}

// runLangRollback — подкоманда lang rollback: откат на предыдущую версию с
// проверкой её сумм (D-120).
func runLangRollback(args []string) error {
	fs := flag.NewFlagSet("lang rollback", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	pack := fs.String("pack", "", "каталог пакета")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if len(fs.Args()) != 0 {
		return fmt.Errorf("tns65 lang rollback: no arguments expected")
	}
	version, err := langpack.Rollback(langPackDir(*pack))
	if err != nil {
		return err
	}
	fmt.Printf("%s (current)\n", version)
	return nil
}

// runLangPin — подкоманда lang pin: пересчёт sha256-пинов манифеста через
// Manifest взамен bash-скрипта (D-124).
func runLangPin(args []string) error {
	fs := flag.NewFlagSet("lang pin", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	pack := fs.String("pack", "", "каталог пакета")
	check := fs.Bool("check", false, "только сверить пины, ничего не писать")
	if err := fs.Parse(args); err != nil {
		return err
	}
	changed, err := langpack.Pin(langPackDir(*pack), fs.Args(), *check)
	if err != nil {
		return err
	}
	if *check {
		for _, name := range changed {
			fmt.Printf("мимо   %s\n", name)
		}
		if len(changed) > 0 {
			return fmt.Errorf("tns65 lang pin: пины не совпадают: %d", len(changed))
		}
		fmt.Println("ok")
		return nil
	}
	for _, name := range changed {
		fmt.Printf("пин    %s\n", name)
	}
	return nil
}

// listPacks печатает пакеты, версии и текущую (T-01-08, шаг 5).
func listPacks() error {
	root, err := enginepath.Root()
	if err != nil {
		root, _ = os.Getwd()
	}
	items, err := langpack.List(filepath.Join(root, "packs"))
	if err != nil {
		return err
	}
	for _, it := range items {
		if it.Current {
			fmt.Printf("%s %s (current)\n", it.ID, it.Version)
		} else {
			fmt.Printf("%s %s\n", it.ID, it.Version)
		}
	}
	return nil
}

func runWorld(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("tns65 world: missing command (birth, list)")
	}
	switch args[0] {
	case "birth":
		return runWorldBirth(args[1:])
	case "list":
		if len(args) != 1 {
			return fmt.Errorf("tns65 world list: no arguments expected")
		}
		return runWorldList()
	default:
		return fmt.Errorf("tns65 world: unknown command %q", args[0])
	}
}

// runWorldList — подкоманда world list: таблица «слаг — заголовок — дата», по
// строке на готовый мир (T-02-10).
func runWorldList() error {
	worlds, err := birth.List("")
	if err != nil {
		return err
	}
	for _, w := range worlds {
		fmt.Printf("%s — %s — %s\n", w.Slug, w.Title, w.BirthDate.Format("2006-01-02"))
	}
	return nil
}

// sharedLiteraryPath — общая литературная база инстанса (МК-6): одна на все
// миры, слаг в пути не участвует.
func sharedLiteraryPath(worldsRoot string) string {
	return filepath.Join(worldsRoot, "literary.db")
}

// runNamePool — команды общего пула имён героев книг (МК-5): backfill pool_names
// в общей литературной базе инстанса.
func runNamePool(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("tns65 namepool: missing command (fill)")
	}
	switch args[0] {
	case "fill":
		return runNamePoolFill(args[1:])
	default:
		return fmt.Errorf("tns65 namepool: unknown command %q", args[0])
	}
}

// runNamePoolFill — подкоманда namepool fill --world <слаг>: сбор имён всех книг
// инстанса в pool_names (МК-5). Печатает число имён в пуле. Литературная база
// общая на инстанс (МК-6), --world остаётся для совместимости вызовов.
func runNamePoolFill(args []string) error {
	fs := flag.NewFlagSet("namepool fill", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	slug := fs.String("world", "", "слаг мира")
	root := fs.String("root", "", "корень миров (по умолчанию world_db)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("tns65 namepool fill: unexpected argument %q", fs.Arg(0))
	}
	if *slug == "" {
		return fmt.Errorf("tns65 namepool fill: флаг --world обязателен")
	}

	worldsRoot := *root
	if worldsRoot == "" {
		worldsRoot = db.WorldsRoot
	}
	lit, err := db.OpenWriterAs(sharedLiteraryPath(worldsRoot), db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		return fmt.Errorf("tns65 namepool fill: %w", err)
	}
	defer func() { _ = lit.Close() }()

	// Мир, рождённый до 0009, получает таблицу пула без перерождения (IMP-13).
	if err := lit.EnsureMigrated(); err != nil {
		return fmt.Errorf("tns65 namepool fill: %w", err)
	}
	n, err := namepool.Fill(lit)
	if err != nil {
		return fmt.Errorf("tns65 namepool fill: %w", err)
	}
	fmt.Printf("пул имён: %d\n", n)
	return nil
}

// runBook — команды книги (IMP-6): пере-экспорт опубликованных глав в ready/.
func runBook(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("tns65 book: missing command (export)")
	}
	switch args[0] {
	case "export":
		return runBookExport(args[1:])
	default:
		return fmt.Errorf("tns65 book: unknown command %q", args[0])
	}
}

// runBookExport — подкоманда book export --world <слаг>: полный пере-экспорт
// опубликованных глав мира в ready/ (backfill, IMP-6). Печатает путь каждого
// записанного файла.
func runBookExport(args []string) error {
	fs := flag.NewFlagSet("book export", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	slug := fs.String("world", "", "слаг мира")
	root := fs.String("root", "", "корень миров (по умолчанию world_db)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("tns65 book export: unexpected argument %q", fs.Arg(0))
	}
	if *slug == "" {
		return fmt.Errorf("tns65 book export: флаг --world обязателен")
	}

	worldsRoot := *root
	if worldsRoot == "" {
		worldsRoot = db.WorldsRoot
	}
	path := db.WorldDBPath(worldsRoot, *slug)
	h, err := db.OpenReaderAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		return fmt.Errorf("tns65 book export: %w", err)
	}
	defer func() { _ = h.Close() }()

	paths, err := book.ExportReadyAll(h, worldsRoot)
	if err != nil {
		return fmt.Errorf("tns65 book export: %w", err)
	}
	for _, p := range paths {
		fmt.Println(p)
	}
	return nil
}

// runWorldBirth — подкоманда world birth --ancketa <файл>: рождение мира по
// анкете без интерфейса (T-02-03). Код выхода: 2 — невалидная анкета,
// 6 — слаг уже существует.
func runWorldBirth(args []string) error {
	fs := flag.NewFlagSet("world birth", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	ancketaPath := fs.String("ancketa", "", "путь к файлу анкеты (JSON)")
	hooks := addE2EBirthFlags(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *ancketaPath == "" {
		return fmt.Errorf("tns65 world birth: флаг --ancketa обязателен")
	}

	data, err := os.ReadFile(*ancketaPath)
	if err != nil {
		return fmt.Errorf("tns65 world birth: %w", err)
	}
	var a birth.Ancketa
	if err := json.Unmarshal(data, &a); err != nil {
		return fmt.Errorf("tns65 world birth: чтение анкеты: %w", err)
	}

	cfg := birth.DefaultConfig(nil, nil)
	if hooks != nil {
		cfg = hooks.config()
	}
	// Глубокая разведка при рождении (DEC-4, B-14.4) — маршрутом режима походов
	// анкеты (D-141); выключена флагом или без ключа — nil (D-009).
	if scout := paganel.LoadRoutedScout("config.yaml", "providers.toml", "settings.toml",
		models.DefaultCallJournalPath, nil); scout != nil {
		cfg.Scout = scout.BirthScout(paganel.TravelMode(a.TravelMode))
	}
	// Лемматизатор синопсиса (шаг 2) — клиент языкового пакета по умолчанию:
	// леммы участвуют в подборе якоря. Пакета нет — nil, якорь по косинусу.
	cfg.Lemmatizer = webapi.DefaultPackLemmatizer(cfg.Logger)
	res, err := birth.Birth(&a, cfg)
	if err != nil {
		return err
	}
	if hooks != nil {
		hooks.finish(os.Stdout)
	}
	fmt.Printf("мир %q создан: %s\n", res.Slug, res.Dir)
	return nil
}

// runTunnel — подкоманда tunnel (T-08-03): читает и проверяет конфигурацию
// исходящего туннеля cloudflared. Без флага --run печатает команду запуска; с
// флагом --run запускает scripts/tunnel.sh, пробрасывая stdout/stderr и
// пересылая SIGINT/SIGTERM дочернему cloudflared. Внешний слушающий адрес
// отвергается (F-04.3).
func runTunnel(args []string) error {
	fs := flag.NewFlagSet("tunnel", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	run := fs.Bool("run", false, "запустить scripts/tunnel.sh")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("tns65 tunnel: unexpected argument %q", fs.Arg(0))
	}

	cfg, err := webapi.LoadBotConfig("config.yaml", "settings.toml")
	if err != nil {
		return fmt.Errorf("tns65 tunnel: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("tns65 tunnel: %w", err)
	}

	if *run {
		return runTunnelScript()
	}

	logger, err := journal.New("state/journal/engine.log")
	if err != nil {
		return err
	}
	webapi.LogTunnelConnect(logger, cfg)
	if cfg.TelegramToken != "" && cfg.TelegramChatID != "" {
		webapi.LogTelegramConnect(logger, cfg)
	}
	fmt.Printf("tunnel: edge=%s local=%s\n", cfg.Edge, cfg.Local)
	if cfg.TelegramToken != "" && cfg.TelegramChatID != "" {
		fmt.Printf("telegram: chat_id=%s mode=long_poll\n", cfg.TelegramChatID)
	} else {
		fmt.Printf("telegram: not configured\n")
	}
	fmt.Printf("run: scripts/tunnel.sh\n")
	return nil
}

// runTunnelScript запускает scripts/tunnel.sh через os/exec: stdout/stderr
// пробрасываются в терминал, SIGINT/SIGTERM пересылаются дочернему процессу
// (после exec это cloudflared). Возврат по завершении скрипта или по сигналу.
func runTunnelScript() error {
	cmd := exec.Command("scripts/tunnel.sh")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("tns65 tunnel: start scripts/tunnel.sh: %w", err)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sig)

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("tns65 tunnel: scripts/tunnel.sh: %w", err)
		}
		return nil
	case s := <-sig:
		_ = cmd.Process.Signal(s)
		<-done //nolint:errcheck // при остановке по сигналу ненулевой код выхода ожидаем
		return nil
	}
}

// runSwarm — операторская точка запуска однозадачных задач роя (T-01-15,
// T-05-02, D-107): tns65 swarm <task> зовётся только из CLI. Отдельный
// бинарник для задач не заводится — задача выполняется тем же бинарником tns65
// перезапуском со скрытой подкомандой swarm-task; ядро сверяет версию по
// рукопожатию (swarm.Launch).
func runSwarm(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("tns65 swarm: missing task (forge-card, deepread)")
	}
	switch args[0] {
	case "forge-card":
		return launchSwarmTask("forge-card", args[1:])
	case "deepread":
		return launchSwarmTask("deepread", args[1:])
	default:
		return fmt.Errorf("tns65 swarm: unknown task %q", args[0])
	}
}

// swarmLogPath — журнал роя: дочерние задачи пишут сюда, а не в журнал ядра
// (D-104). Два процесса на одном engine.log режут строки друг друга при
// ротации, а отказы ребёнка теряются.
const swarmLogPath = "state/journal/swarm.log"

// launchSwarmTask запускает однозадачный прогон роя: аргументы задачи —
// литературная база мира и payload заказа; имя задачи задаёт подкоманду
// swarm-task.
func launchSwarmTask(name string, args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("tns65 swarm %s: expected <literary_db> <payload_json>", name)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	logger, err := journal.New(swarmLogPath)
	if err != nil {
		return err
	}
	res, err := swarm.Launch(logger, swarm.Spec{
		Name: name,
		Cmd:  exe,
		Args: []string{"swarm-task", name, args[0], args[1]},
	}, version.Version)
	if err != nil {
		return err
	}
	fmt.Print(string(res.Output))
	return nil
}

// wireRingHook подключает триггеры колец Паганеля к коммиту хода (T-26-01),
// только когда ковка собрана. Без слота хук снимается: очередь rings не растёт
// без потребителя, причина видна событием журнала (D-105).
func wireRingHook(logger *journal.Logger, slot workshop.Slot) bool {
	if slot == nil {
		turn.SetRingQueueHook(nil)
		if logger != nil {
			_ = logger.Event("paganel", "paganel.ring_unwired",
				journal.Field{Key: "error", Value: "forge slot not wired"})
		}
		return false
	}
	turn.SetRingQueueHook(func(h *db.Handle, heroPlaceID int64) error {
		cfg, err := paganel.LoadPaganelConfig("config.yaml")
		if err != nil {
			return err
		}
		return paganel.QueueRingTriggers(h, cfg, heroPlaceID)
	})
	return true
}

// wireWorkshopSlot подключает слот мастерской по маршрутам источников и
// литературной обработки главы (Э3, Э4): разбор и варка книги-источника идут
// списком провайдеров route_sources, правка главы, дайджест и стилизация —
// списком route_editor; один кусок — одной моделью за один запрос. Маршруты,
// ключи и модели читаются здесь один раз, на старте процесса. Конфиг не
// прочитался — слот не подключён, ковка идёт существующей деградацией, а отказ
// виден событием slot.wiring_fail. Собранный слот возвращается вызывающему: его
// же получает планировщик мастерской (T-20-04). Возврат — обёртка-счётчик
// (T-22-04): задача роя отдаёт её данные в карточку MCP, ядру нужен только слот.
func wireWorkshopSlot(logger *journal.Logger) *workshop.SlotRecorder {
	wireLLMParams()
	wireBookSettings()
	cfg, err := providerroute.LoadSettings("config.yaml", "settings.toml")
	if err != nil {
		if logger != nil {
			_ = logger.Event("workshop", journal.EventSlotWiring,
				journal.Field{Key: "role", Value: "forge-book"},
				journal.Field{Key: "error", Value: err.Error()})
		}
		return nil
	}
	router := providerroute.NewRouter(cfg, providercfg.Load("providers.toml"), logger)
	recorder := workshop.NewSlotRecorder(workshop.NewRoutedWorkshopSlot(router.Slot(providerroute.TaskSources)).
		RouteRoles(router.Slot(providerroute.TaskEditor), workshop.EditorRoles()...))
	workshop.SetSlot(recorder)
	return recorder
}

// slotErrorStats отдаёт счётчики слота; слот не подключён — нули.
func slotErrorStats(r *workshop.SlotRecorder) workshop.SlotStats {
	if r == nil {
		return workshop.SlotStats{}
	}
	return r.Stats()
}

// workshopWorkerTick — шаг воркера мастерской (T-20-04): раз в минуту очередь
// перечитывается, допустимые по простою заказы исполняются по одному.
const workshopWorkerTick = time.Minute

// workshopWorker — живой разбор очереди мастерской (T-20-04). Мир и его хэндлы
// открываются на первом тике и меняются при смене активного мира; планировщик
// держит простой мира, чат сообщает ему активность игрока (webapi).
type workshopWorker struct {
	svc  *webapi.Service
	slot workshop.Slot
	// forgeSlot — слот ковки кольца Паганеля (T-26-01): интерфейс совпадает со
	// слотом мастерской; nil — ковка не подключена (e2e-сборка без слота).
	forgeSlot paganel.Slot
	embedder  models.Embedder
	logger    *journal.Logger
	// ringWarned — событие о несобранной ковке пишется один раз: иначе тик
	// каждую минуту засорял бы журнал (D-105).
	ringWarned bool

	slug  string
	world *db.Handle
	lit   *db.Handle
	forge *db.Handle
	sched *workshop.Scheduler
}

// run гоняет тикер воркера до отмены контекста (SIGTERM ядра).
func (w *workshopWorker) run(ctx context.Context) {
	defer w.closeWorld()
	ticker := time.NewTicker(workshopWorkerTick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.tick(ctx)
		}
	}
}

// tick — один прогон: активный мир не выбран или не открылся — пропуск, воркер
// остаётся жив. Простой и состояние главы перечитываются каждый тик: они
// задают ночное и тяжёлое окна (D-095).
func (w *workshopWorker) tick(ctx context.Context) {
	slug := strings.TrimSpace(readActiveWorldSlug())
	if slug == "" {
		return
	}
	if slug != w.slug {
		if err := w.openWorld(slug); err != nil {
			w.event("workshop.worker_open", err)
			return
		}
	}
	closed := chapterClosed(w.world)
	idle := w.sched.Idle()
	night := workshop.NightWindow(idle, closed)
	heavy := workshop.HeavyWindow(idle, closed)
	// План ковки по релевантности пути (T-21-12): до разбора очереди воркер
	// снимает заготовки вне окна плана, сверх суточной нормы и дальние при
	// занятой очереди — исполняется только релевантное текущему пути. Сбой не
	// валит воркер.
	if _, err := workshop.ApplyForgePlan(w.world, night, time.Now()); err != nil {
		w.event("workshop.worker_forge_plan", err)
	}
	if err := w.sched.Run(ctx, closed); err != nil {
		w.event("workshop.worker_run", err)
	}
	// Уборка закрытых строк очереди (D-096): done/failed старше срока хранения
	// удаляются, живые и снятые остаются. Сбой не валит воркер.
	if err := w.sched.Prune(ctx); err != nil {
		w.event("workshop.worker_prune", err)
	}
	// Заявка книги (D-021): после трёх сессий воркер ставит предложение заявки
	// ночной ковкой; повторный тик возвращает действующую или ждущую решения
	// заявку, не порождая новую. Сбой не валит воркер.
	if w.slot != nil && w.embedder != nil {
		if _, err := book.ProposeClaim(ctx, w.world, w.slot, w.embedder); err != nil && !errors.Is(err, book.ErrClaimTooFewSessions) {
			w.event("workshop.worker_claim", err)
		}
	}
	// Доковка персонажей пачки в тяжёлом окне (T-21-10): по реестру арок
	// воркер ставит заказ complement, если под арку нет карточки. Сбой чтения
	// реестра не валит воркер.
	if err := ensureComplementDemand(w.world, heavy); err != nil {
		w.event("workshop.worker_complement", err)
	}
	// Ночное окно — заказ Пифии за прошедший день книги (T-21-06, D-195);
	// повтор тика в тот же день заказ не дублирует. Сбой постановки не валит воркер.
	if _, err := workshop.EnsurePythiaDemand(w.world, night); err != nil {
		w.event("workshop.worker_pythia", err)
	}
	// Рост карты (T-26-01, D-001): один шаг ковки кольца за тик — очередь
	// rings переходит queued → running → done между ходами; модельный вызов не
	// держит тик сверх одного шага. Сбой шага не валит воркер.
	if err := w.ringStep(); err != nil {
		w.event("workshop.worker_ring", err)
	}
	// Спрос на справочник эпохи и фоновую стилизацию (D-071): заказы ставятся
	// один раз на мир, повтор тика дублей не создаёт. Сбой не валит воркер.
	if _, err := workshop.EnsureEpochDemand(w.world); err != nil {
		w.event("workshop.worker_epoch", err)
	}
	if _, err := workshop.EnsureStyleDemand(w.world); err != nil {
		w.event("workshop.worker_style", err)
	}
}

// ringStep — постановка заказа ковки кольца Паганеля (T-26-01, D-195):
// готовое к ковке кольцо ставится в очередь мастерской заказом KindRing, шаг
// ковки исполняет зарегистрированный обработчик. Слот, мир или хэндл forge не
// подключены — шаг пропускается; несобранная ковка видна событием (D-105).
func (w *workshopWorker) ringStep() error {
	if w.forgeSlot == nil {
		w.warnRingUnwired()
		return nil
	}
	if w.world == nil || w.forge == nil {
		return nil
	}
	if _, ok, err := paganel.NextQueuedRing(w.world); err != nil || !ok {
		return err
	}
	_, err := workshop.EnsureRingOrder(w.world)
	return err
}

// runRingOrder — исполнитель заказа ring в мастерской (D-195): один шаг ковки
// кольца Паганеля между ходами (T-26-01, D-001): queued → running → Forge →
// Promote → счётчики → done. Сбой шага возвращает кольцо в очередь, чтобы отказ
// модели не застревал на одном кольце; чекпойнт — id скованного кольца.
func runRingOrder(_ context.Context, deps workshop.RunnerDeps, _ *workshop.Order) (string, error) {
	if deps.World == nil || deps.Forge == nil || deps.Slot == nil {
		return "", errors.New("workshop: заказ ring без мира, forge и слота мастерской")
	}
	ring, ok, err := paganel.NextQueuedRing(deps.World)
	if err != nil || !ok {
		return "", err
	}
	if _, err := paganel.StartRing(deps.World, ring.ID); err != nil {
		return "", err
	}
	fr := paganel.NewForgeRing(deps.Forge, deps.Slot, nil)
	forged, err := fr.Forge()
	if err != nil {
		_, _ = paganel.RequeueRing(deps.World, ring.ID)
		return "", err
	}
	if _, err := fr.Promote(); err != nil {
		_, _ = paganel.RequeueRing(deps.World, ring.ID)
		return "", err
	}
	if _, err := paganel.UpdateRingCounters(deps.World, ring.ID, paganel.RingCounters{
		Places: int64(len(forged.Places)),
		Paths:  int64(len(forged.Paths)),
	}); err != nil {
		_, _ = paganel.RequeueRing(deps.World, ring.ID)
		return "", err
	}
	if _, err := paganel.FinishRing(deps.World, ring.ID, 1.0); err != nil {
		return "", err
	}
	return strconv.FormatInt(ring.ID, 10), nil
}

// warnRingUnwired пишет одно событие о пропущенном шаге кольца: ковка не
// подключена, очередь колец потребителя не получит (D-105).
func (w *workshopWorker) warnRingUnwired() {
	if w.ringWarned {
		return
	}
	w.ringWarned = true
	if w.logger != nil {
		_ = w.logger.Event("workshop", "workshop.ring_unwired",
			journal.Field{Key: "error", Value: "forge slot not wired"})
	}
}

// ensureComplementDemand ставит заказы доукомплектации пачки по реестру арок
// (T-21-10): реестр читается из файла пакета, тяжёлое окно решает, идёт ли
// доковка.
func ensureComplementDemand(world *db.Handle, heavy bool) error {
	arcs, err := workshop.LoadArcs()
	if err != nil {
		return err
	}
	_, err = workshop.EnsureComplementDemand(world, arcs, heavy)
	return err
}

// openWorld открывает оперативную и литературную базы активного мира и собирает
// планировщик с конвейером оседания (T-05-16) на слоте мастерской. Хэндлы
// прежнего мира закрываются: смена мира не оставляет открытых баз.
func (w *workshopWorker) openWorld(slug string) error {
	w.closeWorld()
	world, err := db.OpenWriterAs(db.WorldDBPath(db.WorldsRoot, slug),
		db.DBWorld, db.WriterCore, w.logger)
	if err != nil {
		return err
	}
	lit, err := db.OpenWriterAs(sharedLiteraryPath(db.WorldsRoot),
		db.DBLiterary, db.WriterSediment, w.logger)
	if err != nil {
		_ = world.Close()
		return err
	}
	// Хэндл forge пишет world_meta (D-09.7): заказы рождения кладут ответ
	// analysis/forge_plan ключами world_meta (T-22-14).
	forge, err := db.OpenWriterAs(db.WorldDBPath(db.WorldsRoot, slug),
		db.DBWorld, db.WriterForge, w.logger)
	if err != nil {
		_ = world.Close()
		_ = lit.Close()
		return err
	}
	// nil-часы планировщика — системные (workshop.realPauseClock); эмбеддер —
	// клиент T-20-01, без него оседание деградирует, заказ закрывается отказом.
	sched := workshop.NewScheduler(world, nil, w.slot, w.logger)
	// Пауза набегает от последней активности мира, а не от запуска ядра
	// (T-21-05): до первой реплики игрока простой уже соответствует прошлому.
	sched.SetLastActive(w.lastWorldActive(slug, world))
	// Заказ edit ведёт book.RunEditOrder: редактура, затем гейт публикации
	// (T-26-08). Эмбеддер нужен публикации — без него заказ закрывается без неё.
	runners := workshop.NewOrderRunners()
	runners[workshop.KindWakeup] = book.RunWakeupOrder
	runners[workshop.KindEdit] = book.RunEditOrder
	runners[workshop.KindRing] = runRingOrder
	sched.SetOrderRunners(runners, workshop.RunnerDeps{
		World: world, Literary: lit, Forge: forge, Slot: w.slot,
		Embedder: w.embedder,
		// Анализ после исполнителя доходит до профиля и банка (D-008):
		// разбор нужен хуку только ошибкой, Analysis отбрасывается.
		StoreAnalysis: func(world, forge *db.Handle, raw string) error {
			_, err := birth.StoreAnalysis(world, forge, raw)
			return err
		},
	})
	// Префильтр Паганеля отсеивает сцены вне географии мира (D-149); отказ
	// сборки не валит конвейер — остаётся пропуск по умолчанию.
	prefilter, err := buildWorldPrefilter(world)
	if err != nil {
		w.event("sediment_prefilter", err)
	}
	pipeline := sediment.NewPipeline(w.embedder, w.slot, packCensor{lang: worldLang(world)}, w.logger, prefilter)
	wireSedimentSettings(pipeline)
	sched.SetSedimentRunner(workshop.NewSedimentRunner(lit, pipeline))

	w.slug, w.world, w.lit, w.forge, w.sched = slug, world, lit, forge, sched
	w.svc.SetScheduler(sched)
	return nil
}

// closeWorld закрывает хэндлы мира и отвязывает планировщик от чата.
func (w *workshopWorker) closeWorld() {
	if w.world != nil {
		_ = w.world.Close()
	}
	if w.lit != nil {
		_ = w.lit.Close()
	}
	if w.forge != nil {
		_ = w.forge.Close()
	}
	w.slug, w.world, w.lit, w.forge, w.sched = "", nil, nil, nil, nil
	w.svc.SetScheduler(nil)
}

// event пишет отказ воркера в журнал станка; отказ не валит ядро.
func (w *workshopWorker) event(event string, err error) {
	if w.logger == nil {
		return
	}
	_ = w.logger.Event("workshop", event, journal.Field{Key: "error", Value: err.Error()})
}

// lastWorldActive возвращает момент последней активности мира для таймера паузы
// (T-21-05): последняя реплика игрока, известная чату этого процесса, иначе старт
// последней сессии мира — у turns колонки created_at нет, а сессия заводится на
// каждый заход игрока. Нулевое время — активности нет, отсчёт от текущего момента.
func (w *workshopWorker) lastWorldActive(slug string, world *db.Handle) time.Time {
	if at := webapi.ChatLastActive(w.svc, slug); !at.IsZero() {
		return at
	}
	var raw string
	if err := world.QueryRow(
		`SELECT started_at FROM sessions ORDER BY started_at DESC, id DESC LIMIT 1`).Scan(&raw); err != nil {
		return time.Time{}
	}
	at, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}
	}
	return at
}

// chapterClosed сообщает, что открытой главы у мира нет: только тогда молчание
// дольше 8 часов открывает ночное окно (T-05-01, шаг 2). Сбой чтения — глава
// считается открытой.
func chapterClosed(world *db.Handle) bool {
	var open int
	if err := world.QueryRow(`SELECT COUNT(*) FROM book_chapters WHERE status = ?`,
		string(book.StatusOpen)).Scan(&open); err != nil {
		return false
	}
	return open == 0
}

// worldLang читает язык мира из world_meta.lang (T-02-03); нет записи — пакет ru.
func worldLang(world *db.Handle) string {
	var raw string
	if err := world.QueryRow(`SELECT value FROM world_meta WHERE "key" = 'lang'`).Scan(&raw); err != nil {
		return "ru"
	}
	var lang string
	if err := json.Unmarshal([]byte(raw), &lang); err != nil || lang == "" {
		return "ru"
	}
	return lang
}

// packDir — каталог языкового пакета языка мира (D-102): корень движка не
// найден — пакет ищется от рабочего каталога, как прежде.
func packDir(lang string) string {
	root, err := enginepath.Root()
	if err != nil {
		root, _ = os.Getwd()
	}
	return langpack.Dir(root, lang)
}

// activeWorldLang — язык активного мира (state/active_world) для выбора
// языкового пакета (D-102): мира нет или запись не читается — пакет поставки.
func activeWorldLang() string {
	slug := strings.TrimSpace(readActiveWorldSlug())
	if slug == "" {
		return langpack.DefaultLang
	}
	world, err := db.OpenReaderAs(db.WorldDBPath(db.WorldsRoot, slug),
		db.DBWorld, db.WriterCore, nil)
	if err != nil {
		return langpack.DefaultLang
	}
	defer world.Close()
	return worldLang(world)
}

// packCensor — Цензор оседания по словарю пакета языка мира (T-04-11): чекер
// пакета кэшируется на процесс, отказ сборки — отказ ступени.
type packCensor struct{ lang string }

func (c packCensor) Check(text string) (bool, []string) { return censor.Check(text, c.lang) }

// wireBookSettings подключает секции книги (D-026): таймер пробуждения и порог
// разбора читаются из config.yaml один раз при старте, битый файл оставляет
// дефолты. Загрузчик пишет действующие значения пакета book.
func wireBookSettings() {
	if cfg, err := book.LoadWakeConfig("config.yaml"); err == nil {
		book.SetWakeConfig(cfg)
	}
	if cfg, err := book.LoadDeepReadConfig("config.yaml"); err == nil {
		book.SetDeepReadConfig(cfg)
	}
}

// buildWorldPrefilter строит префильтр Паганеля по географии мира (D-149).
// nil-ошибка и непустой префильтр — ступень подключена; ошибка оставляет
// конвейеру пропуск по умолчанию.
func buildWorldPrefilter(world *db.Handle) (sediment.Prefilter, error) {
	pf, err := paganel.NewPrefilter(world)
	if err != nil {
		return nil, err
	}
	return pf, nil
}

// wireSedimentSettings подключает секцию sediment конфигурации (D-150): порог
// дедупа читается один раз при сборке мира, битый файл оставляет умолчание.
func wireSedimentSettings(p *sediment.Pipeline) {
	if cfg, err := sediment.LoadDedupConfig("config.yaml"); err == nil {
		p.Dedup = cfg
	}
}

// wireLLMParams передаёт слою параметров генерации станковые значения
// (config.yaml llm:) и состав ролей активного мира (state/active_world), чтобы
// тело запроса модели несло temperature/max_tokens/top_p/top_k/reasoning.
// Нет активного мира — остаются станковые значения.
func wireLLMParams() {
	// Промпты языкового пакета языка активного мира: файл читается при старте,
	// правка packs/<lang>/prompts.json доезжает до запроса модели без пересборки
	// движка. Файла нет — работают дефолты Go.
	_ = prompts.Load(packDir(activeWorldLang()))
	llmparams.SetConfig(llmparams.LoadSettings("config.yaml"))
	slug := strings.TrimSpace(readActiveWorldSlug())
	if slug == "" {
		return
	}
	path := db.WorldDBPath(db.WorldsRoot, slug)
	if roles, err := llmparams.LoadRoleConfigs(path); err == nil {
		llmparams.SetRoleConfigs(roles)
	}
}

// readActiveWorldSlug читает выбор игрока, записанный webapi (state/active_world);
// пусто — мир не выбран.
func readActiveWorldSlug() string {
	data, err := os.ReadFile(filepath.Join("state", "active_world"))
	if err != nil {
		return ""
	}
	return string(data)
}

// defaultSwarmTaskTimeout — общий бюджет задачи роя, когда swarm.task_timeout
// не задан: зависший вызов не держит прогон дольше четырёх часов (D-109).
const defaultSwarmTaskTimeout = 4 * time.Hour

// swarmTaskContext — контекст задачи роя с общим дедлайном из настроек задачи
// (config.yaml, секция swarm: task_timeout). Ключа нет — дефолт; 0 — без
// общего дедлайна (D-109).
func swarmTaskContext(parent context.Context) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	d := loadSwarmTaskTimeout("config.yaml")
	if d == 0 {
		return context.WithCancel(parent)
	}
	return context.WithTimeout(parent, d)
}

// loadSwarmTaskTimeout читает swarm.task_timeout; отсутствие секции или ключа
// и неразбираемое значение оставляют дефолт — настройка задачи не валит запуск.
func loadSwarmTaskTimeout(path string) time.Duration {
	sec, err := configyaml.Load(path, "swarm")
	if err != nil {
		return defaultSwarmTaskTimeout
	}
	raw := sec.Field("task_timeout")
	if raw == "" {
		return defaultSwarmTaskTimeout
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 {
		return defaultSwarmTaskTimeout
	}
	return d
}

// runSwarmTask — скрытая точка входа однозадачной задачи роя: первой строкой
// stdout печатает рукопожатие, затем выполняет работу и печатает результат.
// forge-card, deepread получают три аргумента (задача, литературная база,
// payload); forge-book — два (задача, payload), базы открывает сам по слагу мира.
func runSwarmTask(args []string) int {
	hs, _ := json.Marshal(swarm.Handshake{Version: version.Version})
	fmt.Println(string(hs))
	switch {
	case len(args) == 3 && args[0] == "forge-card":
		return runForgeCardTask(args[1], args[2])
	case len(args) == 3 && args[0] == "deepread":
		return runDeepreadTask(args[1], args[2])
	case len(args) == 2 && args[0] == "forge-book":
		return runForgeBookTask(args[1])
	default:
		return 2
	}
}

// runForgeCardTask выполняет задачу ковки карточки роя (T-05-02): литературная
// база мира и payload заказа complement.
func runForgeCardTask(literaryPath, payloadJSON string) int {
	_ = prompts.Load(packDir(activeWorldLang()))
	literary, err := db.OpenWriterAs(literaryPath, db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer literary.Close()

	var payload workshop.ComplementPayload
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	// D-109: задача получает общий бюджет времени из настроек задачи.
	ctx, cancel := swarmTaskContext(context.Background())
	defer cancel()
	card, err := workshop.RunForgeCard(ctx, literary, payload)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Print(card)
	return 0
}

// runForgeBookTask выполняет задачу ковки книги (P11 §5.6): открывает базы мира
// по слагу, загружает реестр семей и куёт книгу с прогрессом во вкладку MCP.
func runForgeBookTask(payloadJSON string) int {
	var payload workshop.ForgeBookPayload
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	slug := payload.WorldSlug
	if slug == "" {
		fmt.Fprintln(os.Stderr, "tns65 forge-book: world slug required")
		return 1
	}

	world, err := db.OpenWriterAs(
		db.WorldDBPath(db.WorldsRoot, slug), db.DBWorld, db.WriterCore, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer world.Close()

	lit, err := db.OpenWriterAs(
		sharedLiteraryPath(db.WorldsRoot), db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer lit.Close()

	// IMP-13: ребёнок-форжер доносит миграции схемы до баз мира до работы —
	// существующий мир получает таблицы новых волн без перерождения.
	if err := world.EnsureMigrated(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := lit.EnsureMigrated(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	// D-104: ребёнок пишет в журнал роя, а не в журнал ядра — engine.log
	// остаётся с одним писателем (ядро). Журнал открывается до проверок
	// реестра — отказ ребёнка не теряется.
	forgeLogger, _ := journal.New(swarmLogPath)

	// D-172: порча реестра семей не выключает композицию молча — ковка книги
	// отказывает явным сообщением, а не куёт без семей.
	fams, err := structural.LoadFamilies(filepath.Join(db.BaseRoot, "archetypes.json"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "tns65 forge-book: реестр семей: %v\n", err)
		return 1
	}

	// Э3: ковка чанков книги идёт по маршруту sources этого процесса —
	// отдельный запуск роя собирает слот сам, слот ядра сюда не переходит.
	recorder := wireWorkshopSlot(forgeLogger)
	// T-20-03: ребёнок ковки поднимает клиент эмбеддингов сам — векторы чанков
	// (writeBankVector) и векторный счёт смыслов разбора живут в этом процессе.
	emb, err := llmparams.EmbedClient(llmparams.LoadSettings("config.yaml"), forgeLogger)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	workshop.SetEmbedder(emb)

	name := filepath.Base(payload.InputPath)
	_ = webapi.SetForgeProgress(db.WorldsRoot, nil, slug, name, 0)
	// T-22-04: счётчики слота пишутся в карточку книги на каждом шаге — отказ
	// модели виден на месте, а не только в журнале станка.
	reportSlot := func() {
		if err := webapi.SetForgeSlotStats(db.WorldsRoot, nil, slug, name, slotErrorStats(recorder)); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	reportSlot()

	// D-109: ковка книги идёт под общим бюджетом времени задачи из настроек
	// задачи; зависший вызов отпускает прогон по дедлайну.
	ctx, cancel := swarmTaskContext(context.Background())
	defer cancel()
	_, err = workshop.RunForgeBook(ctx, world, lit, payload.InputPath, workshop.ForgeBookOptions{
		Families: fams,
		Deepread: true,
		// D-063: фаза ковки пишется в карточку книги на каждом шаге, иначе
		// дашборд не показывает, на каком этапе стоит книга.
		Stage: func(phase string) { _ = webapi.SetForgeStage(db.WorldsRoot, nil, slug, name, phase) },
		Progress: func(done, total int) {
			p := 0.0
			if total > 0 {
				p = float64(done) / float64(total)
			}
			if err := webapi.SetForgeProgress(db.WorldsRoot, nil, slug, name, p); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
			reportSlot()
		},
	})
	reportSlot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("done")
	return 0
}

// runDeepreadTask выполняет задачу роя deepread (T-14-13): по ключу пересчёта
// прогоняет разбор книги — литературная база приходит аргументом, оперативная
// открывается по слагу мира; чанки режет разбор входа ковки. Сводка прогона
// пишется в forge_log kind='deepread'.
func runDeepreadTask(literaryPath, payloadJSON string) int {
	var payload deepread.Payload
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	// Слаг мира приходит в payload: общая литературная база инстанса (МК-6) пути
	// мира не содержит, угадать его по каталогу базы нельзя.
	slug := payload.WorldSlug
	if slug == "" {
		fmt.Fprintln(os.Stderr, "tns65 deepread: world slug required")
		return 1
	}
	world, err := db.OpenWriterAs(
		db.WorldDBPath(db.WorldsRoot, slug), db.DBWorld, db.WriterCore, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer world.Close()

	lit, err := db.OpenWriterAs(literaryPath, db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer lit.Close()

	parsed, err := workshop.ParseBookInput(payload.InputPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	bookID := payload.BookID
	if bookID <= 0 {
		name := parsed.Meta.Title
		if name == "" {
			name = filepath.Base(payload.InputPath)
		}
		bookID, err = workshop.EnsureBook(lit, name)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}

	chunks := make([]deepread.RunChunk, len(parsed.Chunks))
	for i, chunk := range parsed.Chunks {
		chunks[i] = deepread.RunChunk{Ord: i, Chapter: chunk.Chapter, Text: chunk.Text}
	}

	// Спорные случаи разбора адресуются слоту роя тем же маршрутом источников,
	// что и ковка: слот ядра сюда не переходит.
	// D-104: разбор-ребёнок пишет в журнал роя, а не в журнал ядра.
	deepLogger, _ := journal.New(swarmLogPath)
	// T-20-03: клиент эмбеддингов разбора — векторный счёт смыслов книги.
	emb, err := llmparams.EmbedClient(llmparams.LoadSettings("config.yaml"), deepLogger)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	var slot deepread.DisputeSlot
	if cfg, err := providerroute.LoadSettings("config.yaml", "settings.toml"); err == nil {
		router := providerroute.NewRouter(cfg, providercfg.Load("providers.toml"), deepLogger)
		slot = workshop.NewRoutedWorkshopSlot(router.Slot(providerroute.TaskSources))
	}

	// D-109: разбор и карта книги идут под общим бюджетом времени задачи.
	ctx, cancel := swarmTaskContext(context.Background())
	defer cancel()
	report, err := deepread.RunPipeline(lit, world, deepread.RunInput{
		BookID:   bookID,
		Author:   parsed.Meta.Author,
		Chunks:   chunks,
		Lang:     worldLang(world),
		Slot:     slot,
		Logger:   deepLogger,
		Embedder: emb,
		Context:  ctx,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if report.Skipped {
		fmt.Printf("%s: %s\n", deepread.KindDeepread, report.Reason)
		return 0
	}
	fmt.Printf("%s: чанков %d, рейтинг %q\n", deepread.KindDeepread, report.Chunks, report.Summary.SuggestedRating)

	// Э6: карта книги-источника строится отдельным проходом картографа по
	// местам и временам разбора (book_place/book_scene) под маршрутом
	// sources_map; проза повторно не читается. Пропуск прохода (нет режима
	// походов, пустые выписки, нет ключей) не отменяет завершённый разбор.
	if bm, err := buildBookMap(ctx, world, lit, bookID, deepLogger); err == nil {
		fmt.Printf("%s: карта книги — мест %d, сцен %d\n", deepread.KindDeepread, len(bm.Places), len(bm.Scenes))
	}
	return 0
}

// buildBookMap собирает проход картографа (Э6, PROVIDER-ROUTING-PLAN §6.5):
// режим походов мира выбирает роль, провайдера — маршрут sources_map с
// каскадом на sources и slots.default. Слот собирается здесь же: запуск роя
// не наследует слот ядра.
func buildBookMap(ctx context.Context, world, lit *db.Handle, bookID int64, logger *journal.Logger) (*deepread.BookMap, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	mode, err := paganel.ReadTravelMode(world)
	if err != nil {
		return nil, err
	}
	cfg, err := providerroute.LoadSettings("config.yaml", "settings.toml")
	if err != nil {
		return nil, err
	}
	router := providerroute.NewRouter(cfg, providercfg.Load("providers.toml"), logger)
	// Значения deepread.MapMode совпадают с paganel.TravelMode: пакет разбора
	// не берёт тип атласа, иначе цикл импортов paganel → workshop → deepread.
	slot := workshop.NewRoutedWorkshopSlot(router.Slot(providerroute.TaskSourcesMap))
	return deepread.BuildBookMap(ctx, lit, deepread.MapInput{
		BookID: bookID,
		Mode:   deepread.MapMode(mode),
		Slot:   slot,
	})
}
