package book

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"tns65/internal/db"
	"tns65/internal/structural"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

// newWakeWorld — оперативная база мира с миграциями и полем «Пролог» в
// world_meta (пишет forge по карте писателей).
func newWakeWorld(t *testing.T, prologue string) *db.Handle {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world(a).db")

	w, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(w, "world", "shared"); err != nil {
		_ = w.Close()
		t.Fatalf("Migrate(world, shared): %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	fh, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(forge): %v", err)
	}
	raw, err := json.Marshal(prologue)
	if err != nil {
		_ = fh.Close()
		t.Fatalf("json.Marshal(prologue): %v", err)
	}
	if _, err := fh.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES ('prologue', ?)`, string(raw)); err != nil {
		_ = fh.Close()
		t.Fatalf("INSERT world_meta prologue: %v", err)
	}
	if err := fh.Close(); err != nil {
		t.Fatalf("Close(forge): %v", err)
	}

	h, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// waitFor ждёт условия по реальному времени — страховка синхронизации горутин;
// таймеры в тесте движутся подставными часами testkit.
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

// TestWake — «Проверка» T-07-02.
func TestWake(t *testing.T) {
	prologue := "Раннее утро в порту. Холодный свет ложится на доски причала."
	world := newWakeWorld(t, prologue)

	// Таймер пассивного открытия — из config (секции wakeup в config.yaml нет,
	// поэтому дефолт 30 с).
	cfg, err := LoadWakeConfig(filepath.Join(engineRoot(t), "config.yaml"))
	if err != nil {
		t.Fatalf("LoadWakeConfig: %v", err)
	}
	if cfg.PassiveTimeout != 30*time.Second {
		t.Fatalf("passive_timeout = %v, want 30s", cfg.PassiveTimeout)
	}

	// Первая глава открывается текстом из Пролога (CB-01.4, B-02.4).
	gotPrologue, err := PrologueText(world)
	if err != nil {
		t.Fatalf("PrologueText: %v", err)
	}
	if gotPrologue != prologue {
		t.Fatalf("PrologueText = %q, want %q", gotPrologue, prologue)
	}

	now := "2026-10-27T07:00:00Z"
	ch1, err := OpenChapter(world, 1, now)
	if err != nil {
		t.Fatalf("OpenChapter(день 1): %v", err)
	}
	if ch1.Day != 1 || ch1.Status != StatusOpen || ch1.SessionID <= 0 {
		t.Fatalf("глава 1 = %+v, want day=1 open с сессией", ch1)
	}

	if err := ForgeWakeup(world, ch1.ID, prologue, now); err != nil {
		t.Fatalf("ForgeWakeup(первая глава): %v", err)
	}

	// Текст пробуждения не содержит крючков (CB-01.5).
	if HasHooks(prologue) {
		t.Fatalf("текст пробуждения содержит крючки: %q", prologue)
	}

	clock := testkit.NewClock()
	slot := testkit.NewFakeSlot()

	// Пассивное открытие: без реплики 30 с на подставных часах пробуждение из базы.
	textCh := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		text, err := DeliverWakeup(world, ch1, cfg, clock, slot, "")
		textCh <- text
		errCh <- err
	}()
	waitFor(t, "таймер пассивного открытия зарегистрирован", func() bool {
		return clock.PendingTimers() >= 1
	})
	clock.Advance(cfg.PassiveTimeout)
	if text := <-textCh; text != prologue {
		t.Fatalf("пассивное пробуждение = %q, want %q (из Пролога)", text, prologue)
	}
	if err := <-errCh; err != nil {
		t.Fatalf("DeliverWakeup(пассивно): %v", err)
	}
	if got := slot.Calls(); got != 0 {
		t.Fatalf("вызовов живого слота при готовом пробуждении = %d, want 0", got)
	}

	// Пробуждение подано из базы: ready с delivered_at.
	w1, err := LoadWakeup(world, ch1.ID)
	if err != nil {
		t.Fatalf("LoadWakeup(глава 1): %v", err)
	}
	if w1.Status != WakeReady || w1.DeliveredAt == "" {
		t.Fatalf("пробуждение из базы = %+v, want ready с delivered_at", w1)
	}

	// Повторный вход не создаёт вторую сессию.
	if _, err := OpenChapter(world, 1, now); err != nil {
		t.Fatalf("повторный вход: %v", err)
	}
	var sessions int
	if err := world.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&sessions); err != nil {
		t.Fatalf("SELECT COUNT(sessions): %v", err)
	}
	if sessions != 1 {
		t.Fatalf("сессий после повторного входа = %d, want 1", sessions)
	}

	// Повторная ковка той же главы не создаёт вторую запись wakeups (UNIQUE).
	if err := ForgeWakeup(world, ch1.ID, "Перекованное утро.", now); err != nil {
		t.Fatalf("ForgeWakeup(повторная ковка): %v", err)
	}
	var wakeCount int
	if err := world.QueryRow(`SELECT COUNT(*) FROM wakeups WHERE chapter_id = ?`, ch1.ID).Scan(&wakeCount); err != nil {
		t.Fatalf("SELECT COUNT(wakeups): %v", err)
	}
	if wakeCount != 1 {
		t.Fatalf("записей wakeups для главы 1 = %d, want 1 (UNIQUE)", wakeCount)
	}

	// Закрытие главы.
	if err := ch1.Close(world, "2026-10-27T22:00:00Z"); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Следующая глава открывается приходом игрока; ковка её пробуждения ставится
	// после закрытия предыдущей главы (CB-01.2).
	ch2, err := OpenChapter(world, 2, "2026-10-28T07:00:00Z")
	if err != nil {
		t.Fatalf("OpenChapter(день 2): %v", err)
	}
	if err := EnqueueWakeForge(world, ch2.ID); err != nil {
		t.Fatalf("EnqueueWakeForge: %v", err)
	}

	// Ковка пробуждения главы 2 — со статусом forging; в очереди стоит заказ wakeup.
	w2, err := LoadWakeup(world, ch2.ID)
	if err != nil {
		t.Fatalf("LoadWakeup(глава 2): %v", err)
	}
	if w2.Status != WakeForging {
		t.Fatalf("статус ковки пробуждения = %q, want forging", w2.Status)
	}
	var wakeKind, rawPayload string
	if err := world.QueryRow(`SELECT kind, payload_json FROM workshop_queue WHERE kind = 'wakeup'`).Scan(&wakeKind, &rawPayload); err != nil {
		t.Fatalf("SELECT workshop_queue wakeup: %v", err)
	}
	if wakeKind != "wakeup" {
		t.Fatalf("kind заказа = %q, want wakeup", wakeKind)
	}
	var payload WakeForgePayload
	if err := json.Unmarshal([]byte(rawPayload), &payload); err != nil {
		t.Fatalf("payload заказа wakeup: %v", err)
	}
	if payload.ChapterID != ch2.ID {
		t.Fatalf("payload.ChapterID = %d, want %d", payload.ChapterID, ch2.ID)
	}

	// При непрогретой ковке сработал живой запасной путь (CB-01.2): реплика
	// игрока открывает главу, мир отвечает живой генерацией.
	live := "Живое пробуждение: утро наступает."
	slot.SetResponse("wakeup", live)
	got, err := DeliverWakeup(world, ch2, cfg, clock, slot, "Я проснулся.")
	if err != nil {
		t.Fatalf("DeliverWakeup(живой запасной путь): %v", err)
	}
	if got != live {
		t.Fatalf("живое пробуждение = %q, want %q", got, live)
	}
	if got := slot.Calls(); got != 1 {
		t.Fatalf("вызовов живого слота при непрогретой ковке = %d, want 1", got)
	}
}

// TestOpenChapterResetsDrift — «Проверка» T-10-10 (граница главы, SCR-§6.2):
// OpenChapter сбрасывает chapter-счётчики семей, book-счётчики остаются.
func TestOpenChapterResetsDrift(t *testing.T) {
	world := newWakeWorld(t, "Раннее утро в порту.")

	now := "2026-10-27T07:00:00Z"
	for _, scope := range []string{structural.ScopeChapter, structural.ScopeBook} {
		if err := structural.BumpUsage(world, scope, "escape_liberation", now); err != nil {
			t.Fatalf("BumpUsage(%s): %v", scope, err)
		}
	}

	if _, err := OpenChapter(world, 1, now); err != nil {
		t.Fatalf("OpenChapter(день 1): %v", err)
	}

	chapterUsage, err := structural.Usage(world, structural.ScopeChapter)
	if err != nil {
		t.Fatalf("Usage(chapter): %v", err)
	}
	if len(chapterUsage) != 0 {
		t.Fatalf("chapter-счётчики после OpenChapter = %v, want пустая карта", chapterUsage)
	}
	bookUsage, err := structural.Usage(world, structural.ScopeBook)
	if err != nil {
		t.Fatalf("Usage(book): %v", err)
	}
	if bookUsage["escape_liberation"] != 1 {
		t.Fatalf("book-счётчик после OpenChapter = %d, want 1 (не сброшен)", bookUsage["escape_liberation"])
	}
}

// TestOpenChapterWorldDay — день главы берётся из часов мира (D-055): штамп
// рождения задаёт шкалу дня, переданный день остаётся подсказкой мира без
// штампа. Ту же формулу (DayOfWorld) пишет сцена и событие хода.
func TestOpenChapterWorldDay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	w, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(w, "world", "shared"); err != nil {
		_ = w.Close()
		t.Fatalf("Migrate(world, shared): %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	born := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	fh, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(forge): %v", err)
	}
	for key, value := range map[string]string{
		"world_start_min":  "0",
		"world_started_at": born.Format(time.RFC3339),
	} {
		if _, err := fh.Exec("world_meta",
			`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, key, value); err != nil {
			_ = fh.Close()
			t.Fatalf("INSERT world_meta %s: %v", key, err)
		}
	}
	if err := fh.Close(); err != nil {
		t.Fatalf("Close(forge): %v", err)
	}

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	t.Cleanup(func() { _ = world.Close() })

	// Прошло двое суток и час — третий день мира, а не переданный седьмой.
	now := born.Add(2*24*time.Hour + time.Hour)
	ch, err := OpenChapter(world, 7, now.Format(time.RFC3339))
	if err != nil {
		t.Fatalf("OpenChapter: %v", err)
	}
	if ch.Day != 3 {
		t.Fatalf("день главы = %d, want 3 (день мира)", ch.Day)
	}

	var stored int64
	if err := world.QueryRow(`SELECT day FROM book_chapters WHERE id = ?`, ch.ID).Scan(&stored); err != nil {
		t.Fatalf("book_chapters.day: %v", err)
	}
	if stored != 3 {
		t.Fatalf("book_chapters.day = %d, want 3", stored)
	}
}

