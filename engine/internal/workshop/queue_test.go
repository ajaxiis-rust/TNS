package workshop_test

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tns65/internal/birth"
	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

// TestWorkshopDeps — единая структура зависимостей (D-079): SetDeps задаёт слот
// и рейтинг мира, Set* остаются тестовыми шимами на те же поля.
func TestWorkshopDeps(t *testing.T) {
	slot := testkit.NewFakeSlot()
	workshop.SetDeps(workshop.Deps{Slot: slot, Rating: "18+"})
	t.Cleanup(func() { workshop.SetDeps(workshop.Deps{}) })

	if got := workshop.GenerationSlot(); got != slot {
		t.Fatalf("GenerationSlot = %v, want слот из Deps", got)
	}
	if got := workshop.ActiveRating(); got != "18+" {
		t.Fatalf("ActiveRating = %q, want 18+", got)
	}

	workshop.SetRating("16+")
	if got := workshop.ActiveRating(); got != "16+" {
		t.Fatalf("ActiveRating после SetRating = %q, want 16+", got)
	}
}

// TestEnsureEpochStyleDemand — спрос эпохи и стиля из воркера (D-071): заказы
// ставятся по описанию мира один раз, повторный тик дублей не создаёт.
func TestEnsureEpochStyleDemand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")
	seedEpochMeta(t, path, "Средневековая Англия, IX век. Дороги грязные.")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	if placed, err := workshop.EnsureEpochDemand(world); err != nil || !placed {
		t.Fatalf("EnsureEpochDemand = (%v, %v), want (true, nil)", placed, err)
	}
	if placed, err := workshop.EnsureStyleDemand(world); err != nil || !placed {
		t.Fatalf("EnsureStyleDemand = (%v, %v), want (true, nil)", placed, err)
	}

	countKind := func(kind workshop.Kind) int {
		t.Helper()
		var n int
		if err := world.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE kind = ?`, string(kind)).Scan(&n); err != nil {
			t.Fatalf("COUNT(%s): %v", kind, err)
		}
		return n
	}
	if n := countKind(workshop.KindEpoch); n != 1 {
		t.Fatalf("заказов epoch = %d, want 1", n)
	}
	if n := countKind(workshop.KindStyle); n != 1 {
		t.Fatalf("заказов style = %d, want 1", n)
	}

	// Строки спроса получают ключ дедупа и срок готовности (T-28-02).
	for _, tc := range []struct {
		kind workshop.Kind
		key  string
	}{
		{workshop.KindEpoch, "epoch"},
		{workshop.KindStyle, "style"},
	} {
		var key, notBefore string
		if err := world.QueryRow(`SELECT key, not_before FROM workshop_queue WHERE kind = ?`, string(tc.kind)).Scan(&key, &notBefore); err != nil {
			t.Fatalf("SELECT key/not_before(%s): %v", tc.kind, err)
		}
		if key != tc.key {
			t.Errorf("key(%s) = %q, want %q", tc.kind, key, tc.key)
		}
		if _, err := time.Parse(time.RFC3339, notBefore); err != nil {
			t.Errorf("not_before(%s) = %q не RFC3339: %v", tc.kind, notBefore, err)
		}
	}

	// Повтор тика: спрос уже стоит, дублей нет.
	if placed, err := workshop.EnsureEpochDemand(world); err != nil || placed {
		t.Fatalf("повтор EnsureEpochDemand = (%v, %v), want (false, nil)", placed, err)
	}
	if placed, err := workshop.EnsureStyleDemand(world); err != nil || placed {
		t.Fatalf("повтор EnsureStyleDemand = (%v, %v), want (false, nil)", placed, err)
	}
	if n := countKind(workshop.KindEpoch); n != 1 {
		t.Fatalf("после повтора заказов epoch = %d, want 1", n)
	}
	if n := countKind(workshop.KindStyle); n != 1 {
		t.Fatalf("после повтора заказов style = %d, want 1", n)
	}

	// Закрытый заказ не держит ключ: спрос ставится снова (D-097).
	if _, err := world.Exec("workshop_queue",
		`UPDATE workshop_queue SET status = ?, finished_at = ? WHERE kind = ?`,
		string(workshop.StatusDone), "2026-01-01T00:00:00Z", string(workshop.KindEpoch)); err != nil {
		t.Fatalf("закрытие epoch: %v", err)
	}
	if placed, err := workshop.EnsureEpochDemand(world); err != nil || !placed {
		t.Fatalf("EnsureEpochDemand после done = (%v, %v), want (true, nil)", placed, err)
	}
	if n := countKind(workshop.KindEpoch); n != 2 {
		t.Fatalf("после done заказов epoch = %d, want 2", n)
	}
}

// TestEnsureDemandWorldMetaReadError — сбой чтения world_meta не глотается
// (D-100): повреждённое значение даёт событие журнала, заказ не ставится, но
// ошибка наружу не возвращается.
func TestEnsureDemandWorldMetaReadError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(b).db")
	newDB(t, path, "world", "shared")

	journalPath := filepath.Join(t.TempDir(), "engine.log")
	logger, err := journal.New(journalPath)
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}
	workshop.SetLogger(logger)
	defer workshop.SetLogger(nil)

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	// Значение не JSON-строка: разбор world_meta не удаётся.
	for _, key := range []string{"description", "prologue"} {
		if _, err := world.Exec("world_meta",
			`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, key, "не json"); err != nil {
			t.Fatalf("INSERT world_meta.%s: %v", key, err)
		}
	}

	if placed, err := workshop.EnsureEpochDemand(world); err != nil || placed {
		t.Fatalf("EnsureEpochDemand при сбое чтения = (%v, %v), want (false, nil)", placed, err)
	}
	if placed, err := workshop.EnsureStyleDemand(world); err != nil || placed {
		t.Fatalf("EnsureStyleDemand при сбое чтения = (%v, %v), want (false, nil)", placed, err)
	}

	var n int
	if err := world.QueryRow(`SELECT COUNT(*) FROM workshop_queue`).Scan(&n); err != nil {
		t.Fatalf("COUNT(workshop_queue): %v", err)
	}
	if n != 0 {
		t.Fatalf("заказов после сбоя чтения = %d, want 0", n)
	}

	data, err := os.ReadFile(journalPath)
	if err != nil {
		t.Fatalf("read journal: %v", err)
	}
	type record struct {
		Event  string          `json:"event"`
		Fields []journal.Field `json:"fields"`
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var rec record
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("строка журнала не JSON: %v\n%s", err, line)
		}
		if rec.Event != "workshop.world_meta_read" {
			continue
		}
		for _, f := range rec.Fields {
			if f.Key == "kind" {
				seen[f.Value] = true
			}
		}
	}
	for _, kind := range []string{"description", "prologue"} {
		if !seen[kind] {
			t.Errorf("в журнале нет события сбоя чтения world_meta.%s", kind)
		}
	}
}

