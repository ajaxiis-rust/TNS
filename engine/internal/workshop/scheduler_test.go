package workshop_test

import (
	"context"
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

// TestSchedulerWorker — воркер мастерской на фейковых часах (T-20-04): заказ
// sediment доходит до исполнителя только после порога простоя вида (3 часа),
// на 10 минутах остаётся queued.
func TestSchedulerWorker(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	order := insertSedimentOrder(t, world, 1, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")

	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(world, clk, nil, nil)

	var runs int32
	s.SetSedimentRunner(func(_ context.Context, h *db.Handle, o *workshop.Order, _ *journal.Logger) (workshop.SedimentOutcome, error) {
		atomic.AddInt32(&runs, 1)
		_, err := h.Exec("workshop_queue",
			`UPDATE workshop_queue SET status = ? WHERE id = ?`, string(workshop.StatusDone), o.ID)
		return workshop.SedimentWrite, err
	})

	// Простой меньше порога: заказ sediment не запускается, очередь не тронута.
	clk.Advance(10 * time.Minute)
	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run(10m): %v", err)
	}
	if got := atomic.LoadInt32(&runs); got != 0 {
		t.Fatalf("до порога простоя исполнитель вызван %d раз, want 0", got)
	}
	if got := orderStatus(t, world, order); got != string(workshop.StatusQueued) {
		t.Fatalf("до порога простоя статус заказа = %q, want queued", got)
	}

	// Простой выше порога: исполнитель получил заказ, статус закрыт исходом.
	clk.Advance(4 * time.Hour)
	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run(4h): %v", err)
	}
	if got := atomic.LoadInt32(&runs); got != 1 {
		t.Fatalf("после порога простоя исполнитель вызван %d раз, want 1", got)
	}
	if got := orderStatus(t, world, order); got != string(workshop.StatusDone) {
		t.Fatalf("после порога простоя статус заказа = %q, want done", got)
	}

	// Повторный тик заказ не исполняет: исполненные в прогоне не возвращаются.
	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run(повтор): %v", err)
	}
	if got := atomic.LoadInt32(&runs); got != 1 {
		t.Fatalf("повторный тик вызвал исполнителя %d раз, want 1", got)
	}
}

// TestSchedulerSedimentOutcome — исход оседания ложится чекпойнтом, dup_skip не
// закрывает заказ отказом, а статус пишет только планировщик (D-077).
func TestSchedulerSedimentOutcome(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	dup := insertSedimentOrder(t, world, 1, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
	reject := insertSedimentOrder(t, world, 2, "2026-01-01T00:00:01Z", "2026-01-01T00:00:01Z")

	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(world, clk, nil, nil)
	s.SetSedimentRunner(func(_ context.Context, _ *db.Handle, o *workshop.Order, _ *journal.Logger) (workshop.SedimentOutcome, error) {
		if o.ID == dup {
			return workshop.SedimentDupSkip, nil
		}
		return workshop.SedimentCensorReject, errors.New("цензор отказал")
	})
	clk.Advance(4 * time.Hour)

	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run: %v", err)
	}

	status, _, checkpoint := orderLifecycle(t, world, dup)
	if status != string(workshop.StatusDone) || checkpoint != string(workshop.SedimentDupSkip) {
		t.Fatalf("dup_skip: status=%q checkpoint=%q, want done/dup_skip", status, checkpoint)
	}
	status, _, checkpoint = orderLifecycle(t, world, reject)
	if status != string(workshop.StatusFailed) || checkpoint != string(workshop.SedimentCensorReject) {
		t.Fatalf("censor_reject: status=%q checkpoint=%q, want failed/censor_reject", status, checkpoint)
	}
}

// TestSchedulerWorkerNoWorld — тик воркера без активного мира не падает:
// хэндла нет, Run возвращает пустую очередь на любом простое.
func TestSchedulerWorkerNoWorld(t *testing.T) {
	clk := testkit.NewClock()
	s := workshop.NewScheduler(nil, clk, nil, nil)

	for _, d := range []time.Duration{0, 10 * time.Minute, 4 * time.Hour} {
		clk.Advance(d)
		if err := s.Run(context.Background(), false); err != nil {
			t.Fatalf("Run без активного мира (молчание %v): %v", d, err)
		}
	}

	// Закрытая глава открывает ночное окно — без мира тик так же пуст.
	clk.Advance(5 * time.Hour)
	if err := s.Run(context.Background(), true); err != nil {
		t.Fatalf("Run без активного мира (ночь): %v", err)
	}
}

