package namepool_test

import (
	"path/filepath"
	"testing"

	"tns65/internal/db"
	"tns65/internal/namepool"
)

// newLiterary создаёт литературную базу с одной книгой для тестов пула.
func newLiterary(t *testing.T) (*db.Handle, int64) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "literary.db")
	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter(literary): %v", err)
	}
	if err := db.Migrate(raw, "literary"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate(literary): %v", err)
	}
	_ = raw.Close()

	h, err := db.OpenWriterAs(path, db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(literary): %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	res, err := h.Exec("book",
		`INSERT INTO book (shelf_id, name, lang, genres, rating, chapters, status, created_at)
		 VALUES ('kniga-1', 'Книга', 'ru', 'фэнтези', '16+', 12, 'ready', '2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatalf("INSERT book: %v", err)
	}
	bookID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("book LastInsertId: %v", err)
	}
	return h, bookID
}

// addCharacter пишет героя книги и возвращает его id.
func addCharacter(t *testing.T, h *db.Handle, bookID int64, name, description, appearance string) int64 {
	t.Helper()
	res, err := h.Exec("book_character",
		`INSERT INTO book_character (book_id, name, description, appearance, created_at) VALUES (?, ?, ?, ?, ?)`,
		bookID, name, description, appearance, "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("INSERT book_character %q: %v", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("book_character LastInsertId: %v", err)
	}
	return id
}

// poolRow — строка пула, как её видит проверка.
type poolRow struct {
	characterID int64
	name        string
	culture     string
	descRating  int
}

func readPool(t *testing.T, h *db.Handle) []poolRow {
	t.Helper()
	rows, err := h.Query(`SELECT character_id, name, culture, desc_rating FROM pool_names ORDER BY id`)
	if err != nil {
		t.Fatalf("SELECT pool_names: %v", err)
	}
	defer rows.Close()
	var out []poolRow
	for rows.Next() {
		var r poolRow
		if err := rows.Scan(&r.characterID, &r.name, &r.culture, &r.descRating); err != nil {
			t.Fatalf("scan pool_names: %v", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows pool_names: %v", err)
	}
	return out
}

// TestDescRating — рейтинг описания (МК-5): описание главнее внешности, пустое
// описание даёт 0.
func TestDescRating(t *testing.T) {
	if got := namepool.DescRating("", "шрам через всё лицо"); got != 0 {
		t.Fatalf("рейтинг без описания = %d, want 0", got)
	}
	full := namepool.DescRating("мастер зелий и наставник", "чёрные волосы")
	brief := namepool.DescRating("мастер зелий", "")
	if full <= brief {
		t.Fatalf("полное описание (%d) не выше краткого (%d)", full, brief)
	}
	if desc, appearance := namepool.DescRating("аб", "аб"), namepool.DescRating("аб", ""); desc <= appearance {
		t.Fatalf("описание не главнее внешности: %d vs %d", desc, appearance)
	}
}

// TestFill — сбор всех героев книг в пул (МК-5): строка на персонажа, культура
// по имени, повторный сбор идемпотентен.
func TestFill(t *testing.T) {
	lit, bookID := newLiterary(t)
	addCharacter(t, lit, bookID, "Иван", "Кузнец из Новгорода, высокий и молчаливый", "")
	addCharacter(t, lit, bookID, "Джон", "Стрелок", "шрам на щеке")
	addCharacter(t, lit, bookID, "Чжан", "", "лысый старик")

	n, err := namepool.Fill(lit)
	if err != nil {
		t.Fatalf("Fill: %v", err)
	}
	if n != 3 {
		t.Fatalf("Fill записал %d имён, want 3", n)
	}

	pool := readPool(t, lit)
	if len(pool) != 3 {
		t.Fatalf("строк пула = %d, want 3", len(pool))
	}
	want := map[string]string{"Иван": namepool.CultureRU, "Джон": namepool.CultureEN, "Чжан": namepool.CultureZH}
	for _, row := range pool {
		if want[row.name] != row.culture {
			t.Errorf("культура %q = %q, want %q", row.name, row.culture, want[row.name])
		}
		if row.name == "Чжан" && row.descRating != 0 {
			t.Errorf("герой без описания получил рейтинг %d, want 0", row.descRating)
		}
		if row.name == "Иван" && row.descRating <= 0 {
			t.Errorf("герой с описанием получил рейтинг %d, want > 0", row.descRating)
		}
	}

	// Повторный сбор обновляет строки, а не дублирует их по имени или персонажу.
	if _, err := namepool.Fill(lit); err != nil {
		t.Fatalf("Fill (повтор): %v", err)
	}
	if got := len(readPool(t, lit)); got != 3 {
		t.Fatalf("после повторного Fill строк пула = %d, want 3", got)
	}
}

// TestFillUpdatesRow — повторный сбор обновляет рейтинг изменившегося героя по
// character_id, а не заводит новую строку (идемпотентный upsert).
func TestFillUpdatesRow(t *testing.T) {
	lit, bookID := newLiterary(t)
	id := addCharacter(t, lit, bookID, "Иван", "Кузнец", "")
	if _, err := namepool.Fill(lit); err != nil {
		t.Fatalf("Fill: %v", err)
	}
	before := readPool(t, lit)
	if len(before) != 1 || before[0].descRating <= 0 {
		t.Fatalf("пул после первого Fill = %+v, want одну строку с рейтингом", before)
	}

	if _, err := lit.Exec("book_character",
		`UPDATE book_character SET description = ? WHERE id = ?`,
		"Кузнец из Новгорода, высокий и молчаливый", id); err != nil {
		t.Fatalf("UPDATE book_character: %v", err)
	}
	if _, err := namepool.Fill(lit); err != nil {
		t.Fatalf("Fill (после правки): %v", err)
	}
	after := readPool(t, lit)
	if len(after) != 1 {
		t.Fatalf("строк пула после правки = %d, want 1", len(after))
	}
	if after[0].characterID != id || after[0].descRating <= before[0].descRating {
		t.Fatalf("строка пула = %+v, want обновлённый герой id %d с большим рейтингом", after[0], id)
	}
}

// TestFillEmptyNames — герой без имени в пул не попадает.
func TestFillEmptyNames(t *testing.T) {
	lit, bookID := newLiterary(t)
	addCharacter(t, lit, bookID, "  ", "описание", "внешность")
	n, err := namepool.Fill(lit)
	if err != nil {
		t.Fatalf("Fill: %v", err)
	}
	if n != 0 || len(readPool(t, lit)) != 0 {
		t.Fatalf("Fill записал %d имён без имени, want 0", n)
	}
}

// TestFillNilHandle — сбор без хэндла литературной базы даёт ошибку, а не панику.
func TestFillNilHandle(t *testing.T) {
	if n, err := namepool.Fill(nil); err == nil || n != 0 {
		t.Fatalf("Fill(nil) = (%d, %v), want (0, ошибка)", n, err)
	}
}
