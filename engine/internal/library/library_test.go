package library

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func newShelf(t *testing.T) string {
	t.Helper()
	return t.TempDir()
}

func TestLoadMissingManifest(t *testing.T) {
	books, err := Load(newShelf(t))
	if err != nil {
		t.Fatalf("Load(empty): %v", err)
	}
	if len(books) != 0 {
		t.Fatalf("Load(empty) = %d книг, want 0", len(books))
	}
}

func TestImportLaysFile(t *testing.T) {
	root := newShelf(t)
	content := []byte("Глава 1\nПролог.\n")
	book, err := Import(root, "hp.txt", content)
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if book.ID == "" || book.Format != "txt" || book.Status != StatusImported {
		t.Fatalf("Import = %+v, want id/format/status", book)
	}
	if book.Bytes != int64(len(content)) {
		t.Fatalf("bytes = %d, want %d", book.Bytes, len(content))
	}
	wantSHA := sha256.Sum256(content)
	if book.SHA256 != hex.EncodeToString(wantSHA[:]) {
		t.Fatalf("sha256 = %s, want %s", book.SHA256, hex.EncodeToString(wantSHA[:]))
	}

	// Книга лежит в <root>/books/<id>/<имя>, мир не требуется.
	path := filepath.Join(root, "books", book.ID, "hp.txt")
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", path, err)
	}
	if string(got) != string(content) {
		t.Fatalf("файл книги = %q, want %q", got, content)
	}

	books, err := Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(books) != 1 || books[0].ID != book.ID {
		t.Fatalf("манифест = %+v, want одна книга", books)
	}
}

func TestImportFB2(t *testing.T) {
	root := newShelf(t)
	book, err := Import(root, "war.fb2", []byte("<FictionBook/>"))
	if err != nil {
		t.Fatalf("Import(fb2): %v", err)
	}
	if book.Format != "fb2" {
		t.Fatalf("format = %q, want fb2", book.Format)
	}
}

func TestImportUnsupportedFormat(t *testing.T) {
	_, err := Import(newShelf(t), "book.pdf", []byte("x"))
	if !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("Import(pdf) = %v, want ErrUnsupportedFormat", err)
	}
}

func TestImportUniqueID(t *testing.T) {
	root := newShelf(t)
	first, err := Import(root, "hp.txt", []byte("a"))
	if err != nil {
		t.Fatalf("Import(1): %v", err)
	}
	second, err := Import(root, "hp.txt", []byte("b"))
	if err != nil {
		t.Fatalf("Import(2): %v", err)
	}
	if first.ID == second.ID {
		t.Fatalf("id повторился: %q", first.ID)
	}
	if _, err := os.Stat(filepath.Join(root, "books", second.ID, "hp.txt")); err != nil {
		t.Fatalf("файл второго импорта: %v", err)
	}
}

func TestDelete(t *testing.T) {
	root := newShelf(t)
	book, err := Import(root, "hp.txt", []byte("текст"))
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if err := Delete(root, book.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "books", book.ID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("каталог книги не удалён: %v", err)
	}
	books, err := Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(books) != 0 {
		t.Fatalf("манифест после удаления = %+v, want пусто", books)
	}
}

func TestDeleteNotFound(t *testing.T) {
	if err := Delete(newShelf(t), "no-such-id"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Delete(unknown) = %v, want ErrNotFound", err)
	}
}

// TestConcurrentImportKeepsAll — параллельные импорты не теряют записи:
// Load → правка → Save идут под одним мьютексом процесса.
func TestConcurrentImportKeepsAll(t *testing.T) {
	root := newShelf(t)
	const n = 16

	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name := fmt.Sprintf("book-%02d.txt", i)
			if _, err := Import(root, name, []byte(fmt.Sprintf("text %d", i))); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("Import: %v", err)
	}

	books, err := Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(books) != n {
		t.Fatalf("книг = %d, want %d", len(books), n)
	}
	seen := make(map[string]bool, n)
	for _, b := range books {
		if seen[b.ID] {
			t.Fatalf("id повторился: %s", b.ID)
		}
		seen[b.ID] = true
		if _, err := os.Stat(filepath.Join(root, "books", b.ID, b.Name+".txt")); err != nil {
			t.Fatalf("файл книги %s: %v", b.ID, err)
		}
	}
}

// TestUpdateReadModifyWrite — правка через Update видит текущий манифест и
// сохраняет его целиком.
func TestUpdateReadModifyWrite(t *testing.T) {
	root := newShelf(t)
	if _, err := Import(root, "hp.txt", []byte("текст")); err != nil {
		t.Fatalf("Import: %v", err)
	}

	var seen int
	err := Update(root, func(books []Book) ([]Book, error) {
		seen = len(books)
		for i := range books {
			books[i].Status = StatusReady
			books[i].Progress = 1
		}
		return books, nil
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if seen != 1 {
		t.Fatalf("Update увидел %d книг, want 1", seen)
	}

	books, err := Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(books) != 1 || books[0].Status != StatusReady || books[0].Progress != 1 {
		t.Fatalf("манифест после Update = %+v", books)
	}
}