// probeSlot — слот, снимающий статус заказа в момент исполнения.
type probeSlot struct {
	h    *db.Handle
	id   int64
	out  string
	err  error
	seen []string
}

func (p *probeSlot) Generate(_ context.Context, _, _ string) (string, error) {
	var status string
	if err := p.h.QueryRow(`SELECT status FROM workshop_queue WHERE id = ?`, p.id).Scan(&status); err != nil {
		return "", err
	}
	p.seen = append(p.seen, status)
	return p.out, p.err
}

// startClock сдвигает фейковые часы к текущему моменту: сроки строк очереди
// (not_before) ставятся реальным временем постановки, поэтому часы теста должны
// быть не позже него.
func startClock(clk *testkit.Clock) {
	clk.Advance(time.Since(time.Unix(0, 0).UTC()) + time.Minute)
}

// insertQueueOrder ставит заказ вида kind в очередь мира со сроком готовности
// not_before и временем создания created.
func insertQueueOrder(t *testing.T, h *db.Handle, kind workshop.Kind, notBefore, created string) int64 {
	t.Helper()
	res, err := h.Exec("workshop_queue",
		`INSERT INTO workshop_queue (kind, payload_json, status, resumable, attempts, created_at, not_before) VALUES (?, '{}', 'queued', 0, 0, ?, ?)`,
		string(kind), created, notBefore)
	if err != nil {
		t.Fatalf("INSERT workshop_queue: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("workshop_queue id: %v", err)
	}
	return id
}

// removeOrder снимает заказ, чтобы следующий порог проверялся на другой строке.
func removeOrder(t *testing.T, h *db.Handle, id int64) {
	t.Helper()
	if err := workshop.Cancel(h, id); err != nil {
		t.Fatalf("Cancel %d: %v", id, err)
	}
}

// orderLifecycle читает статус, число попыток и чекпойнт заказа.
func orderLifecycle(t *testing.T, h *db.Handle, id int64) (string, int, string) {
	t.Helper()
	var status, checkpoint string
	var attempts int
	if err := h.QueryRow(
		`SELECT status, attempts, COALESCE(checkpoint_json, '') FROM workshop_queue WHERE id = ?`, id).
		Scan(&status, &attempts, &checkpoint); err != nil {
		t.Fatalf("SELECT заказа %d: %v", id, err)
	}
	return status, attempts, checkpoint
}

// TestSchedulerOrderLifecycle — заказ проходит running → done с чекпойнтом
// ответа (T-21-03): в момент исполнения заказ в running, повторный тик его не
// берёт.
func TestSchedulerOrderLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	order := insertQueueOrder(t, world, workshop.KindForgePlan, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")

	slot := &probeSlot{h: world, id: order, out: "план ковки"}
	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(world, clk, slot, nil)
	workshop.SetFallbackSlot(slot)
	t.Cleanup(func() { workshop.SetFallbackSlot(nil) })
	clk.Advance(10 * time.Minute)

	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(slot.seen) != 1 || slot.seen[0] != string(workshop.StatusRunning) {
		t.Fatalf("заказ пришёл в слот со статусами %v, want [running]", slot.seen)
	}
	status, attempts, checkpoint := orderLifecycle(t, world, order)
	if status != string(workshop.StatusDone) {
		t.Fatalf("статус заказа = %q, want done", status)
	}
	if attempts != 1 {
		t.Fatalf("attempts = %d, want 1", attempts)
	}
	if checkpoint != "план ковки" {
		t.Fatalf("checkpoint = %q, want ответ слота", checkpoint)
	}

	// Повторный тик done не исполняет.
	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run(повтор): %v", err)
	}
	if len(slot.seen) != 1 {
		t.Fatalf("повторный тик вызвал слот %d раз, want 1", len(slot.seen))
	}
}

