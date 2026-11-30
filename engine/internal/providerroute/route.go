// Package providerroute — маршруты провайдеров генерации по задачам:
// упорядоченный список имён на задачу, выбор провайдера на каждый Stream,
// откат на следующего при ошибке до первого чанка. Маршруты, ключи и модели
// читаются один раз на старте ядра; изменение применяется после перезапуска.
package providerroute

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"time"

	"tns65/internal/configyaml"
	"tns65/internal/llmparams"
	"tns65/internal/models"
)

// Task — задача маршрутизации: у каждой задачи свой список провайдеров.
type Task string

const (
	TaskChat         Task = "chat"          // Ткач, живой ход.
	TaskSources      Task = "sources"       // Разбор и варка книги-источника.
	TaskSourcesMap   Task = "sources_map"   // Карта книги-источника отдельным проходом.
	TaskEditor       Task = "editor"        // Литературная обработка готовой главы.
	TaskScoutReal    Task = "scout_real"    // Разведка: реальный мир.
	TaskScoutFiction Task = "scout_fiction" // Разведка: вымышленный мир.
	TaskScoutMixed   Task = "scout_mixed"   // Разведка: смешанный мир.
)

// LocalProvider — локальная запаска :5001: ключа не требует, в цепочке идёт
// последней (решение владельца, план PROVIDER-ROUTING §13.1).
const LocalProvider = "local"

// Tasks — задачи в порядке интерфейса.
func Tasks() []Task {
	return []Task{TaskChat, TaskSources, TaskSourcesMap, TaskEditor, TaskScoutReal, TaskScoutFiction, TaskScoutMixed}
}

// Route — упорядоченный список имён провайдеров; порядок задаёт ротацию.
type Route []string

// ParseRoute разбирает список имён через запятую: пробелы и кавычки
// отбрасываются, пустые элементы пропускаются, повтор остаётся один раз.
func ParseRoute(s string) Route {
	var out Route
	seen := make(map[string]struct{})
	for _, item := range strings.Split(s, ",") {
		name := strings.TrimSpace(strings.Trim(strings.TrimSpace(item), `"'`))
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	return out
}

// Settings — снимок маршрутизации на старте ядра: маршруты задач, ключи и
// модели провайдеров из settings.toml и запасной провайдер slots.default.
type Settings struct {
	Routes     map[Task]Route
	Keys       map[string]string
	Default    string
	GenTimeout time.Duration // llm.gen_timeout: тайм-аут HTTP-клиента слота
}

// LoadSettings читает маршруты и ключи. Маршруты берутся из секции `routes:`
// config.yaml и перекрываются плоскими ключами `route_<задача>` settings.toml
// (их пишет интерфейс маршрутов). Ключи провайдеров и выбранные модели —
// `<имя>` и `<имя>_model` settings.toml. Ошибка чтения config.yaml — ошибка:
// без неё не собрать ни маршруты, ни запасной slots.default.
func LoadSettings(configPath, settingsPath string) (Settings, error) {
	slots, err := models.LoadSlotsConfig(configPath)
	if err != nil {
		return Settings{}, err
	}
	routes, err := parseRoutesSection(configPath)
	if err != nil {
		return Settings{}, err
	}
	keys, err := readSettingsKeys(settingsPath)
	if err != nil {
		return Settings{}, err
	}
	for _, task := range Tasks() {
		if v := strings.TrimSpace(keys[routeKey(task)]); v != "" {
			routes[task] = ParseRoute(v)
		}
	}
	return Settings{
		Routes:     routes,
		Keys:       keys,
		Default:    string(slots.Default),
		GenTimeout: llmparams.LoadSettings(configPath).Timeout,
	}, nil
}

// routeKey — ключ settings.toml с маршрутом задачи.
func routeKey(task Task) string { return "route_" + string(task) }

// RouteFor возвращает маршрут задачи с запасными путями: чат, источники и
// редактор падают на slots.default, карта книги-источника — на route_sources,
// разведка без маршрута выключена. local переставляется в конец цепочки.
func (s Settings) RouteFor(task Task) Route {
	if route := normalizeRoute(s.Routes[task]); len(route) > 0 {
		return route
	}
	switch task {
	case TaskSourcesMap:
		return s.RouteFor(TaskSources)
	case TaskScoutReal, TaskScoutFiction, TaskScoutMixed:
		return nil
	}
	if s.Default == "" {
		return nil
	}
	return normalizeRoute(Route{s.Default})
}

// normalizeRoute переставляет local в конец цепочки и отбрасывает пустые имена.
func normalizeRoute(route Route) Route {
	out := make(Route, 0, len(route))
	local := false
	for _, name := range route {
		name = strings.TrimSpace(name)
		switch {
		case name == "":
			continue
		case name == LocalProvider:
			local = true
		default:
			out = append(out, name)
		}
	}
	if local {
		out = append(out, LocalProvider)
	}
	return out
}

// parseRoutesSection читает топ-ключ `routes:` config.yaml: задача — строка
// через запятую или список в квадратных скобках. Неизвестные задачи
// пропускаются.
func parseRoutesSection(path string) (map[Task]Route, error) {
	sec, err := configyaml.Load(path, "routes")
	if err != nil {
		return nil, err
	}

	out := make(map[Task]Route)
	for key, value := range sec.Fields {
		task := Task(key)
		if !validTask(task) {
			continue
		}
		out[task] = parseRouteValue(value)
	}
	return out, nil
}

// parseRouteValue разбирает значение строки маршрута: `a,b` или `[a, b]`.
func parseRouteValue(v string) Route {
	if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
		v = strings.TrimSuffix(strings.TrimPrefix(v, "["), "]")
	}
	return ParseRoute(v)
}

func validTask(task Task) bool {
	for _, t := range Tasks() {
		if t == task {
			return true
		}
	}
	return false
}

// readSettingsKeys читает settings.toml как top-level строки key = "value";
// файла нет — пустая карта (станок стартует, маршрут деградирует). Сбой чтения
// и строка без знака `=` — ошибка (D-145): иначе битый файл молча оставляет все
// внешние маршруты без ключей.
func readSettingsKeys(path string) (map[string]string, error) {
	out := make(map[string]string)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return out, nil
		}
		return nil, fmt.Errorf("providerroute: чтение %s: %w", path, err)
	}
	for n, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("providerroute: %s:%d: строка без знака =", path, n+1)
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if unquoted, err := strconv.Unquote(val); err == nil {
			val = unquoted
		} else {
			val = strings.Trim(val, `"'`)
		}
		if key != "" {
			out[key] = val
		}
	}
	return out, nil
}
