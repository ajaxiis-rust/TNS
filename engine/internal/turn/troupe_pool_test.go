package turn

import (
	"path/filepath"
	"testing"

	"tns65/internal/db"
	"tns65/internal/namepool"
)

// newPoolLiterary создаёт литературную базу мира с книгой и героями, собранными
// в общий пул имён (МК-5).
func newPoolLiterary(t *testing.T) *db.Handle {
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

	lit, err := db.OpenWriterAs(path, db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(literary): %v", err)
	}
	t.Cleanup(func() { _ = lit.Close() })

	if _, err := lit.Exec("book",
		`INSERT INTO book (shelf_id, name, lang, genres, rating, chapters, status, created_at)
		 VALUES ('kniga-1', 'Книга', 'ru', 'фэнтези', '16+', 12, 'ready', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("INSERT book: %v", err)
	}
	for _, c := range []struct{ name, description string }{
		{"Иван", "Кузнец из Новгорода, высокий и молчаливый"},
		{"Пётр", "Плотник"},
		{"Джон", "Стрелок с очень длинной историей о себе и своих дальних походах"},
	} {
		if _, err := lit.Exec("book_character",
			`INSERT INTO book_character (book_id, name, description, created_at) VALUES (1, ?, ?, '2026-01-01T00:00:00Z')`,
			c.name, c.description); err != nil {
			t.Fatalf("INSERT book_character %q: %v", c.name, err)
		}
	}
	if _, err := namepool.Fill(lit); err != nil {
		t.Fatalf("namepool.Fill: %v", err)
	}
	return lit
}

// newMetaWorld создаёт оперативную базу мира с записями world_meta; значения
// кодируются JSON-строкой, как при рождении мира.
func newMetaWorld(t *testing.T, meta map[string]string) *db.Handle {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world(meta).db")
	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter(world): %v", err)
	}
	if err := db.Migrate(raw, "world", "shared"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate(world): %v", err)
	}
	for k, v := range meta {
		if _, err := raw.Exec(`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, k, v); err != nil {
			_ = raw.Close()
			t.Fatalf("INSERT world_meta.%s: %v", k, err)
		}
	}
	_ = raw.Close()

	h, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// insertEmptyCard пишет карточку лица без имени.
func insertEmptyCard(t *testing.T, h *db.Handle, id int64) {
	t.Helper()
	if _, err := h.Exec("characters",
		`INSERT INTO characters (id, name, psychotype, estate, card_json) VALUES (?, '', 'ENTJ', 'купец', '{}')`, id); err != nil {
		t.Fatalf("INSERT characters %d: %v", id, err)
	}
}

// TestWorldNaming — культура мира и признак книги-источника из world_meta (МК-5).
func TestWorldNaming(t *testing.T) {
	world := newMetaWorld(t, map[string]string{
		"title": "Стужа",
		// Значение приходит JSON-строкой, как его пишет рождение мира.
		"description": `"Древняя Русь накануне нашествия"`,
		"synopsis":    "Кузнец и князь делят власть.",
	})
	culture, sourceBook := worldNaming(world)
	if culture != namepool.CultureRU {
		t.Fatalf("культура мира = %q, want %q", culture, namepool.CultureRU)
	}
	if sourceBook {
		t.Fatal("мир без source_book_id помечен фанфиком")
	}

	fanfic := newMetaWorld(t, map[string]string{
		"description":    "Мир после войны",
		"source_book_id": "17",
	})
	if _, sourceBook := worldNaming(fanfic); !sourceBook {
		t.Fatal("мир с source_book_id не помечен фанфиком")
	}
	if culture, sourceBook := worldNaming(nil); culture != "" || sourceBook {
		t.Fatalf("worldNaming(nil) = (%q, %v), want пусто и не фанфик", culture, sourceBook)
	}
}