// TestSchedulerOrderFailure — сбой заказа закрывает его failed с попыткой и не
// останавливает прогон (T-21-03): второй заказ тоже исполняется, повторный тик
// failed не берёт.
func TestSchedulerOrderFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	first := insertQueueOrder(t, world, workshop.KindForgePlan, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
	second := insertQueueOrder(t, world, workshop.KindForgePlan, "2026-01-01T00:00:01Z", "2026-01-01T00:00:01Z")

	slot := testkit.NewFakeSlot()
	slot.FailWith(errors.New("слот отказал"))
	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(world, clk, slot, nil)
	workshop.SetFallbackSlot(slot)
	t.Cleanup(func() { workshop.SetFallbackSlot(nil) })
	clk.Advance(10 * time.Minute)

	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run на сбое заказа вернул ошибку: %v", err)
	}
	if got := slot.Calls(); got != 2 {
		t.Fatalf("слот вызван %d раз, want 2 (прогон не встал на первом сбое)", got)
	}
	for _, id := range []int64{first, second} {
		status, attempts, _ := orderLifecycle(t, world, id)
		if status != string(workshop.StatusFailed) {
			t.Fatalf("статус заказа %d = %q, want failed", id, status)
		}
		if attempts != 1 {
			t.Fatalf("attempts заказа %d = %d, want 1", id, attempts)
		}
	}

	// Повторный тик failed не исполняет.
	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run(повтор): %v", err)
	}
	if got := slot.Calls(); got != 2 {
		t.Fatalf("повторный тик вызвал слот %d раз, want 2", got)
	}
}

// TestOrderRunnerRegistry — реестр исполнителей по виду заказа (T-21-04): каждый
// вид отдан своему runner'у, заказы рождения (analysis, forge_plan) — общему
// ExecuteBirthOrders (T-22-14). Без зависимостей каждый runner отвечает своей
// ошибкой.
func TestOrderRunnerRegistry(t *testing.T) {
	runners := workshop.NewOrderRunners()
	want := map[workshop.Kind]string{
		workshop.KindAnalysis:   "workshop: заказ рождения без хэндлов мира, forge и слота мастерской",
		workshop.KindForgePlan:  "workshop: заказ рождения без хэндлов мира, forge и слота мастерской",
		workshop.KindHoroscope:  "workshop: заказ horoscope без хэндлов мира и литературной базы",
		workshop.KindPythia:     "workshop: заказ pythia без хэндлов мира и литературной базы",
		workshop.KindEpoch:      "workshop: заказ epoch без хэндлов мира и литературной базы",
		workshop.KindStyle:      "workshop: заказ style без литературной базы",
		workshop.KindComplement: "workshop: заказ complement без хэндлов мира и литературной базы",
		workshop.KindEdit:       "workshop: заказ edit без мира и слота мастерской",
	}
	if len(runners) != len(want) {
		t.Fatalf("реестр исполнителей: %d видов, want %d", len(runners), len(want))
	}
	for kind, msg := range want {
		run, ok := runners[kind]
		if !ok || run == nil {
			t.Fatalf("вид %s без исполнителя в реестре", kind)
		}
		_, err := run(context.Background(), workshop.RunnerDeps{}, &workshop.Order{Kind: kind, Payload: "{}"})
		if err == nil {
			t.Fatalf("исполнитель вида %s без зависимостей не отказал", kind)
		}
		if err.Error() != msg {
			t.Fatalf("исполнитель вида %s ответил %q, want %q (вид ушёл не в свой runner)", kind, err, msg)
		}
	}
}

