package deepread

import (
	"bufio"
	"fmt"
	"strings"
)

// Реестр ключей секции deepread (T-14-32). Секцию разбирает один проход
// (config.go, T-25-06): реестр отсекает опечатки, а ParseDeepread раскладывает
// значения по пяти профилям. До реестра чужой ключ молча давал дефолт, и
// опечатка (window_chars в старом бинарнике 17.11) не была видна. Реестр собран
// по фактическим читателям кода, а не по config.yaml.

// flatKeys — плоские ключи секции deepread: слияние и окна персонажей,
// спорные слоту, смысловой слой, staging, рейтинг и гейт золотых отрывков.
var flatKeys = map[string]struct{}{
	"alias_auto_merge":     {},
	"alias_cosine":         {},
	"alias_min_mentions":   {},
	"window_chars":         {},
	"window_paragraphs":    {},
	"slot_budget":          {},
	"slot_batch":           {},
	"slot_min_confidence":  {},
	"senses_margin":        {},
	"senses_embed_weight":  {},
	"staging_cosine":       {},
	"rating_16":            {},
	"rating_18":            {},
	"golden_min_precision": {}, // читает гейт золотых отрывков (T-14-06)
}

// thresholdFields — поля вложенного блока deepread.thresholds.
var thresholdFields = map[string]struct{}{
	"confident": {},
	"reject":    {},
}

// checkSectionKeys проверяет секцию deepread на неизвестные ключи: плоский
// ключ вне реестра, неизвестный вложенный блок или неизвестное поле thresholds
// — ошибка конфигурации с именем ключа (fail fast). Разбор значений остаётся у
// парсеров: реестр только отсекает опечатки.
func checkSectionKeys(data string) error {
	inDeepread, inThresholds := false, false
	sc := bufio.NewScanner(strings.NewReader(data))
	for sc.Scan() {
		raw := sc.Text()
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
		if indent == 0 {
			inDeepread = trimmed == "deepread:"
			inThresholds = false
			continue
		}
		if !inDeepread {
			continue
		}

		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(strings.SplitN(value, "#", 2)[0])

		if indent <= 2 {
			inThresholds = key == "thresholds" && value == ""
			if value == "" {
				if inThresholds {
					continue
				}
				if _, known := flatKeys[key]; known {
					return fmt.Errorf("deepread: ключ %q без значения", key)
				}
				return fmt.Errorf("deepread: неизвестный блок %q", key)
			}
			if _, known := flatKeys[key]; !known {
				return fmt.Errorf("deepread: неизвестный ключ %q", key)
			}
			continue
		}
		if !inThresholds {
			continue
		}
		if _, known := thresholdFields[key]; !known {
			return fmt.Errorf("deepread: thresholds: неизвестное поле %q", key)
		}
	}
	return sc.Err()
}
