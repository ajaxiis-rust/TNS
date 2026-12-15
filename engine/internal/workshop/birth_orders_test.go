package workshop_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

// birthSlot — слот заказов рождения: запоминает роль, промпт и статус заказа в
// момент вызова. Промпт обязан быть собран из world_meta, а статус — running:
// жизненный цикл заказа ведёт воркер (T-21-03), а не исполнитель.
type birthSlot struct {
	mu       sync.Mutex
	world    *db.Handle
	answers  map[string]string
	prompts  map[string]string
	statuses map[string]string
	calls    int
}

func (s *birthSlot) Generate(_ context.Context, role, prompt string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	s.prompts[role] = prompt
	var status string
	if err := s.world.QueryRow(`SELECT status FROM workshop_queue WHERE kind = ?`, role).Scan(&status); err != nil {
		return "", err
	}
	s.statuses[role] = status
	return s.answers[role], nil
}

func (s *birthSlot) prompt(role string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.prompts[role]
}

// newBirthWorld создаёт базу мира с тремя ключами анкеты, из которых
// собираются промпты заказов рождения; возвращает хэндлы core и forge.
func newBirthWorld(t *testing.T) (*db.Handle, *db.Handle) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	t.Cleanup(func() { _ = core.Close() })
	forge, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(forge): %v", err)
	}
	t.Cleanup(func() { _ = forge.Close() })

	for key, value := range map[string]string{
		"prologue":    "Ты просыпаешься в доме на краю гавани.",
		"description": "Портовый город на краю холодного моря.",
		"synopsis":    "Герой ищет пропавшего брата.",
	} {
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("Marshal %s: %v", key, err)
		}
		if _, err := forge.Exec("world_meta",
			`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, key, string(encoded)); err != nil {
			t.Fatalf("INSERT world_meta.%s: %v", key, err)
		}
	}
	return core, forge
}

// worldMetaValue читает world_meta по ключу; ключа нет — пустая строка.
func worldMetaValue(t *testing.T, h *db.Handle, key string) string {
	t.Helper()
	var value string
	if err := h.QueryRow(`SELECT value FROM world_meta WHERE "key" = ?`, key).Scan(&value); err != nil {
		t.Fatalf("world_meta.%s: %v", key, err)
	}
	return value
}

// birthOrdersQueued — число заказов рождения в статусе queued.
func birthOrdersQueued(t *testing.T, h *db.Handle) int {
	t.Helper()
	var n int
	if err := h.QueryRow(
		`SELECT COUNT(*) FROM workshop_queue WHERE status = ? AND kind IN (?, ?)`,
		string(workshop.StatusQueued), string(workshop.KindAnalysis), string(workshop.KindForgePlan)).Scan(&n); err != nil {
		t.Fatalf("workshop_queue count: %v", err)
	}
	return n
}

// TestExecuteBirthOrders — заказы рождения в реестре T-21-04 исполняются
// воркером: queued → running → done, промпт собран из world_meta, ответ лёг в
// checkpoint_json заказа и в world_meta ключами analysis/forge_plan.
func TestExecuteBirthOrders(t *testing.T) {
	core, forge := newBirthWorld(t)
	defer workshop.SetSlot(nil)

	// Постановка при рождении заказ не исполняет: слот не вызывается, статусы
	// остаются queued (T-22-14: исполняет воркер, а не рождение).
	enqueueProbe := testkit.NewFakeSlot()
	workshop.SetSlot(enqueueProbe)
	if err := workshop.EnqueueBirthOrders(core); err != nil {
		t.Fatalf("EnqueueBirthOrders: %v", err)
	}
	if got := enqueueProbe.Calls(); got != 0 {
		t.Fatalf("слот вызван при постановке %d раз, want 0", got)
	}
	if got := birthOrdersQueued(t, core); got != 2 {
		t.Fatalf("заказов queued после постановки: %d, want 2", got)
	}

	analysisAnswer := `{"psychotype": {"code": "ENTJ", "axes": {}, "metrics": {}}, "voice": {}}`
	planAnswer := `{"premise": "пропавший брат"}`
	slot := &birthSlot{
		world:    core,
		answers:  map[string]string{"analysis": analysisAnswer, "forge_plan": planAnswer},
		prompts:  map[string]string{},
		statuses: map[string]string{},
	}
	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(core, clk, slot, nil)
	s.SetOrderRunners(workshop.NewOrderRunners(),
		workshop.RunnerDeps{World: core, Forge: forge, Slot: slot})
	clk.Advance(4 * time.Hour)

	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run: %v", err)
	}

	for _, role := range []string{"analysis", "forge_plan"} {
		prompt := slot.prompt(role)
		if !strings.Contains(prompt, "Ты просыпаешься в доме на краю гавани.") {
			t.Errorf("промпт %s без пролога мира: %q", role, prompt)
		}
		if !strings.Contains(prompt, "Портовый город на краю холодного моря.") {
			t.Errorf("промпт %s без описания мира: %q", role, prompt)
		}
		if !strings.Contains(prompt, "Герой ищет пропавшего брата.") {
			t.Errorf("промпт %s без синопсиса: %q", role, prompt)
		}
		if got := slot.statuses[role]; got != string(workshop.StatusRunning) {
			t.Errorf("статус заказа %s в момент вызова слота = %q, want running", role, got)
		}
	}
	if !strings.Contains(slot.prompt("analysis"), "extraversion") {
		t.Errorf("промпт analysis без метрик психотипа: %q", slot.prompt("analysis"))
	}

	checks := map[string]struct {
		metaKey string
		answer  string
	}{
		"analysis":   {workshop.MetaKeyAnalysis, analysisAnswer},
		"forge_plan": {workshop.MetaKeyForgePlan, planAnswer},
	}
	for kind, want := range checks {
		if got := worldMetaValue(t, forge, want.metaKey); got != want.answer {
			t.Errorf("world_meta.%s = %q, want %q", want.metaKey, got, want.answer)
		}
		var id int64
		if err := core.QueryRow(`SELECT id FROM workshop_queue WHERE kind = ?`, kind).Scan(&id); err != nil {
			t.Fatalf("workshop_queue %s: %v", kind, err)
		}
		status, attempts, checkpoint := orderLifecycle(t, core, id)
		if status != string(workshop.StatusDone) {
			t.Errorf("статус заказа %s: %q, want done", kind, status)
		}
		if attempts != 1 {
			t.Errorf("attempts заказа %s: %d, want 1", kind, attempts)
		}
		if checkpoint != want.answer {
			t.Errorf("checkpoint_json заказа %s = %q, want %q", kind, checkpoint, want.answer)
		}
	}
}

// TestExecuteBirthOrdersStoreAnalysis — заказ analysis после записи ответа в
// world_meta доходит до хука разбора (D-008): хэндлы мира и forge и сырой ответ
// переданы в StoreAnalysis, заказ закрыт done с чекпойнтом.
func TestExecuteBirthOrdersStoreAnalysis(t *testing.T) {
	core, forge := newBirthWorld(t)
	if err := workshop.EnqueueBirthOrders(core); err != nil {
		t.Fatalf("EnqueueBirthOrders: %v", err)
	}
	analysisAnswer := `{"psychotype": {"code": "ENTJ", "axes": {}, "metrics": {}}, "voice": {}}`
	slot := &birthSlot{
		world:    core,
		answers:  map[string]string{"analysis": analysisAnswer, "forge_plan": `{"premise": "пропавший брат"}`},
		prompts:  map[string]string{},
		statuses: map[string]string{},
	}
	var gotWorld, gotForge *db.Handle
	var gotRaw string
	calls := 0
	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(core, clk, slot, nil)
	s.SetOrderRunners(workshop.NewOrderRunners(), workshop.RunnerDeps{
		World: core, Forge: forge, Slot: slot,
		StoreAnalysis: func(world, forge *db.Handle, raw string) error {
			calls++
			gotWorld, gotForge, gotRaw = world, forge, raw
			return nil
		},
	})
	clk.Advance(4 * time.Hour)
	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run: %v", err)
	}

	if calls != 1 {
		t.Fatalf("хук разбора вызван %d раз, want 1 (только analysis)", calls)
	}
	if gotWorld != core || gotForge != forge {
		t.Errorf("хук получил хэндлы %v/%v, want хэндлы мира и forge", gotWorld, gotForge)
	}
	if gotRaw != analysisAnswer {
		t.Errorf("хук получил ответ %q, want %q", gotRaw, analysisAnswer)
	}
	var id int64
	if err := core.QueryRow(`SELECT id FROM workshop_queue WHERE kind = ?`, string(workshop.KindAnalysis)).Scan(&id); err != nil {
		t.Fatalf("workshop_queue analysis: %v", err)
	}
	status, _, checkpoint := orderLifecycle(t, core, id)
	if status != string(workshop.StatusDone) || checkpoint != analysisAnswer {
		t.Errorf("заказ analysis: статус %q, чекпойнт %q, want done %q", status, checkpoint, analysisAnswer)
	}
}

// TestExecuteBirthOrdersStoreAnalysisFailure — отказ разбора не фатален (D-008):
// строгий контракт ParseAnalysis не валит заказ, ответ остаётся в чекпойнте и
// world_meta, сбой пишется событием журнала станка.
func TestExecuteBirthOrdersStoreAnalysisFailure(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "engine.log")
	logger, err := journal.New(logPath)
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}
	workshop.SetLogger(logger)
	t.Cleanup(func() { workshop.SetLogger(nil) })

	core, forge := newBirthWorld(t)
	if err := workshop.EnqueueBirthOrders(core); err != nil {
		t.Fatalf("EnqueueBirthOrders: %v", err)
	}
	analysisAnswer := `{"psychotype": {"code": "ENTJ", "axes": {}, "metrics": {}}, "voice": {}}`
	planAnswer := `{"premise": "пропавший брат"}`
	slot := &birthSlot{
		world:    core,
		answers:  map[string]string{"analysis": analysisAnswer, "forge_plan": planAnswer},
		prompts:  map[string]string{},
		statuses: map[string]string{},
	}
	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(core, clk, slot, logger)
	s.SetOrderRunners(workshop.NewOrderRunners(), workshop.RunnerDeps{
		World: core, Forge: forge, Slot: slot,
		StoreAnalysis: func(world, forge *db.Handle, raw string) error {
			return errors.New("birth: JSON анализа не отвечает контракту")
		},
	})
	clk.Advance(4 * time.Hour)
	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run при отказе разбора: %v", err)
	}

	checks := map[string]string{
		string(workshop.KindAnalysis):  analysisAnswer,
		string(workshop.KindForgePlan): planAnswer,
	}
	for kind, want := range checks {
		var id int64
		if err := core.QueryRow(`SELECT id FROM workshop_queue WHERE kind = ?`, kind).Scan(&id); err != nil {
			t.Fatalf("workshop_queue %s: %v", kind, err)
		}
		status, _, checkpoint := orderLifecycle(t, core, id)
		if status != string(workshop.StatusDone) {
			t.Errorf("статус заказа %s после отказа разбора: %q, want done", kind, status)
		}
		if checkpoint != want {
			t.Errorf("чекпойнт заказа %s = %q, want %q", kind, checkpoint, want)
		}
	}

	var stores []sedimentJournalEvent
	for _, rec := range sedimentJournalRecords(t, logPath) {
		if rec.Event == "workshop.analysis_store_failed" {
			stores = append(stores, rec)
		}
	}
	if len(stores) != 1 {
		t.Fatalf("событий workshop.analysis_store_failed: %d, want 1", len(stores))
	}
	var reason string
	for _, f := range stores[0].Fields {
		if f.Key == "error" {
			reason = f.Value
		}
	}
	if reason != "birth: JSON анализа не отвечает контракту" {
		t.Errorf("причина сбоя разбора в журнале: %q", reason)
	}
}

// TestExecuteBirthOrdersSlotFailure — отказ слота закрывает заказ failed,
// attempts растёт, ключи world_meta не пишутся; второй заказ при этом исполняется.
func TestExecuteBirthOrdersSlotFailure(t *testing.T) {
	core, forge := newBirthWorld(t)
	if err := workshop.EnqueueBirthOrders(core); err != nil {
		t.Fatalf("EnqueueBirthOrders: %v", err)
	}

	slot := testkit.NewFakeSlot()
	slot.FailWith(errors.New("slot down"))
	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(core, clk, slot, nil)
	s.SetOrderRunners(workshop.NewOrderRunners(),
		workshop.RunnerDeps{World: core, Forge: forge, Slot: slot})
	clk.Advance(4 * time.Hour)

	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run при отказе слота: %v", err)
	}
	if got := slot.Calls(); got != 2 {
		t.Fatalf("вызовов слота: %d, want 2 (analysis и forge_plan)", got)
	}

	rows, err := core.Query(`SELECT id, status, attempts FROM workshop_queue ORDER BY kind`)
	if err != nil {
		t.Fatalf("workshop_queue: %v", err)
	}
	defer rows.Close()
	var seen int
	for rows.Next() {
		var id int64
		var status string
		var attempts int
		if err := rows.Scan(&id, &status, &attempts); err != nil {
			t.Fatalf("workshop_queue scan: %v", err)
		}
		seen++
		if status != string(workshop.StatusFailed) {
			t.Errorf("статус заказа %d: %q, want failed", id, status)
		}
		if attempts == 0 {
			t.Errorf("attempts заказа %d: 0, want > 0", id)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("workshop_queue rows: %v", err)
	}
	if seen != 2 {
		t.Fatalf("заказов в очереди: %d, want 2", seen)
	}
	for _, key := range []string{workshop.MetaKeyAnalysis, workshop.MetaKeyForgePlan} {
		var n int
		if err := forge.QueryRow(`SELECT COUNT(*) FROM world_meta WHERE "key" = ?`, key).Scan(&n); err != nil {
			t.Fatalf("world_meta count: %v", err)
		}
		if n != 0 {
			t.Errorf("ключ world_meta.%s при отказе слота записан (%d строк)", key, n)
		}
	}
}

// TestExecuteBirthOrdersNoSlot — слот не подключён: воркер закрывает заказы
// failed (T-29-03), ключи world_meta не пишутся (B-14).
func TestExecuteBirthOrdersNoSlot(t *testing.T) {
	core, forge := newBirthWorld(t)
	workshop.SetSlot(nil)
	defer workshop.SetSlot(nil)
	workshop.SetFallbackSlot(nil)
	if err := workshop.EnqueueBirthOrders(core); err != nil {
		t.Fatalf("EnqueueBirthOrders: %v", err)
	}
	if got := birthOrdersQueued(t, core); got != 2 {
		t.Fatalf("заказов queued: %d, want 2", got)
	}

	// Без раннера и тестовой шины исполнять нечем: воркер закрывает заказы
	// failed, слот не зовётся.
	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(core, clk, nil, nil)
	clk.Advance(4 * time.Hour)
	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run без слота: %v", err)
	}
	if got := birthOrdersQueued(t, core); got != 0 {
		t.Fatalf("заказов queued после прогона: %d, want 0", got)
	}
	var failed int
	if err := core.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE status = ?`,
		string(workshop.StatusFailed)).Scan(&failed); err != nil {
		t.Fatalf("workshop_queue failed: %v", err)
	}
	if failed != 2 {
		t.Fatalf("заказов failed после прогона: %d, want 2", failed)
	}

	for _, key := range []string{workshop.MetaKeyAnalysis, workshop.MetaKeyForgePlan} {
		var n int
		if err := forge.QueryRow(`SELECT COUNT(*) FROM world_meta WHERE "key" = ?`, key).Scan(&n); err != nil {
			t.Fatalf("world_meta count: %v", err)
		}
		if n != 0 {
			t.Errorf("ключ world_meta.%s без слота записан (%d строк)", key, n)
		}
	}
}

