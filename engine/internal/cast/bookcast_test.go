package cast_test

import (
	"reflect"
	"testing"

	"tns65/internal/cast"
)

// TestBookCast — карта книги читается API пакета (D-032): описание героя, при
// пустом — внешность, роли по отрезкам без повторов; ошибка чтения и пустая
// книга дают пустую карту.
func TestBookCast(t *testing.T) {
	lit := newLit(t)
	defer lit.Close()
	bookID := insertBook(t, lit, "Карта полки")

	snape, err := cast.InsertCharacter(lit, cast.BookCharacter{
		BookID: bookID, Name: "Снейп", Description: "мастер зелий",
		Mentions: 4, Status: cast.StatusConfirmed,
	})
	if err != nil {
		t.Fatalf("InsertCharacter(Снейп): %v", err)
	}
	for _, r := range []cast.BookRole{
		{CharacterID: snape, FromChunk: 1, ToChunk: 2, Role: "антагонист", Confidence: 1},
		{CharacterID: snape, FromChunk: 3, ToChunk: 3, Role: "антагонист", Confidence: 1},
		{CharacterID: snape, FromChunk: 4, ToChunk: 5, Role: "союзник", Confidence: 1},
	} {
		if _, err := cast.InsertRole(lit, r); err != nil {
			t.Fatalf("InsertRole(%s): %v", r.Role, err)
		}
	}
	if _, err := cast.InsertCharacter(lit, cast.BookCharacter{
		BookID: bookID, Name: "Гарри", Appearance: "шрам на лбу",
		Mentions: 2, Status: cast.StatusCandidate,
	}); err != nil {
		t.Fatalf("InsertCharacter(Гарри): %v", err)
	}

	got := cast.BookCast(lit, bookID)
	if len(got) != 2 {
		t.Fatalf("BookCast = %d героев, want 2: %+v", len(got), got)
	}
	if got[0].Name != "Снейп" || got[0].Description != "мастер зелий" {
		t.Errorf("герой 0 = %+v, want Снейп/мастер зелий", got[0])
	}
	if want := []string{"антагонист", "союзник"}; !reflect.DeepEqual(got[0].Roles, want) {
		t.Errorf("роли Снейпа = %v, want %v (без повторов)", got[0].Roles, want)
	}
	if got[1].Name != "Гарри" || got[1].Description != "шрам на лбу" {
		t.Errorf("герой 1 = %+v, want описание из внешности", got[1])
	}

	if empty := cast.BookCast(lit, bookID+100); len(empty) != 0 {
		t.Errorf("BookCast неизвестной книги = %+v, want пусто", empty)
	}
	if none := cast.BookCast(nil, bookID); len(none) != 0 {
		t.Errorf("BookCast без хэндла = %+v, want пусто", none)
	}
}
