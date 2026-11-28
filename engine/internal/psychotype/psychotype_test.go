package psychotype_test

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"tns65/internal/db"
	"tns65/internal/psychotype"
)

// metrics — 14 метрик профиля в каноническом порядке birth/data/metrics.json.
var metrics = []string{
	"extraversion", "sociability", "expressiveness", "initiative",
	"intuition", "abstractness", "foresight", "imagination",
	"rationality", "logic", "analysis",
	"orderliness", "decisiveness", "structure",
}

// TestMatrixDeterministic — тот же профиль даёт ту же матрицу, веса в [0, 1]
// и считаются из значения метрики.
func TestMatrixDeterministic(t *testing.T) {
	profile := map[string]float64{
		"extraversion": 1,
		"sociability":  0.2,
		"structure":    -1,
	}
	first := psychotype.MatrixOf(metrics, profile)
	second := psychotype.MatrixOf(metrics, profile)

	if len(first) != len(metrics) {
		t.Fatalf("ключей матрицы: %d, want %d", len(first), len(metrics))
	}
	for _, name := range metrics {
		if first[name] != second[name] {
			t.Errorf("вес %s не детерминирован: %v != %v", name, first[name], second[name])
		}
		if first[name] < 0 || first[name] > 1 {
			t.Errorf("вес %s = %v вне [0,1]", name, first[name])
		}
	}
	if got := first["extraversion"]; got != 1 {
		t.Errorf("вес extraversion = %v, want 1", got)
	}
	if got := first["structure"]; got != 0 {
		t.Errorf("вес structure = %v, want 0", got)
	}
	if got := first["sociability"]; got != 0.6 {
		t.Errorf("вес sociability = %v, want 0.6", got)
	}
}

// TestMatrixDefault — пустой профиль даёт матрицу по умолчанию: все веса
// нейтральны, ключи на месте.
func TestMatrixDefault(t *testing.T) {
	m := psychotype.MatrixOf(metrics, nil)
	if len(m) != len(metrics) {
		t.Fatalf("ключей матрицы по умолчанию: %d, want %d", len(m), len(metrics))
	}
	for _, name := range metrics {
		if m[name] != 0.5 {
			t.Errorf("вес по умолчанию %s = %v, want 0.5", name, m[name])
		}
	}
}

// TestReadMatrix — матрица читается из world_meta.psychotype_matrix; ключа нет
// или хэндл не задан — пустая матрица без ошибки.
func TestReadMatrix(t *testing.T) {
	if m := psychotype.Read(nil); m == nil || len(m) != 0 {
		t.Fatalf("Read(nil) = %v, want пустую матрицу", m)
	}

	h := newWorld(t)

	if m := psychotype.Read(h); m == nil || len(m) != 0 {
		t.Fatalf("Read без ключа = %v, want пустую матрицу", m)
	}

	want := psychotype.MatrixOf(metrics, map[string]float64{"extraversion": 0})
	value, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if _, err := h.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, psychotype.MetaKey, string(value)); err != nil {
		t.Fatalf("INSERT world_meta: %v", err)
	}

	got := psychotype.Read(h)
	if len(got) != len(metrics) {
		t.Fatalf("ключей прочитанной матрицы: %d, want %d", len(got), len(metrics))
	}
	if got["extraversion"] != 0.5 {
		t.Errorf("вес extraversion = %v, want 0.5", got["extraversion"])
	}
}

// TestReadMatrixBroken — битый JSON в world_meta не роняет чтение: матрица
// пуста, ход идёт с весами по умолчанию.
func TestReadMatrixBroken(t *testing.T) {
	h := newWorld(t)

	if _, err := h.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, psychotype.MetaKey, `{"extraversion": `); err != nil {
		t.Fatalf("INSERT битого JSON: %v", err)
	}

	if m := psychotype.Read(h); m == nil || len(m) != 0 {
		t.Fatalf("Read битого JSON = %v, want пустую матрицу", m)
	}
}

// newWorld поднимает world.db с миграциями и возвращает хэндл writer `forge`
// (world_meta — его таблица).
func newWorld(t *testing.T) *db.Handle {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "world.db")
	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(raw, "world", "shared"); err != nil {
		raw.Close()
		t.Fatalf("Migrate: %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	h, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}
