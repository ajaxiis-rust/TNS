// Package configyaml читает подмножество YAML, которым задан config.yaml
// станка: топ-ключ секции, вложенные пары `key: значение` и списки скаляров
// (`- значение`). Правила скаляров общие для всех читателей (D-085): значение
// обрезается, встроенный комментарий отбрасывается, парные кавычки снимаются;
// типы (int, duration, float) приводят вызывающие.
package configyaml

import (
	"bufio"
	"os"
	"strings"
)

// Section — разобранная секция config.yaml: плоские поля и списки скаляров.
type Section struct {
	Fields map[string]string
	Lists  map[string][]string
}

// Field возвращает значение поля; отсутствующий ключ — пустая строка.
func (s Section) Field(key string) string {
	return s.Fields[key]
}

// List возвращает элементы списка, вложенного в ключ key.
func (s Section) List(key string) []string {
	return s.Lists[key]
}

// Scalar нормализует скаляр YAML: обрезает пробелы, снимает парные кавычки и
// отбрасывает встроенный комментарий. Кавычки проверяются первыми, чтобы `#`
// внутри значения в кавычках не считался комментарием.
func Scalar(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') {
		if i := strings.IndexByte(v[1:], v[0]); i >= 0 {
			return v[1 : i+1]
		}
	}
	if i := strings.IndexByte(v, '#'); i >= 0 {
		v = strings.TrimSpace(v[:i])
	}
	return v
}

// Parse разбирает секцию name. Топ-ключ секции — строка без отступа; строки
// вне секции пропускаются. Ошибка — только сбой построчного чтения.
func Parse(data, name string) (Section, error) {
	sec := Section{Fields: map[string]string{}, Lists: map[string][]string{}}
	inSection := false
	lastKey := ""

	sc := bufio.NewScanner(strings.NewReader(data))
	for sc.Scan() {
		raw := sc.Text()
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
		if indent == 0 {
			key, _, _ := strings.Cut(trimmed, ":")
			inSection = strings.TrimSpace(key) == name
			lastKey = ""
			continue
		}
		if !inSection {
			continue
		}

		if strings.HasPrefix(trimmed, "-") {
			if item := Scalar(strings.TrimPrefix(trimmed, "-")); lastKey != "" && item != "" {
				sec.Lists[lastKey] = append(sec.Lists[lastKey], item)
			}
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
		lastKey = key
		sec.Fields[key] = Scalar(value)
	}
	if err := sc.Err(); err != nil {
		return Section{}, err
	}
	return sec, nil
}

// Load читает файл и разбирает секцию name.
func Load(path, name string) (Section, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Section{}, err
	}
	return Parse(string(data), name)
}