// TestSchedulerKindDispatch — диспетчер по виду (T-21-04): заказ каждого вида
// реестра исполняется своим runner'ом и закрывается done с чекпойнтом ответа;
// виды вне реестра (analysis, forge_plan) по-прежнему уходят в слот.
func TestSchedulerKindDispatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	registered := []workshop.Kind{
		workshop.KindHoroscope, workshop.KindPythia, workshop.KindEpoch,
		workshop.KindStyle, workshop.KindComplement, workshop.KindEdit,
	}
	seen := map[workshop.Kind]int{}
	runners := make(map[workshop.Kind]workshop.OrderRunner, len(registered))
	for _, kind := range registered {
		kind := kind
		runners[kind] = func(_ context.Context, _ workshop.RunnerDeps, o *workshop.Order) (string, error) {
			seen[kind]++
			return "runner:" + string(o.Kind), nil
		}
	}

	orders := make(map[workshop.Kind]int64, len(registered)+2)
	created := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	nb := "2026-01-01T09:00:00Z"
	for i, kind := range registered {
		orders[kind] = insertQueueOrder(t, world, kind, nb, created.Add(time.Duration(i)*time.Second).Format(time.RFC3339))
	}
	slotted := []workshop.Kind{workshop.KindAnalysis, workshop.KindForgePlan}
	for i, kind := range slotted {
		orders[kind] = insertQueueOrder(t, world, kind, nb, created.Add(time.Duration(10+i)*time.Second).Format(time.RFC3339))
	}

	slot := testkit.NewFakeSlot()
	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(world, clk, slot, nil)
	s.SetOrderRunners(runners, workshop.RunnerDeps{World: world})
	workshop.SetFallbackSlot(slot)
	t.Cleanup(func() { workshop.SetFallbackSlot(nil) })
	// Простой выше всех порогов видов: прозаические и тяжёлые виды допустимы.
	clk.Advance(4 * time.Hour)

	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run: %v", err)
	}

	for _, kind := range registered {
		if got := seen[kind]; got != 1 {
			t.Fatalf("runner вида %s вызван %d раз, want 1", kind, got)
		}
		status, _, checkpoint := orderLifecycle(t, world, orders[kind])
		if status != string(workshop.StatusDone) {
			t.Fatalf("статус заказа %s = %q, want done", kind, status)
		}
		if want := "runner:" + string(kind); checkpoint != want {
			t.Fatalf("чекпойнт заказа %s = %q, want %q", kind, checkpoint, want)
		}
	}
	if got := slot.Calls(); got != len(slotted) {
		t.Fatalf("слот вызван %d раз, want %d (только виды вне реестра)", got, len(slotted))
	}
	for _, kind := range slotted {
		if got := seen[kind]; got != 0 {
			t.Fatalf("вид %s ушёл в runner %d раз, want слот", kind, got)
		}
		if status, _, _ := orderLifecycle(t, world, orders[kind]); status != string(workshop.StatusDone) {
			t.Fatalf("статус заказа %s = %q, want done", kind, status)
		}
	}
}

// TestSchedulerUnregisteredKindFails — вид без раннера и без тестовой шины
// закрывается failed (T-29-03): сырой слот запасным путём не зовётся.
func TestSchedulerUnregisteredKindFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	order := insertQueueOrder(t, world, workshop.KindAnalysis, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")

	slot := testkit.NewFakeSlot()
	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(world, clk, slot, nil)
	clk.Advance(4 * time.Hour)

	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := slot.Calls(); got != 0 {
		t.Fatalf("слот без тестовой шины вызван %d раз, want 0", got)
	}
	status, attempts, _ := orderLifecycle(t, world, order)
	if status != string(workshop.StatusFailed) {
		t.Fatalf("статус заказа без исполнителя = %q, want failed", status)
	}
	if attempts != 1 {
		t.Fatalf("attempts = %d, want 1", attempts)
	}
}

