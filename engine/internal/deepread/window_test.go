package deepread_test

import (
	"context"
	"errors"
	"fmt"
	"math"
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
		if err := os.WriteFile(only, []byte("deepread:\n  alias_cosine: 0.92\n"), 0o644); err != nil {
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
		hagrid := windowCandidate(t, cands, "Хагрид")
		if !windowVectorEqual(hagrid.Windows[0].Vector, fix.chunkVec) {
			t.Error("окно «Хагрида» без абзаца не получило вектор чанка")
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
		t.Error("окно «Хагрида» ниже гарда не осталось вектором чанка")
	}
	snejp := windowCandidate(t, cands, "Снейп")
	if windowVectorEqual(snejp.Windows[0].Vector, fix.chunkVec) {
		t.Error("окно «Снейпа» с двумя упоминаниями осталось вектором чанка")
	}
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
			t.Error("в векторе «Хагрида» не вектор чанка")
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

// TestCharacterConfigKeys — реестр ключей секции deepread (T-14-32): полный
// набор ключей пяти парсеров принимается, опечатка в имени ключа, неизвестный
// блок и неизвестное поле thresholds — ошибка конфигурации с именем ключа;
// ключи политики алиасов D-22-6 читаются.
func TestCharacterConfigKeys(t *testing.T) {
	full := strings.Join([]string{
		"deepread:",
		"  thresholds:",
		"    confident: 0.6",
		"    reject: 0.15",
		"  slot_budget: 20",
		"  slot_batch: 5",
		"  slot_min_confidence: 0.6",
		"  senses_margin: 0.5",
		"  senses_embed_weight: 3.0",
		"  alias_auto_merge: false",
		"  alias_cosine: 0.92",
		"  alias_min_mentions: 2",
		"  window_chars: 600",
		"  window_paragraphs: 2",
		"  staging_cosine: 0.8",
		"  golden_min_precision: 0.7",
		"  rating_16: 0.05",
		"  rating_18: 0.15",
		"",
	}, "\n")
	dir := t.TempDir()
	write := func(name, body string) string {
		t.Helper()
		path := filepath.Join(dir, name+".yaml")
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatalf("WriteFile(%s): %v", name, err)
		}
		return path
	}

	cfg, err := deepread.LoadCharacterConfig(write("full", full))
	if err != nil {
		t.Fatalf("полный реестр ключей отвергнут: %v", err)
	}
	if math.Abs(cfg.AliasCosine-0.92) > 1e-9 || cfg.MinMentions != 2 ||
		cfg.WindowChars != 600 || cfg.WindowParagraphs != 2 {
		t.Errorf("прочитано %+v, want alias_cosine 0.92, min 2, окна 600/2", cfg)
	}
	if cfg.AliasMerge != deepread.AliasMergeBySlot {
		t.Errorf("alias_auto_merge false дал режим %v, want слот", cfg.AliasMerge)
	}

	auto, err := deepread.LoadCharacterConfig(write("auto", "deepread:\n  alias_auto_merge: true\n"))
	if err != nil {
		t.Fatalf("LoadCharacterConfig(auto): %v", err)
	}
	if auto.AliasMerge != deepread.AliasMergeByCosine {
		t.Error("alias_auto_merge true не включил союз по косинусу")
	}

	for name, body := range map[string]string{
		"опечатка":        "deepread:\n  window_char: 600\n",
		"чужой блок":      "deepread:\n  windowz:\n    chars: 600\n",
		"поле thresholds": "deepread:\n  thresholds:\n    sure: 0.6\n",
		"ключ без пары":   "deepread:\n  slot_budget:\n",
		"чужой режим":     "deepread:\n  alias_auto_merge: иногда\n",
	} {
		if _, err := deepread.LoadCharacterConfig(write(strings.ReplaceAll(name, " ", "_"), body)); err == nil {
			t.Errorf("конфиг %q (%s) должен вернуть ошибку", name, strings.TrimSpace(body))
		}
	}
}

// TestMergeAliasPolicy — политика алиасов D-22-6: при выключенном
// alias_auto_merge (дефолт) слияния по косинусу нет — пара уходит в спорные
// слоту; при включённом пара с косинусом ≥ alias_cosine сливается, полоса
// alias_cosine−0.05 остаётся спорной.
func TestMergeAliasPolicy(t *testing.T) {
	vec := []float32{1, 0}
	cands := []deepread.CharacterCandidate{
		{ID: 1, Name: "А", Mentions: 3, Windows: []deepread.CharacterWindow{{ChunkID: 10, Mentions: 2, Vector: vec}}},
		{ID: 2, Name: "Б", Mentions: 2, Windows: []deepread.CharacterWindow{{ChunkID: 10, Mentions: 2, Vector: vec}}},
	}

	cfg := deepread.DefaultCharacterConfig()
	if cfg.AliasMerge != deepread.AliasMergeBySlot {
		t.Fatalf("DefaultCharacterConfig AliasMerge = %v, want слот", cfg.AliasMerge)
	}
	groups, disputed, err := deepread.MergeCharacters(cands, nil, cfg)
	if err != nil {
		t.Fatalf("MergeCharacters(слот): %v", err)
	}
	if len(groups) != 2 {
		t.Fatalf("при слоте групп %d, want 2 (склейки нет)", len(groups))
	}
	if len(disputed) != 1 || disputed[0].SeniorID != 1 || disputed[0].JuniorID != 2 {
		t.Fatalf("спорных пар = %+v, want 1→2", disputed)
	}
	if math.Abs(disputed[0].Cosine-1) > 1e-9 {
		t.Errorf("косинус спорной пары = %g, want 1", disputed[0].Cosine)
	}
	questions, err := deepread.BuildDisputes(deepread.DisputeInput{
		BookID:  7,
		Merges:  disputed,
		Windows: map[int64]string{10: "А и Б вошли в дом."},
	})
	if err != nil {
		t.Fatalf("BuildDisputes: %v", err)
	}
	if len(questions) != 1 || questions[0].Kind != deepread.DisputeMerge {
		t.Errorf("вопросов слота = %+v, want один вопрос слияния", questions)
	}

	auto := cfg
	auto.AliasMerge = deepread.AliasMergeByCosine
	groups, disputed, err = deepread.MergeCharacters(cands, nil, auto)
	if err != nil {
		t.Fatalf("MergeCharacters(косинус): %v", err)
	}
	if len(disputed) != 0 {
		t.Errorf("при автослиянии спорных %d, want 0: %+v", len(disputed), disputed)
	}
	if len(groups) != 1 || groups[0].ID != 1 || len(groups[0].Aliases) != 1 || groups[0].Aliases[0] != "Б" {
		t.Fatalf("при автослиянии группа = %+v, want 1 [Б]", groups)
	}

	// Полоса спорных: косинус 0.90 ниже порога 0.92, но выше 0.87.
	near := []deepread.CharacterCandidate{
		{ID: 1, Name: "А", Mentions: 3, Windows: []deepread.CharacterWindow{{ChunkID: 10, Mentions: 2, Vector: []float32{1, 0}}}},
		{ID: 2, Name: "Б", Mentions: 2, Windows: []deepread.CharacterWindow{{ChunkID: 10, Mentions: 2, Vector: []float32{0.9, float32(math.Sqrt(1 - 0.9*0.9))}}}},
	}
	groups, disputed, err = deepread.MergeCharacters(near, nil, auto)
	if err != nil {
		t.Fatalf("MergeCharacters(полоса): %v", err)
	}
	if len(groups) != 2 {
		t.Errorf("в полосе групп %d, want 2", len(groups))
	}
	if len(disputed) != 1 || math.Abs(disputed[0].Cosine-0.9) > 1e-6 {
		t.Errorf("в полосе спорных = %+v, want пара с косинусом 0.90", disputed)
	}
}

// TestMergeMinMentionsGuard — гард упоминаний слияния (W-25.2, приёмка
// T-14-15): при одинаковых векторах кандидат с одним упоминанием не сливается и
// в спорные не попадает, пара с двумя упоминаниями у обоих сливается, ноль
// гарда проверку отключает.
func TestMergeMinMentionsGuard(t *testing.T) {
	vec := []float32{1, 0}
	cands := []deepread.CharacterCandidate{
		{ID: 1, Name: "А", Mentions: 3, Windows: []deepread.CharacterWindow{{ChunkID: 10, Mentions: 3, Vector: vec}}},
		{ID: 2, Name: "Б", Mentions: 1, Windows: []deepread.CharacterWindow{{ChunkID: 10, Mentions: 1, Vector: vec}}},
		{ID: 3, Name: "В", Mentions: 2, Windows: []deepread.CharacterWindow{{ChunkID: 10, Mentions: 2, Vector: vec}}},
	}

	groups, disputed, err := deepread.MergeCharacters(cands, nil,
		deepread.CharacterConfig{AliasMerge: deepread.AliasMergeByCosine, AliasCosine: 0.92, MinMentions: 2})
	if err != nil {
		t.Fatalf("MergeCharacters: %v", err)
	}
	if len(disputed) != 0 {
		t.Fatalf("спорных пар %d, want 0: %+v", len(disputed), disputed)
	}
	if len(groups) != 2 {
		t.Fatalf("групп %d, want 2 (одиночка «Б» отдельно): %+v", len(groups), groups)
	}

	groupOf := func(id int64) *deepread.CharacterGroup {
		for i := range groups {
			for _, member := range groups[i].Members {
				if member == id {
					return &groups[i]
				}
			}
		}
		return nil
	}
	lone := groupOf(2)
	if lone == nil || len(lone.Members) != 1 || lone.ID != 2 {
		t.Fatalf("«Б» с одним упоминанием = %+v, want отдельная группа из одной записи", lone)
	}
	pair := groupOf(1)
	if pair == nil || pair != groupOf(3) {
		t.Fatalf("«А» и «В» с двумя упоминаниями не слиты: %+v", groups)
	}
	if pair.Mentions != 5 {
		t.Errorf("упоминаний слитой пары %d, want 5", pair.Mentions)
	}
	if len(pair.Aliases) != 1 || pair.Aliases[0] != "В" {
		t.Errorf("алиасы слитой пары %v, want [В]", pair.Aliases)
	}

	// Ноль гарда — проверки нет: все трое сливаются.
	groups, disputed, err = deepread.MergeCharacters(cands, nil,
		deepread.CharacterConfig{AliasMerge: deepread.AliasMergeByCosine, AliasCosine: 0.92})
	if err != nil {
		t.Fatalf("MergeCharacters(без гарда): %v", err)
	}
	if len(disputed) != 0 || len(groups) != 1 || len(groups[0].Members) != 3 {
		t.Errorf("без гарда групп %d, want 1 из 3; спорных %d", len(groups), len(disputed))
	}
}