// TestTroupeBookPoolNames — «Проверка» МК-5: мир без книги берёт имя NPC из пула
// книг (сначала с полным описанием), культура мира отсекает чужие имена, занятые
// имена не повторяются, фанфик падает на пул языка.
func TestTroupeBookPoolNames(t *testing.T) {
	t.Run("имя из пула книг по культуре мира", func(t *testing.T) {
		world := newMetaWorld(t, map[string]string{"description": "Древняя Русь накануне нашествия"})
		lit := newPoolLiterary(t)
		culture, sourceBook := worldNaming(world)
		insertEmptyCard(t, world, 3)

		npc, err := NewTroupe(world).WithLiterary(lit).WithWorldCulture(culture, sourceBook).Spawn(3)
		if err != nil {
			t.Fatalf("Spawn: %v", err)
		}
		if npc.Name != "Иван" {
			t.Fatalf("имя из пула книг = %q, want Иван (полное описание, русская культура)", npc.Name)
		}

		var stored string
		if err := world.QueryRow(`SELECT name FROM characters WHERE id = 3`).Scan(&stored); err != nil {
			t.Fatalf("characters query: %v", err)
		}
		if stored != "Иван" {
			t.Fatalf("имя в карточке = %q, want Иван", stored)
		}
	})

	t.Run("занятое имя не повторяется", func(t *testing.T) {
		world := newMetaWorld(t, map[string]string{"description": "Древняя Русь"})
		lit := newPoolLiterary(t)
		insertEmptyCard(t, world, 3)
		insertEmptyCard(t, world, 4)
		if _, err := world.Exec("characters", `UPDATE characters SET name = 'Иван' WHERE id = 3`); err != nil {
			t.Fatalf("UPDATE characters: %v", err)
		}

		npc, err := NewTroupe(world).WithLiterary(lit).WithWorldCulture(namepool.CultureRU, false).Spawn(4)
		if err != nil {
			t.Fatalf("Spawn: %v", err)
		}
		if npc.Name != "Пётр" {
			t.Fatalf("имя второго лица = %q, want Пётр (Иван занят)", npc.Name)
		}
	})

	t.Run("фанфик падает на пул языка", func(t *testing.T) {
		world := newMetaWorld(t, map[string]string{"description": "Древняя Русь", "source_book_id": "17"})
		lit := newPoolLiterary(t)
		basePath := filepath.Join(t.TempDir(), "base.ru.db")
		writeNamePoolBaseDB(t, basePath)
		insertEmptyCard(t, world, 3)

		culture, sourceBook := worldNaming(world)
		npc, err := NewTroupe(world).WithLiterary(lit).WithNamePool(basePath, "ru").
			WithWorldCulture(culture, sourceBook).Spawn(3)
		if err != nil {
			t.Fatalf("Spawn: %v", err)
		}
		if npc.Name != "Боярин" {
			t.Fatalf("имя фанфика = %q, want Боярин (пул языка)", npc.Name)
		}
	})

	t.Run("без литературной базы имя не назначается", func(t *testing.T) {
		world := newMetaWorld(t, nil)
		insertEmptyCard(t, world, 3)

		npc, err := NewTroupe(world).Spawn(3)
		if err != nil {
			t.Fatalf("Spawn: %v", err)
		}
		if npc.Name != "" {
			t.Fatalf("имя без пула = %q, want пусто", npc.Name)
		}
	})
}

// TestPipelineBookPoolNames — алгоритм хода подключает пул книг по культуре мира:
// имя лица назначается без базы языка (МК-5).
func TestPipelineBookPoolNames(t *testing.T) {
	world := newMetaWorld(t, map[string]string{"description": "Древняя Русь накануне нашествия"})
	lit := newPoolLiterary(t)
	insertEmptyCard(t, world, 3)

	p := &Pipeline{DB: world, LitDB: lit}
	troupe := p.troupeFor()
	if troupe == nil {
		t.Fatal("troupeFor() = nil при литературной базе мира")
	}
	if troupe.culture != namepool.CultureRU {
		t.Fatalf("культура труппы = %q, want %q", troupe.culture, namepool.CultureRU)
	}

	npc, err := troupe.Spawn(3)
	if err != nil {
		t.Fatalf("Spawn: %v", err)
	}
	if npc.Name != "Иван" {
		t.Fatalf("имя из пула книг = %q, want Иван", npc.Name)
	}

	// Без пулов труппа не заводится: имя остаётся назначаться позже.
	if bare := (&Pipeline{DB: world}).troupeFor(); bare != nil {
		t.Fatal("troupeFor() без пулов вернул труппу")
	}
}
