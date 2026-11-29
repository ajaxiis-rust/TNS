// config_sections.go — общий построчный разбор секции paganel config.yaml
// (D-002): настройки и бюджет достройки читаются одной функцией; неизвестный
// ключ секции попадает предупреждением в журнал пакета.
package paganel

import (
	"bufio"
	"strings"
	"sync"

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
	fields := make(map[string]string)
	allowed := make(map[string]struct{}, len(known))
	for _, key := range known {
		allowed[key] = struct{}{}
	}

	inSection := false
	sc := bufio.NewScanner(strings.NewReader(data))
	for sc.Scan() {
		raw := sc.Text()
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
		if indent == 0 {
			// Комментарий после имени топ-ключа не мешает опознать секцию.
			inSection = strings.TrimSpace(strings.SplitN(trimmed, "#", 2)[0]) == name+":"
			continue
		}
		if !inSection {
			continue
		}

		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(strings.SplitN(value, "#", 2)[0])
		if _, ok := allowed[key]; !ok {
			warnUnknownConfigKey(name, key)
			continue
		}
		fields[key] = value
	}
	if err := sc.Err(); err != nil {
		return nil, err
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
