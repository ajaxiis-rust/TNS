// Package psychotype — весовая матрица хода из профиля психотипа (P4, шаг 4.3):
// ноль LLM, вычисление детерминированное (механика №15).
package psychotype

import (
	"encoding/json"

	"tns65/internal/db"
)

// MetaKey — ключ world_meta с весовой матрицей хода (JSON-объект имя → вес).
const MetaKey = "psychotype_matrix"

// defaultWeight — вес по умолчанию: метрика без значения выбор не сдвигает.
const defaultWeight = 0.5

// Matrix — веса хода: имя метрики → вес в [0, 1].
type Matrix map[string]float64

// MatrixOf строит веса из профиля: значение метрики v ∈ [−1, 1] переводится в
// вес w = (v + 1) / 2, ключи берутся из names в каноническом порядке, метрика
// без значения получает defaultWeight. Пустой профиль даёт матрицу по
// умолчанию; тот же профиль всегда даёт ту же матрицу.
func MatrixOf(names []string, profile map[string]float64) Matrix {
	m := make(Matrix, len(names))
	for _, name := range names {
		m[name] = weightOf(profile[name])
	}
	return m
}

// weightOf переводит значение метрики в вес [0, 1]; значение вне диапазона
// зажимается к ближней границе.
func weightOf(v float64) float64 {
	w := (v + 1) / 2
	if w < 0 {
		return 0
	}
	if w > 1 {
		return 1
	}
	return w
}

// Read читает матрицу из world_meta (JSON-объект имя → вес). Хэндл не задан,
// ключа нет или значение испорчено — пустая матрица без ошибки: ход идёт с
// весами по умолчанию и не падает.
func Read(h *db.Handle) Matrix {
	if h == nil {
		return Matrix{}
	}
	var raw string
	if err := h.QueryRow(`SELECT value FROM world_meta WHERE "key" = ?`, MetaKey).Scan(&raw); err != nil {
		return Matrix{}
	}
	var m Matrix
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return Matrix{}
	}
	return m
}
