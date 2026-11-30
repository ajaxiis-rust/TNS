package supervisor

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"tns65/internal/journal"
)

// fakeClock — масштабируемые часы: After продвигает Now на длительность и
// срабатывает немедленно; реального ожидания в тестах нет.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock { return &fakeClock{now: time.Unix(0, 0)} }

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	c.now = c.now.Add(d)
	now := c.now
	c.mu.Unlock()
	// Уступаем планировщику, чтобы горутина ребёнка успела отметиться
	// готовой: иначе waitChildReady вхолостую прокручивает часы до дедлайна
	// раньше, чем run() вызовет markReady.
	runtime.Gosched()
	ch := make(chan time.Time, 1)
	ch <- now
	return ch
}

// fakeProcess — тестовый ребёнок: Wait висит до Stop или до вброса ошибки.
type fakeProcess struct {
	name     string
	runner   *fakeRunner
	crashCh  chan error
	stopCh   chan struct{}
	stopOnce sync.Once
}

func (p *fakeProcess) Wait() error {
	select {
	case <-p.stopCh:
		return nil
	case err := <-p.crashCh:
		return err
	}
}

func (p *fakeProcess) Stop() error {
	p.stopOnce.Do(func() {
		close(p.stopCh)
		if p.runner != nil {
			p.runner.recordStop(p.name)
		}
	})
	return nil
}

// Kill — эскалация после потолка остановки (D-174): тестовый процесс
// завершается так же, как по Stop.
func (p *fakeProcess) Kill() error {
	p.stopOnce.Do(func() {
		close(p.stopCh)
		if p.runner != nil {
			p.runner.recordStop(p.name)
		}
	})
	return nil
}

func (p *fakeProcess) isStopped() bool {
	select {
	case <-p.stopCh:
		return true
	default:
		return false
	}
}

// fakeRunner — тестовая фабрика процессов, считает запуски и порядок остановок.
type fakeRunner struct {
	mu        sync.Mutex
	starts    []string
	stops     []string
	startArgs [][]string
	stdout    io.Writer
	stderr    io.Writer
	makeProc  func(name string) *fakeProcess
}

func (r *fakeRunner) Start(spec Config, stdout, stderr io.Writer) (Process, error) {
	p := r.makeProc(spec.Name)
	r.mu.Lock()
	r.starts = append(r.starts, spec.Name)
	r.startArgs = append(r.startArgs, append([]string(nil), spec.Args...))
	r.stdout = stdout
	r.stderr = stderr
	r.mu.Unlock()
	return p, nil
}

// lastArgs — аргументы последнего запуска (nil, если запусков не было).
func (r *fakeRunner) lastArgs() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.startArgs) == 0 {
		return nil
	}
	return append([]string(nil), r.startArgs[len(r.startArgs)-1]...)
}

func (r *fakeRunner) recordStop(name string) {
	r.mu.Lock()
	r.stops = append(r.stops, name)
	r.mu.Unlock()
}

func (r *fakeRunner) startCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.starts)
}

func (r *fakeRunner) stopOrder() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.stops...)
}

// newTestLogger создаёт журнал во временном каталоге и возвращает путь к нему.
func newTestLogger(t *testing.T) (*journal.Logger, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "engine.log")
	l, err := journal.New(path)
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}
	return l, path
}

// waitFor ждёт выполнения условия (потолок — защита от зависания, не ожидание
// тестируемого времени: подставные часы мгновенны).
func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("условие не наступило за отведённое время")
}

func TestRestart(t *testing.T) {
	logger, logPath := newTestLogger(t)

	var mu sync.Mutex
	var procs []*fakeProcess
	runner := &fakeRunner{
		makeProc: func(name string) *fakeProcess {
			p := &fakeProcess{name: name, crashCh: make(chan error, 1), stopCh: make(chan struct{})}
			mu.Lock()
			procs = append(procs, p)
			mu.Unlock()
			return p
		},
	}

	s := New(logger, []Config{{Name: "res", Cmd: "fake"}},
		WithClock(newFakeClock()),
		WithRunner(runner),
		WithReady(func(Config) error { return nil }))

	go s.Run()

	waitFor(t, func() bool { return runner.startCount() >= 1 })

	mu.Lock()
	procs[0].crashCh <- errors.New("boom")
	mu.Unlock()

	// После аварийного выхода появляется перезапуск.
	waitFor(t, func() bool { return runner.startCount() >= 2 })
	// Готовность второго запуска обнуляет текущий счётчик (D-178).
	waitFor(t, func() bool {
		sts := s.Status()
		return len(sts) == 1 && sts[0].Healthy
	})

	s.Stop()

	if got := s.children[0].degraded.Load(); got != 0 {
		t.Fatalf("текущий счётчик деградаций = %d, want 0 после готовности", got)
	}
	if got := s.children[0].failures.Load(); got != 1 {
		t.Fatalf("история падений = %d, want 1", got)
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read journal: %v", err)
	}
	if !strings.Contains(string(data), "child.degraded") {
		t.Fatalf("в журнале нет строки child.degraded:\n%s", data)
	}
}

