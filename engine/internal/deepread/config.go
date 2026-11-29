package deepread

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// Секцию deepread config.yaml разбирает один типизированный проход (D-042):
// реестр ключей configkeys.go отсекает опечатки, значения раскладываются по
// пяти профилям. До T-25-06 секцию читали пять самописных парсеров, и чужой
// ключ в четырёх из них молча давал дефолт.

// defaultGoldenMinPrecision — deepread.golden_min_precision по умолчанию: гейт
// золотых отрывков, значение из config.yaml.
const defaultGoldenMinPrecision = 0.7

// DeepreadConfig — полный типизированный разбор секции deepread: пороги
// salience, бюджет спорных, настройки персонажей, staging, рейтинг и гейт
// золотых отрывков.
type DeepreadConfig struct {
	Salience           SalienceConfig
	Dispute            DisputeConfig
	Character          CharacterConfig
	Staging            StagingConfig
	Rating             RatingConfig
	GoldenMinPrecision float64
}

// DefaultDeepreadConfig возвращает значения, совпадающие с config.yaml.
func DefaultDeepreadConfig() DeepreadConfig {
	return DeepreadConfig{
		Salience:           DefaultSalienceConfig(),
		Dispute:            DefaultDisputeConfig(),
		Character:          DefaultCharacterConfig(),
		Staging:            DefaultStagingConfig(),
		Rating:             DefaultRatingConfig(),
		GoldenMinPrecision: defaultGoldenMinPrecision,
	}
}

// LoadDeepreadConfig читает секцию deepread из файла конфигурации.
func LoadDeepreadConfig(path string) (DeepreadConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return DeepreadConfig{}, err
	}
	return ParseDeepread(string(data))
}

// ParseDeepread разбирает секцию deepread в типизированную структуру: сначала
// секция проходит реестр ключей (configkeys.go), затем плоские ключи и поля
// вложенного блока thresholds раскладываются по профилям. Отсутствующий ключ
// оставляет дефолт, неизвестный — ошибка конфигурации.
func ParseDeepread(data string) (DeepreadConfig, error) {
	cfg := DefaultDeepreadConfig()
	if err := checkSectionKeys(data); err != nil {
		return DeepreadConfig{}, err
	}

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
		if indent <= 2 {
			inThresholds = trimmed == "thresholds:"
			key, value, ok := strings.Cut(trimmed, ":")
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			if key == "thresholds" {
				continue
			}
			if err := cfg.setFlatKey(key, scalarValue(value)); err != nil {
				return DeepreadConfig{}, err
			}
			continue
		}
		if !inThresholds {
			continue
		}

		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}
		f, err := strconv.ParseFloat(scalarValue(value), 64)
		if err != nil {
			return DeepreadConfig{}, fmt.Errorf("deepread: thresholds.%s: %w", strings.TrimSpace(key), err)
		}
		switch strings.TrimSpace(key) {
		case "confident":
			cfg.Salience.Confident = f
		case "reject":
			cfg.Salience.Reject = f
		}
	}
	if err := sc.Err(); err != nil {
		return DeepreadConfig{}, err
	}
	if err := cfg.validate(); err != nil {
		return DeepreadConfig{}, err
	}
	return cfg, nil
}

// setFlatKey раскладывает плоский ключ секции по профилям конфигурации.
func (cfg *DeepreadConfig) setFlatKey(key, value string) error {
	switch key {
	case "alias_auto_merge":
		b, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("deepread: alias_auto_merge: %w", err)
		}
		if b {
			cfg.Character.AliasMerge = AliasMergeByCosine
		} else {
			cfg.Character.AliasMerge = AliasMergeBySlot
		}
	case "alias_cosine":
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("deepread: alias_cosine: %w", err)
		}
		cfg.Character.AliasCosine = f
	case "alias_min_mentions":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("deepread: alias_min_mentions: %w", err)
		}
		cfg.Character.MinMentions = n
	case "window_chars":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("deepread: window_chars: %w", err)
		}
		cfg.Character.WindowChars = n
	case "window_paragraphs":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("deepread: window_paragraphs: %w", err)
		}
		cfg.Character.WindowParagraphs = n
	case "slot_budget":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("deepread: slot_budget: %w", err)
		}
		cfg.Dispute.Budget = n
	case "slot_batch":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("deepread: slot_batch: %w", err)
		}
		cfg.Dispute.Batch = n
	case "slot_min_confidence":
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("deepread: slot_min_confidence: %w", err)
		}
		cfg.Dispute.MinConfidence = f
	case "senses_margin":
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("deepread: senses_margin: %w", err)
		}
		cfg.Salience.SensesMargin = f
	case "senses_embed_weight":
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("deepread: senses_embed_weight: %w", err)
		}
		cfg.Salience.SensesEmbedWeight = f
	case "staging_cosine":
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("deepread: staging_cosine: %w", err)
		}
		cfg.Staging.Cosine = f
	case "golden_min_precision":
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("deepread: golden_min_precision: %w", err)
		}
		cfg.GoldenMinPrecision = f
	case "rating_16":
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("deepread: rating_16: %w", err)
		}
		cfg.Rating.Rating16 = f
	case "rating_18":
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("deepread: rating_18: %w", err)
		}
		cfg.Rating.Rating18 = f
	}
	return nil
}

// validate проверяет профили теми же правилами, что и прежние парсеры.
func (cfg DeepreadConfig) validate() error {
	if err := validateSalienceConfig(cfg.Salience); err != nil {
		return err
	}
	if err := validateDisputeConfig(cfg.Dispute); err != nil {
		return err
	}
	if err := validateCharacterConfig(cfg.Character); err != nil {
		return err
	}
	if err := validateStagingConfig(cfg.Staging); err != nil {
		return err
	}
	if err := validateRatingConfig(cfg.Rating); err != nil {
		return err
	}
	if math.IsNaN(cfg.GoldenMinPrecision) || cfg.GoldenMinPrecision <= 0 || cfg.GoldenMinPrecision > 1 {
		return fmt.Errorf("deepread: golden_min_precision %g: нужно 0 < p ≤ 1", cfg.GoldenMinPrecision)
	}
	return nil
}

// scalarValue обрезает комментарий и пробелы у значения YAML.
func scalarValue(v string) string {
	return strings.TrimSpace(strings.SplitN(v, "#", 2)[0])
}
