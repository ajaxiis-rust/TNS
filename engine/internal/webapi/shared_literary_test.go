package webapi

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"tns65/internal/cast"
	"tns65/internal/db"
	"tns65/internal/library"
	"tns65/internal/namepool"
	"tns65/internal/workshop"
)

// TestLitDBPathShared — МК-6: литературная база одна на инстанс, слаг мира в
// пути не участвует.
func TestLitDBPathShared(t *testing.T) {
	want := filepath.Join(db.WorldsRoot, "literary.db")
	if got := testSvc.LitDB("alpha"); got != want {
		t.Fatalf("testSvc.LitDB(alpha) = %q, want %q", got, want)
	}
	if testSvc.LitDB("alpha") != testSvc.LitDB("beta") {
		t.Fatalf("миры открывают разные литературные базы: %q и %q", testSvc.LitDB("alpha"), testSvc.LitDB("beta"))
	}
}

// TestAtlasDeleteKeepsSharedLiterary — удаление мира не трогает общую
// литературную базу (МК-6): книги, герои и пул имён переживают удаление мира.
func TestAtlasDeleteKeepsSharedLiterary(t *testing.T) {
	dir := setupAtlas(t)
	seedWorld(t, dir, "alpha-world", "Альфа-мир")

	oldLit := testSvc.LitDB
	testSvc.LitDB = func(string) string { return filepath.Join(dir, "literary.db") }
	t.Cleanup(func() { testSvc.LitDB = oldLit })

	// Книга с героем в общей базе инстанса и имя героя в общем пуле.
	lit, err := db.OpenWriterAs(testSvc.LitDB("alpha-world"), db.DBLiterary, db.WriterForge, nil)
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
	if _, err := namepool.Fill(lit); err != nil {
		t.Fatalf("namepool.Fill: %v", err)
	}
	if err := lit.Close(); err != nil {
		t.Fatalf("Close(literary): %v", err)
	}

	h := newTestHandler(Config{})
	rr := atlasRequest(t, h, http.MethodDelete, atlasDeletePath+"?world=alpha-world&confirm=alpha-world", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("DELETE мира: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "worlds", "alpha-world")); !os.IsNotExist(err) {
		t.Fatalf("каталог мира не удалён: %v", err)
	}

	shared, err := db.OpenReader(testSvc.LitDB("beta-world"))
	if err != nil {
		t.Fatalf("OpenReader(общая литературная база): %v", err)
	}
	defer shared.Close()
	for _, table := range []string{"book", "book_character", "pool_names"} {
		var n int
		if err := shared.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err != nil {
			t.Fatalf("%s count: %v", table, err)
		}
		if n == 0 {
			t.Fatalf("%s опустела после удаления мира", table)
		}
	}
}
