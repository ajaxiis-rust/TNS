package deepread_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tns65/internal/db"
	"tns65/internal/deepread"
	"tns65/internal/models"
	"tns65/internal/testkit"
)

// windowEmbed — фейковый эмбеддер testkit, запоминающий тексты окон; err
// имитирует отказ слота.
type windowEmbed struct {
	base  *testkit.FakeEmbed
	texts []string
	err   error
}

func newWindowEmbed() *windowEmbed {
	return &windowEmbed{base: testkit.NewFakeEmbed()}
}

func (e *windowEmbed) Embed(ctx context.Context, text string) ([]float32, error) {
	e.texts = append(e.texts, text)
	if e.err != nil {
		return nil, e.err
	}
	return e.base.Embed(ctx, text)
}

// windowFixture — книга с одним чанком из трёх абзацев: «Снейп» и «Дамблдор»
// упомянуты в разных абзацах, «Хагрид» — в чанке без своего абзаца.
type windowFixture struct {
	bookID   int64
	chunk    deepread.SalienceChunk
	chunkVec []float32
	chars    map[string]int64
}

func newWindowFixture(t *testing.T, lit, world *db.Handle, bookID int64) windowFixture {
	t.Helper()

	paragraphs := []string{
		"Снейп вошёл в класс и сел за стол.",
		"Дамблдор долго смотрел в окно на замок.",
		"Замок спал до утра.",
	}
	text := strings.Join(paragraphs, "\n")

	res, err := lit.Exec("book_chunk",
		`INSERT INTO book_chunk (book_id, ord, chapter, text_hash) VALUES (?, 0, '1', 'h0')`, bookID)
	if err != nil {
		t.Fatalf("INSERT book_chunk: %v", err)
	}
	chunkID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("book_chunk LastInsertId: %v", err)
	}

	chunkVec := testVector(map[int]float32{0: 1})
	res, err = lit.Exec("bank_pool",
		`INSERT INTO bank_pool (kind, text, lang, tags, trust_level, origin, created_at, book_id) VALUES ('routine', ?, 'ru', 't', 2, ?, '2026-01-01T00:00:00Z', ?)`,
		text, fmt.Sprintf("forge-book:%d:0", bookID), bookID)
	if err != nil {
		t.Fatalf("INSERT bank_pool: %v", err)
	}
	bankID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("bank_pool LastInsertId: %v", err)
	}
	if _, err := world.Exec("vectors",
		`INSERT INTO vectors (owner_table, owner_id, model, dim, lang, source_text, vec, created_at) VALUES ('bank_pool', ?, 'bge-m3', 1024, 'ru', ?, ?, '2026-01-01T00:00:00Z')`,
		bankID, text, testVectorBlob(chunkVec)); err != nil {
		t.Fatalf("INSERT vectors чанка: %v", err)
	}

	fix := windowFixture{
		bookID:   bookID,
		chunkVec: chunkVec,
		chars:    map[string]int64{},
		chunk: deepread.SalienceChunk{ID: chunkID, Text: text, Lemmas: []deepread.Lemma{
			{Form: "Снейп", Lemma: "снейп", POS: "S", Line: 1},
			{Form: "Дамблдор", POS: "S", Line: 2},
			{Form: "замок", Lemma: "замок", POS: "S", Line: 3},
		}},
	}
	cards := []struct {
		name     string
		mentions int64
	}{
		{"Снейп", 2},
		{"Дамблдор", 2},
		{"Хагрид", 1},
	}
	for _, card := range cards {
		res, err := lit.Exec("book_character",
			`INSERT INTO book_character (book_id, name, aliases, confidence, first_chunk, last_chunk, mentions, status, created_at) VALUES (?, ?, '[]', 0.5, ?, ?, ?, 'candidate', '2026-01-01T00:00:00Z')`,
			bookID, card.name, chunkID, chunkID, card.mentions)
		if err != nil {
			t.Fatalf("INSERT book_character %s: %v", card.name, err)
		}
		charID, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("book_character LastInsertId: %v", err)
		}
		fix.chars[card.name] = charID
		if err := insertMention(lit, charID, chunkID, card.mentions); err != nil {
			t.Fatalf("INSERT mention %s: %v", card.name, err)
		}
	}
	return fix
}

