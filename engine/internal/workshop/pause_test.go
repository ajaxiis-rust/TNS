package workshop_test

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"tns65/internal/db"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

func TestPauseBoundaries(t *testing.T) {
	cases := []struct {
		name   string
		idle   time.Duration
		closed bool
		night  bool
		heavy  bool
	}{
		{"7:59:59 закрытая — только тяжёлое", 8*time.Hour - time.Second, true, false, true},
		{"8:00 закрытая — ночь", 8 * time.Hour, true, true, false},
		{"8:00 открытая — тяжёлое", 8 * time.Hour, false, false, true},
		{"3:00 — тяжёлое", 3 * time.Hour, true, false, true},
		{"2:59:59 — ни одного окна", 3*time.Hour - time.Second, true, false, false},
		{"9:00 открытая — тяжёлое", 9 * time.Hour, false, false, true},
		{"9:00 закрытая — ночь", 9 * time.Hour, true, true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := workshop.NightWindow(c.idle, c.closed); got != c.night {
				t.Fatalf("NightWindow(%v, closed=%v) = %v, want %v", c.idle, c.closed, got, c.night)
			}
			if got := workshop.HeavyWindow(c.idle, c.closed); got != c.heavy {
				t.Fatalf("HeavyWindow(%v, closed=%v) = %v, want %v", c.idle, c.closed, got, c.heavy)
			}
		})
	}
}

// TestPauseSteps — пороги простоя видов (D-095): forge_plan — 10 минут, style —
// час, прочие виды — три часа; граница включительная.
func TestPauseSteps(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs: %v", err)
	}
	defer world.Close()

	forge := insertQueueOrder(t, world, workshop.KindForgePlan, "2026-01-01T10:00:00Z", "2026-01-01T10:00:00Z")
	style := insertQueueOrder(t, world, workshop.KindStyle, "2026-01-01T10:01:00Z", "2026-01-01T10:01:00Z")
	heavy := insertQueueOrder(t, world, workshop.KindSediment, "2026-01-01T10:02:00Z", "2026-01-01T10:02:00Z")

	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(world, clk, nil, nil)

	// 9:59 — forge_plan ещё не дозрел.
	clk.Advance(10*time.Minute - time.Second)
	if o, err := s.Next(false); err != nil || o != nil {
		t.Fatalf("Next(9:59) = %+v, %v, want nil", o, err)
	}
	// 10:00 — допускается один forge_plan.
	clk.Advance(time.Second)
	if o, err := s.Next(false); err != nil || o == nil || o.ID != forge {
		t.Fatalf("Next(10:00) = %+v, %v, want forge_plan %d", o, err, forge)
	}
	removeOrder(t, world, forge)

	// 59:59 — style ещё не дозрел, ровно час — допускается.
	clk.Advance(50*time.Minute - time.Second)
	if o, err := s.Next(false); err != nil || o != nil {
		t.Fatalf("Next(59:59) = %+v, %v, want nil", o, err)
	}
	clk.Advance(time.Second)
	if o, err := s.Next(false); err != nil || o == nil || o.ID != style {
		t.Fatalf("Next(1:00) = %+v, %v, want style %d", o, err, style)
	}
	removeOrder(t, world, style)

	// 2:59:59 — тяжёлый вид ещё не дозрел, ровно три часа — допускается.
	clk.Advance(2*time.Hour - time.Second)
	if o, err := s.Next(false); err != nil || o != nil {
		t.Fatalf("Next(2:59:59) = %+v, %v, want nil", o, err)
	}
	clk.Advance(time.Second)
	if o, err := s.Next(false); err != nil || o == nil || o.ID != heavy {
		t.Fatalf("Next(3:00) = %+v, %v, want sediment %d", o, err, heavy)
	}
}