func TestNoShortReadyBudget(t *testing.T) {
	logger, _ := newTestLogger(t)
	clock := newFakeClock()
	start := clock.Now()

	var mu sync.Mutex
	var readyFlag bool
	var procs []*fakeProcess
	// Подменённый порт-чек: тест не зависит от реального сокета на Port (T-21-01).
	var portChecks atomic.Int32
	runner := &fakeRunner{
		makeProc: func(name string) *fakeProcess {
			p := &fakeProcess{name: name, crashCh: make(chan error, 1), stopCh: make(chan struct{})}
			mu.Lock()
			procs = append(procs, p)
			mu.Unlock()
			return p
		},
	}

	s := New(logger, []Config{{
		Name:         "res",
		Cmd:          "fake",
		Port:         5001,
		HealthPath:   "/health",
		ReadyTimeout: 1000 * time.Second,
		PollInterval: time.Second,
	}},
		WithClock(clock),
		WithRunner(runner),
		WithPortCheck(func(int) error {
			portChecks.Add(1)
			return nil
		}),
		WithReady(func(Config) error {
			mu.Lock()
			defer mu.Unlock()
			if clock.Now().Sub(start) >= 900*time.Second {
				readyFlag = true
				return nil
			}
			return errors.New("not ready")
		}))

	go s.Run()

	// Ребёнок признаётся готовым на 900-й «секунде», а не убитым коротким бюджетом.
	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return readyFlag
	})

	mu.Lock()
	proc := procs[0]
	mu.Unlock()
	if proc.isStopped() {
		t.Fatal("ребёнок убит до готовности — короткий бюджет всё же есть")
	}
	if portChecks.Load() == 0 {
		t.Fatal("порт-чек не вызван — тест прошёл мимо подмены")
	}

	s.Stop()
}

func TestStopOrder(t *testing.T) {
	logger, _ := newTestLogger(t)

	runner := &fakeRunner{}
	runner.makeProc = func(name string) *fakeProcess {
		return &fakeProcess{name: name, runner: runner, crashCh: make(chan error, 1), stopCh: make(chan struct{})}
	}

	s := New(logger, []Config{
		{Name: "a", Cmd: "fake"},
		{Name: "b", Cmd: "fake"},
		{Name: "c", Cmd: "fake"},
	},
		WithClock(newFakeClock()),
		WithRunner(runner),
		WithReady(func(Config) error { return nil }))

	go s.Run()

	waitFor(t, func() bool { return runner.startCount() >= 3 })

	s.Stop()

	got := runner.stopOrder()
	want := []string{"c", "b", "a"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("порядок остановки = %v, want %v", got, want)
	}
}

// TestCheckHealth — «Проверка» health-запроса (T-12-17): живой /health —
// готов, 500 и пустая спецификация — поведение по шагу 2.
func TestCheckHealth(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer ok.Close()

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer bad.Close()

	if err := CheckHealth(Config{Port: portOf(t, ok.URL), HealthPath: "/health"}); err != nil {
		t.Fatalf("CheckHealth(200) = %v, want nil", err)
	}
	if err := CheckHealth(Config{Port: portOf(t, bad.URL), HealthPath: "/health"}); err == nil {
		t.Fatal("CheckHealth(500) = nil, want error")
	}
	if err := CheckHealth(Config{}); err != nil {
		t.Fatalf("CheckHealth(no port) = %v, want nil", err)
	}
}

