package workshop

import (
	"sync"
	"time"
)

// Окна тика (D-095): допуск работы задаёт порог простоя вида (min_idle в
// scheduler.go), ночное и тяжёлое окна остаются булевым расчётом от простоя и
// состояния главы.
const (
	nightWindowIdle = 8 * time.Hour
	heavyWindowIdle = 3 * time.Hour
)

// NightWindow — ночное окно: простой не меньше 8 часов при закрытой главе.
func NightWindow(idle time.Duration, chapterClosed bool) bool {
	return idle >= nightWindowIdle && chapterClosed
}

// HeavyWindow — тяжёлое окно: простой не меньше 3 часов вне ночного окна.
func HeavyWindow(idle time.Duration, chapterClosed bool) bool {
	return idle >= heavyWindowIdle && !NightWindow(idle, chapterClosed)
}

// PauseClock — источник времени паузы (T-05-01, шаг 1): текущий момент.
// testkit.Clock удовлетворяет контракту; в проде — системные часы.
type PauseClock interface {
	Now() time.Time
}

// realPauseClock — системные часы по умолчанию.
type realPauseClock struct{}

func (realPauseClock) Now() time.Time { return time.Now() }

// PauseTimer — таймер паузы: измеряет молчание игрока на сервере (шаг 1). Время
// приходит из PauseClock; реального ожидания в тестах нет.
type PauseTimer struct {
	mu         sync.Mutex
	clock      PauseClock
	lastActive time.Time
}

// NewPauseTimer заводит таймер на нулевом молчании; nil — системные часы.
func NewPauseTimer(c PauseClock) *PauseTimer {
	t := &PauseTimer{clock: c}
	if t.clock == nil {
		t.clock = realPauseClock{}
	}
	t.lastActive = t.clock.Now()
	return t
}

// SetLastActive задаёт момент последней активности мира (T-21-05): молчание
// считается от него, а не от создания таймера. Нулевое время — отсчёт от
// текущего момента, как в NewPauseTimer.
func (t *PauseTimer) SetLastActive(at time.Time) {
	if at.IsZero() {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lastActive = at
}

// SetLastActive задаёт момент последней активности мира таймеру паузы (T-21-05):
// при открытии мира воркером простой набегает от прошлой реплики игрока, а не от
// запуска ядра.
func (s *Scheduler) SetLastActive(at time.Time) {
	s.timer.SetLastActive(at)
}

// MarkActive фиксирует активность игрока — молчание обнуляется.
func (t *PauseTimer) MarkActive() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lastActive = t.clock.Now()
}

// Now — текущий момент часов паузы.
func (t *PauseTimer) Now() time.Time {
	return t.clock.Now()
}

// Silence — длительность молчания с последней активности.
func (t *PauseTimer) Silence() time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.clock.Now().Sub(t.lastActive)
}
