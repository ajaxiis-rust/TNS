package supervisor

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"tns65/internal/configyaml"
	"tns65/internal/journal"
)

// DefaultReadyTimeout и DefaultPollInterval — значения по умолчанию для ребёнка,
// чьи поля не заданы в конфигурации (T-01-13, шаг 1).
const (
	DefaultReadyTimeout = 600 * time.Second
	DefaultPollInterval = 2 * time.Second
	// DefaultStopTimeout — потолок ожидания остановки ребёнка: после него
	// SIGTERM-упрямца добивает Kill (D-174).
	DefaultStopTimeout = 10 * time.Second
)

// Config — один резидент-ребёнок из секции children (шаг 1). Интервал и тайм-аут
// инжектируются: тесты масштабируют время, подменяя часы.
type Config struct {
	Name         string
	Cmd          string
	Args         []string
	Port         int
	HealthPath   string
	LogPath      string
	ReadyTimeout time.Duration
	PollInterval time.Duration
	// StopTimeout — сколько ждать выхода после SIGTERM, прежде чем добить
	// процесс Kill (D-174).
	StopTimeout time.Duration
}

// Clock — источник времени надзирателя. Тесты подменяют реальные часы
// масштабируемыми, чтобы паузы и тайм-ауты не ждали по-настоящему.
type Clock interface {
	Now() time.Time
	After(time.Duration) <-chan time.Time
}

// wallClock — реальные часы.
type wallClock struct{}

