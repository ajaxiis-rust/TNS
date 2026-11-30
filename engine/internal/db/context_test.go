package db

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// TestExecContextCanceled — D-117: отменённый контекст снимает запись, строка
// в базу не попадает.
func TestExecContextCanceled(t *testing.T) {
	h := openMigrated(t, filepath.Join(t.TempDir(), "world.db"), DBWorld, []string{"world", "shared"}, WriterCore, nil)
	defer h.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := h.ExecContext(ctx, "turns",
		`INSERT INTO turns (session_id, player_text, reply_text, saw_recommendation, trust_level, latency_ms, degraded) VALUES (?,?,?,?,?,?,?)`,
		1, "p", "r", 0, 0, 0, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("ExecContext(отменён): err = %v, want context.Canceled", err)
	}
	var n int
	if err := h.QueryRow(`SELECT COUNT(*) FROM turns`).Scan(&n); err != nil {
		t.Fatalf("COUNT turns: %v", err)
	}
	if n != 0 {
		t.Fatalf("строк turns после отменённого ExecContext: %d, want 0", n)
	}
}

// TestBeginTxCanceled — D-117: отменённый контекст не открывает транзакцию, fn
// не вызывается.
func TestBeginTxCanceled(t *testing.T) {
	h := openMigrated(t, filepath.Join(t.TempDir(), "world.db"), DBWorld, []string{"world", "shared"}, WriterCore, nil)
	defer h.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	err := h.BeginTx(ctx, WriterCore, func(*Tx) error {
		called = true
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("BeginTx(отменён): err = %v, want context.Canceled", err)
	}
	if called {
		t.Fatal("BeginTx(отменён) вызвал fn, want отказ до транзакции")
	}
}

// TestTxExecCanceled — D-117: контекст транзакции хранится в Tx и снимает
// запись, начатую после отмены.
func TestTxExecCanceled(t *testing.T) {
	h := openMigrated(t, filepath.Join(t.TempDir(), "world.db"), DBWorld, []string{"world", "shared"}, WriterCore, nil)
	defer h.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := h.BeginTx(ctx, WriterCore, func(tx *Tx) error {
		cancel()
		_, err := tx.Exec("turns",
			`INSERT INTO turns (session_id, player_text, reply_text, saw_recommendation, trust_level, latency_ms, degraded) VALUES (?,?,?,?,?,?,?)`,
			1, "p", "r", 0, 0, 0, 0)
		return err
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Tx.Exec после отмены: err = %v, want context.Canceled", err)
	}
	var n int
	if err := h.QueryRow(`SELECT COUNT(*) FROM turns`).Scan(&n); err != nil {
		t.Fatalf("COUNT turns: %v", err)
	}
	if n != 0 {
		t.Fatalf("строк turns после отменённой транзакции: %d, want 0", n)
	}
}

// TestQueryContextCanceled — D-117: отменённый контекст снимает чтение.
func TestQueryContextCanceled(t *testing.T) {
	h := openMigrated(t, filepath.Join(t.TempDir(), "world.db"), DBWorld, []string{"world", "shared"}, WriterCore, nil)
	defer h.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := h.QueryContext(ctx, `SELECT COUNT(*) FROM turns`); !errors.Is(err, context.Canceled) {
		t.Fatalf("QueryContext(отменён): err = %v, want context.Canceled", err)
	}
	var n int
	if err := h.QueryRowContext(ctx, `SELECT COUNT(*) FROM turns`).Scan(&n); !errors.Is(err, context.Canceled) {
		t.Fatalf("QueryRowContext(отменён): err = %v, want context.Canceled", err)
	}
}

// TestMigrateErrorNamesFile — D-119: сбой миграции называет каталог и файл
// виновника, а не только текст SQLite.
func TestMigrateErrorNamesFile(t *testing.T) {
	raw, err := OpenWriter(filepath.Join(t.TempDir(), "world.db"))
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	defer raw.Close()

	tree := fstest.MapFS{
		"schema/world/0001_init.sql": {Data: []byte(`CREATE TABLE broken (`)},
	}
	err = migrateFS(raw, tree, "world")
	if err == nil {
		t.Fatal("migrateFS с битым DDL прошёл, want ошибку")
	}
	if !strings.Contains(err.Error(), "db: migration world/0001_init.sql:") {
		t.Fatalf("ошибка миграции = %q, want имя файла world/0001_init.sql", err)
	}
}