// TestExecuteBirthOrdersCheckpoint — продолжение forge_plan с места остановки
// (D-201): сбой записи world_meta после генерации возвращает ответ чекпойнтом,
// воркер ставит заказ обратно в очередь, а продолжение пишет ответ без
// повторного вызова слота.
func TestExecuteBirthOrdersCheckpoint(t *testing.T) {
	core, forge := newBirthWorld(t)
	analysisAnswer := `{"psychotype": {"code": "ENTJ", "axes": {}, "metrics": {}}, "voice": {}}`
	planAnswer := `{"premise": "пропавший брат"}`
	if err := workshop.EnqueueBirthOrders(core); err != nil {
		t.Fatalf("EnqueueBirthOrders: %v", err)
	}
	slot := testkit.NewFakeSlot()
	slot.SetResponse("analysis", analysisAnswer)
	slot.SetResponse("forge_plan", planAnswer)

	// Сбой записи world_meta для forge_plan: генерация прошла, запись нет.
	if _, err := forge.Exec("world_meta",
		`CREATE TRIGGER fail_forge_plan_meta BEFORE INSERT ON world_meta
		 WHEN NEW."key" = 'forge_plan' BEGIN SELECT RAISE(ABORT, 'сбой записи'); END`); err != nil {
		t.Fatalf("CREATE TRIGGER: %v", err)
	}

	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(core, clk, nil, nil)
	s.SetOrderRunners(workshop.NewOrderRunners(),
		workshop.RunnerDeps{World: core, Forge: forge, Slot: slot})
	clk.Advance(4 * time.Hour)

	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run(сбой записи): %v", err)
	}
	var planID int64
	if err := core.QueryRow(`SELECT id FROM workshop_queue WHERE kind = ?`,
		string(workshop.KindForgePlan)).Scan(&planID); err != nil {
		t.Fatalf("SELECT forge_plan: %v", err)
	}
	status, attempts, checkpoint := orderLifecycle(t, core, planID)
	if status != string(workshop.StatusQueued) || checkpoint != planAnswer {
		t.Fatalf("после сбоя записи status=%q checkpoint=%q, want queued/%q", status, checkpoint, planAnswer)
	}
	if attempts != 1 {
		t.Fatalf("attempts после сбоя = %d, want 1", attempts)
	}
	if got := slot.Calls(); got != 2 {
		t.Fatalf("вызовов слота после сбоя = %d, want 2 (analysis и forge_plan)", got)
	}

	// Запись восстановлена: продолжение читает чекпойнт без новой генерации.
	if _, err := forge.Exec("world_meta", `DROP TRIGGER fail_forge_plan_meta`); err != nil {
		t.Fatalf("DROP TRIGGER: %v", err)
	}
	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run(продолжение): %v", err)
	}
	status, attempts, checkpoint = orderLifecycle(t, core, planID)
	if status != string(workshop.StatusDone) || checkpoint != planAnswer {
		t.Fatalf("после продолжения status=%q checkpoint=%q, want done/%q", status, checkpoint, planAnswer)
	}
	if attempts != 2 {
		t.Fatalf("attempts после продолжения = %d, want 2", attempts)
	}
	if got := slot.Calls(); got != 2 {
		t.Fatalf("продолжение вызвало слот: %d, want 2", got)
	}
	if got := worldMetaValue(t, forge, workshop.MetaKeyForgePlan); got != planAnswer {
		t.Fatalf("world_meta.%s = %q, want %q", workshop.MetaKeyForgePlan, got, planAnswer)
	}
}

