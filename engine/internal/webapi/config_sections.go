package webapi

import "tns65/internal/configyaml"

// parseConfigSection — разбор плоской секции config.yaml через configyaml
// (D-180): карту полей читают web, tunnel и llm. Обёртка нужна вызывающему
// parseLLMSection (handlers_settings.go, секция llm — задача T-30-07).
func parseConfigSection(data, name string) (map[string]string, error) {
	sec, err := configyaml.Parse(data, name)
	if err != nil {
		return nil, err
	}
	return sec.Fields, nil
}
