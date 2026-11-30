package main

import (
	"os"
	"path/filepath"
	"testing"

	"tns65/internal/db"
	"tns65/internal/sediment"
)

// TestWireSedimentSettings — порог дедупа читается из секции sediment (D-150);
// битый файл оставляет умолчание конвейера.
func TestWireSedimentSettings(t *testing.T) {
	t.Chdir(t.TempDir())

	p := sediment.NewPipeline(nil, nil, nil, nil)
	wireSedimentSettings(p)
	if got, want := p.Dedup.Threshold, sediment.DefaultDedupConfig().Threshold; got != want {
		t.Errorf("порог без файла = %v, want %v", got, want)
	}

	if err := os.WriteFile("config.yaml", []byte("sediment:\n  dedup_threshold: 0.7\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(config.yaml): %v", err)
	}
	wireSedimentSettings(p)
	if got, want := p.Dedup.Threshold, 0.7; got != want {
		t.Errorf("порог из конфигурации = %v, want %v", got, want)
	}

	if err := os.WriteFile("config.yaml", []byte("sediment: [битый\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(config.yaml): %v", err)
	}
	wireSedimentSettings(p)
	if got, want := p.Dedup.Threshold, sediment.DefaultDedupConfig().Threshold; got != want {
		t.Errorf("битый файл: порог = %v, want умолчание %v", got, want)
	}
}

// TestBuildWorldPrefilter — сборка мира подключает префильтр Паганеля (D-149):
// известное игроку место пропускается, чужое отсеивается.
func TestBuildWorldPrefilter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world.db")
	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(raw, "world", "shared"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate(world, shared): %v", err)
	}
	if _, err := raw.Exec(`INSERT INTO places (id, name, kind, x, y, origin, status) VALUES
		(1, 'Иерусалим', 'место', 0, 0, 'paganel', 'baked'),
		(2, 'Тир', 'место', 1, 1, 'paganel', 'baked')`); err != nil {
		_ = raw.Close()
		t.Fatalf("INSERT places: %v", err)
	}
	if _, err := raw.Exec(`INSERT INTO player_map (place_id, known_at, drawn) VALUES (1, '3', 0)`); err != nil {
		_ = raw.Close()
		t.Fatalf("INSERT player_map: %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	h, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })

	pf, err := buildWorldPrefilter(h)
	if err != nil {
		t.Fatalf("buildWorldPrefilter: %v", err)
	}
	if pf == nil {
		t.Fatal("buildWorldPrefilter вернул nil без ошибки")
	}
	if !pf.Keep(sediment.Scene{Prose: "Иван вошёл в Иерусалим."}) {
		t.Error("префильтр отсеял сцену в известной географии")
	}
	if pf.Keep(sediment.Scene{Prose: "Иван вошёл в Афины."}) {
		t.Error("префильтр пропустил сцену вне географии мира")
	}
}