// TestEnqueueBirthOrdersForgePlanPriority — план варки приоритетен при постановке
// (D-202): not_before заказа forge_plan смещён раньше analysis.
func TestEnqueueBirthOrdersForgePlanPriority(t *testing.T) {
	core, _ := newBirthWorld(t)
	if err := workshop.EnqueueBirthOrders(core); err != nil {
		t.Fatalf("EnqueueBirthOrders: %v", err)
	}
	notBeforeOf := func(kind workshop.Kind) time.Time {
		t.Helper()
		var raw string
		if err := core.QueryRow(
			`SELECT not_before FROM workshop_queue WHERE kind = ?`, string(kind)).Scan(&raw); err != nil {
			t.Fatalf("SELECT not_before(%s): %v", kind, err)
		}
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			t.Fatalf("not_before(%s) = %q не RFC3339: %v", kind, raw, err)
		}
		return parsed
	}
	plan := notBeforeOf(workshop.KindForgePlan)
	analysis := notBeforeOf(workshop.KindAnalysis)
	if !plan.Before(analysis) {
		t.Fatalf("not_before forge_plan = %v, want раньше analysis %v", plan, analysis)
	}
}

// TestForgePlanTargetOrdersPriority — план варки из world_meta.forge_plan читается
// при постановке заказов (D-202): заказ, варящий цель плана (арка/глава/пик),
// получает приоритет смещением not_before раньше прочих заказов.
func TestForgePlanTargetOrdersPriority(t *testing.T) {
	core, forge := newBirthWorld(t)
	if err := workshop.EnqueueBirthOrders(core); err != nil {
		t.Fatalf("EnqueueBirthOrders: %v", err)
	}
	planAnswer := `{"premise":"путь","chapters":[{"day":1,"title":"Торг у пристани","goal":"Сделка с купцом"}],"arcs":["Месть"],"peaks":["Пожар в порту"]}`
	slot := &birthSlot{
		world:    core,
		answers:  map[string]string{"analysis": `{"psychotype":{}}`, "forge_plan": planAnswer},
		prompts:  map[string]string{},
		statuses: map[string]string{},
	}
	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(core, clk, slot, nil)
	s.SetOrderRunners(workshop.NewOrderRunners(),
		workshop.RunnerDeps{World: core, Forge: forge, Slot: slot})
	clk.Advance(4 * time.Hour)
	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run: %v", err)
	}

	plan, ok, err := workshop.ReadForgePlan(core)
	if err != nil || !ok {
		t.Fatalf("ReadForgePlan = (%v, %v), want план из world_meta", ok, err)
	}
	if len(plan.Arcs) != 1 || plan.Arcs[0] != "Месть" {
		t.Fatalf("арки плана = %v, want [Месть]", plan.Arcs)
	}

	if err := workshop.Enqueue(core, workshop.KindComplement, workshop.DefaultProvider,
		workshop.ComplementPayload{Arc: "Месть", SceneID: 1}); err != nil {
		t.Fatalf("Enqueue(цель плана): %v", err)
	}
	if err := workshop.Enqueue(core, workshop.KindComplement, workshop.DefaultProvider,
		workshop.ComplementPayload{Arc: "Дружба", SceneID: 2}); err != nil {
		t.Fatalf("Enqueue(вне плана): %v", err)
	}

	rows, err := core.Query(
		`SELECT not_before FROM workshop_queue WHERE kind = ? ORDER BY id`, string(workshop.KindComplement))
	if err != nil {
		t.Fatalf("SELECT not_before: %v", err)
	}
	defer rows.Close()
	var times []time.Time
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			t.Fatalf("scan not_before: %v", err)
		}
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			t.Fatalf("not_before = %q не RFC3339: %v", raw, err)
		}
		times = append(times, parsed)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	if len(times) != 2 {
		t.Fatalf("заказов complement: %d, want 2", len(times))
	}
	if !times[0].Before(times[1]) {
		t.Fatalf("not_before цели плана = %v, want раньше заказа вне плана %v", times[0], times[1])
	}
}