// attachWindowVectors загружает кандидатов карты и подставляет векторы окон.
func attachWindowVectors(t *testing.T, lit, world *db.Handle, fix windowFixture,
	cfg deepread.CharacterConfig, emb models.Embedder) []deepread.CharacterCandidate {
	t.Helper()
	cands, err := deepread.LoadCharacterCandidates(lit, fix.bookID)
	if err != nil {
		t.Fatalf("LoadCharacterCandidates: %v", err)
	}
	if err := deepread.AttachWindowVectors(lit, world, fix.bookID, cands,
		[]deepread.SalienceChunk{fix.chunk}, cfg, emb); err != nil {
		t.Fatalf("AttachWindowVectors: %v", err)
	}
	return cands
}

// windowCandidate ищет кандидата по имени карты.
func windowCandidate(t *testing.T, cands []deepread.CharacterCandidate, name string) deepread.CharacterCandidate {
	t.Helper()
	for _, cand := range cands {
		if cand.Name == name {
			if len(cand.Windows) != 1 {
				t.Fatalf("у героя %q окон %d, want 1", name, len(cand.Windows))
			}
			return cand
		}
	}
	t.Fatalf("в карте нет героя %q", name)
	return deepread.CharacterCandidate{}
}

// windowVectorEqual сравнивает векторы поэлементно.
func windowVectorEqual(a, b []float32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestWindowTextParagraphs — окно упоминания (W-25.1, приёмка T-14-14): текст
// окна — абзацы чанка с упоминанием героя, а не весь чанк; пределы окна берутся
// из deepread.window_chars/window_paragraphs с дефолтами 600/2.
func TestWindowTextParagraphs(t *testing.T) {
	root := findEngineRoot()
	if root == "" {
		t.Fatal("корень движка не найден")
	}

	t.Run("конфиг", func(t *testing.T) {
		def := deepread.DefaultCharacterConfig()
		if def.WindowChars != 600 || def.WindowParagraphs != 2 {
			t.Errorf("DefaultCharacterConfig окна = %d/%d, want 600/2", def.WindowChars, def.WindowParagraphs)
		}

		cfg, err := deepread.LoadCharacterConfig(filepath.Join(root, "config.yaml"))
		if err != nil {
			t.Fatalf("LoadCharacterConfig(config.yaml): %v", err)
		}
		if cfg.WindowChars != 600 || cfg.WindowParagraphs != 2 {
			t.Errorf("config.yaml окна = %d/%d, want 600/2", cfg.WindowChars, cfg.WindowParagraphs)
		}

		dir := t.TempDir()
		only := filepath.Join(dir, "only.yaml")
		if err := os.WriteFile(only, []byte("deepread:\n  alias_cosine: 0.85\n"), 0o644); err != nil {
			t.Fatalf("WriteFile(only): %v", err)
		}
		cfg, err = deepread.LoadCharacterConfig(only)
		if err != nil {
			t.Fatalf("LoadCharacterConfig(only): %v", err)
		}
		if cfg.WindowChars != 600 || cfg.WindowParagraphs != 2 {
			t.Errorf("без ключей окна = %d/%d, want дефолты 600/2", cfg.WindowChars, cfg.WindowParagraphs)
		}

		custom := filepath.Join(dir, "custom.yaml")
		if err := os.WriteFile(custom, []byte("deepread:\n  window_chars: 40\n  window_paragraphs: 3\n"), 0o644); err != nil {
			t.Fatalf("WriteFile(custom): %v", err)
		}
		cfg, err = deepread.LoadCharacterConfig(custom)
		if err != nil {
			t.Fatalf("LoadCharacterConfig(custom): %v", err)
		}
		if cfg.WindowChars != 40 || cfg.WindowParagraphs != 3 {
			t.Errorf("ключи окна = %d/%d, want 40/3", cfg.WindowChars, cfg.WindowParagraphs)
		}
		for name, body := range map[string]string{
			"битый":   "deepread:\n  window_chars: много\n",
			"отрицат": "deepread:\n  window_paragraphs: -1\n",
		} {
			path := filepath.Join(dir, name+".yaml")
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatalf("WriteFile(%s): %v", name, err)
			}
			if _, err := deepread.LoadCharacterConfig(path); err == nil {
				t.Errorf("конфиг %q (%s) должен вернуть ошибку", name, strings.TrimSpace(body))
			}
		}
	})

	t.Run("абзацы", func(t *testing.T) {
		lit, bookID := newTestLiterary(t)
		world := newTestWorld(t)
		fix := newWindowFixture(t, lit, world, bookID)

		cfg := deepread.CharacterConfig{AliasCosine: 0.85, WindowChars: 600, WindowParagraphs: 1}
		emb := newWindowEmbed()
		cands := attachWindowVectors(t, lit, world, fix, cfg, emb)

		if len(emb.texts) != 2 {
			t.Fatalf("в эмбеддер ушло %d окон, want 2 (Хагрид без абзаца): %q", len(emb.texts), emb.texts)
		}
		if want := "Снейп вошёл в класс и сел за стол."; emb.texts[0] != want {
			t.Errorf("окно Снейпа = %q, want %q", emb.texts[0], want)
		}
		if want := "Дамблдор долго смотрел в окно на замок."; emb.texts[1] != want {
			t.Errorf("окно Дамблдора = %q, want %q", emb.texts[1], want)
		}

		snejp := windowCandidate(t, cands, "Снейп")
		albus := windowCandidate(t, cands, "Дамблдор")
		if deepread.Cosine(snejp.Windows[0].Vector, albus.Windows[0].Vector) >= 0.9 {
			t.Error("у героев разных абзацев один вектор: окно всё ещё чанк")
		}
		for _, name := range []string{"Хагрид"} {
			cand := windowCandidate(t, cands, name)
			if !windowVectorEqual(cand.Windows[0].Vector, fix.chunkVec) {
				t.Errorf("окно %q = %v, want вектор чанка", name, cand.Windows[0].Vector[:3])
			}
		}
	})

	t.Run("короткое имя пропускается", func(t *testing.T) {
		lit, bookID := newTestLiterary(t)
		world := newTestWorld(t)
		fix := newWindowFixture(t, lit, world, bookID)

		cfg := deepread.CharacterConfig{AliasCosine: 0.85, WindowChars: 600, WindowParagraphs: 1}
		emb := newWindowEmbed()
		cands := []deepread.CharacterCandidate{{
			ID: 99, Name: "Ан",
			Windows: []deepread.CharacterWindow{{ChunkID: fix.chunk.ID, Mentions: 1}},
		}}
		if err := deepread.AttachWindowVectors(lit, world, bookID, cands,
			[]deepread.SalienceChunk{fix.chunk}, cfg, emb); err != nil {
			t.Fatalf("AttachWindowVectors: %v", err)
		}
		if len(emb.texts) != 0 {
			t.Errorf("для имени из двух рун ушло окно %q, want пусто", emb.texts)
		}
		if !windowVectorEqual(cands[0].Windows[0].Vector, fix.chunkVec) {
			t.Error("короткое имя не получило запасной вектор чанка")
		}
	})

	t.Run("абзацы подряд", func(t *testing.T) {
		lit, bookID := newTestLiterary(t)
		world := newTestWorld(t)
		fix := newWindowFixture(t, lit, world, bookID)

		cfg := deepread.CharacterConfig{AliasCosine: 0.85, WindowChars: 600, WindowParagraphs: 2}
		emb := newWindowEmbed()
		attachWindowVectors(t, lit, world, fix, cfg, emb)

		if len(emb.texts) != 2 {
			t.Fatalf("в эмбеддер ушло %d окон, want 2", len(emb.texts))
		}
		want := "Снейп вошёл в класс и сел за стол.\nДамблдор долго смотрел в окно на замок."
		if emb.texts[0] != want {
			t.Errorf("окно из двух абзацев = %q, want %q", emb.texts[0], want)
		}
		want = "Дамблдор долго смотрел в окно на замок.\nЗамок спал до утра."
		if emb.texts[1] != want {
			t.Errorf("окно Дамблдора из двух абзацев = %q, want %q", emb.texts[1], want)
		}
	})

	t.Run("обрезка по рунам", func(t *testing.T) {
		lit, bookID := newTestLiterary(t)
		world := newTestWorld(t)
		fix := newWindowFixture(t, lit, world, bookID)

		cfg := deepread.CharacterConfig{AliasCosine: 0.85, WindowChars: 20, WindowParagraphs: 1}
		emb := newWindowEmbed()
		attachWindowVectors(t, lit, world, fix, cfg, emb)

		if len(emb.texts) != 2 {
			t.Fatalf("в эмбеддер ушло %d окон, want 2", len(emb.texts))
		}
		if want := "Снейп вошёл в класс"; emb.texts[0] != want {
			t.Errorf("обрезанное окно = %q, want %q", emb.texts[0], want)
		}
		if want := "Дамблдор долго"; emb.texts[1] != want {
			t.Errorf("обрезанное окно Дамблдора = %q, want %q", emb.texts[1], want)
		}
		for _, text := range emb.texts {
			if n := len([]rune(text)); n > 20 {
				t.Errorf("окно %q длиной %d рун, want ≤ 20", text, n)
			}
			if strings.HasSuffix(text, " ") {
				t.Errorf("окно %q кончается пробелом", text)
			}
		}
	})
}

