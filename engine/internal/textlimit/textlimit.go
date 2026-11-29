// Package textlimit — общая оценка токенов вводимых текстов (IMP-7).
// Формула одна для движка и счётчика в браузере (web/static/tokenlimit.js):
// вес руны 2 для кириллицы (U+0400–U+04FF, включая ё) и 1 для остальных,
// tokens = (units + 3) / 4. Кириллица на той же длине даёт вдвое больше единиц,
// поэтому русский текст упирается в лимит раньше латиницы.
package textlimit

import (
	"fmt"
	"strconv"

	"tns65/internal/configyaml"
)

const (
	// DefaultLimit — потолок по умолчанию для реплики игрока и описания мира.
	DefaultLimit = 2000

	// CyrillicWeight и OtherWeight — вес руны в единицах оценки.
	CyrillicWeight = 2
	OtherWeight    = 1

	// UnitsPerToken — сколько единиц приходится на один токен.
	UnitsPerToken = 4

	// KindPlayerMessage и KindWorldDescription — названия текстов в подсказке.
	KindPlayerMessage    = "Реплика игрока"
	KindWorldDescription = "Описание мира"
)

// Estimate возвращает оценку числа токенов текста с поправкой на язык.
func Estimate(text string) int {
	units := 0
	for _, r := range text {
		units += RuneWeight(r)
	}
	if units == 0 {
		return 0
	}
	return (units + UnitsPerToken - 1) / UnitsPerToken
}

// RuneWeight возвращает вес руны: 2 для кириллицы, 1 для остальных.
func RuneWeight(r rune) int {
	if r >= 0x0400 && r <= 0x04FF {
		return CyrillicWeight
	}
	return OtherWeight
}

// Hint собирает подсказку игроку: что длиннее, насколько и что делать.
func Hint(kind string, tokens, limit int) string {
	return fmt.Sprintf("%s длиннее %d токенов (≈%d): сократите текст", kind, limit, tokens)
}

// TooLongError — текст длиннее лимита. Message хранит готовую подсказку
// сервера, когда ошибка пришла из его ответа (Telegram-канал).
type TooLongError struct {
	Kind    string
	Tokens  int
	Limit   int
	Message string
}

func (e *TooLongError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return Hint(e.Kind, e.Tokens, e.Limit)
}

// Check проверяет текст против лимита; limit ≤ 0 — DefaultLimit.
func Check(kind, text string, limit int) error {
	if limit <= 0 {
		limit = DefaultLimit
	}
	tokens := Estimate(text)
	if tokens <= limit {
		return nil
	}
	return &TooLongError{Kind: kind, Tokens: tokens, Limit: limit}
}

// Limits — потоки вводимых текстов из config.yaml (секция limits).
type Limits struct {
	PlayerMessage    int
	WorldDescription int
}

// DefaultLimits возвращает лимиты, совпадающие со значениями config.yaml.
func DefaultLimits() Limits {
	return Limits{PlayerMessage: DefaultLimit, WorldDescription: DefaultLimit}
}

// LoadConfig читает секцию limits из файла конфигурации. Поля
// player_message_tokens и world_description_tokens приводятся к int; нет
// секции или ключа, нечисловое значение — умолчание.
func LoadConfig(path string) (Limits, error) {
	sec, err := configyaml.Load(path, "limits")
	if err != nil {
		return Limits{}, err
	}

	cfg := DefaultLimits()
	if n, err := strconv.Atoi(sec.Field("player_message_tokens")); err == nil && n > 0 {
		cfg.PlayerMessage = n
	}
	if n, err := strconv.Atoi(sec.Field("world_description_tokens")); err == nil && n > 0 {
		cfg.WorldDescription = n
	}
	return cfg, nil
}
