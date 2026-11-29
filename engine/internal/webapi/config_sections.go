package webapi

import (
	"bufio"
	"strings"
)

// parseConfigSection — общий построчный разбор плоской секции config.yaml
// (D-064): топ-ключ `name:` и вложенные скалярные поля `key: value`. Значения
// возвращаются без отступов и встроенных комментариев; кавычки снимают
// вызывающие, если формат секции их допускает. Один разбор на web, tunnel и llm,
// чтобы правила формата не расходились; типы значений приводят вызывающие.
func parseConfigSection(data, name string) (map[string]string, error) {
	fields := make(map[string]string)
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
			inSection = trimmed == name+":"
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
		if key == "" {
			continue
		}
		value = strings.TrimSpace(strings.SplitN(value, "#", 2)[0])
		fields[key] = value
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return fields, nil
}