// TestSchedulerNightPythia — ночной заказ Пифии (T-21-06, D-195): вне ночного
// окна заказ не ставится, в ночном — в очередь встаёт KindPythia за день
// последней главы и исполнитель пополняет карту; повтор тика в тот же день
// заказ не дублирует и слот не дёргает.
func TestSchedulerNightPythia(t *testing.T) {
	dir := t.TempDir()
	worldPath := filepath.Join(dir, "world(a).db")
	litPath := filepath.Join(dir, "literary.db")
	newDB(t, worldPath, "world", "shared")
	newDB(t, litPath, "literary")
	seedPythiaMeta(t, worldPath, "простолюдин")

	world, err := db.OpenWriterAs(worldPath, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()
	lit, err := db.OpenWriterAs(litPath, db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(literary): %v", err)
	}
	defer lit.Close()

	seedPythiaHeroCard(t, world, "ENTJ")
	seedPythiaTurns(t, world)
	const day = 2
	if _, err := world.Exec("book_chapters",
		`INSERT INTO book_chapters (day, title, status, kind) VALUES (?, 'Глава 2', 'closed', 'chapter')`, day); err != nil {
		t.Fatalf("INSERT book_chapters: %v", err)
	}

	slot := testkit.NewFakeSlot()
	slot.SetResponse("pythia", pythiaOutput("INTP"))
	workshop.SetSlot(slot)
	defer workshop.SetSlot(nil)

	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(world, clk, nil, nil)
	s.SetOrderRunners(workshop.NewOrderRunners(), workshop.RunnerDeps{World: world, Literary: lit, Slot: slot})

	// Простой 10 минут: ночного заказа нет.
	clk.Advance(10 * time.Minute)
	if night := workshop.NightWindow(s.Idle(), true); night {
		t.Fatalf("простой %v при закрытой главе — ночное окно, want нет", s.Idle())
	}
	if placed, err := workshop.EnsurePythiaDemand(world, workshop.NightWindow(s.Idle(), true)); err != nil || placed {
		t.Fatalf("EnsurePythiaDemand(день) = (%v, %v), want (false, nil)", placed, err)
	}
	var orders int
	if err := world.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE kind = ?`, string(workshop.KindPythia)).Scan(&orders); err != nil {
		t.Fatalf("COUNT(workshop_queue): %v", err)
	}
	if orders != 0 {
		t.Fatalf("вне ночного окна заказов pythia = %d, want 0", orders)
	}
	if got := countAtlasDay(t, world, day); got != 0 {
		t.Fatalf("вне ночного окна карта дня пополнена: %d строк, want 0", got)
	}
	if got := slot.Calls(); got != 0 {
		t.Fatalf("вне ночного окна слот Пифии вызван %d раз, want 0", got)
	}

	// Ночное окно: заказ за день последней главы книги и его исполнение.
	clk.Advance(8 * time.Hour)
	if night := workshop.NightWindow(s.Idle(), true); !night {
		t.Fatalf("простой %v при закрытой главе — не ночное окно", s.Idle())
	}
	if placed, err := workshop.EnsurePythiaDemand(world, workshop.NightWindow(s.Idle(), true)); err != nil || !placed {
		t.Fatalf("EnsurePythiaDemand(ночь) = (%v, %v), want (true, nil)", placed, err)
	}
	if err := world.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE kind = ?`, string(workshop.KindPythia)).Scan(&orders); err != nil {
		t.Fatalf("COUNT(workshop_queue): %v", err)
	}
	if orders != 1 {
		t.Fatalf("в ночном окне заказов pythia = %d, want 1", orders)
	}
	if err := s.Run(context.Background(), true); err != nil {
		t.Fatalf("Run: %v", err)
	}
	rows := countAtlasDay(t, world, day)
	if rows == 0 {
		t.Fatal("в ночном окне заказ pythia не пополнил карту дня")
	}
	if got := slot.Calls(); got != 1 {
		t.Fatalf("в ночном окне слот Пифии вызван %d раз, want 1", got)
	}

	// Повтор ночного тика карту не дублирует, заказ не ставит и слот не дёргает.
	if placed, err := workshop.EnsurePythiaDemand(world, workshop.NightWindow(s.Idle(), true)); err != nil || placed {
		t.Fatalf("EnsurePythiaDemand(повтор) = (%v, %v), want (false, nil)", placed, err)
	}
	if err := world.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE kind = ?`, string(workshop.KindPythia)).Scan(&orders); err != nil {
		t.Fatalf("COUNT(workshop_queue): %v", err)
	}
	if orders != 1 {
		t.Fatalf("после повтора заказов pythia = %d, want 1", orders)
	}
	if err := s.Run(context.Background(), true); err != nil {
		t.Fatalf("Run(повтор): %v", err)
	}
	if got := countAtlasDay(t, world, day); got != rows {
		t.Fatalf("повторный ночной тик добавил строк карты: %d → %d", rows, got)
	}
	if got := slot.Calls(); got != 1 {
		t.Fatalf("повторный ночной тик вызвал слот %d раз, want 1", got)
	}
}

// TestSchedulerPrune — уборка закрытых строк (D-096): done/failed старше семи
// суток удаляются, недавние закрытые, снятые и живые строки остаются.
func TestSchedulerPrune(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	insert := func(kind workshop.Kind, status, finished string) int64 {
		t.Helper()
		var fin any
		if finished != "" {
			fin = finished
		}
		res, err := world.Exec("workshop_queue",
			`INSERT INTO workshop_queue (kind, payload_json, status, resumable, attempts, created_at, not_before, finished_at) VALUES (?, '{}', ?, 0, 0, '2025-12-01T00:00:00Z', '2025-12-01T00:00:00Z', ?)`,
			string(kind), status, fin)
		if err != nil {
			t.Fatalf("INSERT workshop_queue (%s/%s): %v", kind, status, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("workshop_queue id: %v", err)
		}
		return id
	}

	// Сроки закрытия — относительно текущего момента: часы теста сдвинуты к нему
	// же, поэтому граница хранения в семь суток проверяется без дат-констант.
	base := time.Now().UTC()
	old := base.Add(-8 * 24 * time.Hour).Format(time.RFC3339)
	recent := base.Add(-6 * 24 * time.Hour).Format(time.RFC3339)
	oldDone := insert(workshop.KindHoroscope, string(workshop.StatusDone), old)
	oldFailed := insert(workshop.KindStyle, string(workshop.StatusFailed), base.Add(-9*24*time.Hour).Format(time.RFC3339))
	recentDone := insert(workshop.KindHoroscope, string(workshop.StatusDone), recent)
	oldCancelled := insert(workshop.KindHoroscope, string(workshop.StatusCancelled), base.Add(-30*24*time.Hour).Format(time.RFC3339))
	failedNoFinish := insert(workshop.KindHoroscope, string(workshop.StatusFailed), "")
	queued := insert(workshop.KindHoroscope, string(workshop.StatusQueued), "")

	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(world, clk, nil, nil)
	if err := s.Prune(context.Background()); err != nil {
		t.Fatalf("Prune: %v", err)
	}

	alive := func(id int64) bool {
		var n int
		if err := world.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE id = ?`, id).Scan(&n); err != nil {
			t.Fatalf("SELECT заказа %d: %v", id, err)
		}
		return n > 0
	}
	for name, id := range map[string]int64{"старый done": oldDone, "старый failed": oldFailed} {
		if alive(id) {
			t.Fatalf("%s не удалён уборкой", name)
		}
	}
	for name, id := range map[string]int64{
		"недавний done": recentDone, "снятый": oldCancelled,
		"failed без finished_at": failedNoFinish, "queued": queued,
	} {
		if !alive(id) {
			t.Fatalf("%s удалён уборкой", name)
		}
	}
}

