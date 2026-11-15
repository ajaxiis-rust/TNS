package workshop

import (
	"context"
	"sync"
	"time"
)

// SlotRecorder — обёртка слота генерации: считает отказы модели и помнит
// последний. Задача роя отдаёт эти данные в карточку MCP, чтобы «ключ сохранён,
// а ковка стоит» объяснялось на месте, без чтения журнала станка.
type SlotRecorder struct {
	inner Slot

	mu    sync.Mutex
	count int64
	role  string
	msg   string
	at    time.Time
}

// NewSlotRecorder оборачивает слот; nil-слот остаётся заботой вызывающего.
func NewSlotRecorder(inner Slot) *SlotRecorder {
	return &SlotRecorder{inner: inner}
}

// Slot (T-02-14): обёртка удовлетворяет контракту слота мастерской.
var _ Slot = (*SlotRecorder)(nil)

// Generate выполняет запрос слота и запоминает отказ с ролью и временем.
func (r *SlotRecorder) Generate(ctx context.Context, role, prompt string) (string, error) {
	if r == nil || r.inner == nil {
		return "", ErrRouteNotWired
	}
	out, err := r.inner.Generate(ctx, role, prompt)
	if err != nil {
		r.mu.Lock()
		r.count++
		r.role = role
		r.msg = err.Error()
		r.at = time.Now().UTC()
		r.mu.Unlock()
	}
	return out, err
}

// Stats отдаёт число отказов и последний отказ: роль, текст, время.
func (r *SlotRecorder) Stats() (count int64, role, msg string, at time.Time) {
	if r == nil {
		return 0, "", "", time.Time{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.count, r.role, r.msg, r.at
}
