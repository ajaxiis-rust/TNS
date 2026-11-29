package birth

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"tns65/internal/db"
	"tns65/internal/psychotype"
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

// analysisPayload собирает JSON анализа по контракту шага 4.2: код из 16, оси
// со знаками кода, 14 метрик, голос мира и три категории банка.
func analysisPayload(t *testing.T, code string, value float64) map[string]any {
	t.Helper()
	c, err := ParseCode(code)
	if err != nil {
		t.Fatalf("ParseCode(%q): %v", code, err)
	}
	axes := make(map[string]float64, len(Axes))
	for i, ax := range Axes {
		if c[i] == ax.Left[0] {
			axes[ax.Name] = value
			continue
		}
		axes[ax.Name] = -value
	}
	list, err := LoadMetrics()
	if err != nil {
		t.Fatalf("LoadMetrics: %v", err)
	}
	metrics := make(map[string]float64, len(list))
	for _, m := range list {
		metrics[m.Name] = value
	}
	return map[string]any{
		"psychotype": map[string]any{"code": code, "axes": axes, "metrics": metrics},
		"voice":      map[string]string{"voice": "низкий", "language": "ru", "narration": "от третьего лица"},
		"claims":     []string{"вернуть долг"},
		"hooks":      []string{"письмо без подписи"},
		"promises":   []string{"буря придёт к третьему дню"},
	}
}

// analysisRaw сериализует полезную нагрузку анализа.
func analysisRaw(t *testing.T, payload map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Marshal анализа: %v", err)
	}
	return string(raw)
}

// TestParseAnalysis — валидный JSON в markdown-ограждении разбирается: код,
// четыре оси, 14 метрик, голос и три категории банка; код выводится из знаков
// осей.
func TestParseAnalysis(t *testing.T) {
	raw := "```json\n" + analysisRaw(t, analysisPayload(t, "ENTJ", 0.5)) + "\n```"
	a, err := ParseAnalysis(raw)
	if err != nil {
		t.Fatalf("ParseAnalysis: %v", err)
	}
	if a.Psychotype.Code != "ENTJ" {
		t.Errorf("код = %q, want ENTJ", a.Psychotype.Code)
	}
	if len(a.Psychotype.Axes) != len(Axes) {
		t.Errorf("осей %d, want %d", len(a.Psychotype.Axes), len(Axes))
	}
	if len(a.Psychotype.Metrics) != 14 {
		t.Errorf("метрик %d, want 14", len(a.Psychotype.Metrics))
	}
	if a.Psychotype.Axes["E/I"] != 0.5 {
		t.Errorf("ось E/I = %v, want 0.5", a.Psychotype.Axes["E/I"])
	}
	if a.Voice.Voice == "" || a.Voice.Language == "" || a.Voice.Narration == "" {
		t.Errorf("голос неполон: %+v", a.Voice)
	}
	if len(a.Claims) != 1 || len(a.Hooks) != 1 || len(a.Promises) != 1 {
		t.Errorf("категории банка: claims=%v hooks=%v promises=%v",
			a.Claims, a.Hooks, a.Promises)
	}
	profile := ProfileLayer{Axes: a.Psychotype.Axes, Metrics: a.Psychotype.Metrics, Voice: a.Voice}
	if got := profile.Code().String(); got != "ENTJ" {
		t.Errorf("код из знаков осей = %q, want ENTJ", got)
	}
}

// TestParseAnalysisStrict — разбор отклоняет анализ вне контракта: код не из
// 16, код не сходится с осями, неполный набор осей и метрик, значения вне
// [−1,1], пустой голос, пустая и раздутая категория банка, отсутствие JSON.
func TestParseAnalysisStrict(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, p map[string]any)
		raw    string
		want   string
	}{
		{
			name: "код не из 16",
			mutate: func(_ *testing.T, p map[string]any) {
				p["psychotype"].(map[string]any)["code"] = "XXXX"
			},
		},
		{
			name: "код не сходится с осями",
			mutate: func(_ *testing.T, p map[string]any) {
				p["psychotype"].(map[string]any)["axes"].(map[string]float64)["E/I"] = -0.5
			},
			want: "не сходится",
		},
		{
			name: "нет оси",
			mutate: func(_ *testing.T, p map[string]any) {
				delete(p["psychotype"].(map[string]any)["axes"].(map[string]float64), "J/P")
			},
			want: "нет оси",
		},
		{
			name: "ось вне диапазона",
			mutate: func(_ *testing.T, p map[string]any) {
				p["psychotype"].(map[string]any)["axes"].(map[string]float64)["N/S"] = 1.5
			},
			want: "вне",
		},
		{
			name: "нет метрики",
			mutate: func(_ *testing.T, p map[string]any) {
				delete(p["psychotype"].(map[string]any)["metrics"].(map[string]float64), "analysis")
			},
			want: "нет метрики",
		},
		{
			name: "лишняя метрика",
			mutate: func(_ *testing.T, p map[string]any) {
				p["psychotype"].(map[string]any)["metrics"].(map[string]float64)["лишняя"] = 0.1
			},
			want: "метрик",
		},
		{
			name: "метрика вне диапазона",
			mutate: func(_ *testing.T, p map[string]any) {
				p["psychotype"].(map[string]any)["metrics"].(map[string]float64)["logic"] = -2
			},
			want: "вне",
		},
		{
			name: "пустой голос",
			mutate: func(_ *testing.T, p map[string]any) {
				p["voice"].(map[string]string)["language"] = "  "
			},
			want: "voice.language",
		},
		{
			name: "пустая категория банка",
			mutate: func(_ *testing.T, p map[string]any) {
				p["hooks"] = []string{}
			},
			want: "пустая категория банка hook",
		},
		{
			name: "раздутая категория банка",
			mutate: func(_ *testing.T, p map[string]any) {
				items := make([]string, analysisBankLimit+1)
				for i := range items {
					items[i] = "крючок"
				}
				p["hooks"] = items
			},
			want: "предел",
		},
		{
			name: "нет JSON-объекта",
			raw:  "модель ответила прозой",
			want: "JSON",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := tc.raw
			if raw == "" {
				p := analysisPayload(t, "ENTJ", 0.5)
				tc.mutate(t, p)
				raw = analysisRaw(t, p)
			}
			if _, err := ParseAnalysis(raw); !errors.Is(err, ErrAnalysisContract) {
				t.Fatalf("ParseAnalysis = %v, want ErrAnalysisContract", err)
			} else if tc.want != "" && !strings.Contains(err.Error(), tc.want) {
				t.Errorf("ошибка %q не содержит %q", err, tc.want)
			}
		})
	}
}