// TestWindowVectorsSplitSameChunk — два героя одного чанка, упомянутые в разных
// абзацах, получают разные векторы окон и не сливаются (W-25.1, приёмка
// T-14-14); без эмбеддера окно живёт вектором чанка и герои склеиваются.
func TestWindowVectorsSplitSameChunk(t *testing.T) {
	lit, bookID := newTestLiterary(t)
	world := newTestWorld(t)
	fix := newWindowFixture(t, lit, world, bookID)

	cfg := deepread.CharacterConfig{AliasCosine: 0.85, WindowChars: 600, WindowParagraphs: 1}
	emb := newWindowEmbed()
	groups, disputed, err := deepread.BuildCharacters(lit, world, deepread.CharacterInput{
		BookID:   bookID,
		Chunks:   []deepread.SalienceChunk{fix.chunk},
		Config:   cfg,
		Embedder: emb,
	})
	if err != nil {
		t.Fatalf("BuildCharacters: %v", err)
	}
	if len(disputed) != 0 {
		t.Errorf("спорных пар %d, want 0: %+v", len(disputed), disputed)
	}
	if len(groups) != 3 {
		t.Fatalf("групп %d, want 3 (окна разделяют героев): %+v", len(groups), groups)
	}

	fake := testkit.NewFakeEmbed()
	wantSnejp, err := fake.Embed(context.Background(), "Снейп вошёл в класс и сел за стол.")
	if err != nil {
		t.Fatalf("fake embed Снейпа: %v", err)
	}
	snejp := windowGroup(t, groups, "Снейп")
	if len(snejp.Members) != 1 {
		t.Errorf("у «Снейпа» участников %d, want 1: %v", len(snejp.Members), snejp.Members)
	}
	if cos := deepread.Cosine(snejp.Centroid, wantSnejp); cos < 0.999 {
		t.Errorf("центроид «Снейпа» не совпал с вектором окна: косинус %g", cos)
	}
	if windowGroup(t, groups, "Дамблдор").ID == snejp.ID {
		t.Error("«Дамблдор» слит со «Снейпом»")
	}

	// Без эмбеддера окно — весь чанк: у всех героев один вектор и одна группа.
	groups, _, err = deepread.BuildCharacters(lit, world, deepread.CharacterInput{
		BookID: bookID,
		Chunks: []deepread.SalienceChunk{fix.chunk},
		Config: cfg,
	})
	if err != nil {
		t.Fatalf("BuildCharacters без эмбеддера: %v", err)
	}
	if len(groups) != 1 || len(groups[0].Members) != 3 {
		t.Errorf("без эмбеддера групп %d, want 1 из 3 участников: %+v", len(groups), groups)
	}
}

