package sediment

import (
	"math"
	"strconv"

	"tns65/internal/configyaml"
)

// DedupConfig — порог смыслового дедупа из config.yaml (секция sediment).
type DedupConfig struct {
	Threshold float64 // близость ≥ порога — дубль по смыслу, сцена отклоняется.
}

// DefaultDedupConfig возвращает порог, совпадающий со значением config.yaml.
func DefaultDedupConfig() DedupConfig {
	return DedupConfig{Threshold: 0.85}
}

// LoadDedupConfig читает секцию sediment из файла конфигурации: скалярное поле
// dedup_threshold. Нет ключа или нечисловое значение — умолчание.
func LoadDedupConfig(path string) (DedupConfig, error) {
	sec, err := configyaml.Load(path, "sediment")
	if err != nil {
		return DedupConfig{}, err
	}

	cfg := DefaultDedupConfig()
	if f, err := strconv.ParseFloat(sec.Field("dedup_threshold"), 64); err == nil {
		cfg.Threshold = f
	}
	return cfg, nil
}

// IsDuplicate сообщает, дублирует ли vec смысл какой-либо существующей записи:
// линейный перебор всех векторов, близость не ниже порога — дубль (W-03.4).
// Первая запись без существующих векторов проходит всегда.
func IsDuplicate(vec []float32, existing [][]float32, threshold float64) bool {
	for _, other := range existing {
		if cosine(vec, other) >= threshold {
			return true
		}
	}
	return false
}

// cosine — косинусная близость двух векторов; расхождение размерности или
// нулевая норма защищены — дают 0.
func cosine(a, b []float32) float64 {
	if len(a) == 0 || len(b) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		ai := float64(a[i])
		bi := float64(b[i])
		dot += ai * bi
		na += ai * ai
		nb += bi * bi
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}
