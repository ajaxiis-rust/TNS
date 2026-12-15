package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

func TestWorldSchema(t *testing.T) {
	dir := t.TempDir()
	slug := "alpha"
	path := filepath.Join(dir, "world("+slug+").db")

	w, err := OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	defer w.Close()

	if err := Migrate(w, "world", "shared"); err != nil {
		t.Fatalf("Migrate(world, shared): %v", err)
	}

	// 1. По слагу создаётся файл world(<slug>).db.
	if _, err := os.Stat(path); err != nil {
		t.Errorf("world db file %q not created: %v", path, err)
	}

	// 2. Список таблиц равен schema/world/tables.txt.
	raw, err := schemaFS.ReadFile("schema/world/tables.txt")
	if err != nil {
		t.Fatalf("ReadFile tables.txt: %v", err)
	}
	var want []string
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			want = append(want, line)
		}
	}
	sort.Strings(want)

	rows, err := w.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite\_%' ESCAPE '\' ORDER BY name`)
	if err != nil {
		t.Fatalf("sqlite_master query: %v", err)
	}
	var got []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("sqlite_master scan: %v", err)
		}
		got = append(got, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("sqlite_master rows: %v", err)
	}
	rows.Close()

	if !slices.Equal(got, want) {
		t.Errorf("tables = %v, want %v", got, want)
	}

	// 3. Учёт миграций: общий vectors подключён отдельным шагом, очередь
	// мастерской — третьей миграцией, Пила и арка сцены — четвёртой, сигналы
	// игрока — пятой, Паганель — шестой, пробуждение — седьмой, глубокий разбор —
	// восьмой, заявка книги — девятой, эпилог и метки пиков — десятой, лексикон
	// мира — одиннадцатой, счётчики дрейфа — двенадцатой, пересборка профиля
	// игрока — тринадцатой, категория банка заявки — четырнадцатой, UNIQUE имени
	// места — пятнадцатой, поля очереди мастерской — шестнадцатой, удаление
	// priority/step — семнадцатой, пометка Цензора правок — восемнадцатой
	// (user_version == 18).
	var uv int
	if err := w.QueryRow(`PRAGMA user_version`).Scan(&uv); err != nil {
		t.Fatalf("PRAGMA user_version: %v", err)
	}
	if uv != 18 {
		t.Errorf("user_version = %d, want 18", uv)
	}

	type migration struct {
		version int
		name    string
	}
	var gotMigs []migration
	mrows, err := w.Query(`SELECT version, name FROM schema_migrations ORDER BY version`)
	if err != nil {
		t.Fatalf("schema_migrations query: %v", err)
	}
	for mrows.Next() {
		var m migration
		if err := mrows.Scan(&m.version, &m.name); err != nil {
			t.Fatalf("schema_migrations scan: %v", err)
		}
		gotMigs = append(gotMigs, m)
	}
	mrows.Close()

	wantMigs := []migration{{1, "0001_init"}, {2, "0002_vectors"}, {3, "0003_workshop_queue"}, {4, "0004_saw"}, {5, "0005_scene_signals"}, {6, "0006_paganel"}, {7, "0007_book_wakeup"}, {8, "0008_book_deepread"}, {9, "0009_book_claim"}, {10, "0010_book_epilogue"}, {11, "0011_world_lexicon"}, {12, "0012_structural_drift"}, {13, "0013_player_profile"}, {14, "0014_book_claim_kind"}, {15, "0015_places_name_unique"}, {16, "0016_workshop_queue_fields"}, {17, "0017_workshop_queue_drop"}, {18, "0018_book_text_censor_passed"}}
	if !slices.Equal(gotMigs, wantMigs) {
		t.Errorf("schema_migrations = %v, want %v", gotMigs, wantMigs)
	}

	// 4. CHECK paths.type: только trakt/river/sea.
	insertPathType := func(typ string) error {
		_, err := w.Exec(`INSERT INTO paths (from_place_id, to_place_id, type) VALUES (1, 2, ?)`, typ)
		return err
	}
	if err := insertPathType("trakt"); err != nil {
		t.Errorf("INSERT paths type='trakt': %v", err)
	}
	if err := insertPathType("road"); err == nil {
		t.Errorf("INSERT paths type='road' should fail CHECK (type)")
	}

	// 5. CHECK book_chapters.status: 'published' проходит, 'draft' отклоняется.
	insertChapterStatus := func(status string) error {
		_, err := w.Exec(`INSERT INTO book_chapters (day, title, status, kind) VALUES (1, 't', ?, 'chapter')`, status)
		return err
	}
	if err := insertChapterStatus("published"); err != nil {
		t.Errorf("INSERT book_chapters status='published': %v", err)
	}
	if err := insertChapterStatus("draft"); err == nil {
		t.Errorf("INSERT book_chapters status='draft' should fail CHECK (status)")
	}

	// 6. В character_state есть колонки x и y.
	irows, err := w.Query(`PRAGMA table_info(character_state)`)
	if err != nil {
		t.Fatalf("table_info(character_state): %v", err)
	}
	var cols []string
	for irows.Next() {
		var cid int
		var name, typ string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := irows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			t.Fatalf("table_info(character_state) scan: %v", err)
		}
		cols = append(cols, name)
	}
	if err := irows.Err(); err != nil {
		t.Fatalf("table_info(character_state) rows: %v", err)
	}
	irows.Close()

	wantCols := []string{"character_id", "place_id", "x", "y", "mood", "status"}
	if !slices.Equal(cols, wantCols) {
		t.Errorf("character_state columns = %v, want %v", cols, wantCols)
	}

	// 7. Контракт DDL Пилы и арки сцены (T-03-06): колонки обеих таблиц и
	// индекс saw_state по (character_id, thread_id).
	if got := colsOf(t, w, "saw_state"); !slices.Equal(got, []string{"character_id", "thread_id", "value", "updated_at"}) {
		t.Errorf("saw_state columns = %v", got)
	}
	if got := colsOf(t, w, "scene_arc"); !slices.Equal(got, []string{"scene_id", "value", "updated_at"}) {
		t.Errorf("scene_arc columns = %v", got)
	}
	if !indexHasCols(t, w, "saw_state_character_thread_idx", "character_id", "thread_id") {
		t.Errorf("saw_state index on (character_id, thread_id) missing")
	}

	// 8. Контракт DDL сигналов игрока (T-04-06): колонки scene_signals и
	// CHECK kind IN ('like','dislike').
	if got := colsOf(t, w, "scene_signals"); !slices.Equal(got, []string{"scene_id", "kind", "created_at"}) {
		t.Errorf("scene_signals columns = %v", got)
	}
	insertSignal := func(kind string) error {
		_, err := w.Exec(`INSERT INTO scene_signals (scene_id, kind, created_at) VALUES (1, ?, '2026-01-01T00:00:00Z')`, kind)
		return err
	}
	if err := insertSignal("like"); err != nil {
		t.Errorf("INSERT scene_signals kind='like': %v", err)
	}
	if err := insertSignal("dislike"); err != nil {
		t.Errorf("INSERT scene_signals kind='dislike': %v", err)
	}
	if err := insertSignal("neutral"); err == nil {
		t.Errorf("INSERT scene_signals kind='neutral' should fail CHECK (kind)")
	}

	// 9. Контракт DDL Паганеля (T-06-05): колонки origin/status/pinned мест и
	// путей, расширение rings со счётчиками и CHECK статуса, расширение
	// corridors опорными точками и обещанным сроком.
	if got := colsOf(t, w, "places"); !slices.Equal(got, []string{"id", "name", "kind", "x", "y", "epoch_ref", "origin", "status", "pinned"}) {
		t.Errorf("places columns = %v", got)
	}
	if got := colsOf(t, w, "paths"); !slices.Equal(got, []string{"id", "from_place_id", "to_place_id", "type", "length_km", "friction", "origin", "status"}) {
		t.Errorf("paths columns = %v", got)
	}
	if got := colsOf(t, w, "rings"); !slices.Equal(got, []string{"id", "status", "progress", "budget_used", "started_at", "finished_at", "places_count", "paths_count", "people_count"}) {
		t.Errorf("rings columns = %v", got)
	}
	if got := colsOf(t, w, "corridors"); !slices.Equal(got, []string{"id", "ring_id", "from_place_id", "to_place_id", "status", "waypoints_json", "stops_json", "promised_days"}) {
		t.Errorf("corridors columns = %v", got)
	}

	// Дефолты origin/status/pinned на месте: место без новых колонок получает
	// forge/baked/0.
	if _, err := w.Exec(`INSERT INTO places (name, kind) VALUES ('дефолт', 'city')`); err != nil {
		t.Errorf("INSERT places (defaults): %v", err)
	}
	var origin, status string
	var pinned int
	if err := w.QueryRow(`SELECT origin, status, pinned FROM places WHERE name = 'дефолт'`).
		Scan(&origin, &status, &pinned); err != nil {
		t.Errorf("places defaults: %v", err)
	}
	if origin != "forge" || status != "baked" || pinned != 0 {
		t.Errorf("places defaults = (%q, %q, %d), want (forge, baked, 0)", origin, status, pinned)
	}

	// UNIQUE-индекс имени места (T-24-01, D-005): повторное имя отвергается
	// схемой, а не проверкой кода.
	if !indexHasCols(t, w, "places_name_unique_idx", "name") {
		t.Errorf("places_name_unique_idx on (name) missing")
	}
	if _, err := w.Exec(`INSERT INTO places (name, kind) VALUES ('дефолт', 'city')`); err == nil {
		t.Errorf("INSERT places повторного имени должен упасть на UNIQUE")
	}

	// CHECK rings.status: queued/running/done проходят, прочее отвергается.
	insertRingStatus := func(status string) error {
		_, err := w.Exec(`INSERT INTO rings (status, progress, budget_used, started_at) VALUES (?, 0, 0, '2026-01-01T00:00:00Z')`, status)
		return err
	}
	for _, status := range []string{"queued", "running", "done"} {
		if err := insertRingStatus(status); err != nil {
			t.Errorf("INSERT rings status=%q: %v", status, err)
		}
	}
	if err := insertRingStatus("bogus"); err == nil {
		t.Errorf("INSERT rings status='bogus' should fail CHECK (status)")
	}

	// 10. Контракт DDL пробуждения (T-07-02): колонки wakeups, CHECK status
	// IN ('forging','ready') и UNIQUE по chapter_id.
	if got := colsOf(t, w, "wakeups"); !slices.Equal(got, []string{"id", "chapter_id", "text", "status", "forged_at", "delivered_at"}) {
		t.Errorf("wakeups columns = %v", got)
	}
	insertWakeup := func(chapterID int64, status string) error {
		_, err := w.Exec(`INSERT INTO wakeups (chapter_id, status) VALUES (?, ?)`, chapterID, status)
		return err
	}
	if err := insertWakeup(1, "forging"); err != nil {
		t.Errorf("INSERT wakeups status='forging': %v", err)
	}
	if err := insertWakeup(2, "ready"); err != nil {
		t.Errorf("INSERT wakeups status='ready': %v", err)
	}
	if err := insertWakeup(3, "bogus"); err == nil {
		t.Errorf("INSERT wakeups status='bogus' should fail CHECK (status)")
	}
	if err := insertWakeup(1, "ready"); err == nil {
		t.Errorf("INSERT wakeups повторного chapter_id должен упасть на UNIQUE")
	}

	// 11. Контракт DDL глубокого разбора (T-07-03): колонки deep_reads и
	// UNIQUE по chapter_id — один разбор на главу (CB-02.1).
	if got := colsOf(t, w, "deep_reads"); !slices.Equal(got, []string{"id", "chapter_id", "intent_json", "plan_json", "foreboding_json", "open_thread_json", "citations_json", "raw_json", "created_at"}) {
		t.Errorf("deep_reads columns = %v", got)
	}
	insertDeepRead := func(chapterID int64) error {
		_, err := w.Exec(`INSERT INTO deep_reads (chapter_id, intent_json, plan_json, foreboding_json, open_thread_json, citations_json, raw_json, created_at) VALUES (?, '{}', '{}', '{}', '{}', '[]', '{}', '2026-01-01T00:00:00Z')`, chapterID)
		return err
	}
	if err := insertDeepRead(1); err != nil {
		t.Errorf("INSERT deep_reads chapter_id=1: %v", err)
	}
	if err := insertDeepRead(1); err == nil {
		t.Errorf("INSERT deep_reads повторного chapter_id должен упасть на UNIQUE")
	}

	// 12. Контракт DDL лексикона мира (T-07-05): колонки world_lexicon и
	// CHECK status IN ('candidate','approved').
	if got := colsOf(t, w, "world_lexicon"); !slices.Equal(got, []string{"id", "word", "status", "created_at"}) {
		t.Errorf("world_lexicon columns = %v", got)
	}
	insertLexicon := func(status string) error {
		_, err := w.Exec(`INSERT INTO world_lexicon (word, status, created_at) VALUES ('слово', ?, '2026-01-01T00:00:00Z')`, status)
		return err
	}
	if err := insertLexicon("candidate"); err != nil {
		t.Errorf("INSERT world_lexicon status='candidate': %v", err)
	}
	if err := insertLexicon("approved"); err != nil {
		t.Errorf("INSERT world_lexicon status='approved': %v", err)
	}
	if err := insertLexicon("bogus"); err == nil {
		t.Errorf("INSERT world_lexicon status='bogus' should fail CHECK (status)")
	}

	// 12a. Контракт DDL счётчиков дрейфа (T-10-10): колонки family_usage и
	// CHECK scope IN ('chapter','book').
	if got := colsOf(t, w, "family_usage"); !slices.Equal(got, []string{"scope", "family", "count", "updated_at"}) {
		t.Errorf("family_usage columns = %v", got)
	}
	insertUsage := func(scope string) error {
		_, err := w.Exec(`INSERT INTO family_usage (scope, family, count, updated_at) VALUES (?, 'escape_liberation', 1, '2026-01-01T00:00:00Z')`, scope)
		return err
	}
	if err := insertUsage("chapter"); err != nil {
		t.Errorf("INSERT family_usage scope='chapter': %v", err)
	}
	if err := insertUsage("book"); err != nil {
		t.Errorf("INSERT family_usage scope='book': %v", err)
	}
	if err := insertUsage("bogus"); err == nil {
		t.Errorf("INSERT family_usage scope='bogus' should fail CHECK (scope)")
	}

	// 13. Контракт DDL заявки книги (T-07-09): колонки book_claim и CHECK
	// status IN ('proposed','approved'); миграция 0014 (T-22-13) добавляет
	// категорию банка kind с CHECK kind IN ('claim','hook','promise') и
	// умолчанием 'claim'.
	if got := colsOf(t, w, "book_claim"); !slices.Equal(got, []string{"id", "text", "vector_id", "status", "created_at", "kind"}) {
		t.Errorf("book_claim columns = %v", got)
	}
	insertClaim := func(status string) error {
		_, err := w.Exec(`INSERT INTO book_claim (text, vector_id, status, created_at) VALUES ('заявка', 0, ?, '2026-01-01T00:00:00Z')`, status)
		return err
	}
	if err := insertClaim("proposed"); err != nil {
		t.Errorf("INSERT book_claim status='proposed': %v", err)
	}
	if err := insertClaim("approved"); err != nil {
		t.Errorf("INSERT book_claim status='approved': %v", err)
	}
	if err := insertClaim("bogus"); err == nil {
		t.Errorf("INSERT book_claim status='bogus' should fail CHECK (status)")
	}
	insertBank := func(kind string) error {
		_, err := w.Exec(`INSERT INTO book_claim (text, vector_id, status, created_at, kind) VALUES ('строка банка', 0, 'proposed', '2026-01-01T00:00:00Z', ?)`, kind)
		return err
	}
	for _, kind := range []string{"claim", "hook", "promise"} {
		if err := insertBank(kind); err != nil {
			t.Errorf("INSERT book_claim kind=%q: %v", kind, err)
		}
	}
	if err := insertBank("bogus"); err == nil {
		t.Errorf("INSERT book_claim kind='bogus' should fail CHECK (kind)")
	}
	var defaultKind string
	if err := w.QueryRow(`SELECT kind FROM book_claim ORDER BY id LIMIT 1`).Scan(&defaultKind); err != nil {
		t.Fatalf("book_claim kind по умолчанию: %v", err)
	}
	if defaultKind != "claim" {
		t.Errorf("book_claim kind по умолчанию = %q, want claim", defaultKind)
	}

	// 14. Контракт DDL эпилога и меток пиков (T-07-13): колонки book_peaks и
	// CHECK kind IN ('scene','chapter'). Миграция 0018 (T-37-14) добавляет
	// book_text.censor_passed с умолчанием 0.
	if got := colsOf(t, w, "book_text"); !slices.Equal(got, []string{"id", "chapter_id", "version", "text", "edited_by", "published", "censor_passed"}) {
		t.Errorf("book_text columns = %v", got)
	}
	if got := colsOf(t, w, "book_peaks"); !slices.Equal(got, []string{"id", "chapter_id", "scene_id", "kind", "note", "created_at"}) {
		t.Errorf("book_peaks columns = %v", got)
	}
	insertPeak := func(kind string) error {
		_, err := w.Exec(`INSERT INTO book_peaks (chapter_id, scene_id, kind, note, created_at) VALUES (1, 1, ?, 'пометка', '2026-01-01T00:00:00Z')`, kind)
		return err
	}
	if err := insertPeak("scene"); err != nil {
		t.Errorf("INSERT book_peaks kind='scene': %v", err)
	}
	if err := insertPeak("chapter"); err != nil {
		t.Errorf("INSERT book_peaks kind='chapter': %v", err)
	}
	if err := insertPeak("bogus"); err == nil {
		t.Errorf("INSERT book_peaks kind='bogus' should fail CHECK (kind)")
	}

	// 15. Контракт DDL профиля игрока (T-17-04): в player_atlas есть колонки
	// психотипа и привычек, дефолт — пустая строка.
	if got := colsOf(t, w, "player_atlas"); !slices.Equal(got, []string{"id", "day", "theme", "mood", "interest", "source", "psychotype", "habits"}) {
		t.Errorf("player_atlas columns = %v", got)
	}
	if _, err := w.Exec(`INSERT INTO player_atlas (day, theme, mood, interest, source) VALUES (1, 'interest', 'спокойное', 'семья', 'pythia')`); err != nil {
		t.Errorf("INSERT player_atlas: %v", err)
	}
	var psychotype, habits string
	if err := w.QueryRow(`SELECT psychotype, habits FROM player_atlas WHERE day = 1`).Scan(&psychotype, &habits); err != nil {
		t.Errorf("player_atlas defaults: %v", err)
	}
	if psychotype != "" || habits != "" {
		t.Errorf("player_atlas defaults = (%q, %q), want пустые строки", psychotype, habits)
	}
}