// TestWindowSkipsBelowGuard — гард упоминаний окна (W-25.2, приёмка T-14-15):
// кандидат с одним упоминанием эмбеддер не вызывает и остаётся с вектором чанка,
// а окно героя с двумя упоминаниями эмбеддится.
func TestWindowSkipsBelowGuard(t *testing.T) {
	lit, bookID := newTestLiterary(t)
	world := newTestWorld(t)
	fix := newWindowFixture(t, lit, world, bookID)

	cfg := deepread.CharacterConfig{AliasCosine: 0.92, MinMentions: 2, WindowChars: 600, WindowParagraphs: 1}
	emb := newWindowEmbed()
	cands := attachWindowVectors(t, lit, world, fix, cfg, emb)

	if len(emb.texts) != 2 {
		t.Fatalf("в эмбеддер ушло %d окон, want 2 (Хагрид ниже гарда): %q", len(emb.texts), emb.texts)
	}
	if want := "Снейп вошёл в класс и сел за стол."; emb.texts[0] != want {
		t.Errorf("окно Снейпа = %q, want %q", emb.texts[0], want)
	}

	hagrid := windowCandidate(t, cands, "Хагрид")
	if !windowVectorEqual(hagrid.Windows[0].Vector, fix.chunkVec) {
		t.Errorf("окно «Хагрида» = %v, want вектор чанка", hagrid.Windows[0].Vector[:3])
	}
	snejp := windowCandidate(t, cands, "Снейп")
	if windowVectorEqual(snejp.Windows[0].Vector, fix.chunkVec) {
		t.Error("окно «Снейпа» с двумя упоминаниями осталось вектором чанка")
	}
}

