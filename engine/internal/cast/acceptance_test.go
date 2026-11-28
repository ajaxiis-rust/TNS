package cast_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tns65/internal/cast"
)

// aliasPair — пара приёмки алиасов из фикстуры T-14-30.
type aliasPair struct {
	Book    int64  `json:"book"`
	Senior  string `json:"senior"`
	Junior  string `json:"junior"`
	Verdict string `json:"verdict"`
}

// aliasFixture — фикстура приёмки алиасов волны T-14-23…T-14-28: 12 merge-пар
// пересборки карт GOLD 17.11 и 13 пар, отклонённых калибровкой.
type aliasFixture struct {
	Comment string      `json:"comment"`
	Pairs   []aliasPair `json:"pairs"`
}

// Книги GOLD, на которых замерялась волна, и ожидаемый счёт вердиктов.
const (
	aliasBooks  = 15
	aliasMerge  = 12
	aliasReject = 13
)

// TestAliasAcceptanceFixture — «Проверка» T-22-10: фикстура приёмки алиасов
// грузится, схема пар валидна, пары уникальны и счёт совпадает с записью волны.
// Кавычки в именах запрещены: имя подставляется в алиасы JSON метрик волны.
func TestAliasAcceptanceFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "alias-acceptance.json"))
	if err != nil {
		t.Fatalf("чтение фикстуры: %v", err)
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var fix aliasFixture
	if err := dec.Decode(&fix); err != nil {
		t.Fatalf("разбор фикстуры: %v", err)
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		t.Error("после фикстуры лишние данные")
	}

	if strings.TrimSpace(fix.Comment) == "" {
		t.Error("фикстура без поля comment: запись волны не задокументирована")
	}
	if len(fix.Pairs) == 0 {
		t.Fatal("фикстура без пар")
	}

	seen := make(map[string]bool, len(fix.Pairs))
	merge, reject := 0, 0
	for i, pair := range fix.Pairs {
		where := fmt.Sprintf("пара %d (%s+%s)", i, pair.Senior, pair.Junior)

		if pair.Book < 1 || pair.Book > aliasBooks {
			t.Errorf("%s: book=%d вне книг GOLD 1..%d", where, pair.Book, aliasBooks)
		}

		if strings.TrimSpace(pair.Senior) == "" || strings.TrimSpace(pair.Junior) == "" {
			t.Errorf("%s: пустое имя", where)
			continue
		}
		if pair.Senior != strings.TrimSpace(pair.Senior) || pair.Junior != strings.TrimSpace(pair.Junior) {
			t.Errorf("%s: имя с пробелами по краям", where)
		}
		if strings.ContainsAny(pair.Senior, `"'`) || strings.ContainsAny(pair.Junior, `"'`) {
			t.Errorf("%s: кавычка в имени ломает подстановку алиасов", where)
		}
		if strings.EqualFold(pair.Senior, pair.Junior) {
			t.Errorf("%s: старшая и младшая — одно имя", where)
		}
		if seen[where] {
			t.Errorf("%s: повтор", where)
		}
		seen[where] = true

		switch pair.Verdict {
		case "merge":
			merge++
		case "reject":
			reject++
		default:
			t.Errorf("%s: вердикт %q, want merge или reject", where, pair.Verdict)
		}
	}

	if merge != aliasMerge || reject != aliasReject {
		t.Errorf("пар приёмки merge/reject: %d/%d, want %d/%d", merge, reject, aliasMerge, aliasReject)
	}
}

// TestPackNamesFamilies — словарь семей имён пака грузится загрузчиком скана:
// «Лёша» — семья «Алексей», неоднозначная «Саша» отброшена (T-14-28).
func TestPackNamesFamilies(t *testing.T) {
	path := filepath.Join("..", "..", "packs", "ru", "names.txt")
	fams, err := cast.LoadNameFamilies(path)
	if err != nil {
		t.Fatalf("LoadNameFamilies(%s): %v", path, err)
	}
	if len(fams) == 0 {
		t.Fatal("словарь семей имён пуст")
	}
	if canon := fams["лёша"]; canon != "алексей" {
		t.Errorf("семья «Лёша»: %q, want «алексей»", canon)
	}
	if _, bad := fams["саша"]; bad {
		t.Error("неоднозначная форма «Саша» попала в словарь семей")
	}
}
