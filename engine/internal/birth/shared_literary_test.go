package birth

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"tns65/internal/library"
	"tns65/internal/testkit"
)

// TestSharedLiteraryDBOnePerInstance — МК-6: литературная база одна на инстанс
// (world_db/literary.db), папка мира держит только оперативную <slug>.db. Два
// мира с разными языками пишут сид в общую базу: банки обоих языков на месте.
func TestSharedLiteraryDBOnePerInstance(t *testing.T) {
	root := t.TempDir()
	packRoot := t.TempDir()
	writeLangPack(t, packRoot, "ru")
	writeLangPack(t, packRoot, "en")
	ruBase := writeLangBaseDB(t, root, "ru")
	enBase := writeLangBaseDB(t, root, "en")

	ru := validAncketa()
	ruRes, err := Birth(ru, Config{WorldsRoot: root, PacksRoot: packRoot, BaseDBPath: ruBase, Embed: testkit.NewFakeEmbed()})
	if err != nil {
		t.Fatalf("Birth(ru): %v", err)
	}

	en := validAncketa()
	en.Slug = "english-world"
	en.Lang = "en"
	enRes, err := Birth(en, Config{WorldsRoot: root, PacksRoot: packRoot, BaseDBPath: enBase, Embed: testkit.NewFakeEmbed()})
	if err != nil {
		t.Fatalf("Birth(en): %v", err)
	}

	shared := filepath.Join(root, "literary.db")
	if ruRes.LiteraryDB != shared || enRes.LiteraryDB != shared {
		t.Fatalf("литературная база миров: %q / %q, want %q", ruRes.LiteraryDB, enRes.LiteraryDB, shared)
	}
	for _, slug := range []string{ru.Slug, en.Slug} {
		if _, statErr := os.Stat(filepath.Join(root, "worlds", slug, "literary.db")); !os.IsNotExist(statErr) {
			t.Fatalf("папка мира %s держит литературную базу: %v", slug, statErr)
		}
	}

	// Банк общего инстанса содержит кождый язык, сид отмечен на каждый пакет.
	lit := openReader(t, shared)
	langs := map[string]int{}
	rows, err := lit.Query(`SELECT lang, COUNT(*) FROM bank_pool GROUP BY lang`)
	if err != nil {
		t.Fatalf("bank_pool by lang: %v", err)
	}
	for rows.Next() {
		var lang string
		var n int
		if err := rows.Scan(&lang, &n); err != nil {
			t.Fatalf("bank_pool scan: %v", err)
		}
		langs[lang] = n
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("bank_pool close: %v", err)
	}
	for _, lang := range []string{"ru", "en"} {
		if langs[lang] == 0 {
			t.Fatalf("банк языка %q пуст: %v", lang, langs)
		}
	}

	var seeds int
	if err := lit.QueryRow(`SELECT COUNT(*) FROM forge_log WHERE kind = 'seed'`).Scan(&seeds); err != nil {
		t.Fatalf("forge_log seed count: %v", err)
	}
	if seeds != 2 {
		t.Fatalf("записей seed в общей базе: %d, want 2 (по одной на язык)", seeds)
	}

	// Мир того же языка банк не дублирует: гвардия по языку, а не по базе.
	var before int
	if err := lit.QueryRow(`SELECT COUNT(*) FROM bank_pool`).Scan(&before); err != nil {
		t.Fatalf("bank_pool count: %v", err)
	}
	second := validAncketa()
	second.Slug = "vtoroj-russkij-mir"
	thirdRes, err := Birth(second, Config{WorldsRoot: root, PacksRoot: packRoot, BaseDBPath: ruBase, Embed: testkit.NewFakeEmbed()})
	if err != nil {
		t.Fatalf("Birth(ru, второй мир): %v", err)
	}
	if thirdRes.LiteraryDB != shared {
		t.Fatalf("литературная база третьего мира: %q, want %q", thirdRes.LiteraryDB, shared)
	}
	after := openReader(t, shared)
	var now int
	if err := after.QueryRow(`SELECT COUNT(*) FROM bank_pool`).Scan(&now); err != nil {
		t.Fatalf("bank_pool count after: %v", err)
	}
	if now != before {
		t.Fatalf("bank_pool после мира того же языка: %d, want %d", now, before)
	}
}

