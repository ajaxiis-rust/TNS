package main

import (
	"os"
	"path/filepath"
	"testing"

	"tns65/internal/cast"
	"tns65/internal/db"
	"tns65/internal/library"
	"tns65/internal/workshop"
)

// TestNamePoolFillWritesSharedLiterary — МК-6: namepool fill пишет в общую
// литературную базу инстанса <root>/literary.db; папка мира литературной базы
// не держит. Слаг мира остаётся флагом вызова.
func TestNamePoolFillWritesSharedLiterary(t *testing.T) {
	root := t.TempDir()
	raw, err := db.OpenWriter(filepath.Join(root, "literary.db"))
	if err != nil {
		t.Fatalf("OpenWriter(literary): %v", err)
	}
	if err := db.Migrate(raw, "literary", "shared"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate(literary): %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("Close(literary raw): %v", err)
	}
	lit, err := db.OpenWriterAs(filepath.Join(root, "literary.db"), db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(literary): %v", err)
	}
	bookID, err := workshop.InsertBook(lit, workshop.Book{
		ShelfID: "kniga",
		Name:    "Книга",
		Lang:    "ru",
		Status:  library.StatusReady,
	})
	if err != nil {
		t.Fatalf("InsertBook: %v", err)
	}
	if _, err := cast.InsertCharacter(lit, cast.BookCharacter{
		BookID:      bookID,
		Name:        "Иван",
		Description: "Крепкий молодец с открытым лицом.",
	}); err != nil {
		t.Fatalf("InsertCharacter: %v", err)
	}
	if err := lit.Close(); err != nil {
		t.Fatalf("Close(literary): %v", err)
	}

	if err := runNamePoolFill([]string{"--world", "alpha", "--root", root}); err != nil {
		t.Fatalf("namepool fill: %v", err)
	}

	shared, err := db.OpenReader(filepath.Join(root, "literary.db"))
	if err != nil {
		t.Fatalf("OpenReader(общая литературная база): %v", err)
	}
	defer shared.Close()
	var n int
	if err := shared.QueryRow(`SELECT COUNT(*) FROM pool_names`).Scan(&n); err != nil {
		t.Fatalf("pool_names count: %v", err)
	}
	if n != 1 {
		t.Fatalf("имён в общем пуле: %d, want 1", n)
	}
	if _, err := os.Stat(filepath.Join(root, "worlds", "alpha", "literary.db")); !os.IsNotExist(err) {
		t.Fatalf("папка мира держит литературную базу: %v", err)
	}
}

// TestForgeBookWritesSharedLiterary — МК-6: задача ковки forge-book открывает
// общую литературную базу инстанса world_db/literary.db, а не базу в папке мира.
func TestForgeBookWritesSharedLiterary(t *testing.T) {
	oldRoot := db.WorldsRoot
	db.WorldsRoot = filepath.Join(t.TempDir(), "world_db")
	t.Cleanup(func() { db.WorldsRoot = oldRoot })
	// Журнал станка и настройки пишутся относительно рабочего каталога.
	t.Chdir(t.TempDir())

	worldDir := filepath.Join(db.WorldsRoot, "worlds", "alpha")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Сырья нет: ковка отказывает после открытия баз — проверяются сами пути.
	payload := `{"world_slug": "alpha", "input_path": "` + filepath.Join(worldDir, "net-takogo.fb2") + `"}`
	if code := runForgeBookTask(payload); code == 0 {
		t.Fatalf("forge-book без файла сырья: код %d, want отказ", code)
	}
	if _, err := os.Stat(filepath.Join(db.WorldsRoot, "literary.db")); err != nil {
		t.Fatalf("общая литературная база не открыта: %v", err)
	}
	if _, err := os.Stat(filepath.Join(worldDir, "literary.db")); !os.IsNotExist(err) {
		t.Fatalf("папка мира держит литературную базу: %v", err)
	}
}
