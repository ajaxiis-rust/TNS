# Источники — internal/supervisor

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/supervisor.

## Комментарии кода

### internal/supervisor/child.go

```go
// ErrNotReady — ребёнок не стал готов за ready_timeout (T-01-13, шаг 2).
→ var ErrNotReady = errors.New("supervisor: child not ready in time")

// restartPause — пауза перед перезапуском после падений: 5, 10, 20, 30, далее 60 с
// (шаг 3).
→ var restartPause = []time.Duration{

// child — один резидент под надзором: запуск, лечение и остановка.
→ type child struct {

	// failures — история падений за жизнь ребёнка: не сбрасывается при
	// готовности, в отличие от degraded (D-178).
→ 	failures atomic.Int64

	// jlog — журнал ребёнка (state/journal/<name>.log): закрывается в
	// terminate, чтобы смена модели не копила дескрипторы (D-176).
→ 	jlog     *journal.Logger

	// Отдельный файл журнала ребёнка (state/journal/llama.log, T-12-19).
	// Ошибка открытия не глотается: ребёнок продолжит писать в общий журнал,
	// а причина уйдёт событием (D-176).
→ 	if spec.LogPath != "" {

// run — цикл надзора за одним ребёнком: старт → готовность → ожидание выхода →
// лечение. Завершается по Stop (общий stopCh) или по своей остановке (смена
// модели, T-12-19).
→ func (c *child) run() {

		// Проверка занятости порта до старта: понятная ошибка вместо тихой
		// неудачи llama-server (T-12-19).
→ 		if c.spec.Port != 0 {

			// Рабочая готовность обнуляет текущий счётчик: пауза после
			// следующего падения снова начинается с 5 с (D-178).
→ 			c.degraded.Store(0)

			// Не готов в срок — гасим и лечим как неудачу (шаг 2).
→ 			_ = proc.Stop()

			// Готов — процесс живёт до Stop/terminate, который его гасит.
			// Остановка во время старта: terminate мог прочитать c.proc до
			// setProc (гонка) и пропустить Stop, поэтому гасим здесь; Stop
			// идемпотентен.
→ 			if stopping {

// waitReady опрашивает готовность каждые poll_interval до ready_timeout без
// фиксированного короткого бюджета: загрузка модели идёт минутами (шаг 2).
// Возвращает (готов, остановлен).
→ func (c *child) waitReady() (ready, stopping bool) {

// markReady сигналит о первой готовности ребёнка; используется SwitchModel для
// ожидания health после старта с новыми аргументами.
→ func (c *child) markReady() {

// backoff спит паузу перезапуска для текущего числа деградаций; false — ребёнок
// или надзиратель остановлены и цикл завершается.
→ func (c *child) backoff() bool {

// pauseFor выбирает паузу перезапуска по порядковому номеру неудачи.
→ func pauseFor(n int) time.Duration {

// terminate останавливает текущий процесс ребёнка и ждёт завершения его цикла.
// Ожидание ограничено StopTimeout: упрямца, пережившего SIGTERM, добивает Kill,
// иначе остановка висела бы до конца процесса (D-174). Журнал ребёнка
// закрывается после выхода цикла (D-176).
→ func (c *child) terminate() {

		// Процесс мог появиться после остановки цикла: читаем его заново.
→ 		c.mu.Lock()

// stopTimeout — потолок ожидания остановки с учётом значения по умолчанию.
→ func (c *child) stopTimeout() time.Duration {

// closeJournal закрывает файл журнала ребёнка; повторный вызов — бездействие.
→ func (c *child) closeJournal() {

// stop гасит цикл ребёнка (его собственный stopCh), не трогая надзирателя.
→ func (c *child) stop() {

// outputWriter — куда писать stdout/stderr ребёнка: отдельный файл, если задан
// LogPath, иначе общий журнал надзирателя.
→ func (c *child) outputWriter() io.Writer {

// incDegraded фиксирует деградацию: текущий счётчик (для пауз) и историю
// падений за жизнь ребёнка (D-178).
→ func (c *child) incDegraded() {

// snapshot — снимок состояния ребёнка для Status (T-12-19).
→ func (c *child) snapshot() ChildStatus {

// logDegraded пишет событие child.degraded (шаг 3).
→ func (c *child) logDegraded(err error) {

// logStopped пишет событие child.stopped (шаг 4).
→ func (c *child) logStopped() {

// closeWriter сбрасывает хвост writer'а, если он его поддерживает (journal.Pipe).
→ func closeWriter(w io.Writer) error {

// execRunner — реальная фабрика: os/exec с stdout/stderr через journal.Pipe,
// прямой os.Stdout ребёнка запрещён (шаг 2).
→ type execRunner struct{}

// execProcess — запущенный процесс ОС.
→ type execProcess struct {

// Kill добивает процесс, не вышедший после SIGTERM за StopTimeout (D-174).
→ func (p *execProcess) Kill() error {

// signalProcess останавливает процесс: SIGTERM на unix, Kill на Windows
// (SIGTERM в syscall объявлен и на Windows, но os.Process.Signal его не шлёт).
→ func signalProcess(proc *os.Process) error {
```