// TestStoreAnalysis — валидный JSON пишет слой profile героя (оси, 14 метрик,
// голос; код из знаков осей), три категории банка в book_claim.kind и весовую
// матрицу; повторный разбор не дублирует ни банк, ни слой.
func TestStoreAnalysis(t *testing.T) {
	core, forge := newAnalysisWorld(t)
	raw := analysisRaw(t, analysisPayload(t, "ENTJ", 0.5))

	if _, err := StoreAnalysis(core, forge, raw); err != nil {
		t.Fatalf("StoreAnalysis: %v", err)
	}

	profile, err := ReadProfile(core)
	if err != nil {
		t.Fatalf("ReadProfile: %v", err)
	}
	if len(profile.Axes) != len(Axes) {
		t.Errorf("осей в слое profile: %d, want %d", len(profile.Axes), len(Axes))
	}
	if len(profile.Metrics) != 14 {
		t.Errorf("метрик в слое profile: %d, want 14", len(profile.Metrics))
	}
	if profile.Axes["E/I"] != 0.5 {
		t.Errorf("ось E/I в слое = %v, want 0.5", profile.Axes["E/I"])
	}
	if profile.Voice.Voice == "" || profile.Voice.Language == "" || profile.Voice.Narration == "" {
		t.Errorf("голос в слое неполон: %+v", profile.Voice)
	}
	if got := profile.Code().String(); got != "ENTJ" {
		t.Errorf("код из знаков осей = %q, want ENTJ", got)
	}
	var layers int
	if err := core.QueryRow(
		`SELECT COUNT(*) FROM character_layers WHERE character_id = 0 AND layer = 'profile'`).Scan(&layers); err != nil {
		t.Fatalf("character_layers: %v", err)
	}
	if layers != 1 {
		t.Errorf("строк слоя profile: %d, want 1", layers)
	}

	kinds := bankKinds(t, core)
	wantKinds := []string{BankClaim, BankHook, BankPromise}
	if len(kinds) != len(wantKinds) {
		t.Fatalf("строк банка: %v, want %v", kinds, wantKinds)
	}
	for i := range wantKinds {
		if kinds[i] != wantKinds[i] {
			t.Errorf("категория банка %d = %q, want %q", i, kinds[i], wantKinds[i])
		}
	}

	matrix := psychotype.Read(forge)
	if len(matrix) != 14 {
		t.Fatalf("весов в матрице: %d, want 14", len(matrix))
	}
	if matrix["extraversion"] != 0.75 {
		t.Errorf("вес extraversion = %v, want 0.75", matrix["extraversion"])
	}

	// Повторный разбор того же анализа не дублирует банк и слой профиля.
	if _, err := StoreAnalysis(core, forge, raw); err != nil {
		t.Fatalf("повторный StoreAnalysis: %v", err)
	}
	if again := bankKinds(t, core); len(again) != len(wantKinds) {
		t.Errorf("строк банка после повтора: %v, want %v", again, wantKinds)
	}
	if err := core.QueryRow(
		`SELECT COUNT(*) FROM character_layers WHERE character_id = 0 AND layer = 'profile'`).Scan(&layers); err != nil {
		t.Fatalf("character_layers после повтора: %v", err)
	}
	if layers != 1 {
		t.Errorf("строк слоя profile после повтора: %d, want 1", layers)
	}
}

// TestStoreAnalysisInvalid — невалидный анализ таблицы не пишет: слоя profile,
// банка и матрицы нет.
func TestStoreAnalysisInvalid(t *testing.T) {
	core, forge := newAnalysisWorld(t)

	raw := `{"psychotype": {"code": "ENTJ"}}`
	if _, err := StoreAnalysis(core, forge, raw); !errors.Is(err, ErrAnalysisContract) {
		t.Fatalf("StoreAnalysis(невалидный) = %v, want ErrAnalysisContract", err)
	}

	for _, table := range []string{"character_layers", "book_claim"} {
		var n int
		if err := core.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if n != 0 {
			t.Errorf("%s после невалидного анализа: %d строк, want 0", table, n)
		}
	}
	if m := psychotype.Read(forge); len(m) != 0 {
		t.Errorf("весовая матрица после невалидного анализа: %v, want пусто", m)
	}
}

// bankKinds возвращает категории строк банка в порядке вставки.
func bankKinds(t *testing.T, h *db.Handle) []string {
	t.Helper()
	rows, err := h.Query(`SELECT kind FROM book_claim ORDER BY id`)
	if err != nil {
		t.Fatalf("book_claim: %v", err)
	}
	defer rows.Close()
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
	return kinds
}