// TestWorldPlacesNameUniqueMigration — миграция 0015 (T-24-01, D-005): старые
// дубли имён сводятся к строке с наименьшим id, ссылки переводятся на неё,
// затем UNIQUE-индекс отвергает повторное имя.
func TestWorldPlacesNameUniqueMigration(t *testing.T) {
	w, err := OpenWriter(filepath.Join(t.TempDir(), "world(dupes).db"))
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	defer w.Close()

	// Схема до 0015: 0001 уже содержит places, paths и все place_id-ссылки.
	base, err := schemaFS.ReadFile("schema/world/0001_init.sql")
	if err != nil {
		t.Fatalf("ReadFile 0001_init: %v", err)
	}
	if _, err := w.Exec(string(base)); err != nil {
		t.Fatalf("apply 0001_init: %v", err)
	}

	// Дубли: «Лес» (id 1, 2) и «Город» (id 3, 4); остаются id 1 и 3.
	for _, name := range []string{"Лес", "Лес", "Город", "Город"} {
		if _, err := w.Exec(`INSERT INTO places (name, kind) VALUES (?, 'место')`, name); err != nil {
			t.Fatalf("INSERT place %q: %v", name, err)
		}
	}

	// Ссылки на дубли во всех таблицах, где хранится place_id.
	for _, q := range []string{
		`INSERT INTO paths (from_place_id, to_place_id, type) VALUES (2, 3, 'trakt')`,
		`INSERT INTO paths (from_place_id, to_place_id, type) VALUES (3, 4, 'trakt')`,
		`INSERT INTO paths (from_place_id, to_place_id, type) VALUES (2, 1, 'trakt')`,
		`INSERT INTO character_state (character_id, place_id, x, y) VALUES (5, 2, 0, 0)`,
		`INSERT INTO scenes (session_id, day, place_id, status, prose) VALUES (1, 1, 2, 'live', 'текст')`,
		`INSERT INTO collisions (place_id, day, kind, payload_json) VALUES (2, 1, 'kind', '{}')`,
		`INSERT INTO corridors (ring_id, from_place_id, to_place_id, status) VALUES (1, 2, 3, 'queued')`,
		`INSERT INTO player_map (place_id, known_at, drawn) VALUES (2, 'день 5', 1)`,
		`INSERT INTO player_map (place_id, known_at, drawn) VALUES (3, 'день 7', 1)`,
		`INSERT INTO player_map (place_id, known_at, drawn) VALUES (4, 'день 8', 1)`,
	} {
		if _, err := w.Exec(q); err != nil {
			t.Fatalf("подготовка ссылки: %v\n%s", err, q)
		}
	}

	mig, err := schemaFS.ReadFile("schema/world/0015_places_name_unique.sql")
	if err != nil {
		t.Fatalf("ReadFile 0015_places_name_unique: %v", err)
	}
	if _, err := w.Exec(string(mig)); err != nil {
		t.Fatalf("apply 0015: %v", err)
	}

	// Осталось по одной строке на имя, id — наименьший.
	var placeCount int
	if err := w.QueryRow(`SELECT COUNT(*) FROM places`).Scan(&placeCount); err != nil {
		t.Fatalf("COUNT places: %v", err)
	}
	if placeCount != 2 {
		t.Errorf("places = %d, want 2 (дубли сведены)", placeCount)
	}
	for name, wantID := range map[string]int64{"Лес": 1, "Город": 3} {
		var id int64
		if err := w.QueryRow(`SELECT id FROM places WHERE name = ?`, name).Scan(&id); err != nil {
			t.Fatalf("SELECT id %q: %v", name, err)
		}
		if id != wantID {
			t.Errorf("id места %q = %d, want %d", name, id, wantID)
		}
	}

	// Ссылки переведены на оставленные строки.
	var charPlace, scenePlace, collisionPlace int64
	if err := w.QueryRow(`SELECT place_id FROM character_state WHERE character_id = 5`).Scan(&charPlace); err != nil {
		t.Fatalf("character_state: %v", err)
	}
	if err := w.QueryRow(`SELECT place_id FROM scenes WHERE session_id = 1`).Scan(&scenePlace); err != nil {
		t.Fatalf("scenes: %v", err)
	}
	if err := w.QueryRow(`SELECT place_id FROM collisions`).Scan(&collisionPlace); err != nil {
		t.Fatalf("collisions: %v", err)
	}
	if charPlace != 1 || scenePlace != 1 || collisionPlace != 1 {
		t.Errorf("place_id ссылок = (%d, %d, %d), want (1, 1, 1)", charPlace, scenePlace, collisionPlace)
	}

	var fromID, toID int64
	if err := w.QueryRow(`SELECT from_place_id, to_place_id FROM corridors`).Scan(&fromID, &toID); err != nil {
		t.Fatalf("corridors: %v", err)
	}
	if fromID != 1 || toID != 3 {
		t.Errorf("концы коридора = (%d, %d), want (1, 3)", fromID, toID)
	}

	// Путь 1→3 сохранился, пути-петли после сведения удалены.
	var pathCount int
	if err := w.QueryRow(`SELECT COUNT(*) FROM paths`).Scan(&pathCount); err != nil {
		t.Fatalf("COUNT paths: %v", err)
	}
	if pathCount != 1 {
		t.Errorf("paths = %d, want 1 (петли удалены)", pathCount)
	}
	if err := w.QueryRow(`SELECT from_place_id, to_place_id FROM paths`).Scan(&fromID, &toID); err != nil {
		t.Fatalf("SELECT path: %v", err)
	}
	if fromID != 1 || toID != 3 {
		t.Errorf("концы пути = (%d, %d), want (1, 3)", fromID, toID)
	}

	// player_map: известность дубля перенесена, известность оставленной строки
	// не перезаписана.
	var knownAt string
	if err := w.QueryRow(`SELECT known_at FROM player_map WHERE place_id = 1`).Scan(&knownAt); err != nil {
		t.Fatalf("player_map place_id=1: %v", err)
	}
	if knownAt != "день 5" {
		t.Errorf("known_at места 1 = %q, want «день 5»", knownAt)
	}
	if err := w.QueryRow(`SELECT known_at FROM player_map WHERE place_id = 3`).Scan(&knownAt); err != nil {
		t.Fatalf("player_map place_id=3: %v", err)
	}
	if knownAt != "день 7" {
		t.Errorf("known_at места 3 = %q, want «день 7» (оставленная строка)", knownAt)
	}
	var mapCount int
	if err := w.QueryRow(`SELECT COUNT(*) FROM player_map`).Scan(&mapCount); err != nil {
		t.Fatalf("COUNT player_map: %v", err)
	}
	if mapCount != 2 {
		t.Errorf("player_map = %d, want 2", mapCount)
	}

	// UNIQUE-индекс стоит и отвергает повторное имя.
	if !indexHasCols(t, w, "places_name_unique_idx", "name") {
		t.Errorf("places_name_unique_idx on (name) missing")
	}
	if _, err := w.Exec(`INSERT INTO places (name, kind) VALUES ('Лес', 'место')`); err == nil {
		t.Errorf("INSERT повторного имени должен упасть на UNIQUE")
	}
}

