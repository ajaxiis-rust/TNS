package paganel

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// ScoutBudgetDefault — бюджет разведки на сессию по умолчанию (W-10.4).
const ScoutBudgetDefault = 3

// ScoutTimeoutDefault — тайм-аут целевого вызова разведки по умолчанию (W-10.3).
const ScoutTimeoutDefault = 30 * time.Second

// paganelSection — имя топ-ключа config.yaml с настройками Паганеля.
const paganelSection = "paganel"

// paganelKeys — все скалярные ключи секции paganel (D-002); разбор один — здесь,
// прочие ключи уходят предупреждением в журнал.
var paganelKeys = []string{
	"enabled", "build_budget", "scout_enabled", "scout_budget", "scout_timeout", "key_ref",
}

// PaganelConfig — настройки Паганеля из config.yaml (секция paganel, T-06-05,
// шаг 3). Переключатель «включён» — ковка колец; поля разведки наружу (T-06-10)
// лежат в поле Scout; BuildBudget — бюджет достройки кольца/коридора (T-06-09).
type PaganelConfig struct {
	Enabled     bool        // paganel.enabled: ковка колец включена.
	BuildBudget int         // paganel.build_budget: вызовов модели на кольцо/коридор.
	Scout       ScoutConfig // paganel: разведка наружу (W-10).
}

// ScoutConfig — настройки разведки наружу (T-06-10, W-10): переключатель
// «походы наружу», бюджет сессии, тайм-аут целевого вызова и ссылка на ключ
// внешней модели (сам ключ — в settings.toml, B-4).
type ScoutConfig struct {
	Enabled bool          // scout_enabled: разрешение «походы наружу» (F-08).
	Budget  int           // scout_budget: вызовов разведки на сессию.
	Timeout time.Duration // scout_timeout: тайм-аут целевого вызова.
	KeyRef  string        // key_ref: ссылка на ключ в settings.toml.
}

// DefaultScoutConfig возвращает значения по умолчанию из config.yaml:
// разведка выключена, бюджет 3 вызова, тайм-аут 30 с.
func DefaultScoutConfig() ScoutConfig {
	return ScoutConfig{Enabled: false, Budget: ScoutBudgetDefault, Timeout: ScoutTimeoutDefault}
}

// DefaultPaganelConfig возвращает настройки, совпадающие со значениями
// config.yaml: ковка включена, разведка выключена, бюджет достройки 10.
func DefaultPaganelConfig() PaganelConfig {
	return PaganelConfig{Enabled: true, BuildBudget: BuildBudgetDefault, Scout: DefaultScoutConfig()}
}

// LoadPaganelConfig читает секцию paganel из файла конфигурации.
func LoadPaganelConfig(path string) (PaganelConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return PaganelConfig{}, err
	}
	return parsePaganelSection(string(data))
}

// parsePaganelSection разбирает топ-ключ `paganel:` одним проходом (D-002):
// enabled, build_budget, scout_enabled, scout_budget, scout_timeout, key_ref.
// Ключа нет — значение по умолчанию; неизвестный ключ — предупреждение.
func parsePaganelSection(data string) (PaganelConfig, error) {
	cfg := DefaultPaganelConfig()
	fields, err := parseConfigSection(data, paganelSection, paganelKeys...)
	if err != nil {
		return PaganelConfig{}, err
	}

	if v, ok := fields["enabled"]; ok {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.Enabled = b
		}
	}
	if v, ok := fields["build_budget"]; ok {
		n, err := strconv.Atoi(v)
		if err != nil {
			return PaganelConfig{}, fmt.Errorf("paganel: build_budget %q не число", v)
		}
		if n < 0 {
			return PaganelConfig{}, fmt.Errorf("paganel: build_budget %d вне допустимого", n)
		}
		cfg.BuildBudget = n
	}
	if v, ok := fields["scout_enabled"]; ok {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.Scout.Enabled = b
		}
	}
	if v, ok := fields["scout_budget"]; ok {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			cfg.Scout.Budget = n
		}
	}
	if v, ok := fields["scout_timeout"]; ok {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			cfg.Scout.Timeout = d
		}
	}
	if v, ok := fields["key_ref"]; ok {
		cfg.Scout.KeyRef = v
	}
	return cfg, nil
}