### internal/supervisor/doc.go

```go
// Package supervisor — ядро-надзиратель — запуск, лечение и остановка детей-резидентов (T-01-13, T-01-14).
→ package supervisor
```

### internal/supervisor/health.go

```go
// ReadyFunc проверяет готовность ребёнка. Реальная — health-запрос к
// 127.0.0.1:<port><health_path> через netgate.Local; тесты подменяют функцией
// на подставных часах.
→ type ReadyFunc func(spec Config) error

// CheckHealth — health-запрос loopback-резидента (шаг 2). Ребёнок без порта или
// пути готов сразу: stdio-резидентов (лемматизатор) health-эндпоинт не касается.
// Экспортируется для эмбеддера :5002 (T-12-17): здоровье проверяется до
// косинус-проверки пулинга.
→ func CheckHealth(spec Config) error {

// healthTimeout — тайм-аут health-запроса: интервал опроса, иначе ready_timeout
// (D-175). Зависший эндпоинт не держит опрос готовности дольше одного интервала.
→ func healthTimeout(spec Config) time.Duration {

// defaultReady — health-запрос loopback-резидента (шаг 2).
→ func defaultReady(spec Config) error {
```

### internal/supervisor/lock.go

```go
// ErrAlreadyRunning — ядро уже запущено: замок занят другим процессом. main.go
// отображает его в код возврата 4 (T-01-14, шаг 1).
→ var ErrAlreadyRunning = errors.New("supervisor: core already running")

// Lock — замок одного экземпляра ядра на файле state/tns65.lock. Блокировка
// держится на открытом файловом описании: при аварийном выходе ОС снимает её
// сама, поэтому остаток файла новому старту не мешает (шаг 2).
→ type Lock struct {

// Acquire создаёт каталог пути и берёт эксклюзивный неблокирующий замок.
// Второй вызов по тому же пути возвращает ErrAlreadyRunning.
→ func Acquire(path string) (*Lock, error) {

		// Прочие сбои замка не выдаются за второй экземпляр ядра (D-179).
→ 		return nil, fmt.Errorf("supervisor: lock %s: %w", path, err)

// lockFileFn — точка подмены в тестах: проверяются не-«занятые» сбои замка.
→ var lockFileFn = lockFile

// lockBusy — замок занят другим процессом: flock(2) отдаёт EWOULDBLOCK,
// LockFileEx на Windows — ERROR_LOCK_VIOLATION (33) (D-179).
→ func lockBusy(err error) bool {

// Release снимает замок и закрывает файл. Идемпотентен; nil-приёмник — бездействие.
→ func (l *Lock) Release() error {
```

### internal/supervisor/lock_unix.go

