package core_test

import (
	"context"
	"runtime"
	"sync"
	"testing"
	"time"

	"tns65/internal/core"
	"tns65/internal/testkit"
)

// TestTurnPriority — бюджет четырёх ядер с приоритетом хода (T-03-17, «Проверка»):
// при активном ходе запросов мастерской к слоту ноль, семафор задач не выше трёх,
// после хода задачи продолжаются. Тест на семафоре и подставном слоте testkit;
// задержки движутся подставными часами, а не реальным временем.
func TestTurnPriority(t *testing.T) {
	// runTask повторяет путь воркера мастерской (scheduler.runOne): слот ковки
	// берётся с разрешения ядра, затем вызывается подставной слот.
	runTask := func(sched *core.Scheduler, slot *testkit.FakeSlot, role string) {
		release := sched.AcquireWorkshop()
		defer release()
		_, _ = slot.Generate(context.Background(), role, "")
	}
	t.Run("активный ход держит слот: запросов к слоту ноль, после хода задачи идут", func(t *testing.T) {
		sched := core.NewScheduler()
		slot := testkit.NewFakeSlot()
		slot.SetResponse("", "ок")

		guard := sched.BeginTurn()

		var wg sync.WaitGroup
		for _, role := range []string{"sediment", "style"} {
			wg.Add(1)
			go func(role string) {
				defer wg.Done()
				runTask(sched, slot, role)
			}(role)
		}

		// Обе задачи дошли до планировщика и стоят у сжатого семафора.
		waitFor(t, "две задачи ждут слот", func() bool {
			return sched.WorkshopWaiting() == 2
		})

		if got := slot.Calls(); got != 0 {
			t.Fatalf("запросов к слоту при активном ходе = %d, want 0", got)
		}
		if got := sched.WorkshopBusy(); got != 0 {
			t.Fatalf("занятых слотов при активном ходе = %d, want 0", got)
		}

		guard.End()
		wg.Wait()

		if got := slot.Calls(); got != 2 {
			t.Fatalf("запросов к слоту после хода = %d, want 2", got)
		}
		if got := sched.WorkshopBusy(); got != 0 {
			t.Fatalf("занятых слотов после хода = %d, want 0", got)
		}
		if got := sched.WorkshopWaiting(); got != 0 {
			t.Fatalf("ожидающих слот после хода = %d, want 0", got)
		}
	})

	t.Run("семафор мастерской не выше трёх задач", func(t *testing.T) {
		sched := core.NewScheduler()
		clock := testkit.NewClock()
		slot := testkit.NewFakeSlot()
		slot.SetResponse("", "ок")
		slot.SetClock(clock)
		slot.SetDelay(time.Second)

		roles := []string{"analysis", "forge_plan", "complement", "horoscope", "pythia"}
		var wg sync.WaitGroup
		for _, role := range roles {
			wg.Add(1)
			go func(role string) {
				defer wg.Done()
				runTask(sched, slot, role)
			}(role)
		}

		// Три слота заняты, две задачи стоят в очереди к семафору.
		waitFor(t, "три слота заняты и две задачи ждут", func() bool {
			return sched.WorkshopBusy() == core.WorkshopSlots && sched.WorkshopWaiting() == 2
		})

		// Слот считает вызов до подписки на часы, поэтому перед Advance ждём
		// фактической регистрации таймеров трёх занятых слотов — иначе Advance
		// пройдёт мимо ещё не зарегистрированного таймера и задача не выпустится.
		waitFor(t, "три таймера занятых слотов зарегистрированы", func() bool {
			return clock.PendingTimers() >= core.WorkshopSlots
		})
		if got := slot.Calls(); got != core.WorkshopSlots {
			t.Fatalf("вошло в слот = %d, want %d", got, core.WorkshopSlots)
		}

		// Выпускаем первую тройку по подставным часам; следом входят две оставшиеся.
		clock.Advance(time.Second)
		waitFor(t, "все пять задач вошли в слот", func() bool {
			return slot.Calls() == len(roles)
		})
		// Та же гонка для второй пары: ждём регистрации двух новых таймеров.
		waitFor(t, "два новых таймера зарегистрированы", func() bool {
			return clock.PendingTimers() >= len(roles)-core.WorkshopSlots
		})
		clock.Advance(time.Second)
		wg.Wait()

		if got := slot.Calls(); got != len(roles) {
			t.Fatalf("всего запросов к слоту = %d, want %d", got, len(roles))
		}
		if got := sched.WorkshopBusy(); got != 0 {
			t.Fatalf("занятых слотов в конце = %d, want 0", got)
		}
		if got := sched.WorkshopWaiting(); got != 0 {
			t.Fatalf("ожидающих слот в конце = %d, want 0", got)
		}
	})

	t.Run("ход не ждёт освобождения слота: BeginTurn при занятых трёх", func(t *testing.T) {
		sched := core.NewScheduler()
		slot := testkit.NewFakeSlot()
		slot.SetResponse("", "ок")

		// Заняли все три слота напрямую, не трогая слот генерации.
		release := []func(){sched.AcquireWorkshop(), sched.AcquireWorkshop(), sched.AcquireWorkshop()}
		if got := sched.WorkshopBusy(); got != core.WorkshopSlots {
			t.Fatalf("занято слотов = %d, want %d", got, core.WorkshopSlots)
		}

		// BeginTurn при занятых слотах возвращается немедленно: ход не ждёт ковки.
		guardCh := make(chan *core.TurnGuard, 1)
		go func() { guardCh <- sched.BeginTurn() }()
		var guard *core.TurnGuard
		select {
		case guard = <-guardCh:
		case <-time.After(time.Second):
			t.Fatalf("BeginTurn ждёт освобождения слотов мастерской")
		}

		// Пока идёт ход, слот генерации не получает ни одного запроса.
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			runTask(sched, slot, "style")
		}()
		waitFor(t, "задача ждёт конца хода", func() bool {
			return sched.WorkshopWaiting() == 1
		})
		if got := slot.Calls(); got != 0 {
			t.Fatalf("запросов к слоту при ходе = %d, want 0", got)
		}

		// После End хода и освобождения слотов задача продолжается.
		guard.End()
		for _, rel := range release {
			rel()
		}
		wg.Wait()
		if got := slot.Calls(); got != 1 {
			t.Fatalf("запросов к слоту после хода = %d, want 1", got)
		}
	})
}

// TestNewSchedulerKeepsGOMAXPROCS — конструктор не меняет число потоков Go
// (D-091): решение о GOMAXPROCS принимает запуск программы.
func TestNewSchedulerKeepsGOMAXPROCS(t *testing.T) {
	old := runtime.GOMAXPROCS(2)
	t.Cleanup(func() { runtime.GOMAXPROCS(old) })

	_ = core.NewScheduler()

	if got := runtime.GOMAXPROCS(0); got != 2 {
		t.Fatalf("GOMAXPROCS после NewScheduler = %d, want 2", got)
	}
}

// waitFor ждёт условия с ограничением по реальному времени. Задержки в тесте
// движутся подставными часами; реальное время здесь — лишь страховка синхронизации
// горутин, работающих с БД и слотом.
func waitFor(t *testing.T, name string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("не дождались: %s", name)
		}
		time.Sleep(time.Millisecond)
	}
}