// TestQueueKeyDedup — дедуп живых строк по key (T-28-02, D-097): повтор
// постановки с тем же key не создаёт строку, после done тот же key ставится
// снова; публичный Enqueue ключа не задаёт и живые строки не схлопывает.
func TestQueueKeyDedup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	countKind := func(kind workshop.Kind) int {
		t.Helper()
		var n int
		if err := world.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE kind = ?`, string(kind)).Scan(&n); err != nil {
			t.Fatalf("COUNT(%s): %v", kind, err)
		}
		return n
	}

	if err := workshop.EnqueueBirthOrders(world); err != nil {
		t.Fatalf("EnqueueBirthOrders: %v", err)
	}
	// Повтор живой постановки с тем же key строку не создаёт.
	if err := workshop.EnqueueBirthOrders(world); err != nil {
		t.Fatalf("повтор EnqueueBirthOrders: %v", err)
	}
	if n := countKind(workshop.KindAnalysis); n != 1 {
		t.Fatalf("после повтора заказов analysis = %d, want 1", n)
	}
	if n := countKind(workshop.KindForgePlan); n != 1 {
		t.Fatalf("после повтора заказов forge_plan = %d, want 1", n)
	}

	for _, tc := range []struct {
		kind workshop.Kind
		key  string
	}{
		{workshop.KindAnalysis, "birth:analysis"},
		{workshop.KindForgePlan, "birth:forge_plan"},
	} {
		var key string
		if err := world.QueryRow(`SELECT key FROM workshop_queue WHERE kind = ?`, string(tc.kind)).Scan(&key); err != nil {
			t.Fatalf("SELECT key(%s): %v", tc.kind, err)
		}
		if key != tc.key {
			t.Errorf("key(%s) = %q, want %q", tc.kind, key, tc.key)
		}
	}

	// Закрытая строка ключ не держит: та же постановка создаёт новую.
	if _, err := world.Exec("workshop_queue",
		`UPDATE workshop_queue SET status = ?, finished_at = ? WHERE kind = ?`,
		string(workshop.StatusDone), "2026-01-01T00:00:00Z", string(workshop.KindAnalysis)); err != nil {
		t.Fatalf("закрытие analysis: %v", err)
	}
	if err := workshop.EnqueueBirthOrders(world); err != nil {
		t.Fatalf("EnqueueBirthOrders после done: %v", err)
	}
	if n := countKind(workshop.KindAnalysis); n != 2 {
		t.Fatalf("после done заказов analysis = %d, want 2", n)
	}
	if n := countKind(workshop.KindForgePlan); n != 1 {
		t.Fatalf("после done заказов forge_plan = %d, want 1", n)
	}

	// Публичный Enqueue идёт без ключа: живые строки не схлопываются.
	for i := 0; i < 2; i++ {
		if err := workshop.Enqueue(world, workshop.KindWakeup, workshop.DefaultProvider,
			map[string]string{"kind": string(workshop.KindWakeup)}); err != nil {
			t.Fatalf("Enqueue(wakeup) #%d: %v", i+1, err)
		}
	}
	if n := countKind(workshop.KindWakeup); n != 2 {
		t.Fatalf("заказов wakeup = %d, want 2", n)
	}
	var key sql.NullString
	if err := world.QueryRow(`SELECT key FROM workshop_queue WHERE kind = ? LIMIT 1`, string(workshop.KindWakeup)).Scan(&key); err != nil {
		t.Fatalf("SELECT key(wakeup): %v", err)
	}
	if key.Valid {
		t.Errorf("key заказа без дедупа = %q, want NULL", key.String)
	}
}

func TestBirthOrders(t *testing.T) {
	dir := t.TempDir()

	res, err := birth.Birth(validAncketa(), birth.Config{WorldsRoot: dir, BaseDBPath: testkit.BaseFixture(t, dir), Embed: testkit.NewFakeEmbed()})
	if err != nil {
		t.Fatalf("Birth: %v", err)
	}

	worldDB := openReader(t, res.WorldDB)

	// После рождения в очереди ровно два заказа: analysis и forge_plan.
	type order struct {
		kind   string
		status string
	}
	var orders []order
	rows, err := worldDB.Query(`SELECT kind, status FROM workshop_queue ORDER BY kind`)
	if err != nil {
		t.Fatalf("workshop_queue query: %v", err)
	}
	for rows.Next() {
		var o order
		if err := rows.Scan(&o.kind, &o.status); err != nil {
			t.Fatalf("workshop_queue scan: %v", err)
		}
		orders = append(orders, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatalf("workshop_queue rows: %v", err)
	}

	if len(orders) != 2 {
		t.Fatalf("заказов в очереди: %d, want 2", len(orders))
	}
	want := []order{{"analysis", "queued"}, {"forge_plan", "queued"}}
	for i := range want {
		if orders[i] != want[i] {
			t.Errorf("заказ %d = %+v, want %+v", i, orders[i], want[i])
		}
	}

	// При пресете local оба привязаны к локальному слоту (:5001).
	type binding struct {
		role     string
		modelRef string
		provider string
	}
	var bindings []binding
	brows, err := worldDB.Query(`SELECT role, model_ref, provider FROM model_bindings WHERE role IN ('analysis','forge_plan') ORDER BY role`)
	if err != nil {
		t.Fatalf("model_bindings query: %v", err)
	}
	for brows.Next() {
		var b binding
		if err := brows.Scan(&b.role, &b.modelRef, &b.provider); err != nil {
			t.Fatalf("model_bindings scan: %v", err)
		}
		bindings = append(bindings, b)
	}
	brows.Close()

	wantBindings := []binding{
		{"analysis", ":5001", "local"},
		{"forge_plan", ":5001", "local"},
	}
	if len(bindings) != len(wantBindings) {
		t.Fatalf("привязок к слоту: %d, want %d", len(bindings), len(wantBindings))
	}
	for i := range wantBindings {
		if bindings[i] != wantBindings[i] {
			t.Errorf("привязка %d = %+v, want %+v", i, bindings[i], wantBindings[i])
		}
	}
}

// TestQueueWakeupPriorityResumable — постановка пробуждения (D-201): приоритет 1
// выражается сдвигом not_before раньше прочих видов, а resumable=1 разрешает
// продолжение с места остановки; заказ кольца ставится один раз на живой.
func TestQueueWakeupPriorityResumable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")
	newDB(t, path, "world", "shared")

	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	if err := workshop.Enqueue(world, workshop.KindStyle, workshop.DefaultProvider, map[string]string{"draft": "x"}); err != nil {
		t.Fatalf("Enqueue(style): %v", err)
	}
	if err := workshop.Enqueue(world, workshop.KindWakeup, workshop.DefaultProvider, map[string]int64{"chapter_id": 1}); err != nil {
		t.Fatalf("Enqueue(wakeup): %v", err)
	}

	var wakeNB, styleNB string
	var wakeResumable int
	if err := world.QueryRow(`SELECT not_before, resumable FROM workshop_queue WHERE kind = ?`,
		string(workshop.KindWakeup)).Scan(&wakeNB, &wakeResumable); err != nil {
		t.Fatalf("SELECT wakeup: %v", err)
	}
	if wakeResumable != 1 {
		t.Fatalf("resumable заказа wakeup = %d, want 1", wakeResumable)
	}
	if err := world.QueryRow(`SELECT not_before FROM workshop_queue WHERE kind = ?`,
		string(workshop.KindStyle)).Scan(&styleNB); err != nil {
		t.Fatalf("SELECT style: %v", err)
	}
	wakeT, err := time.Parse(time.RFC3339, wakeNB)
	if err != nil {
		t.Fatalf("not_before wakeup %q: %v", wakeNB, err)
	}
	styleT, err := time.Parse(time.RFC3339, styleNB)
	if err != nil {
		t.Fatalf("not_before style %q: %v", styleNB, err)
	}
	if !wakeT.Before(styleT) {
		t.Fatalf("not_before wakeup %v не раньше style %v (приоритет 1)", wakeT, styleT)
	}

	// Спрос кольца: живой заказ один, повтор дублей не создаёт.
	if placed, err := workshop.EnsureRingOrder(world); err != nil || !placed {
		t.Fatalf("EnsureRingOrder = (%v, %v), want (true, nil)", placed, err)
	}
	if placed, err := workshop.EnsureRingOrder(world); err != nil || placed {
		t.Fatalf("повтор EnsureRingOrder = (%v, %v), want (false, nil)", placed, err)
	}
	var n int
	if err := world.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE kind = ?`, string(workshop.KindRing)).Scan(&n); err != nil {
		t.Fatalf("COUNT(ring): %v", err)
	}
	if n != 1 {
		t.Fatalf("заказов ring = %d, want 1", n)
	}
	var key string
	if err := world.QueryRow(`SELECT key FROM workshop_queue WHERE kind = ?`, string(workshop.KindRing)).Scan(&key); err != nil {
		t.Fatalf("SELECT key(ring): %v", err)
	}
	if key != "ring" {
		t.Errorf("key заказа ring = %q, want ring", key)
	}
}