func (wallClock) Now() time.Time                         { return time.Now() }
func (wallClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

// ProcessRunner запускает процесс ребёнка; stdout и stderr уже подключены к
// journal.Pipe. Тесты подменяют фабрику целиком.
type ProcessRunner interface {
	Start(spec Config, stdout, stderr io.Writer) (Process, error)
}

// Process — запущенный ребёнок надзирателя.
type Process interface {
	// Wait блокируется до выхода процесса и возвращает его ошибку.
	Wait() error
	// Stop останавливает процесс (SIGTERM на unix, Kill на Windows). Идемпотентен.
	Stop() error
	// Kill добивает процесс, не вышедший после Stop за StopTimeout (D-174).
	Kill() error
}

// Option настраивает Supervisor; используется тестами для инжекции часов,
// фабрики процессов и проверки готовности.
type Option func(*Supervisor)

// WithClock подменяет часы (тесты масштабируют время).
func WithClock(c Clock) Option { return func(s *Supervisor) { s.clock = c } }

// WithRunner подменяет фабрику процессов (тестовый ребёнок).
func WithRunner(r ProcessRunner) Option { return func(s *Supervisor) { s.runner = r } }

// WithReady подменяет проверку готовности (тест без живого health-эндпоинта).
func WithReady(f ReadyFunc) Option { return func(s *Supervisor) { s.ready = f } }

// WithPortCheck подменяет проверку занятости порта (тесты без реального сокета).
func WithPortCheck(f func(int) error) Option { return func(s *Supervisor) { s.checkPort = f } }

// Supervisor — ядро-надзиратель: запускает детей, лечит падения и останавливает
// детей в обратном порядке (T-01-13).
type Supervisor struct {
	logger *journal.Logger
	clock  Clock
	runner ProcessRunner
	ready  ReadyFunc

	checkPort func(int) error

	specs []Config

	mu       sync.Mutex
	children []*child
	stopCh   chan struct{}
	stopped  bool
	wg       sync.WaitGroup
}

// New собирает надзирателя из спецификаций детей и применяет значения по
// умолчанию к недозаданным тайм-аутам.
func New(logger *journal.Logger, specs []Config, opts ...Option) *Supervisor {
	normalized := make([]Config, len(specs))
	for i, spec := range specs {
		normalized[i] = normalize(spec)
	}
	s := &Supervisor{
		logger:    logger,
		clock:     wallClock{},
		runner:    execRunner{},
		ready:     defaultReady,
		checkPort: CheckPortFree,
		specs:     normalized,
		stopCh:    make(chan struct{}),
	}
	for _, o := range opts {
		o(s)
	}
	return s
}

// Run запускает по горутине на ребёнка и возвращается; дети живут до Stop.
// После Stop повторный вызов — бездействие.
func (s *Supervisor) Run() {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	for _, spec := range s.specs {
		s.children = append(s.children, newChild(s, spec))
	}
	children := append([]*child(nil), s.children...)
	s.mu.Unlock()

	s.wg.Add(len(children))
	for _, c := range children {
		go func(c *child) {
			defer s.wg.Done()
			c.run()
		}(c)
	}
}

// Stop гасит детей в обратном порядке запуска, ожидает выхода каждого и
// дожидается завершения всех горутин надзирателя (шаг 4).
func (s *Supervisor) Stop() {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	close(s.stopCh)
	children := append([]*child(nil), s.children...)
	s.mu.Unlock()

	for i := len(children) - 1; i >= 0; i-- {
		children[i].terminate()
	}
	s.wg.Wait()
}

// normalize заполняет нулевые ReadyTimeout и PollInterval значениями по умолчанию.
func normalize(spec Config) Config {
	if spec.ReadyTimeout <= 0 {
		spec.ReadyTimeout = DefaultReadyTimeout
	}
	if spec.PollInterval <= 0 {
		spec.PollInterval = DefaultPollInterval
	}
	if spec.StopTimeout <= 0 {
		spec.StopTimeout = DefaultStopTimeout
	}
	return spec
}

// Load читает секцию children из файла конфигурации и возвращает спецификации
// детей с применёнными значениями по умолчанию.
func Load(path string) ([]Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	specs, err := parseChildren(string(data))
	if err != nil {
		return nil, err
	}
	out := make([]Config, len(specs))
	for i, spec := range specs {
		out[i] = normalize(spec)
	}
	return out, nil
}

// parseChildren разбирает топ-ключ `children:` — список детей с полями шага 1.
// Каждый элемент списка — вложенная секция: её поля и список `args` читает
// configyaml, поэтому кавычки и встроенные комментарии снимаются общими
// правилами (D-085, D-177).
func parseChildren(data string) ([]Config, error) {
	var out []Config
	var block []string
	itemIndent := -1
	inChildren := false

	flush := func() error {
		if len(block) == 0 {
			return nil
		}
		sec, err := configyaml.Parse(childSection(block), "child")
		if err != nil {
			return err
		}
		var cfg Config
		for _, key := range childFields {
			if val, ok := sec.Fields[key]; ok {
				if err := setField(&cfg, key, val); err != nil {
					return err
				}
			}
		}
		cfg.Args = sec.List("args")
		out = append(out, cfg)
		block = nil
		return nil
	}

	for _, raw := range strings.Split(data, "\n") {
		line := strings.TrimRight(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		if indent == 0 {
			if err := flush(); err != nil {
				return nil, err
			}
			inChildren = trimmed == "children:" || trimmed == "children: []"
			itemIndent = -1
			continue
		}
		if !inChildren {
			continue
		}
		if strings.HasPrefix(trimmed, "-") && (itemIndent < 0 || indent <= itemIndent) {
			if err := flush(); err != nil {
				return nil, err
			}
			itemIndent = indent
		}
		if itemIndent < 0 {
			continue
		}
		block = append(block, trimmed)
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return out, nil
}

// childFields — поля Config в порядке разбора: имя первым, чтобы ошибка значения
// называла ребёнка.
var childFields = []string{
	"name", "cmd", "port", "health_path", "log_path", "ready_timeout", "poll_interval",
}

// childSection собирает элемент списка children в секцию `child:` для
// configyaml: первая строка элемента — её первое поле.
func childSection(lines []string) string {
	var b strings.Builder
	b.WriteString("child:\n")
	for i, line := range lines {
		if i == 0 {
			line = strings.TrimSpace(strings.TrimPrefix(line, "-"))
		}
		b.WriteString("  " + line + "\n")
	}
	return b.String()
}

// setField раскладывает поле key со значением val по полям Config.
func setField(c *Config, key, val string) error {
	switch key {
	case "name":
		c.Name = val
	case "cmd":
		c.Cmd = val
	case "port":
		n, err := strconv.Atoi(val)
		if err != nil {
			return fmt.Errorf("supervisor: child %q: bad port %q", c.Name, val)
		}
		c.Port = n
	case "health_path":
		c.HealthPath = val
	case "log_path":
		c.LogPath = val
	case "ready_timeout":
		d, err := time.ParseDuration(val)
		if err != nil {
			return fmt.Errorf("supervisor: child %q: bad ready_timeout %q", c.Name, val)
		}
		c.ReadyTimeout = d
	case "poll_interval":
		d, err := time.ParseDuration(val)
		if err != nil {
			return fmt.Errorf("supervisor: child %q: bad poll_interval %q", c.Name, val)
		}
		c.PollInterval = d
	}
	return nil
}
