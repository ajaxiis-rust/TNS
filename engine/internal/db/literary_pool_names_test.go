package db

import (
	"path/filepath"
	"slices"
	"testing"
)

// TestPoolNamesSchema — миграция 0009_pool_names (T-22-05): пул имён героев
// книг, одна строка на персонажа, каскад по book_character и индексы культуры
// и рейтинга описания.
func TestPoolNamesSchema(t *testing.T) {
	w, err := OpenWriter(filepath.Join(t.TempDir(), "literary.db"))
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	defer w.Close()
	if err := Migrate(w, "literary"); err != nil {
		t.Fatalf("Migrate(literary): %v", err)
	}

	if got, want := userVersionOf(t, w), 11; got != want {
		t.Errorf("user_version = %d, want %d", got, want)
	}

	wantCols := []string{"id", "name", "character_id", "book_id", "culture", "desc_rating", "created_at"}
	if got := colsOf(t, w, "pool_names"); !slices.Equal(got, wantCols) {
		t.Errorf("pool_names columns = %v, want %v", got, wantCols)
	}
	if !indexHasCols(t, w, "idx_pool_names_culture", "culture") {
		t.Errorf("индекс idx_pool_names_culture отсутствует или не по той колонке")
	}
	if !indexHasCols(t, w, "idx_pool_names_desc_rating", "desc_rating") {
		t.Errorf("индекс idx_pool_names_desc_rating отсутствует или не по той колонке")
	}

	bookRes, err := w.Exec(`INSERT INTO book (name, lang, status, created_at) VALUES ('книга', 'ru', 'ready', '2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatalf("INSERT book: %v", err)
	}
	bookID, err := bookRes.LastInsertId()
	if err != nil {
		t.Fatalf("book LastInsertId: %v", err)
	}
	charRes, err := w.Exec(`INSERT INTO book_character (book_id, name, created_at) VALUES (?, 'Гарри', '2026-01-01T00:00:00Z')`, bookID)
	if err != nil {
		t.Fatalf("INSERT book_character: %v", err)
	}
	charID, err := charRes.LastInsertId()
	if err != nil {
		t.Fatalf("book_character LastInsertId: %v", err)
	}

	insertPool := func(characterID int64) error {
		_, err := w.Exec(`INSERT INTO pool_names (name, character_id, book_id, culture, desc_rating, created_at) VALUES ('Гарри', ?, ?, 'en', 3, '2026-01-01T00:00:00Z')`, characterID, bookID)
		return err
	}
	if err := insertPool(charID); err != nil {
		t.Fatalf("INSERT pool_names: %v", err)
	}
	// Вторая строка того же персонажа запрещена: сбор идемпотентен по character_id.
	if err := insertPool(charID); err == nil {
		t.Errorf("повторный INSERT по character_id должен падать UNIQUE (character_id)")
	}

	// Повторный сбор обновляет строку, а не дублирует её.
	if _, err := w.Exec(`INSERT INTO pool_names (name, character_id, book_id, culture, desc_rating, created_at) VALUES ('Гарри', ?, ?, 'en', 5, '2026-01-01T00:00:00Z') ON CONFLICT(character_id) DO UPDATE SET desc_rating = excluded.desc_rating`, charID, bookID); err != nil {
		t.Fatalf("upsert pool_names: %v", err)
	}
	var rating, rows int
	if err := w.QueryRow(`SELECT desc_rating FROM pool_names WHERE character_id = ?`, charID).Scan(&rating); err != nil {
		t.Fatalf("SELECT desc_rating: %v", err)
	}
	if rating != 5 {
		t.Errorf("desc_rating после повторного сбора = %d, want 5", rating)
	}
	if err := w.QueryRow(`SELECT COUNT(*) FROM pool_names`).Scan(&rows); err != nil {
		t.Fatalf("COUNT pool_names: %v", err)
	}
	if rows != 1 {
		t.Errorf("строк пула после повторного сбора = %d, want 1", rows)
	}

	// Каскад: персонаж удаляется вместе с картой книги — строка пула уходит.
	if _, err := w.Exec(`DELETE FROM book_character WHERE id = ?`, charID); err != nil {
		t.Fatalf("DELETE book_character: %v", err)
	}
	if err := w.QueryRow(`SELECT COUNT(*) FROM pool_names`).Scan(&rows); err != nil {
		t.Fatalf("COUNT pool_names после удаления: %v", err)
	}
	if rows != 0 {
		t.Errorf("строк пула после удаления персонажа = %d, want 0 (ON DELETE CASCADE)", rows)
	}
}
