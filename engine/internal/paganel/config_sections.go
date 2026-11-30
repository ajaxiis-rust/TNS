// config_sections.go — общая проверка ключей секции paganel config.yaml
// (D-002): настройки и бюджет достройки читаются через configyaml; неизвестный
// ключ секции попадает предупреждением в журнал пакета.
package paganel

import (
	"sync"

	"tns65/internal/configyaml"
	"tns65/internal/journal"
)

// configUnknownKeyEvent — событие журнала о неизвестном ключе секции config.yaml.
const configUnknownKeyEvent = "paganel.config_unknown_key"

var (
	logMu     sync.RWMutex
	curLogger *journal.Logger
)

// SetLogger задаёт журнал станка для предупреждений разбора конфигурации;
// nil — предупреждения не пишутся.
func SetLogger(l *journal.Logger) {
	logMu.Lock()
	defer logMu.Unlock()
	curLogger = l
}

// loggerOf возвращает журнал станка пакета; nil — предупреждения не пишутся.
func loggerOf() *journal.Logger {
	logMu.RLock()
	defer logMu.RUnlock()
	return curLogger
}

// parseConfigSection разбирает плоские скалярные поля топ-секции name в карту
// «ключ → значение без комментария». known — допустимые ключи секции: прочие
// ключи уходят предупреждением в журнал пакета и в результат не попадают.
// Отсутствующая секция — пустая карта.
func parseConfigSection(data, name string, known ...string) (map[string]string, error) {
	sec, err := configyaml.Parse(data, name)
	if err != nil {
		return nil, err
	}
	allowed := make(map[string]struct{}, len(known))
	for _, key := range known {
		allowed[key] = struct{}{}
	}

	fields := make(map[string]string, len(sec.Fields))
	for key, value := range sec.Fields {
		if _, ok := allowed[key]; !ok {
			warnUnknownConfigKey(name, key)
			continue
		}
		fields[key] = value
	}
	return fields, nil
}

// warnUnknownConfigKey пишет предупреждение о неизвестном ключе секции; журнал
// пакета не задан — предупреждение теряется.
func warnUnknownConfigKey(section, key string) {
	logger := loggerOf()
	if logger == nil || key == "" {
		return
	}
	_ = logger.Event("paganel", configUnknownKeyEvent,
		journal.Field{Key: "section", Value: section},
		journal.Field{Key: "key", Value: key})
}
