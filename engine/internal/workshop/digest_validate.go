package workshop

import (
	"errors"
	"fmt"
	"strings"
)

// Границы дайджеста (D-025): сводка главы — 5–6 предложений. Проверка живёт
// в мастерской, потому что текст пишет Редактор, а book уже импортирует
// workshop — обратного импорта нет.
const (
	DigestMinSentences = 5
	DigestMaxSentences = 6
)

// ErrDigestSentences — дайджест не в границах 5–6 предложений.
var ErrDigestSentences = errors.New("workshop: дайджест — не 5–6 предложений")

// isDigestDelimiter — терминатор предложения дайджеста: `.`, `!`, `?`, `…`.
// `;` и `:` терминаторами не являются.
func isDigestDelimiter(r rune) bool {
	switch r {
	case '.', '!', '?', '…':
		return true
	}
	return false
}

// SplitDigestSentences режет дайджест на предложения по `. ! ? …` и отбрасывает
// пустые куски: непрерывные терминаторы считаются одним концом предложения.
func SplitDigestSentences(text string) []string {
	parts := strings.FieldsFunc(text, isDigestDelimiter)
	out := parts[:0]
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return out
}

// CountDigestSentences — число предложений дайджеста.
func CountDigestSentences(text string) int {
	return len(SplitDigestSentences(text))
}

// ValidateDigest проверяет, что дайджест содержит 5–6 предложений по сплиттеру
// `. ! ? …`.
func ValidateDigest(text string) error {
	n := CountDigestSentences(text)
	if n < DigestMinSentences || n > DigestMaxSentences {
		return fmt.Errorf("%w: %d предложений, нужно %d–%d", ErrDigestSentences, n, DigestMinSentences, DigestMaxSentences)
	}
	return nil
}
