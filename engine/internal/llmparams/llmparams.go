// Параметры генерации слота из настроек станка и состава роли (П3 плана
// GEN-PARAMS-PROMPTS): config.yaml `llm:` и world_meta `role.<роль>`.
// Значения живут в общем пакете, чтобы webapi (парсинг, экран настроек) и
// мастерская (тело запроса модели) читали один и тот же источник.
package llmparams

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"tns65/internal/configyaml"
	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/models"
)

// ReasoningUnset — значение gen_reasoning «поле не отправлять»: рассуждения
// остаются дефолтом модели.
const ReasoningUnset = -1

// roleKeyPrefix — префикс ключа world_meta с составом роли.
const roleKeyPrefix = "role."

// RoleConfig — состав слота роли из world_meta role.<роль>: температура,
// промпты и приоритет. Нулевая температура — «не задана»: значение берётся из
// config.yaml llm.gen_temperature.
type RoleConfig struct {
	Temperature float64 `json:"temperature"`
	Prompts     string  `json:"prompts"`
	Priority    int     `json:"priority"`
}

// RoleConfigKey — ключ world_meta состава роли.
func RoleConfigKey(role string) string { return roleKeyPrefix + role }

// ParseRoleConfig разбирает JSON состава роли; битый JSON — ok=false.
func ParseRoleConfig(raw string) (RoleConfig, bool) {
	var rc RoleConfig
	if err := json.Unmarshal([]byte(raw), &rc); err != nil {
		return RoleConfig{}, false
	}
	return rc, true
}

