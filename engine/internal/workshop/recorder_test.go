package workshop_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"tns65/internal/workshop"
)

// failingSlot — слот, который отказывает как провайдер без доступа.
type failingSlot struct {
	err error
}

func (f failingSlot) Generate(context.Context, string, string) (string, error) {
	return "", f.err
}

// TestSlotRecorderCountsFailures — задача роя получает число отказов модели и
// текст последнего: «ключ сохранён, а вызов не прошёл» объясняется в карточке
// MCP, а не только в журнале станка.
func TestSlotRecorderCountsFailures(t *testing.T) {
	rec := workshop.NewSlotRecorder(failingSlot{err: errors.New("netgate: denied host")})

	for i := 0; i < 3; i++ {
		if _, err := rec.Generate(context.Background(), "compose", "prompt"); err == nil {
			t.Fatal("Generate err = nil, want отказ слота")
		}
	}

	count, role, msg, at := rec.Stats()
	if count != 3 {
		t.Fatalf("отказов = %d, want 3", count)
	}
	if role != "compose" {
		t.Fatalf("роль последнего отказа = %q, want compose", role)
	}
	if !strings.Contains(msg, "netgate: denied host") {
		t.Fatalf("текст последнего отказа = %q, want причину", msg)
	}
	if at.IsZero() {
		t.Fatal("время отказа не записано")
	}
}

// TestSlotRecorderWithoutSlot — слот не подключён: отказ маршрута и ноль
// отказов модели (вызова не было).
func TestSlotRecorderWithoutSlot(t *testing.T) {
	rec := workshop.NewSlotRecorder(nil)
	if _, err := rec.Generate(context.Background(), "compose", "prompt"); !errors.Is(err, workshop.ErrRouteNotWired) {
		t.Fatalf("err = %v, want ErrRouteNotWired", err)
	}
	if count, _, _, _ := rec.Stats(); count != 0 {
		t.Fatalf("отказов = %d, want 0", count)
	}
}