// TestSchedulerWakeupPriority — приоритет 1 очереди (D-201): пробуждение
// выбирается раньше заказа с более ранним not_before.
func TestSchedulerWakeupPriority(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	base := time.Now().UTC().Add(-time.Hour)
	style := insertQueueOrder(t, world, workshop.KindStyle,
		base.Format(time.RFC3339), base.Format(time.RFC3339))
	wakeup := insertQueueOrder(t, world, workshop.KindWakeup,
		base.Add(30*time.Minute).Format(time.RFC3339), base.Add(30*time.Minute).Format(time.RFC3339))

	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(world, clk, nil, nil)
	clk.Advance(4 * time.Hour)

	got, err := s.Next(false)
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	if got == nil || got.ID != wakeup {
		t.Fatalf("Next = %+v, want пробуждение %d раньше style %d", got, wakeup, style)
	}
}

// TestSchedulerRequeueCheckpoint — продолжение с места остановки (D-201):
// возобновляемый заказ после сбоя с чекпойнтом возвращается в очередь
// (RequeueAllowed), следующий тик получает чекпойнт и продолжает; работа с
// resumable=0 при сбое закрывается failed.
func TestSchedulerRequeueCheckpoint(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	res, err := world.Exec("workshop_queue",
		`INSERT INTO workshop_queue (kind, payload_json, status, resumable, attempts, created_at, not_before) VALUES (?, '{}', 'queued', 1, 0, ?, ?)`,
		string(workshop.KindWakeup), "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("INSERT workshop_queue: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("workshop_queue id: %v", err)
	}

	calls := 0
	runners := map[workshop.Kind]workshop.OrderRunner{
		workshop.KindWakeup: func(_ context.Context, _ workshop.RunnerDeps, o *workshop.Order) (string, error) {
			calls++
			if calls == 1 {
				return "частичный текст", errors.New("сбой после чекпойнта")
			}
			if o.Checkpoint != "частичный текст" {
				return "", errors.New("чекпойнт не прочитан")
			}
			return "готовый текст", nil
		},
	}

	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(world, clk, nil, nil)
	s.SetOrderRunners(runners, workshop.RunnerDeps{})
	clk.Advance(4 * time.Hour)

	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run(1): %v", err)
	}
	status, attempts, checkpoint := orderLifecycle(t, world, id)
	if status != string(workshop.StatusQueued) || checkpoint != "частичный текст" {
		t.Fatalf("после сбоя status=%q checkpoint=%q, want queued/частичный текст", status, checkpoint)
	}
	if attempts != 1 {
		t.Fatalf("attempts = %d, want 1", attempts)
	}

	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run(2): %v", err)
	}
	status, attempts, checkpoint = orderLifecycle(t, world, id)
	if status != string(workshop.StatusDone) || checkpoint != "готовый текст" {
		t.Fatalf("после продолжения status=%q checkpoint=%q, want done/готовый текст", status, checkpoint)
	}
	if attempts != 2 {
		t.Fatalf("attempts = %d, want 2", attempts)
	}
}