```go
// lockFile — flock(2): эксклюзивный неблокирующий замок (T-01-14, шаг 1).
→ func lockFile(f *os.File) error {

// unlockFile — flock(2): снятие замка при штатной остановке.
→ func unlockFile(f *os.File) error {
```

### internal/supervisor/lock_windows.go

```go
// lockFile — LockFileEx: эксклюзивный неблокирующий замок на весь файл
// (T-01-14, шаг 1). Отказ сразу — без ожидания другого процесса.
→ func lockFile(f *os.File) error {

// unlockFile — UnlockFileEx: снятие замка при штатной остановке.
→ func unlockFile(f *os.File) error {
```

### internal/supervisor/port.go

```go
// CheckPortFree проверяет, что loopback-порт свободен, до старта ребёнка.
// Порт 0 — без проверки (ребёнок без сетевого health-эндпоинта). Занятый порт —
// понятная ошибка (T-12-19, «порт занят → понятная ошибка»).
→ func CheckPortFree(port int) error {
```

### internal/supervisor/status.go

```go
// ErrStopped — надзиратель остановлен: смена модели невозможна.
→ var ErrStopped = errors.New("supervisor: stopped")

// ChildStatus — снимок состояния одного ребёнка надзирателя для UI (T-12-19).
→ type ChildStatus struct {

// Status — снимок всех детей надзирателя. Не блокирует запуск: читает только
// зафиксированные поля.
→ func (s *Supervisor) Status() []ChildStatus {

// SwitchModel переключает аргументы модели ребёнка: стоп → старт → health.
// При провале health откатывает на прежние аргументы и возвращает ошибку
// (T-12-19, «смена модели с откатом»).
→ func (s *Supervisor) SwitchModel(name string, args []string) error {

	// Стоп прежнего ребёнка и ожидание выхода его цикла.
→ 	old.terminate()

	// Старт с новыми аргументами.
→ 	newc := newChild(s, newSpec)

		// Откат: гасим нового, восстанавливаем прежние аргументы.
→ 		newc.terminate()

// StopChild гасит одного ребёнка по имени и снимает его с надзора —
// удаление модели роли (T-13-03): ребёнку нечего обслуживать после снятия
// файла. terminate ждёт выхода цикла, порт освобождается до возврата;
// отсутствующий ребёнок — ошибка, остановленный надзиратель — ErrStopped.
→ func (s *Supervisor) StopChild(name string) error {

// waitChildReady ждёт готовности ребёнка (закрытие readyCh) или его выхода,
// но не дольше ready_timeout спецификации.
→ func (s *Supervisor) waitChildReady(c *child) error {
```

### internal/supervisor/supervisor.go

