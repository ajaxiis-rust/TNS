package book

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"tns65/internal/workshop"
)

// RunEditOrder — заказ edit в реестре мастерской (T-26-08): та же пакетная
// редактура главы, что и workshop.RunEditorOrder (T-05-08), но после неё глава
// проходит гейт публикации. Держащий гейт — не ошибка заказа: правки игрока
// придут позже и опубликуют главу сами (ApplyPlayerEdits), заказ закрывается
// done.
func RunEditOrder(ctx context.Context, deps workshop.RunnerDeps, o *workshop.Order) (string, error) {
	if deps.World == nil || deps.Slot == nil {
		return "", errors.New("book: заказ edit без мира и слота мастерской")
	}
	if o == nil {
		return "", errors.New("book: нет заказа редактуры")
	}
	chapterID, err := editOrderChapterID(o)
	if err != nil {
		return "", err
	}
	res, err := workshop.RunEditorTask(ctx, deps.World, deps.Slot,
		&workshop.EditorQueueTask{ID: o.ID, ChapterID: chapterID})
	if err != nil {
		return "", err
	}
	if deps.Embedder == nil {
		return res.Summary, nil
	}
	if err := Process(ctx, deps.World, deps.Embedder, chapterID); err != nil && !errors.Is(err, ErrChapterNotProcessed) {
		return res.Summary, err
	}
	return res.Summary, nil
}

// editOrderChapterID читает id главы из payload заказа edit — так же, как
// workshop.RunEditorOrder: пустой payload или id без значения — ошибка.
func editOrderChapterID(o *workshop.Order) (int64, error) {
	if strings.TrimSpace(o.Payload) == "" {
		return 0, errors.New("book: заказ edit без id главы")
	}
	var p workshop.EditorQueuePayload
	if err := json.Unmarshal([]byte(o.Payload), &p); err != nil {
		return 0, fmt.Errorf("book: payload заказа edit: %w", err)
	}
	if p.ChapterID <= 0 {
		return 0, errors.New("book: заказ edit без id главы")
	}
	return p.ChapterID, nil
}