// TestExecuteBirthOrdersForgePlanUsesEpochReference — справочник эпохи из банка
// доступен варке плана (D-202): промпт forge_plan читает реалии эпохи через
// ReadEpochReference.
func TestExecuteBirthOrdersForgePlanUsesEpochReference(t *testing.T) {
	core, forge := newBirthWorld(t)

	litPath := filepath.Join(t.TempDir(), "literary.db")
	newDB(t, litPath, "literary")
	lit, err := db.OpenWriterAs(litPath, db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(literary): %v", err)
	}
	defer lit.Close()
	const epochText = "Реалии эпохи: замки, рынки и дороги."
	if _, err := lit.Exec("bank_pool",
		`INSERT INTO bank_pool (kind, text, lang, tags, trust_level, origin, created_at)
		 VALUES ('routine', ?, 'ru', 'epoch', 2, 'epoch:Средневековье', '2026-01-01T00:00:00Z')`, epochText); err != nil {
		t.Fatalf("INSERT bank_pool epoch: %v", err)
	}

	if err := workshop.EnqueueBirthOrders(core); err != nil {
		t.Fatalf("EnqueueBirthOrders: %v", err)
	}
	slot := &birthSlot{
		world:    core,
		answers:  map[string]string{"analysis": `{"psychotype":{}}`, "forge_plan": `{"premise":"брат"}`},
		prompts:  map[string]string{},
		statuses: map[string]string{},
	}
	clk := testkit.NewClock()
	startClock(clk)
	s := workshop.NewScheduler(core, clk, slot, nil)
	s.SetOrderRunners(workshop.NewOrderRunners(),
		workshop.RunnerDeps{World: core, Literary: lit, Forge: forge, Slot: slot})
	clk.Advance(4 * time.Hour)
	if err := s.Run(context.Background(), false); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if prompt := slot.prompt("forge_plan"); !strings.Contains(prompt, epochText) {
		t.Fatalf("промпт forge_plan без справочника эпохи: %q", prompt)
	}
}