```go
// DefaultReadyTimeout и DefaultPollInterval — значения по умолчанию для ребёнка,
// чьи поля не заданы в конфигурации (T-01-13, шаг 1).
→ const (

	// DefaultStopTimeout — потолок ожидания остановки ребёнка: после него
	// SIGTERM-упрямца добивает Kill (D-174).
→ 	DefaultStopTimeout = 10 * time.Second

// Config — один резидент-ребёнок из секции children (шаг 1). Интервал и тайм-аут
// инжектируются: тесты масштабируют время, подменяя часы.
→ type Config struct {

	// StopTimeout — сколько ждать выхода после SIGTERM, прежде чем добить
	// процесс Kill (D-174).
→ 	StopTimeout time.Duration

// Clock — источник времени надзирателя. Тесты подменяют реальные часы
// масштабируемыми, чтобы паузы и тайм-ауты не ждали по-настоящему.
→ type Clock interface {

// wallClock — реальные часы.
→ type wallClock struct{}

// ProcessRunner запускает процесс ребёнка; stdout и stderr уже подключены к
// journal.Pipe. Тесты подменяют фабрику целиком.
→ type ProcessRunner interface {

// Process — запущенный ребёнок надзирателя.
→ type Process interface {

	// Wait блокируется до выхода процесса и возвращает его ошибку.
→ 	Wait() error

	// Stop останавливает процесс (SIGTERM на unix, Kill на Windows). Идемпотентен.
→ 	Stop() error

	// Kill добивает процесс, не вышедший после Stop за StopTimeout (D-174).
→ 	Kill() error

// Option настраивает Supervisor; используется тестами для инжекции часов,
// фабрики процессов и проверки готовности.
→ type Option func(*Supervisor)

// WithClock подменяет часы (тесты масштабируют время).
→ func WithClock(c Clock) Option { return func(s *Supervisor) { s.clock = c } }

// WithRunner подменяет фабрику процессов (тестовый ребёнок).
→ func WithRunner(r ProcessRunner) Option { return func(s *Supervisor) { s.runner = r } }

// WithReady подменяет проверку готовности (тест без живого health-эндпоинта).
→ func WithReady(f ReadyFunc) Option { return func(s *Supervisor) { s.ready = f } }

// WithPortCheck подменяет проверку занятости порта (тесты без реального сокета).
→ func WithPortCheck(f func(int) error) Option { return func(s *Supervisor) { s.checkPort = f } }

// Supervisor — ядро-надзиратель: запускает детей, лечит падения и останавливает
// детей в обратном порядке (T-01-13).
→ type Supervisor struct {

// New собирает надзирателя из спецификаций детей и применяет значения по
// умолчанию к недозаданным тайм-аутам.
→ func New(logger *journal.Logger, specs []Config, opts ...Option) *Supervisor {

// Run запускает по горутине на ребёнка и возвращается; дети живут до Stop.
// После Stop повторный вызов — бездействие.
→ func (s *Supervisor) Run() {

// Stop гасит детей в обратном порядке запуска, ожидает выхода каждого и
// дожидается завершения всех горутин надзирателя (шаг 4).
→ func (s *Supervisor) Stop() {

// normalize заполняет нулевые ReadyTimeout и PollInterval значениями по умолчанию.
→ func normalize(spec Config) Config {

// Load читает секцию children из файла конфигурации и возвращает спецификации
// детей с применёнными значениями по умолчанию.
→ func Load(path string) ([]Config, error) {

// parseChildren разбирает топ-ключ `children:` — список детей с полями шага 1.
// Каждый элемент списка — вложенная секция: её поля и список `args` читает
// configyaml, поэтому кавычки и встроенные комментарии снимаются общими
// правилами (D-085, D-177).
→ func parseChildren(data string) ([]Config, error) {

// childFields — поля Config в порядке разбора: имя первым, чтобы ошибка значения
// называла ребёнка.
→ var childFields = []string{

// childSection собирает элемент списка children в секцию `child:` для
// configyaml: первая строка элемента — её первое поле.
→ func childSection(lines []string) string {

// setField раскладывает поле key со значением val по полям Config.
→ func setField(c *Config, key, val string) error {
```

## История коммитов (11)

- T-31-12 Надзиратель: потолок остановки, health-тайм-аут, журнал ребёнка, счётчик, замок
- T-30-01 Семь секций config.yaml — на configyaml
- supervisor: убрать гонку terminate/run при SwitchModel
- T-21-01 TestNoShortReadyBudget: тест не зависит от занятого порта 5001
- fix: P0-волна линта — 31 находка: 22 правки + 9 осознанных nolint (bodyclose/nilerr/errcheck/errorlint/rowserrcheck/ineffassign/staticcheck/gocritic/govet); build/vet/test зелёные
- T-13-03 хвост: StopChild в надзирателе + проводка остановки ребёнка роли при удалении
- T-12-19 Супервизор
- T-12-17 Запуск `:5002`
- T-01-14 Один экземпляр ядра
- T-01-13 Ядро-надзиратель: запуск, лечение, остановка резидентов
- T-01-02: package layout, import direction, ARCHITECTURE.md contracts (F-12.1, F-12.6)
