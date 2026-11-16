package birth

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"tns65/internal/db"
	"tns65/internal/psychotype"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

// newAnalysisWorld создаёт оперативную базу мира и хэндлы core и forge.
func newAnalysisWorld(t *testing.T) (*db.Handle, *db.Handle) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world(a).db")

	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(raw, "world", "shared"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate(world, shared): %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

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
	return core, forge
}

// analysisJSON собирает JSON анализа по контракту шага 4.2: код ENTJ, четыре
// оси, 14 метрик, голос мира и три категории банка.
func analysisJSON(t *testing.T, value float64) string {
	t.Helper()
	axes := make(map[string]float64, len(Axes))
	for _, ax := range Axes {
		axes[ax.Name] = value
	}
	list, err := LoadMetrics()
	if err != nil {
		t.Fatalf("LoadMetrics: %v", err)
	}
	metrics := make(map[string]float64, len(list))
	for _, m := range list {
		metrics[m.Name] = value
	}
	payload := map[string]any{
		"psychotype": map[string]any{"code": "ENTJ", "axes": axes, "metrics": metrics},
		"voice":      map[string]string{"voice": "низкий", "language": "ru", "narration": "от третьего лица"},
		"claims":     []string{"вернуть долг"},
		"hooks":      []string{"письмо без подписи"},
		"promises":   []string{"буря придёт к третьему дню"},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Marshal анализа: %v", err)
	}
	return string(raw)
}

// TestStoreAnalysis — валидный JSON пишет профиль (оси, 14 метрик, код, голос),
// три категории банка и весовую матрицу; повторный разбор не дублирует банк.
func TestStoreAnalysis(t *testing.T) {
	core, forge := newAnalysisWorld(t)

	if _, err := StoreAnalysis(core, forge, analysisJSON(t, 0.5)); err != nil {
		t.Fatalf("StoreAnalysis: %v", err)
	}

	var axesRaw, metricsRaw, code, voiceRaw string
	if err := core.QueryRow(`SELECT axes_json, metrics_json, type_code, voice_json FROM player_profile WHERE id = 1`).
		Scan(&axesRaw, &metricsRaw, &code, &voiceRaw); err != nil {
		t.Fatalf("player_profile: %v", err)
	}
	if code != "ENTJ" {
		t.Errorf("type_code = %q, want ENTJ", code)
	}
	var axes map[string]float64
	if err := json.Unmarshal([]byte(axesRaw), &axes); err != nil {
		t.Fatalf("axes_json: %v", err)
	}
	if len(axes) != len(Axes) {
		t.Errorf("осей в профиле: %d, want %d", len(axes), len(Axes))
	}
	var metrics map[string]float64
	if err := json.Unmarshal([]byte(metricsRaw), &metrics); err != nil {
		t.Fatalf("metrics_json: %v", err)
	}
	if len(metrics) != 14 {
		t.Errorf("метрик в профиле: %d, want 14", len(metrics))
	}
	var voice AnalysisVoice
	if err := json.Unmarshal([]byte(voiceRaw), &voice); err != nil {
		t.Fatalf("voice_json: %v", err)
	}
	if voice.Voice == "" || voice.Language == "" || voice.Narration == "" {
		t.Errorf("voice_json неполон: %+v", voice)
	}

	// Банк: три категории, по строке в каждой.
	rows, err := core.Query(`SELECT kind FROM book_claim ORDER BY kind`)
	if err != nil {
		t.Fatalf("book_claim: %v", err)
	}
	var kinds []string
	for rows.Next() {
		var kind string
		if err := rows.Scan(&kind); err != nil {
			t.Fatalf("book_claim scan: %v", err)
		}
		kinds = append(kinds, kind)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("book_claim rows: %v", err)
	}
	_ = rows.Close()
	wantKinds := []string{BankClaim, BankHook, BankPromise}
	if len(kinds) != len(wantKinds) {
		t.Fatalf("строк банка: %v, want %v", kinds, wantKinds)
	}
	for i := range wantKinds {
		if kinds[i] != wantKinds[i] {
			t.Errorf("категория банка %d = %q, want %q", i, kinds[i], wantKinds[i])
		}
	}

	// Весовая матрица: 14 весов, значение 0.5 даёт вес 0.75.
	matrix := psychotype.Read(forge)
	if len(matrix) != 14 {
		t.Fatalf("весов в матрице: %d, want 14", len(matrix))
	}
	if matrix["extraversion"] != 0.75 {
		t.Errorf("вес extraversion = %v, want 0.75", matrix["extraversion"])
	}

	// Повторный разбор того же анализа банк не дублирует.
	if _, err := StoreAnalysis(core, forge, analysisJSON(t, 0.5)); err != nil {
		t.Fatalf("повторный StoreAnalysis: %v", err)
	}
	var bank int
	if err := core.QueryRow(`SELECT COUNT(*) FROM book_claim`).Scan(&bank); err != nil {
		t.Fatalf("book_claim count: %v", err)
	}
	if bank != len(wantKinds) {
		t.Errorf("строк банка после повтора: %d, want %d", bank, len(wantKinds))
	}
}

