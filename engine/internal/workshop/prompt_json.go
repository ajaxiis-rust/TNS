// Строгий JSON-контракт промптов JSON-ролей мастерской (МК-4.1): контракт
// вывода в самом промпте и устойчивый разбор ответа. Системный промпт роли
// локального слота внешнему провайдеру не достаётся, поэтому требование JSON и
// схема полей живут в промпте; markdown-ограждение и проза по краям ответа
// разбор не валят.
package workshop

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// FieldSpec — поле контракта вывода JSON-роли: имя, тип, закрытый список
// допустимых значений и примечание к вложенной структуре.
type FieldSpec struct {
	Name   string
	Type   string
	Values []string
	Note   string
}

// jsonContractHead — требование к форме ответа JSON-роли.
const jsonContractHead = "Ответь только JSON-объектом, без пояснений и без markdown-ограждения."

// JSONContract строит самодостаточный контракт вывода JSON-роли: требование
// строгого JSON, схема полей и закрытые списки значений.
func JSONContract(fields []FieldSpec) string {
	var b strings.Builder
	b.WriteString(jsonContractHead)
	b.WriteString("\nСхема ответа:\n{\n")
	for i, f := range fields {
		b.WriteString("  ")
		b.WriteString(strconv.Quote(f.Name))
		b.WriteString(": ")
		b.WriteString(fieldType(f))
		if i < len(fields)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("}")
	for _, f := range fields {
		if len(f.Values) > 0 {
			b.WriteString("\nДопустимые значения ")
			b.WriteString(f.Name)
			b.WriteString(": ")
			b.WriteString(strings.Join(f.Values, ", "))
		}
		if f.Note != "" {
			b.WriteString("\n")
			b.WriteString(f.Name)
			b.WriteString(": ")
			b.WriteString(f.Note)
		}
	}
	return b.String()
}

// fieldType — тип поля схемы; пустой тип — строка.
func fieldType(f FieldSpec) string {
	if f.Type == "" {
		return "string"
	}
	return f.Type
}

// withJSONContract вставляет контракт вывода полем output в готовый промпт
// роли: промпт — JSON-объект файла пакета или дефолта Go. Не-JSON промпт
// оборачивается объектом с полем prompt, чтобы контракт не потерялся.
func withJSONContract(prompt string, fields []FieldSpec) string {
	var m map[string]any
	if err := json.Unmarshal([]byte(prompt), &m); err != nil || m == nil {
		m = map[string]any{"prompt": prompt}
	}
	m["output"] = JSONContract(fields)
	raw, err := json.Marshal(m)
	if err != nil {
		return prompt
	}
	return string(raw)
}

// ParseJSONOutput разбирает выход модели: markdown-ограждение снимается, из
// ответа берётся первый JSON-объект, проза по краям отбрасывается. Пусто или
// мусор без объекта — ошибка.
func ParseJSONOutput(out string, dst any) error {
	body := stripCodeFence(strings.TrimSpace(out))
	start := strings.IndexByte(body, '{')
	if start < 0 {
		return errors.New("workshop: выход модели без JSON-объекта")
	}
	dec := json.NewDecoder(strings.NewReader(body[start:]))
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("workshop: разбор JSON модели: %w", err)
	}
	return nil
}

// stripCodeFence снимает markdown-ограждение ```json … ``` вокруг ответа.
func stripCodeFence(s string) string {
	if !strings.HasPrefix(s, "```") {
		return s
	}
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[i+1:]
	}
	s = strings.TrimSpace(s)
	return strings.TrimSpace(strings.TrimSuffix(s, "```"))
}