// windowGroup ищет группу по имени старшей записи.
func windowGroup(t *testing.T, groups []deepread.CharacterGroup, name string) deepread.CharacterGroup {
	t.Helper()
	for _, group := range groups {
		if group.Name == name {
			return group
		}
	}
	t.Fatalf("в группах нет %q", name)
	return deepread.CharacterGroup{}
}

// TestWindowFallbackChunkVector — запасной путь окна (приёмка T-14-14): герой
// без совпавшего абзаца получает вектор чанка из банка, отказ слота и
// отсутствие эмбеддера не валят прогон и оставляют вектор чанка.
func TestWindowFallbackChunkVector(t *testing.T) {
	lit, bookID := newTestLiterary(t)
	world := newTestWorld(t)
	fix := newWindowFixture(t, lit, world, bookID)
	cfg := deepread.CharacterConfig{AliasCosine: 0.85, WindowChars: 600, WindowParagraphs: 1}

	t.Run("без абзаца", func(t *testing.T) {
		emb := newWindowEmbed()
		cands := attachWindowVectors(t, lit, world, fix, cfg, emb)
		hagrid := windowCandidate(t, cands, "Хагрид")
		if !windowVectorEqual(hagrid.Windows[0].Vector, fix.chunkVec) {
			t.Errorf("в векторе «Хагрида» не вектор чанка: %v", hagrid.Windows[0].Vector[:3])
		}
		snejp := windowCandidate(t, cands, "Снейп")
		if windowVectorEqual(snejp.Windows[0].Vector, fix.chunkVec) {
			t.Error("вектор окна «Снейпа» остался вектором чанка")
		}
	})

	t.Run("отказ слота", func(t *testing.T) {
		emb := newWindowEmbed()
		emb.err = errors.New("слот недоступен")
		cands := attachWindowVectors(t, lit, world, fix, cfg, emb)
		if len(emb.texts) != 2 {
			t.Errorf("попыток эмбеддинга %d, want 2", len(emb.texts))
		}
		for _, name := range []string{"Снейп", "Дамблдор", "Хагрид"} {
			cand := windowCandidate(t, cands, name)
			if !windowVectorEqual(cand.Windows[0].Vector, fix.chunkVec) {
				t.Errorf("при отказе слота окно %q не получило вектор чанка", name)
			}
		}
	})

	t.Run("без эмбеддера", func(t *testing.T) {
		cands := attachWindowVectors(t, lit, world, fix, cfg, nil)
		for _, name := range []string{"Снейп", "Дамблдор", "Хагрид"} {
			cand := windowCandidate(t, cands, name)
			if !windowVectorEqual(cand.Windows[0].Vector, fix.chunkVec) {
				t.Errorf("без эмбеддера окно %q не получило вектор чанка", name)
			}
		}
	})
}