// TestSharedLiteraryDBSourceBookUpsert — МК-6: книга-источник попадает в общий
// реестр по shelf_id без дублей, id реестра у двух миров-фанфиков совпадает.
func TestSharedLiteraryDBSourceBookUpsert(t *testing.T) {
	dir := t.TempDir()

	shelf := filepath.Join(dir, "library")
	book := library.Book{
		ID:        "garry-potter",
		Name:      "Гарри Поттер",
		Format:    "txt",
		Lang:      "ru",
		Status:    library.StatusImported,
		CreatedAt: "2026-01-01T00:00:00Z",
	}
	if err := library.Save(shelf, []library.Book{book}); err != nil {
		t.Fatalf("Save полки: %v", err)
	}
	base := testBaseDB(t, dir)

	first := validAncketa()
	first.Genres = []string{"фанфик"}
	first.SourceBook = "garry-potter"
	firstRes, err := Birth(first, Config{WorldsRoot: dir, BaseDBPath: base, Embed: testkit.NewFakeEmbed()})
	if err != nil {
		t.Fatalf("Birth(первый фанфик): %v", err)
	}

	second := validAncketa()
	second.Slug = "vtoroj-fanfik"
	second.Genres = []string{"фанфик"}
	second.SourceBook = "garry-potter"
	secondRes, err := Birth(second, Config{WorldsRoot: dir, BaseDBPath: base, Embed: testkit.NewFakeEmbed()})
	if err != nil {
		t.Fatalf("Birth(второй фанфик): %v", err)
	}

	firstID := sourceBookID(t, firstRes.WorldDB)
	secondID := sourceBookID(t, secondRes.WorldDB)
	if firstID == 0 || firstID != secondID {
		t.Fatalf("source_book_id миров: %d / %d, want один id реестра", firstID, secondID)
	}

	lit := openReader(t, firstRes.LiteraryDB)
	var n int
	if err := lit.QueryRow(`SELECT COUNT(*) FROM book WHERE shelf_id = 'garry-potter'`).Scan(&n); err != nil {
		t.Fatalf("book by shelf_id: %v", err)
	}
	if n != 1 {
		t.Fatalf("строк книги-источника в общем реестре: %d, want 1 (upsert по shelf_id)", n)
	}
}

// sourceBookID читает source_book_id мира из world_meta.
func sourceBookID(t *testing.T, worldDB string) int64 {
	t.Helper()
	h := openReader(t, worldDB)
	var raw string
	if err := h.QueryRow(`SELECT value FROM world_meta WHERE "key" = 'source_book_id'`).Scan(&raw); err != nil {
		t.Fatalf("source_book_id в world_meta: %v", err)
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		t.Fatalf("source_book_id не число: %q", raw)
	}
	return id
}

// writeLangPack создаёт фикстуру языкового пакета lang: сид-банки трёх видов,
// словарные шаблоны, манифест и указатель current.
func writeLangPack(t *testing.T, packRoot, lang string) {
	t.Helper()
	dir := filepath.Join(packRoot, lang)
	versionDir := filepath.Join(dir, "versions", "1.0.0")
	if err := os.MkdirAll(versionDir, 0o755); err != nil {
		t.Fatal(err)
	}

	writeJSONL := func(path string, lines []map[string]string) {
		var b []byte
		for _, l := range lines {
			raw, err := json.Marshal(l)
			if err != nil {
				t.Fatal(err)
			}
			b = append(b, raw...)
			b = append(b, '\n')
		}
		if err := os.WriteFile(path, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	writeJSONL(filepath.Join(versionDir, "bank_routine.jsonl"), []map[string]string{
		{"kind": "routine", "text": "реплика-" + lang, "tags": "приветствие", "lang": lang},
	})
	writeJSONL(filepath.Join(versionDir, "bank_drama.jsonl"), []map[string]string{
		{"kind": "drama", "text": "драма-" + lang, "tags": "нагнетание", "lang": lang},
	})
	writeJSONL(filepath.Join(versionDir, "bank_fallback.jsonl"), []map[string]string{
		{"kind": "fallback", "text": "страховка-" + lang, "tags": "нейтрально", "lang": lang},
	})
	writeJSONL(filepath.Join(dir, "lit_templates.jsonl"), []map[string]string{
		{"kind": "phrase", "text": "шаблон-" + lang, "tags": "сенсорика", "lang": lang},
	})

	manifest := map[string]any{"id": lang, "name": lang, "lang": lang, "version": "1.0.0", "files": map[string]string{}}
	mb, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), mb, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "current"), []byte("1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