// TestOpenChapterEnqueuesWakeForge — «Проверка» T-26-07 (D-020): открытие новой
// главы ставит заказ wakeup при подключённом слоте мастерской; повторный вход
// главу не открывает и дубля в очереди не создаёт.
func TestOpenChapterEnqueuesWakeForge(t *testing.T) {
	slot := testkit.NewFakeSlot()
	workshop.SetSlot(slot)
	t.Cleanup(func() { workshop.SetSlot(nil) })

	world := newWakeWorld(t, "Раннее утро в порту.")
	now := "2026-10-27T07:00:00Z"
	ch, err := OpenChapter(world, 1, now)
	if err != nil {
		t.Fatalf("OpenChapter: %v", err)
	}

	w, err := LoadWakeup(world, ch.ID)
	if err != nil {
		t.Fatalf("LoadWakeup: %v", err)
	}
	if w.Status != WakeForging {
		t.Fatalf("статус пробуждения = %q, want forging", w.Status)
	}
	var rawPayload string
	if err := world.QueryRow(`SELECT payload_json FROM workshop_queue WHERE kind = 'wakeup'`).Scan(&rawPayload); err != nil {
		t.Fatalf("SELECT workshop_queue wakeup: %v", err)
	}
	var payload WakeForgePayload
	if err := json.Unmarshal([]byte(rawPayload), &payload); err != nil {
		t.Fatalf("payload заказа wakeup: %v", err)
	}
	if payload.ChapterID != ch.ID {
		t.Fatalf("payload.ChapterID = %d, want %d", payload.ChapterID, ch.ID)
	}

	// Повторный вход возвращает ту же главу: новой строки wakeups и нового
	// заказа нет.
	if _, err := OpenChapter(world, 1, now); err != nil {
		t.Fatalf("повторный вход: %v", err)
	}
	var orders int
	if err := world.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE kind = 'wakeup'`).Scan(&orders); err != nil {
		t.Fatalf("SELECT COUNT(workshop_queue): %v", err)
	}
	if orders != 1 {
		t.Fatalf("заказов wakeup = %d, want 1", orders)
	}
}

// TestRunWakeupOrder — «Проверка» T-26-07 (D-076): исполнитель wakeup пишет
// пробуждение и delivered_at; текст с крючком отклоняется гейтом HasHooks;
// мир и слот обязательны.
func TestRunWakeupOrder(t *testing.T) {
	world := newWakeWorld(t, "Раннее утро в порту.")
	ch, err := OpenChapter(world, 1, "2026-10-27T07:00:00Z")
	if err != nil {
		t.Fatalf("OpenChapter: %v", err)
	}
	order := &workshop.Order{Kind: workshop.KindWakeup, Payload: `{"chapter_id":` + strconv.FormatInt(ch.ID, 10) + `}`}
	slot := testkit.NewFakeSlot()
	text := "Утро встаёт над тихим портом."
	slot.SetResponse("wakeup", text)

	if _, err := RunWakeupOrder(context.Background(), workshop.RunnerDeps{}, order); err == nil {
		t.Fatal("RunWakeupOrder без мира и слота: want ошибку")
	}
	got, err := RunWakeupOrder(context.Background(), workshop.RunnerDeps{World: world, Slot: slot}, order)
	if err != nil {
		t.Fatalf("RunWakeupOrder: %v", err)
	}
	if got != text {
		t.Fatalf("чекпойнт = %q, want скованный текст %q", got, text)
	}
	w, err := LoadWakeup(world, ch.ID)
	if err != nil {
		t.Fatalf("LoadWakeup: %v", err)
	}
	if w.Status != WakeReady || w.Text != text || w.DeliveredAt == "" {
		t.Fatalf("пробуждение = %+v, want ready с текстом и delivered_at", w)
	}

	// Продолжение с места остановки (D-201): чекпойнт с текстом не зовёт слот
	// повторно, а сразу доводит запись до готовности.
	calls := slot.Calls()
	order.Checkpoint = "Готовый текст из чекпойнта."
	if _, err := RunWakeupOrder(context.Background(), workshop.RunnerDeps{World: world, Slot: slot}, order); err != nil {
		t.Fatalf("RunWakeupOrder(чекпойнт): %v", err)
	}
	if slot.Calls() != calls {
		t.Fatalf("читение чекпойнта вызвало слот: %d → %d", calls, slot.Calls())
	}
	if w, err := LoadWakeup(world, ch.ID); err != nil || w.Text != order.Checkpoint {
		t.Fatalf("пробуждение из чекпойнта = %+v (%v), want %q", w, err, order.Checkpoint)
	}
	text = order.Checkpoint
	order.Checkpoint = ""

	// Крючок в тексте — отказ гейта, запись остаётся ready прежней.
	slot.SetResponse("wakeup", "Тебя ждёт неожиданность?")
	if _, err := RunWakeupOrder(context.Background(), workshop.RunnerDeps{World: world, Slot: slot}, order); !errors.Is(err, ErrWakeHooks) {
		t.Fatalf("RunWakeupOrder(крючок) = %v, want ErrWakeHooks", err)
	}
	if w, err := LoadWakeup(world, ch.ID); err != nil || w.Text != text {
		t.Fatalf("пробуждение после крючка = %+v (%v), want прежний текст", w, err)
	}
}

// TestWakeupHookOrderFailsTerminal — отказ гейта крючков через воркер (D-201):
// возобновляемый заказ wakeup не уходит в бесконечный requeue с отвергнутым
// текстом, а закрывается failed; повторный прогон заказ не переисполняет.
func TestWakeupHookOrderFailsTerminal(t *testing.T) {
	workshop.SetSlot(nil)
	defer workshop.SetSlot(nil)
	world := newWakeWorld(t, "Раннее утро в порту.")
	ch, err := OpenChapter(world, 1, "2026-10-27T07:00:00Z")
	if err != nil {
		t.Fatalf("OpenChapter: %v", err)
	}
	if err := EnqueueWakeForge(world, ch.ID); err != nil {
		t.Fatalf("EnqueueWakeForge: %v", err)
	}
	slot := testkit.NewFakeSlot()
	slot.SetResponse("wakeup", "Тебя ждёт неожиданность?")

	clk := testkit.NewClock()
	start := time.Since(time.Unix(0, 0).UTC()) + time.Minute
	clk.Advance(start)
	s := workshop.NewScheduler(world, clk, nil, nil)
	s.SetOrderRunners(map[workshop.Kind]workshop.OrderRunner{
		workshop.KindWakeup: RunWakeupOrder,
	}, workshop.RunnerDeps{World: world, Slot: slot})
	clk.Advance(4 * time.Hour)

	for i := 1; i <= 2; i++ {
		if err := s.Run(context.Background(), false); err != nil {
			t.Fatalf("Run(%d): %v", i, err)
		}
	}
	var status, checkpoint string
	var attempts, resumable int
	if err := world.QueryRow(
		`SELECT status, attempts, resumable, COALESCE(checkpoint_json, '') FROM workshop_queue WHERE kind = ?`,
		string(workshop.KindWakeup)).Scan(&status, &attempts, &resumable, &checkpoint); err != nil {
		t.Fatalf("SELECT заказа wakeup: %v", err)
	}
	if status != string(workshop.StatusFailed) {
		t.Fatalf("статус заказа wakeup = %q, want failed", status)
	}
	if checkpoint != "" {
		t.Fatalf("чекпойнт отвергнутого текста = %q, want пусто", checkpoint)
	}
	if attempts != 1 {
		t.Fatalf("attempts = %d, want 1", attempts)
	}
	if resumable != 1 {
		t.Fatalf("resumable = %d, want 1", resumable)
	}
	if got := slot.Calls(); got != 1 {
		t.Fatalf("слот вызван %d раз, want 1", got)
	}
	w, err := LoadWakeup(world, ch.ID)
	if err != nil {
		t.Fatalf("LoadWakeup: %v", err)
	}
	if w.Status != WakeForging {
		t.Fatalf("статус пробуждения = %q, want forging", w.Status)
	}
}
