package deepread_test

import (
	"math"
	"testing"

	"tns65/internal/deepread"
)

// TestParseDeepread — единый разбор секции deepread (T-25-06, D-042): все ключи
// реестра раскладываются по профилям, неизвестный ключ и битое значение —
// ошибка, отсутствующий ключ оставляет дефолт.
func TestParseDeepread(t *testing.T) {
	const full = `deepread:
  thresholds:
    confident: 0.7
    reject: 0.2
  slot_budget: 7
  slot_batch: 3
  slot_min_confidence: 0.55
  senses_margin: 0.4
  senses_embed_weight: 2.5
  alias_auto_merge: true
  alias_cosine: 0.9
  alias_min_mentions: 4
  window_chars: 500
  window_paragraphs: 3
  staging_cosine: 0.75
  golden_min_precision: 0.65
  rating_16: 0.04
  rating_18: 0.12
`
	cfg, err := deepread.ParseDeepread(full)
	if err != nil {
		t.Fatalf("ParseDeepread(full): %v", err)
	}
	if cfg.Salience.Confident != 0.7 || cfg.Salience.Reject != 0.2 ||
		cfg.Salience.SensesMargin != 0.4 || cfg.Salience.SensesEmbedWeight != 2.5 {
		t.Errorf("salience = %+v", cfg.Salience)
	}
	if cfg.Dispute.Budget != 7 || cfg.Dispute.Batch != 3 || cfg.Dispute.MinConfidence != 0.55 {
		t.Errorf("dispute = %+v", cfg.Dispute)
	}
	if cfg.Character.AliasMerge != deepread.AliasMergeByCosine ||
		math.Abs(cfg.Character.AliasCosine-0.9) > 1e-9 || cfg.Character.MinMentions != 4 ||
		cfg.Character.WindowChars != 500 || cfg.Character.WindowParagraphs != 3 {
		t.Errorf("character = %+v", cfg.Character)
	}
	if math.Abs(cfg.Staging.Cosine-0.75) > 1e-9 {
		t.Errorf("staging = %+v", cfg.Staging)
	}
	if cfg.Rating.Rating16 != 0.04 || cfg.Rating.Rating18 != 0.12 {
		t.Errorf("rating = %+v", cfg.Rating)
	}
	if math.Abs(cfg.GoldenMinPrecision-0.65) > 1e-9 {
		t.Errorf("golden_min_precision = %g, want 0.65", cfg.GoldenMinPrecision)
	}

	def := deepread.DefaultDeepreadConfig()
	if def.Salience != deepread.DefaultSalienceConfig() ||
		def.Character != deepread.DefaultCharacterConfig() ||
		def.Staging != deepread.DefaultStagingConfig() ||
		def.Rating != deepread.DefaultRatingConfig() ||
		math.Abs(def.GoldenMinPrecision-0.7) > 1e-9 {
		t.Errorf("DefaultDeepreadConfig = %+v", def)
	}

	for name, body := range map[string]string{
		"опечатка":      "deepread:\n  slot_budjet: 5\n",
		"битое число":   "deepread:\n  slot_budget: много\n",
		"чужой блок":    "deepread:\n  windowz:\n    chars: 1\n",
		"поле порогов":  "deepread:\n  thresholds:\n    sure: 0.6\n",
		"битый рейтинг": "deepread:\n  rating_16: 0.3\n  rating_18: 0.2\n",
	} {
		if _, err := deepread.ParseDeepread(body); err == nil {
			t.Errorf("конфиг %q (%s) должен вернуть ошибку", name, body)
		}
	}
}