func portOf(t *testing.T, raw string) int {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	n, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestLoadChildren(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	cfg := `children:
  - name: llama
    cmd: bin/llama-server
    args:
      - -m
      - models/generation.gguf
    port: 5001
    health_path: /health
    ready_timeout: 600s
    poll_interval: 2s
  - name: embed
    cmd: bin/embed-server
    port: 5002
    health_path: /healthz
`
	if err := os.WriteFile(path, []byte(cfg), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	specs, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(specs) != 2 {
		t.Fatalf("children = %d, want 2", len(specs))
	}

	llama := specs[0]
	if llama.Name != "llama" || llama.Cmd != "bin/llama-server" {
		t.Fatalf("llama = %+v", llama)
	}
	if !reflect.DeepEqual(llama.Args, []string{"-m", "models/generation.gguf"}) {
		t.Fatalf("llama.Args = %v", llama.Args)
	}
	if llama.Port != 5001 || llama.HealthPath != "/health" {
		t.Fatalf("llama port/path = %d/%q", llama.Port, llama.HealthPath)
	}
	if llama.ReadyTimeout != 600*time.Second || llama.PollInterval != 2*time.Second {
		t.Fatalf("llama тайм-ауты = %v/%v", llama.ReadyTimeout, llama.PollInterval)
	}

	embed := specs[1]
	if embed.ReadyTimeout != DefaultReadyTimeout || embed.PollInterval != DefaultPollInterval {
		t.Fatalf("embed дефолты = %v/%v, want %v/%v",
			embed.ReadyTimeout, embed.PollInterval, DefaultReadyTimeout, DefaultPollInterval)
	}
}

// TestSwitchModel — «Действие» T-12-19: смена модели стоп → старт → health.
func TestSwitchModel(t *testing.T) {
	logger, _ := newTestLogger(t)

	runner := &fakeRunner{}
	runner.makeProc = func(name string) *fakeProcess {
		return &fakeProcess{name: name, runner: runner, crashCh: make(chan error, 1), stopCh: make(chan struct{})}
	}

	s := New(logger, []Config{{Name: "llama", Cmd: "fake", Args: []string{"-m", "a.gguf"}}},
		WithClock(newFakeClock()), WithRunner(runner),
		WithReady(func(Config) error { return nil }))
	go s.Run()
	waitFor(t, func() bool { return runner.startCount() >= 1 })

	if err := s.SwitchModel("llama", []string{"-m", "b.gguf"}); err != nil {
		t.Fatalf("SwitchModel: %v", err)
	}
	if got := runner.lastArgs(); !reflect.DeepEqual(got, []string{"-m", "b.gguf"}) {
		t.Fatalf("последние args = %v, want [-m b.gguf]", got)
	}

	s.Stop()
}

// TestSwitchModelRollback — смена модели с откатом на прежние аргументы при
// провале health (T-12-19).
func TestSwitchModelRollback(t *testing.T) {
	logger, _ := newTestLogger(t)

	runner := &fakeRunner{}
	runner.makeProc = func(name string) *fakeProcess {
		return &fakeProcess{name: name, runner: runner, crashCh: make(chan error, 1), stopCh: make(chan struct{})}
	}

	good := []string{"-m", "good.gguf"}
	bad := []string{"-m", "bad.gguf"}
	s := New(logger, []Config{{
		Name:         "llama",
		Cmd:          "fake",
		Args:         good,
		ReadyTimeout: 60 * time.Second,
		PollInterval: time.Second,
	}},
		WithClock(newFakeClock()), WithRunner(runner),
		WithReady(func(spec Config) error {
			if len(spec.Args) >= 2 && spec.Args[1] == "bad.gguf" {
				return errors.New("not ready")
			}
			return nil
		}))
	go s.Run()
	waitFor(t, func() bool { return runner.startCount() >= 1 })

	err := s.SwitchModel("llama", bad)
	if err == nil {
		t.Fatal("SwitchModel(bad) = nil, want error")
	}
	if got := runner.lastArgs(); !reflect.DeepEqual(got, good) {
		t.Fatalf("после отката args = %v, want %v", got, good)
	}

	s.Stop()
}

// TestStopChild — выборочная остановка одного ребёнка (удаление модели,
// T-13-03): гасит только его и снимает с надзора, сосед живёт, финальный
// Stop остаётся чистым; отсутствующее имя — ошибка.
func TestStopChild(t *testing.T) {
	logger, _ := newTestLogger(t)

	runner := &fakeRunner{}
	runner.makeProc = func(name string) *fakeProcess {
		return &fakeProcess{name: name, runner: runner, crashCh: make(chan error, 1), stopCh: make(chan struct{})}
	}

	s := New(logger, []Config{
		{Name: "embed", Cmd: "fake"},
		{Name: "llama", Cmd: "fake"},
	},
		WithClock(newFakeClock()), WithRunner(runner),
		WithReady(func(Config) error { return nil }))
	go s.Run()
	waitFor(t, func() bool { return runner.startCount() >= 2 })

	if err := s.StopChild("llama"); err != nil {
		t.Fatalf("StopChild: %v", err)
	}
	embedAlive := false
	for _, st := range s.Status() {
		if st.Name == "llama" {
			t.Fatal("llama остался в Status после StopChild")
		}
		if st.Name == "embed" && st.Running {
			embedAlive = true
		}
	}
	if !embedAlive {
		t.Fatal("embed должен продолжать работать после StopChild(llama)")
	}

	if err := s.StopChild("nope"); err == nil {
		t.Fatal("StopChild(отсутствующее имя) = nil, want error")
	}

	s.Stop()
}

// TestChildLogPath — логи ребёнка пишутся в отдельный файл (T-12-19).
func TestChildLogPath(t *testing.T) {
	logger, _ := newTestLogger(t)
	llamaLog := filepath.Join(t.TempDir(), "state", "journal", "llama.log")

	runner := &fakeRunner{}
	runner.makeProc = func(name string) *fakeProcess {
		return &fakeProcess{name: name, runner: runner, crashCh: make(chan error, 1), stopCh: make(chan struct{})}
	}

	s := New(logger, []Config{{Name: "llama", Cmd: "fake", LogPath: llamaLog}},
		WithClock(newFakeClock()), WithRunner(runner),
		WithReady(func(Config) error { return nil }))
	go s.Run()
	waitFor(t, func() bool { return runner.startCount() >= 1 })

	runner.mu.Lock()
	stdout := runner.stdout
	runner.mu.Unlock()
	if stdout == nil {
		t.Fatal("stdout не передан фабрике")
	}
	if _, err := io.WriteString(stdout, "привет\n"); err != nil {
		t.Fatalf("write stdout: %v", err)
	}

	s.Stop()

	data, err := os.ReadFile(llamaLog)
	if err != nil {
		t.Fatalf("read llama.log: %v", err)
	}
	if !strings.Contains(string(data), "привет") {
		t.Fatalf("llama.log не содержит строку ребёнка:\n%s", data)
	}
}

// TestStatus — снимок состояния ребёнка надзирателя (T-12-19).
func TestStatus(t *testing.T) {
	logger, _ := newTestLogger(t)

	runner := &fakeRunner{}
	runner.makeProc = func(name string) *fakeProcess {
		return &fakeProcess{name: name, runner: runner, crashCh: make(chan error, 1), stopCh: make(chan struct{})}
	}

	s := New(logger, []Config{{Name: "llama", Cmd: "fake"}},
		WithClock(newFakeClock()), WithRunner(runner),
		WithReady(func(Config) error { return nil }))
	go s.Run()

	waitFor(t, func() bool {
		sts := s.Status()
		return len(sts) == 1 && sts[0].Healthy
	})

	sts := s.Status()
	if len(sts) != 1 {
		t.Fatalf("Status = %d детей, want 1", len(sts))
	}
	if sts[0].Name != "llama" || !sts[0].Running {
		t.Fatalf("Status[0] = %+v, want llama+running", sts[0])
	}

	s.Stop()
}

// stubbornProcess игнорирует SIGTERM и выходит только по Kill (D-174).
type stubbornProcess struct {
	stopCh   chan struct{}
	stopOnce sync.Once
	killed   atomic.Bool
}

func (p *stubbornProcess) Wait() error { <-p.stopCh; return nil }
func (p *stubbornProcess) Stop() error { return nil }
func (p *stubbornProcess) Kill() error {
	p.killed.Store(true)
	p.stopOnce.Do(func() { close(p.stopCh) })
	return nil
}

// singleRunner отдаёт предсозданный процесс и сигналит о старте.
type singleRunner struct {
	proc    Process
	started chan struct{}
	once    sync.Once
}

func (r *singleRunner) Start(Config, io.Writer, io.Writer) (Process, error) {
	r.once.Do(func() { close(r.started) })
	return r.proc, nil
}

// TestStopTimeoutKills — потолок остановки: процесс, игнорирующий Stop, добит
// Kill, а не висит до бесконечности (D-174).
func TestStopTimeoutKills(t *testing.T) {
	logger, _ := newTestLogger(t)
	proc := &stubbornProcess{stopCh: make(chan struct{})}
	runner := &singleRunner{proc: proc, started: make(chan struct{})}

	s := New(logger, []Config{{Name: "res", Cmd: "fake", StopTimeout: time.Second}},
		WithClock(newFakeClock()), WithRunner(runner),
		WithReady(func(Config) error { return nil }))
	go s.Run()

	select {
	case <-runner.started:
	case <-time.After(5 * time.Second):
		t.Fatal("ребёнок не запустился")
	}
	waitFor(t, func() bool {
		sts := s.Status()
		return len(sts) == 1 && sts[0].Healthy
	})

	s.Stop()

	if !proc.killed.Load() {
		t.Fatal("процесс, переживший Stop, не добит Kill")
	}
}

// TestCheckHealthTimeout — зависший health-эндпоинт обрывается тайм-аутом из
// poll_interval, а не держит опрос готовности (D-175).
func TestCheckHealthTimeout(t *testing.T) {
	blocked := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer blocked.Close()

	start := time.Now()
	err := CheckHealth(Config{
		Port:         portOf(t, blocked.URL),
		HealthPath:   "/health",
		PollInterval: 100 * time.Millisecond,
	})
	if err == nil {
		t.Fatal("CheckHealth(зависший эндпоинт) = nil, want ошибку тайм-аута")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("health-запрос ждал %v, want не дольше интервала опроса", elapsed)
	}
	var ne net.Error
	if !errors.As(err, &ne) || !ne.Timeout() {
		t.Fatalf("ошибка = %v, want тайм-аут", err)
	}
}

// TestChildJournalClosed — смена модели закрывает журнал прежнего ребёнка и не
// копит дескрипторы (D-176).
func TestChildJournalClosed(t *testing.T) {
	logger, _ := newTestLogger(t)
	llamaLog := filepath.Join(t.TempDir(), "llama.log")

	runner := &fakeRunner{}
	runner.makeProc = func(name string) *fakeProcess {
		return &fakeProcess{name: name, runner: runner, crashCh: make(chan error, 1), stopCh: make(chan struct{})}
	}

	s := New(logger, []Config{{Name: "llama", Cmd: "fake", LogPath: llamaLog}},
		WithClock(newFakeClock()), WithRunner(runner),
		WithReady(func(Config) error { return nil }))
	go s.Run()
	waitFor(t, func() bool { return runner.startCount() >= 1 })

	s.mu.Lock()
	old := s.children[0]
	s.mu.Unlock()

	if err := s.SwitchModel("llama", []string{"-m", "b.gguf"}); err != nil {
		t.Fatalf("SwitchModel: %v", err)
	}
	if err := old.jlog.Event("test", "after.close"); !errors.Is(err, journal.ErrClosed) {
		t.Fatalf("журнал прежнего ребёнка не закрыт: err = %v", err)
	}

	s.Stop()
}

// TestChildLogOpenErrorEvent — ошибка открытия журнала ребёнка не глотается,
// а уходит событием в общий журнал (D-176).
func TestChildLogOpenErrorEvent(t *testing.T) {
	logger, logPath := newTestLogger(t)
	badPath := t.TempDir() // каталог вместо файла: journal.New не откроет

	runner := &fakeRunner{}
	runner.makeProc = func(name string) *fakeProcess {
		return &fakeProcess{name: name, runner: runner, crashCh: make(chan error, 1), stopCh: make(chan struct{})}
	}

	s := New(logger, []Config{{Name: "llama", Cmd: "fake", LogPath: badPath}},
		WithClock(newFakeClock()), WithRunner(runner),
		WithReady(func(Config) error { return nil }))
	go s.Run()
	waitFor(t, func() bool { return runner.startCount() >= 1 })
	s.Stop()

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read journal: %v", err)
	}
	if !strings.Contains(string(data), "child.degraded") || !strings.Contains(string(data), badPath) {
		t.Fatalf("в журнале нет события об ошибке открытия журнала ребёнка:\n%s", data)
	}
}
