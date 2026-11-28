package namepool_test

import (
	"testing"

	"tns65/internal/namepool"
)

// TestPick — выбор имени из пула книг (МК-5): культура мира, рейтинг описания,
// занятые имена и пул без описаний.
func TestPick(t *testing.T) {
	lit, bookID := newLiterary(t)
	// Джон — самое длинное описание, но культура мира русская: он не подходит.
	john := addCharacter(t, lit, bookID, "Джон", "Стрелок с очень длинной историей о себе и своих походах", "шрам")
	ivan := addCharacter(t, lit, bookID, "Иван", "Кузнец из Новгорода", "")
	petr := addCharacter(t, lit, bookID, "Пётр", "Плотник", "")
	empty := addCharacter(t, lit, bookID, "Чжан", "", "лысый старик")
	if _, err := namepool.Fill(lit); err != nil {
		t.Fatalf("Fill: %v", err)
	}

	name, id, ok := namepool.Pick(lit, namepool.CultureRU, nil)
	if !ok {
		t.Fatal("Pick(ru): пул исчерпан, want имя")
	}
	if name != "Иван" || id != ivan {
		t.Fatalf("Pick(ru) = %q (id %d), want Иван (id %d): полное описание раньше краткого", name, id, ivan)
	}

	// Занятое имя пропускается.
	name, id, ok = namepool.Pick(lit, namepool.CultureRU, map[string]bool{"Иван": true})
	if !ok || name != "Пётр" || id != petr {
		t.Fatalf("Pick(ru) при занятом Иване = %q (id %d, ok=%v), want Пётр (id %d)", name, id, ok, petr)
	}

	// Весь русский пул занят — чужие культуры не подставляются.
	name, _, ok = namepool.Pick(lit, namepool.CultureRU, map[string]bool{"Иван": true, "Пётр": true})
	if ok {
		t.Fatalf("Pick(ru) после исчерпания = %q, want ok=false", name)
	}

	// Английская культура находит Джона; США получает английские имена.
	if name, id, ok := namepool.Pick(lit, namepool.CultureEN, nil); !ok || name != "Джон" || id != john {
		t.Fatalf("Pick(en) = %q (id %d, ok=%v), want Джон", name, id, ok)
	}
	if name, _, ok := namepool.Pick(lit, namepool.CultureUS, nil); !ok || name != "Джон" {
		t.Fatalf("Pick(us) = %q (ok=%v), want Джон", name, ok)
	}

	// Имя без культуры мира берётся по рейтингу, герой без описания — никогда.
	for _, taken := range []map[string]bool{nil, {"Джон": true, "Иван": true}} {
		name, id, ok := namepool.Pick(lit, "", taken)
		if !ok {
			t.Fatalf("Pick(\"\") исчерпан раньше времени, taken=%v", taken)
		}
		if id == empty {
			t.Fatalf("Pick(\"\") вернул героя без описания (%q)", name)
		}
	}

	// Пустой пул — ok=false без ошибки.
	emptyLit, _ := newLiterary(t)
	if name, _, ok := namepool.Pick(emptyLit, "", nil); ok {
		t.Fatalf("Pick пустого пула = %q, want ok=false", name)
	}
	if name, _, ok := namepool.Pick(nil, "", nil); ok {
		t.Fatalf("Pick без хэндла = %q, want ok=false", name)
	}
}
