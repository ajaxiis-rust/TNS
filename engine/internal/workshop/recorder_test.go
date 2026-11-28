package workshop_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"tns65/internal/models"
	"tns65/internal/workshop"
)

// failingSlot — слот, который отказывает как провайдер без доступа.
type failingSlot struct {
	err error
}

func (f failingSlot) Generate(context.Context, string, string) (string, error) {
	return "", f.err
}

// okSlot — слот, который отвечает: вызов считается, отказов нет.
type okSlot struct {
	out string
}

func (s okSlot) Generate(context.Context, string, string) (string, error) {
	return s.out, nil
}

// paramsRecSlot — слот с параметрами генерации: помнит params каждого вызова.
type paramsRecSlot struct {
	okSlot
	params []models.GenerateParams
}

func (s *paramsRecSlot) GenerateParams(ctx context.Context, role, prompt string, params models.GenerateParams) (string, error) {
	s.params = append(s.params, params)
	return s.Generate(ctx, role, prompt)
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

	stats := rec.Stats()
	if stats.Failures != 3 {
		t.Fatalf("отказов = %d, want 3", stats.Failures)
	}
	if stats.Calls != 3 {
		t.Fatalf("вызовов = %d, want 3", stats.Calls)
	}
	if stats.Role != "compose" {
		t.Fatalf("роль последнего отказа = %q, want compose", stats.Role)
	}
	if !strings.Contains(stats.Message, "netgate: denied host") {
		t.Fatalf("текст последнего отказа = %q, want причину", stats.Message)
	}
	if stats.At.IsZero() {
		t.Fatal("время отказа не записано")
	}
}

// TestSlotRecorderCountsCalls — карточка MCP показывает вызовы модели и на
// успешной ковке: иначе не отличить «через модель» от «словарями».
func TestSlotRecorderCountsCalls(t *testing.T) {
	rec := workshop.NewSlotRecorder(okSlot{out: "{}"})
	for i := 0; i < 4; i++ {
		if _, err := rec.Generate(context.Background(), "compose", "prompt"); err != nil {
			t.Fatalf("Generate: %v", err)
		}
	}
	stats := rec.Stats()
	if stats.Calls != 4 || stats.Failures != 0 {
		t.Fatalf("вызовов/отказов = %d/%d, want 4/0", stats.Calls, stats.Failures)
	}
}

// TestSlotRecorderWithoutSlot — слот не подключён: отказ маршрута и ноль
// вызовов модели (вызова не было).
func TestSlotRecorderWithoutSlot(t *testing.T) {
	rec := workshop.NewSlotRecorder(nil)
	if _, err := rec.Generate(context.Background(), "compose", "prompt"); !errors.Is(err, workshop.ErrRouteNotWired) {
		t.Fatalf("err = %v, want ErrRouteNotWired", err)
	}
	if stats := rec.Stats(); stats.Calls != 0 || stats.Failures != 0 {
		t.Fatalf("вызовов/отказов = %d/%d, want 0/0", stats.Calls, stats.Failures)
	}
}

// TestSlotRecorderPassesParams — состав роли не гасится обёрткой: параметры
// доходят до слота, а вызов с параметрами считается наравне с обычным.
func TestSlotRecorderPassesParams(t *testing.T) {
	temp := 0.4
	inner := &paramsRecSlot{okSlot: okSlot{out: "{}"}}
	rec := workshop.NewSlotRecorder(inner)

	if _, err := rec.GenerateParams(context.Background(), "compose", "prompt",
		models.GenerateParams{Temperature: &temp}); err != nil {
		t.Fatalf("GenerateParams: %v", err)
	}
	if len(inner.params) != 1 || inner.params[0].Temperature == nil || *inner.params[0].Temperature != temp {
		t.Fatalf("params = %+v, want температура %v", inner.params, temp)
	}
	if stats := rec.Stats(); stats.Calls != 1 || stats.Failures != 0 {
		t.Fatalf("вызовов/отказов = %d/%d, want 1/0", stats.Calls, stats.Failures)
	}
}