// TestStoreAnalysisInvalid — невалидный JSON не пишет таблицы, анализ остаётся
// сырым в world_meta.
func TestStoreAnalysisInvalid(t *testing.T) {
	core, forge := newAnalysisWorld(t)

	raw := `{"psychotype": {"code": "ENTJ"}}`
	if _, err := forge.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, workshop.MetaKeyAnalysis, raw); err != nil {
		t.Fatalf("INSERT world_meta.analysis: %v", err)
	}

	if _, err := StoreAnalysis(core, forge, raw); !errors.Is(err, ErrAnalysisContract) {
		t.Fatalf("StoreAnalysis(невалидный) = %v, want ErrAnalysisContract", err)
	}

	for _, table := range []string{"player_profile", "book_claim"} {
		var n int
		if err := core.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if n != 0 {
			t.Errorf("%s после невалидного анализа: %d строк, want 0", table, n)
		}
	}
	if got, err := ReadAnalysis(forge); err != nil || got != raw {
		t.Errorf("world_meta.analysis = %q (%v), want сырой %q", got, err, raw)
	}
	if m := psychotype.Read(forge); len(m) != 0 {
		t.Errorf("весовая матрица после невалидного анализа: %v, want пусто", m)
	}
}

// TestBirthStoresAnalysis — рождение с подставным слотом: в world_meta есть
// analysis и forge_plan, player_profile заполнен, банк содержит три категории,
// psychotype_matrix на месте.
func TestBirthStoresAnalysis(t *testing.T) {
	dir := t.TempDir()

	slot := testkit.NewFakeSlot()
	slot.SetResponse(string(workshop.KindAnalysis), analysisJSON(t, -0.5))
	slot.SetResponse(string(workshop.KindForgePlan), `{"premise": "пропавший брат"}`)
	workshop.SetSlot(slot)
	t.Cleanup(func() { workshop.SetSlot(nil) })

	res, err := Birth(validAncketa(), Config{WorldsRoot: dir, BaseDBPath: testBaseDB(t, dir), Embed: testkit.NewFakeEmbed()})
	if err != nil {
		t.Fatalf("Birth: %v", err)
	}

	d := openReader(t, res.WorldDB)
	for _, key := range []string{workshop.MetaKeyAnalysis, workshop.MetaKeyForgePlan} {
		var value string
		if err := d.QueryRow(`SELECT value FROM world_meta WHERE "key" = ?`, key).Scan(&value); err != nil {
			t.Fatalf("world_meta.%s: %v", key, err)
		}
		if value == "" {
			t.Errorf("world_meta.%s пуст", key)
		}
	}

	var code string
	if err := d.QueryRow(`SELECT type_code FROM player_profile WHERE id = 1`).Scan(&code); err != nil {
		t.Fatalf("player_profile: %v", err)
	}
	if code != "ENTJ" {
		t.Errorf("type_code = %q, want ENTJ", code)
	}

	var kinds int
	if err := d.QueryRow(`SELECT COUNT(DISTINCT kind) FROM book_claim`).Scan(&kinds); err != nil {
		t.Fatalf("book_claim: %v", err)
	}
	if kinds != 3 {
		t.Errorf("категорий банка: %d, want 3", kinds)
	}

	var matrix string
	if err := d.QueryRow(`SELECT value FROM world_meta WHERE "key" = ?`, psychotype.MetaKey).Scan(&matrix); err != nil {
		t.Fatalf("world_meta.%s: %v", psychotype.MetaKey, err)
	}
	var weights map[string]float64
	if err := json.Unmarshal([]byte(matrix), &weights); err != nil {
		t.Fatalf("psychotype_matrix: %v", err)
	}
	if len(weights) != 14 {
		t.Errorf("весов в матрице: %d, want 14", len(weights))
	}
	if weights["extraversion"] != 0.25 {
		t.Errorf("вес extraversion = %v, want 0.25", weights["extraversion"])
	}
}