func TestQueueKinds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "world(a).db")

	w, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	defer w.Close()
	if err := db.Migrate(w, "world", "shared"); err != nil {
		t.Fatalf("Migrate(world, shared): %v", err)
	}

	// Запись через хэндл core: вид вне реестра отвергается CHECK таблицы.
	h, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs: %v", err)
	}
	defer h.Close()

	_, err = h.Exec("workshop_queue",
		`INSERT INTO workshop_queue (kind, payload_json, status, resumable, attempts, created_at, key, not_before) VALUES ('poem', '{}', 'queued', 0, 0, '2026-01-01T00:00:00Z', NULL, '2026-01-01T00:00:00Z')`)
	if err == nil {
		t.Fatal("вид заказа вне реестра не отвергнут CHECK")
	}
	if !strings.Contains(err.Error(), "CHECK") {
		t.Errorf("ошибка не упоминает CHECK: %v", err)
	}

	// Всякий вид из реестра Kinds принимается CHECK-ом; строки получают
	// not_before, а ключ дедупа допускает NULL у не-дедуп заказов.
	for _, k := range workshop.Kinds {
		if _, err := h.Exec("workshop_queue",
			`INSERT INTO workshop_queue (kind, payload_json, status, resumable, attempts, created_at, key, not_before) VALUES (?, '{}', 'queued', 0, 0, '2026-01-01T00:00:00Z', ?, '2026-01-01T00:00:00Z')`,
			string(k), "test:"+string(k)); err != nil {
			t.Errorf("вид %q из реестра отвергнут CHECK: %v", k, err)
		}
	}
}

func validAncketa() *birth.Ancketa {
	return &birth.Ancketa{
		Slug:        "sumerechnyj-mir",
		Title:       "Тёмный мир",
		Description: "Мир, где свет угас навсегда.",
		Synopsis:    "Герой приходит в мир без света. Он ищет источник тьмы. Финал решает всё.",
		Prologue:    "Всё началось с тишины.",
		Lang:        "ru",
		TravelMode:  "вымышленная",
		Genres:      []string{"фэнтези", "хоррор"},
		WorldRules:  []string{"магия: редкая и опасная"},
		SocialOrder: "феодализм",
		EconomyMods: []string{"бартер"},
		Magic:       "редкая",
		HeroBirth:   "простолюдин",
		Censorship:  "16+",
	}
}

func openReader(t *testing.T, path string) *sql.DB {
	t.Helper()
	d, err := db.OpenReader(path)
	if err != nil {
		t.Fatalf("OpenReader(%s): %v", path, err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}
