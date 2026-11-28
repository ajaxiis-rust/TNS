package workshop

import (
	"context"
	"sync"
	"time"

	"tns65/internal/models"
)

// SlotRecorder — обёртка слота генерации: считает вызовы и отказы модели и
// помнит последний. Задача роя отдаёт эти данные в карточку MCP, чтобы «ключ
// сохранён, а ковка стоит» объяснялось на месте, без чтения журнала станка.
type SlotRecorder struct {
	inner Slot

	mu       sync.Mutex
	calls    int64
	failures int64
	role     string
	msg      string
	at       time.Time
}

// SlotStats — счётчики слота за прогон. Calls — сколько раз модель звали,
// Failures — сколько вызовов отказало: карточка MCP показывает, шла обработка
// через модель или мимо неё.
type SlotStats struct {
	Calls    int64
	Failures int64
	Role     string
	Message  string
	At       time.Time
}

// NewSlotRecorder оборачивает слот; nil-слот остаётся заботой вызывающего.
func NewSlotRecorder(inner Slot) *SlotRecorder {
	return &SlotRecorder{inner: inner}
}

// Slot (T-02-14): обёртка удовлетворяет контракту слота мастерской.
var _ Slot = (*SlotRecorder)(nil)

// Generate выполняет запрос слота и запоминает отказ с ролью и временем.
func (r *SlotRecorder) Generate(ctx context.Context, role, prompt string) (string, error) {
	return r.count(role, func() (string, error) {
		return r.inner.Generate(ctx, role, prompt)
	})
}

// GenerateParams — параметры генерации сквозь обёртку (П1): состав роли не
// гасится, слот без GenerateParams получает прежний вызов. Считается так же,
// как обычный вызов: лестница ходит в слот именно этим путём.
func (r *SlotRecorder) GenerateParams(ctx context.Context, role, prompt string, params models.GenerateParams) (string, error) {
	return r.count(role, func() (string, error) {
		if ps, ok := r.inner.(ParamsSlot); ok {
			return ps.GenerateParams(ctx, role, prompt, params)
		}
		return r.inner.Generate(ctx, role, prompt)
	})
}

// count — общий счётчик вызовов: каждый поход в слот и его отказ видны карточке.
func (r *SlotRecorder) count(role string, call func() (string, error)) (string, error) {
	if r == nil || r.inner == nil {
		return "", ErrRouteNotWired
	}
	out, err := call()
	r.mu.Lock()
	r.calls++
	if err != nil {
		r.failures++
		r.role = role
		r.msg = err.Error()
		r.at = time.Now().UTC()
	}
	r.mu.Unlock()
	return out, err
}

// Stats отдаёт счётчики за прогон и последний отказ: роль, текст, время.
func (r *SlotRecorder) Stats() SlotStats {
	if r == nil {
		return SlotStats{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return SlotStats{
		Calls:    r.calls,
		Failures: r.failures,
		Role:     r.role,
		Message:  r.msg,
		At:       r.at,
	}
}