// TestPauseFromLastActive — таймер, заведённый от последней активности мира
// (T-21-05), сразу показывает простой прошлого простоя, а не отсчёт от запуска
// ядра: час молчания, два часа у планировщика.
func TestPauseFromLastActive(t *testing.T) {
	clk := testkit.NewClock()
	tm := workshop.NewPauseTimer(clk)
	tm.SetLastActive(clk.Now().Add(-time.Hour))
	if got := tm.Silence(); got != time.Hour {
		t.Fatalf("час молчания от последней активности = %v, want 1h", got)
	}

	// Планировщик получает тот же момент от воркера при открытии мира.
	s := workshop.NewScheduler(nil, clk, nil, nil)
	s.SetLastActive(clk.Now().Add(-2 * time.Hour))
	if got := s.Idle(); got != 2*time.Hour {
		t.Fatalf("два часа молчания = %v, want 2h", got)
	}
	if got := s.Now(); !got.Equal(clk.Now()) {
		t.Fatalf("Now = %v, want %v", got, clk.Now())
	}

	// Нулевое время отсчёт не сбрасывает: остаётся прошлая активность.
	tm.SetLastActive(time.Time{})
	if got := tm.Silence(); got != time.Hour {
		t.Fatalf("нулевое время сбросило отсчёт: %v, want 1h", got)
	}
}

// recordSlot — слот, записывающий порядок ролей и максимум одновременных вызовов.
type recordSlot struct {
	mu        sync.Mutex
	roles     []string
	inFlight  int
	maxFlight int
}

func (s *recordSlot) Generate(_ context.Context, role, _ string) (string, error) {
	s.mu.Lock()
	s.inFlight++
	if s.inFlight > s.maxFlight {
		s.maxFlight = s.inFlight
	}
	s.roles = append(s.roles, role)
	s.mu.Unlock()

	// Короткая пауза расширяет окно пересечения для детектора одновременности;
	// к таймеру паузы (testkit.Clock) это не относится.
	time.Sleep(2 * time.Millisecond)

	s.mu.Lock()
	s.inFlight--
	s.mu.Unlock()
	return "ok", nil
}

func TestSchedulerOrder(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "world(a).db")

	w, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(w, "world", "shared"); err != nil {
		w.Close()
		t.Fatalf("Migrate: %v", err)
	}
	w.Close()

	h, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs: %v", err)
	}
	defer h.Close()

	insert := func(kind workshop.Kind, notBefore, created string) {
		t.Helper()
		insertQueueOrder(t, h, kind, notBefore, created)
	}

	// Порядок — (not_before, created_at, id).
	insert(workshop.KindStyle, "2026-01-01T10:00:00Z", "2026-01-01T10:00:00Z")
	insert(workshop.KindSediment, "2026-01-01T11:00:00Z", "2026-01-01T10:00:00Z")
	insert(workshop.KindComplement, "2026-01-01T10:30:00Z", "2026-01-01T10:30:00Z")
	insert(workshop.KindHoroscope, "2026-01-01T10:00:00Z", "2026-01-01T09:00:00Z")
	// Равные not_before и created_at с style, но вставлен позже — позже по id.
	insert(workshop.KindSediment, "2026-01-01T10:00:00Z", "2026-01-01T10:00:00Z")

	clk := testkit.NewClock()
	startClock(clk)

	slot := &recordSlot{}
	s := workshop.NewScheduler(h, clk, slot, nil)
	workshop.SetFallbackSlot(slot)
	t.Cleanup(func() { workshop.SetFallbackSlot(nil) })
	clk.Advance(4 * time.Hour) // простой выше всех порогов видов

	// Раньше всех по (not_before, created_at) — гороскоп.
	o, err := s.Next(false)
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	if o == nil || o.Kind != workshop.KindHoroscope {
		t.Fatalf("Next = %+v, want horoscope", o)
	}

	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run: %v", err)
	}

	want := []string{"horoscope", "style", "sediment", "complement", "sediment"}
	if len(slot.roles) != len(want) {
		t.Fatalf("исполнено заказов: %d (%v), want %d", len(slot.roles), slot.roles, len(want))
	}
	for i := range want {
		if slot.roles[i] != want[i] {
			t.Fatalf("порядок исполнения = %v, want %v", slot.roles, want)
		}
	}
	if slot.maxFlight != 1 {
		t.Fatalf("одновременных запросов к слоту: %d, want 1", slot.maxFlight)
	}
}
