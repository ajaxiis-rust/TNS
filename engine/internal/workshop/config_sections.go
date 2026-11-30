// config_sections.go — общая проверка ключей секций config.yaml (D-078):
// style и horoscope читают плоские скалярные поля через configyaml; неизвестный
// ключ секции попадает предупреждением в журнал пакета.
package workshop

import (
	"tns65/internal/configyaml"
	"tns65/internal/journal"
)

// configUnknownKeyEvent — событие журнала о неизвестном ключе секции config.yaml.
const configUnknownKeyEvent = "workshop.config_unknown_key"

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
	_ = logger.Event("workshop", configUnknownKeyEvent,
		journal.Field{Key: "section", Value: section},
		journal.Field{Key: "key", Value: key})
}