// TestWorldWorkshopQueueFieldsMigration — миграция 0016 (T-28-01, D-095/D-097):
// у строк очереди появляются key и not_before, а частичный UNIQUE держит
// уникальность ключа только среди живых (queued/running) строк.
func TestWorldWorkshopQueueFieldsMigration(t *testing.T) {
	w, err := OpenWriter(filepath.Join(t.TempDir(), "world(queue-fields).db"))
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	defer w.Close()

	if err := Migrate(w, "world", "shared"); err != nil {
		t.Fatalf("Migrate(world, shared): %v", err)
	}

	wantCols := []string{"id", "kind", "payload_json", "status", "resumable", "checkpoint_json", "attempts", "created_at", "started_at", "finished_at", "key", "not_before"}
	if got := colsOf(t, w, "workshop_queue"); !slices.Equal(got, wantCols) {
		t.Errorf("workshop_queue columns = %v, want %v", got, wantCols)
	}
	if !indexHasCols(t, w, "workshop_queue_live_key_idx", "key") {
		t.Errorf("workshop_queue_live_key_idx on (key) missing")
	}

	insert := func(status string, key any, createdAt string) error {
		_, err := w.Exec(`INSERT INTO workshop_queue (kind, payload_json, status, resumable, attempts, created_at, key, not_before) VALUES ('analysis', '{}', ?, 0, 0, ?, ?, ?)`,
			status, createdAt, key, createdAt)
		return err
	}
	if err := insert("queued", "birth:analysis", "2026-01-01T00:00:00Z"); err != nil {
		t.Errorf("INSERT живой строки: %v", err)
	}
	if err := insert("queued", "birth:analysis", "2026-01-01T00:00:01Z"); err == nil {
		t.Errorf("второй queued с тем же key должен упасть на UNIQUE")
	}
	if err := insert("running", "birth:analysis", "2026-01-01T00:00:02Z"); err == nil {
		t.Errorf("running с тем же key должен упасть на UNIQUE")
	}
	// Не-дедуп заказы несут key = NULL и друг другу не мешают.
	if err := insert("queued", nil, "2026-01-01T00:00:03Z"); err != nil {
		t.Errorf("INSERT строки без key: %v", err)
	}
	if err := insert("queued", nil, "2026-01-01T00:00:04Z"); err != nil {
		t.Errorf("INSERT второй строки без key: %v", err)
	}
	// Завершённая строка с тем же key не конфликтует и не переводится в живые.
	if err := insert("done", "birth:analysis", "2026-01-01T00:00:05Z"); err != nil {
		t.Errorf("done с тем же key не должен конфликтовать: %v", err)
	}
	if _, err := w.Exec(`UPDATE workshop_queue SET status = 'queued' WHERE status = 'done'`); err == nil {
		t.Errorf("перевод done в queued с занятым key должен упасть на UNIQUE")
	}

	// Заполнение not_before существующих строк их created_at: схема до 0016,
	// строка создана раньше — после миграции FIFO не сдвигается.
	old, err := OpenWriter(filepath.Join(t.TempDir(), "world(queue-backfill).db"))
	if err != nil {
		t.Fatalf("OpenWriter (backfill): %v", err)
	}
	defer old.Close()

	for _, name := range []string{"0001_init.sql", "0003_workshop_queue.sql"} {
		raw, err := schemaFS.ReadFile("schema/world/" + name)
		if err != nil {
			t.Fatalf("ReadFile %s: %v", name, err)
		}
		if _, err := old.Exec(string(raw)); err != nil {
			t.Fatalf("apply %s: %v", name, err)
		}
	}
	if _, err := old.Exec(`INSERT INTO workshop_queue (kind, payload_json, priority, status, step, resumable, attempts, created_at) VALUES ('analysis', '{}', 100, 'queued', 'light', 0, 0, '2026-01-02T03:04:05Z')`); err != nil {
		t.Fatalf("INSERT строки до 0016: %v", err)
	}

	mig, err := schemaFS.ReadFile("schema/world/0016_workshop_queue_fields.sql")
	if err != nil {
		t.Fatalf("ReadFile 0016_workshop_queue_fields: %v", err)
	}
	if _, err := old.Exec(string(mig)); err != nil {
		t.Fatalf("apply 0016: %v", err)
	}

	var oldKey sql.NullString
	var notBefore, createdAt string
	if err := old.QueryRow(`SELECT key, not_before, created_at FROM workshop_queue`).Scan(&oldKey, &notBefore, &createdAt); err != nil {
		t.Fatalf("SELECT строки после 0016: %v", err)
	}
	if oldKey.Valid {
		t.Errorf("key старой строки = %q, want NULL", oldKey.String)
	}
	if notBefore != createdAt {
		t.Errorf("not_before = %q, want created_at %q", notBefore, createdAt)
	}
}

// colsOf возвращает имена колонок таблицы в порядке PRAGMA table_info.
func colsOf(t *testing.T, w *sql.DB, table string) []string {
	t.Helper()
	rows, err := w.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		t.Fatalf("table_info(%s): %v", table, err)
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var cid int
		var name, typ string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			t.Fatalf("table_info(%s) scan: %v", table, err)
		}
		cols = append(cols, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("table_info(%s) rows: %v", table, err)
	}
	return cols
}

// indexHasCols проверяет, что индекс indexName покрывает ровно заданные колонки
// в заданном порядке (по PRAGMA index_info).
func indexHasCols(t *testing.T, w *sql.DB, indexName string, want ...string) bool {
	t.Helper()
	rows, err := w.Query(`PRAGMA index_info(` + indexName + `)`)
	if err != nil {
		t.Fatalf("index_info(%s): %v", indexName, err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var seqno, cid int
		var name sql.NullString
		if err := rows.Scan(&seqno, &cid, &name); err != nil {
			t.Fatalf("index_info(%s) scan: %v", indexName, err)
		}
		got = append(got, name.String)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("index_info(%s) rows: %v", indexName, err)
	}
	return slices.Equal(got, want)
}
