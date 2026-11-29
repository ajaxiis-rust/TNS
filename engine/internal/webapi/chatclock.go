package webapi

import (
	"time"

	"tns65/internal/book"
	"tns65/internal/db"
	"tns65/internal/turn"
)

// chatClock — часы сервера хода: момент последней активности, порог ночи и
// прогон паузы (returnStage). e2e-хук подменяет их фейковыми часами через
// SetE2EClock (файл с тегом e2e); в проде — системные часы.
var chatClock turn.ClockSource = wallChatClock{}

// chatWorldClock — часы мира из штампа рождения world_meta (D-053): мировая
// минута от world_start_min и реальный якорь world_started_at, темп 1:1.
// Штампа нет (мир рождён до часов мира) — nil: пауза считает минуты Unix, а
// день записи хода — первый.
func chatWorldClock(h *db.Handle) *turn.WorldClock {
	startMin, born, ok := book.WorldStartedAt(h)
	if !ok {
		return nil
	}
	// Часы ядра (e2e) могут стоять раньше рождения мира: тогда якорь — текущий
	// момент часов, иначе мир не сдвинулся бы ни на минуту.
	if now := chatClock.Now(); born.After(now) {
		born = now
	}
	return turn.NewWorldClockAt(startMin, born, chatClock)
}

// wallChatClock — системные часы по умолчанию.
type wallChatClock struct{}

func (wallChatClock) Now() time.Time                         { return time.Now() }
func (wallChatClock) After(d time.Duration) <-chan time.Time { return time.After(d) }