// ReadRoleConfigs читает составы всех ролей мира из world_meta.
func ReadRoleConfigs(h *db.Handle) (map[string]RoleConfig, error) {
	rows, err := h.Query(`SELECT "key", value FROM world_meta WHERE "key" LIKE 'role.%'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]RoleConfig{}
	for rows.Next() {
		var key, raw string
		if err := rows.Scan(&key, &raw); err != nil {
			return nil, err
		}
		rc, ok := ParseRoleConfig(raw)
		if !ok {
			continue
		}
		out[strings.TrimPrefix(key, roleKeyPrefix)] = rc
	}
	return out, rows.Err()
}

// LoadRoleConfigs читает составы ролей из файла оперативной базы мира.
func LoadRoleConfigs(path string) (map[string]RoleConfig, error) {
	h, err := db.OpenReaderAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		return nil, err
	}
	defer h.Close()
	return ReadRoleConfigs(h)
}

// Config — секция `llm:` config.yaml: параметры генерации слота и станка.
// nil-поле означает «ключа нет»: соответствующее поле запроса не отправляется,
// модель работает на своём дефолте.
type Config struct {
	GenAddr      string        // gen_addr: адрес слота генерации
	GenModel     string        // gen_model: имя модели генерации
	Timeout      time.Duration // gen_timeout: тайм-аут HTTP-клиента слота
	MaxTokens    *int          // gen_max_tokens; 0 — без ограничения (не отправлять)
	Temperature  *float64      // gen_temperature; 0 — не отправлять
	TopP         *float64      // gen_top_p; 0 — не отправлять
	TopK         *int          // gen_top_k; 0 — не отправлять
	Reasoning    *int          // gen_reasoning: -1 — не отправлять, 0 — выключить, >0 — бюджет
	Retries      int           // gen_retries: повторы запроса слота; 0 — без повторов
	Concurrency  int           // gen_concurrency: параллельные запросы слота; 0 — ключа нет
	Ctx          int           // gen_ctx: контекст llama-server; 0 — дефолт 8192
	Threads      int           // gen_threads: потоки llama-server; 0 — дефолт физические ядра
	Parallel     int           // gen_parallel: параллель llama-server; 0 — дефолт 1
	EmbedAddr    string        // embed_addr: адрес эмбеддера BGE-M3; "" — эмбеддер не подключён
	EmbedModel   string        // embed_model: имя эмбеддинг-модели; "" — DefaultEmbedModel
	EmbedTimeout time.Duration // embed_timeout: тайм-аут HTTP-клиента эмбеддера
	EmbedThreads int           // embed_threads: потоки llama-server эмбеддера; 0 — дефолт 3
	Local        *bool         // local: локальные вычисления; nil — ключа нет (экран берёт «да»)
	Sampling     string        // sampling: режим семплирования (greedy/top_p)
}

// LoadSettings читает секцию llm из config.yaml; файла нет — пустая настройка
// (все поля запроса не отправляются).
func LoadSettings(path string) Config {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}
	}
	return ParseSettings(string(data))
}

// ParseSettings разбирает топ-ключ `llm:` в config.yaml.
func ParseSettings(data string) Config {
	var cfg Config
	sec, err := configyaml.Parse(data, "llm")
	if err != nil {
		return cfg
	}
	for key, value := range sec.Fields {
		switch key {
		case "gen_addr":
			cfg.GenAddr = value
		case "gen_model":
			cfg.GenModel = value
		case "gen_timeout":
			if d, err := time.ParseDuration(value); err == nil && d > 0 {
				cfg.Timeout = d
			}
		case "gen_max_tokens":
			if n, err := strconv.Atoi(value); err == nil && n > 0 {
				cfg.MaxTokens = &n
			}
		case "gen_temperature":
			// ≤ 0 — поле не отправлять: greedy-температура 0 на малых моделях
			// уводит в петли повторов, работает дефолт модели.
			if f, err := strconv.ParseFloat(value, 64); err == nil && f > 0 {
				cfg.Temperature = &f
			}
		case "gen_top_p":
			if f, err := strconv.ParseFloat(value, 64); err == nil && f > 0 {
				cfg.TopP = &f
			}
		case "gen_top_k":
			if n, err := strconv.Atoi(value); err == nil && n > 0 {
				cfg.TopK = &n
			}
		case "gen_reasoning":
			if n, err := strconv.Atoi(value); err == nil && n >= 0 {
				cfg.Reasoning = &n
			}
		case "gen_retries":
			if n, err := strconv.Atoi(value); err == nil && n >= 0 {
				cfg.Retries = n
			}
		case "gen_concurrency":
			if n, err := strconv.Atoi(value); err == nil && n > 0 {
				cfg.Concurrency = n
			}
		case "gen_ctx":
			if n, err := strconv.Atoi(value); err == nil && n >= 0 {
				cfg.Ctx = n
			}
		case "gen_threads":
			if n, err := strconv.Atoi(value); err == nil && n >= 0 {
				cfg.Threads = n
			}
		case "gen_parallel":
			if n, err := strconv.Atoi(value); err == nil && n >= 0 {
				cfg.Parallel = n
			}
		case "embed_addr":
			cfg.EmbedAddr = value
		case "embed_model":
			cfg.EmbedModel = value
		case "embed_timeout":
			if d, err := time.ParseDuration(value); err == nil && d > 0 {
				cfg.EmbedTimeout = d
			}
		case "embed_threads":
			if n, err := strconv.Atoi(value); err == nil && n >= 0 {
				cfg.EmbedThreads = n
			}
		case "local":
			if b, err := strconv.ParseBool(value); err == nil {
				cfg.Local = &b
			}
		case "sampling":
			cfg.Sampling = value
		}
	}
	return cfg
}

// EmbedClient собирает клиент эмбеддера из настроек llm:. Пустой embed_addr —
// (nil, nil): эмбеддер не подключён, вызовы деградируют без падения. Адрес вида
// ":5002" приводится к http://127.0.0.1:5002 (как в проводке генерации).
func EmbedClient(cfg Config, logger *journal.Logger) (models.Embedder, error) {
	addr := strings.TrimSpace(cfg.EmbedAddr)
	if addr == "" {
		return nil, nil
	}
	if strings.HasPrefix(addr, ":") {
		addr = "http://127.0.0.1" + addr
	}
	return models.NewClientTimeout(addr, logger, cfg.EmbedTimeout, cfg.EmbedModel)
}

// Resolve собирает параметры запроса: состав роли главнее config.yaml, пустое —
// дефолт модели. У роли есть только температура; прочие параметры — станковые.
func Resolve(cfg Config, role *RoleConfig) models.GenerateParams {
	params := models.GenerateParams{
		MaxTokens:   cfg.MaxTokens,
		Temperature: cfg.Temperature,
		TopP:        cfg.TopP,
		TopK:        cfg.TopK,
		Reasoning:   cfg.Reasoning,
	}
	if role != nil && role.Temperature != 0 {
		t := role.Temperature
		params.Temperature = &t
	}
	return params
}

// Снимок настроек процесса: станковые значения и составы ролей активного мира.
// Проводка ставит его на старте (config.yaml) и при открытии мира (world_meta).
var (
	mu    sync.RWMutex
	cfg   Config
	roles map[string]RoleConfig
)

// SetConfig задаёт станковые параметры генерации; пустая настройка снимает их.
func SetConfig(c Config) {
	mu.Lock()
	cfg = c
	mu.Unlock()
}

// SetRoleConfigs задаёт составы ролей активного мира; nil снимает их.
func SetRoleConfigs(m map[string]RoleConfig) {
	mu.Lock()
	roles = m
	mu.Unlock()
}

// Prompts возвращает правку промптов роли из снимка (world_meta
// role.<роль>.prompts); пусто — правки нет, промпт берётся из файла пакета.
func Prompts(role string) string {
	mu.RLock()
	defer mu.RUnlock()
	return roles[role].Prompts
}

// Params возвращает параметры генерации роли по снимку настроек процесса.
func Params(role string) models.GenerateParams {
	mu.RLock()
	c := cfg
	rc, ok := roles[role]
	mu.RUnlock()
	if ok {
		return Resolve(c, &rc)
	}
	return Resolve(c, nil)
}

// Timeout возвращает станковый тайм-аут генерации (gen_timeout) из снимка;
// 0 — ключ не задан.
func Timeout() time.Duration {
	mu.RLock()
	defer mu.RUnlock()
	return cfg.Timeout
}
