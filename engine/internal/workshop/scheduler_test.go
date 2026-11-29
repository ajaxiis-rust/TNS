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
// sediment доходит до исполнителя только на тяжёлой ступени, на лёгкой
// остаётся queued.
func TestSchedulerWorker(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	order := insertSedimentOrder(t, world, 1, 50, "2026-01-01T00:00:00Z")

	clk := testkit.NewClock()
	s := workshop.NewScheduler(world, clk, nil, nil)

	var runs int32
	s.SetSedimentRunner(func(_ context.Context, h *db.Handle, o *workshop.Order, _ *journal.Logger) (workshop.SedimentOutcome, error) {
		atomic.AddInt32(&runs, 1)
		_, err := h.Exec("workshop_queue",
			`UPDATE workshop_queue SET status = ? WHERE id = ?`, string(workshop.StatusDone), o.ID)
		return workshop.SedimentWrite, err
	})

	// Лёгкая ступень: заказ sediment не запускается, очередь не тронута.
	clk.Advance(10 * time.Minute)
	if err := s.Run(context.Background()); err != nil {
		t.Fatalf("Run(light): %v", err)
	}
	if got := atomic.LoadInt32(&runs); got != 0 {
		t.Fatalf("на лёгкой ступени исполнитель вызван %d раз, want 0", got)
	}
	if got := orderStatus(t, world, order); got != string(workshop.StatusQueued) {
		t.Fatalf("на лёгкой ступени статус заказа = %q, want queued", got)
	}

	// Тяжёлая ступень: исполнитель получил заказ, статус закрыт исходом.
	clk.Advance(4 * time.Hour)
	if err := s.Run(context.Background()); err != nil {
		t.Fatalf("Run(heavy): %v", err)
	}
	if got := atomic.LoadInt32(&runs); got != 1 {
		t.Fatalf("на тяжёлой ступени исполнитель вызван %d раз, want 1", got)
	}
	if got := orderStatus(t, world, order); got != string(workshop.StatusDone) {
		t.Fatalf("на тяжёлой ступени статус заказа = %q, want done", got)
	}

	// Повторный тик заказ не исполняет: исполненные в прогоне не возвращаются.
	if err := s.Run(context.Background()); err != nil {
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

	dup := insertSedimentOrder(t, world, 1, 50, "2026-01-01T00:00:00Z")
	reject := insertSedimentOrder(t, world, 2, 40, "2026-01-01T00:00:01Z")

	clk := testkit.NewClock()
	s := workshop.NewScheduler(world, clk, nil, nil)
	s.SetSedimentRunner(func(_ context.Context, _ *db.Handle, o *workshop.Order, _ *journal.Logger) (workshop.SedimentOutcome, error) {
		if o.ID == dup {
			return workshop.SedimentDupSkip, nil
		}
		return workshop.SedimentCensorReject, errors.New("цензор отказал")
	})
	clk.Advance(4 * time.Hour)

	if err := s.Run(context.Background()); err != nil {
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
// хэндла нет, Run возвращает пустую очередь на любой ступени.
func TestSchedulerWorkerNoWorld(t *testing.T) {
	clk := testkit.NewClock()
	s := workshop.NewScheduler(nil, clk, nil, nil)

	for _, d := range []time.Duration{0, 10 * time.Minute, 4 * time.Hour} {
		clk.Advance(d)
		if err := s.Run(context.Background()); err != nil {
			t.Fatalf("Run без активного мира (молчание %v): %v", d, err)
		}
	}

	// Закрытая глава открывает ночное окно — без мира тик так же пуст.
	s.SetChapterClosed(true)
	clk.Advance(5 * time.Hour)
	if err := s.Run(context.Background()); err != nil {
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

// insertQueueOrder ставит заказ вида kind со ступенью step в очередь мира.
func insertQueueOrder(t *testing.T, h *db.Handle, kind workshop.Kind, step workshop.Step, priority int, created string) int64 {
	t.Helper()
	res, err := h.Exec("workshop_queue",
		`INSERT INTO workshop_queue (kind, payload_json, priority, status, step, resumable, attempts, created_at) VALUES (?, '{}', ?, 'queued', ?, 0, 0, ?)`,
		string(kind), priority, string(step), created)
	if err != nil {
		t.Fatalf("INSERT workshop_queue: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("workshop_queue id: %v", err)
	}
	return id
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

	order := insertQueueOrder(t, world, workshop.KindForgePlan, workshop.StepLight, 10, "2026-01-01T00:00:00Z")

	slot := &probeSlot{h: world, id: order, out: "план ковки"}
	clk := testkit.NewClock()
	s := workshop.NewScheduler(world, clk, slot, nil)
	clk.Advance(10 * time.Minute)

	if err := s.Run(context.Background()); err != nil {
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
	if err := s.Run(context.Background()); err != nil {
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

	first := insertQueueOrder(t, world, workshop.KindForgePlan, workshop.StepLight, 20, "2026-01-01T00:00:00Z")
	second := insertQueueOrder(t, world, workshop.KindForgePlan, workshop.StepLight, 10, "2026-01-01T00:00:01Z")

	slot := testkit.NewFakeSlot()
	slot.FailWith(errors.New("слот отказал"))
	clk := testkit.NewClock()
	s := workshop.NewScheduler(world, clk, slot, nil)
	clk.Advance(10 * time.Minute)

	if err := s.Run(context.Background()); err != nil {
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
	if err := s.Run(context.Background()); err != nil {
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
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, kind := range registered {
		orders[kind] = insertQueueOrder(t, world, kind, workshop.StepLight, 10, created.Add(time.Duration(i)*time.Second).Format(time.RFC3339))
	}
	slotted := []workshop.Kind{workshop.KindAnalysis, workshop.KindForgePlan}
	for i, kind := range slotted {
		orders[kind] = insertQueueOrder(t, world, kind, workshop.StepLight, 10, created.Add(time.Duration(10+i)*time.Second).Format(time.RFC3339))
	}

	slot := testkit.NewFakeSlot()
	clk := testkit.NewClock()
	s := workshop.NewScheduler(world, clk, slot, nil)
	s.SetOrderRunners(runners, workshop.RunnerDeps{World: world})
	// Тяжёлая ступень: прозаические виды допустимы.
	clk.Advance(4 * time.Hour)

	if err := s.Run(context.Background()); err != nil {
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

// TestSchedulerNightPythia — ночной прогон Пифии из воркера (T-21-06): на лёгкой
// ступени RunPythia не вызывается, на ночной — пополняет карту за день
// последней главы; повтор тика в тот же день слот не дёргает.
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
	s := workshop.NewScheduler(world, clk, nil, nil)

	// Лёгкая ступень: ночного прогона нет.
	clk.Advance(10 * time.Minute)
	if step := s.Step(); step != workshop.PauseLight {
		t.Fatalf("ступень после 10 минут = %q, want light", step)
	}
	if err := workshop.RunNightPythia(world, lit, s.Step()); err != nil {
		t.Fatalf("RunNightPythia(light): %v", err)
	}
	if got := countAtlasDay(t, world, day); got != 0 {
		t.Fatalf("на лёгкой ступени карта дня пополнена: %d строк, want 0", got)
	}
	if got := slot.Calls(); got != 0 {
		t.Fatalf("на лёгкой ступени слот Пифии вызван %d раз, want 0", got)
	}

	// Ночное окно: прогон за день последней главы книги.
	s.SetChapterClosed(true)
	clk.Advance(8 * time.Hour)
	if step := s.Step(); step != workshop.PauseNight {
		t.Fatalf("ступень в ночном окне = %q, want night", step)
	}
	if err := workshop.RunNightPythia(world, lit, s.Step()); err != nil {
		t.Fatalf("RunNightPythia(night): %v", err)
	}
	rows := countAtlasDay(t, world, day)
	if rows == 0 {
		t.Fatal("на ночной ступени RunPythia не пополнил карту дня")
	}
	if got := slot.Calls(); got != 1 {
		t.Fatalf("на ночной ступени слот Пифии вызван %d раз, want 1", got)
	}

	// Повтор ночного тика карту не дублирует и слот не дёргает.
	if err := workshop.RunNightPythia(world, lit, s.Step()); err != nil {
		t.Fatalf("RunNightPythia(повтор): %v", err)
	}
	if got := countAtlasDay(t, world, day); got != rows {
		t.Fatalf("повторный ночной тик добавил строк карты: %d → %d", rows, got)
	}
	if got := slot.Calls(); got != 1 {
		t.Fatalf("повторный ночной тик вызвал слот %d раз, want 1", got)
	}
}
