package turn

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tns65/internal/bank"
	"tns65/internal/deepread"
	"tns65/internal/lemmarpc"
	"tns65/internal/testkit"
)

// sceneTagPackDirForTest — каталог пакета ru от корня движка.
func sceneTagPackDirForTest(t *testing.T) string {
	t.Helper()
	return filepath.Join(engineRootForTest(t), "packs", "ru")
}

// TestSceneCategoryTags — ключи категорий словарей берутся из смыслов фразы:
// «лес» даёт nature, намерение остаётся отдельным тегом сцены.
func TestSceneCategoryTags(t *testing.T) {
	packDir := sceneTagPackDirForTest(t)
	st := &TurnState{
		Prepath: Prepath{Intent: Intent{Name: "восприятие"}, Mood: ""},
		Cut: Cut{Segments: []Segment{{
			Text: "Я иду по лесу к реке.",
			Tokens: []lemmarpc.Token{
				{Form: "иду", Lemma: "идти", Pos: "VERB"},
				{Form: "лесу", Lemma: "лес", Pos: "NOUN"},
				{Form: "реке", Lemma: "река", Pos: "NOUN"},
			},
		}}},
	}

	tags := sceneTagsFrom(packDir, st)
	if !containsString(tags, "nature") {
		t.Fatalf("sceneTags = %v, want ключ категории nature", tags)
	}
	if !containsString(tags, "восприятие") {
		t.Fatalf("sceneTags = %v, want тег намерения", tags)
	}
}

// TestSceneTagLayersUseTurnEmbedder — D-165: загрузчик векторов хода доходит до
// смыслового слоя тегов сцены и тратит вызовы на омоним; без загрузчика слоя
// векторов нет, а слой с загрузчиком кэшируется отдельно от слоя без него.
func TestSceneTagLayersUseTurnEmbedder(t *testing.T) {
	packDir := sceneTagPackDirForTest(t)
	emb := testkit.NewFakeEmbed()
	withVectors := loadSceneTagLayers(packDir, emb)
	if withVectors.senses == nil || withVectors.senses.Vector == nil {
		t.Fatal("слой смыслов без векторного счёта при загрузчике хода")
	}
	if withVectors.senses.Vector.Weight() != deepread.DefaultSalienceConfig().SensesEmbedWeight {
		t.Fatalf("вес векторного счёта %g, ожидался вес настроек смыслов",
			withVectors.senses.Vector.Weight())
	}
	plain := loadSceneTagLayers(packDir, nil)
	if plain.senses == nil {
		t.Fatal("без загрузчика смысловой слой не загружен")
	}
	if plain.senses.Vector != nil {
		t.Fatal("без загрузчика собран векторный слой смыслов")
	}

	st := &TurnState{
		Embedder: emb,
		Cut: Cut{Segments: []Segment{{
			Text: "Замок стоит у реки.",
			Tokens: []lemmarpc.Token{
				{Form: "замок", Lemma: "замок", Pos: "NOUN"},
				{Form: "ров", Lemma: "ров", Pos: "NOUN"},
				{Form: "решётка", Lemma: "решётка", Pos: "NOUN"},
				{Form: "рыцарь", Lemma: "рыцарь", Pos: "NOUN"},
			},
		}}},
	}
	sceneTagsFrom(packDir, st)
	if emb.Calls() == 0 {
		t.Fatal("эмбеддер хода не вызывался: векторный счёт смыслов не подключён")
	}
}

// TestBankPicksRecordByScenePhrase — реальная сцена находит запись банка по
// тегам категории фразы; без моста намерение «восприятие» с тегами
// book_chunk_tag не пересекается.
func TestBankPicksRecordByScenePhrase(t *testing.T) {
	f := newCompositionFixture(t)
	if _, err := f.litForge.Exec("bank_pool",
		`INSERT INTO bank_pool (kind, text, lang, tags, trust_level, origin, created_at) VALUES
		 ('routine', 'Запись о лесе.', 'ru', 'nature', 2, 'forge', '2026-01-01T00:00:00Z'),
		 ('routine', 'Запись о стенах.', 'ru', 'architecture', 2, 'forge', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("insert bank_pool: %v", err)
	}

	st := &TurnState{
		Prepath: Prepath{Intent: Intent{Name: "восприятие"}},
		Cut: Cut{Segments: []Segment{{
			Text: "Я иду по лесу к реке.",
			Tokens: []lemmarpc.Token{
				{Form: "лесу", Lemma: "лес", Pos: "NOUN"},
				{Form: "реке", Lemma: "река", Pos: "NOUN"},
			},
		}}},
	}
	tags := sceneTagsFrom(sceneTagPackDirForTest(t), st)

	shuttle := bank.New(f.litReader, nil, nil, nil)
	rec, err := shuttle.Pick(tags)
	if err != nil {
		t.Fatalf("Pick(%v): %v", tags, err)
	}
	if rec.Text != "Запись о лесе." {
		t.Fatalf("выбрана запись %q, want «Запись о лесе.»", rec.Text)
	}
}

// TestPackDirFromConfig — каталог языкового пакета берётся из конфигурации
// конвейера, а не из рабочего каталога (D-057).
func TestPackDirFromConfig(t *testing.T) {
	configured := filepath.Join(t.TempDir(), "pack")
	p := &Pipeline{PackDir: configured, Lang: "ru"}
	if got := p.packDir(); got != configured {
		t.Fatalf("packDir = %q, want каталог из конфигурации %q", got, configured)
	}

	// Конфигурация пуста — каталог поставки от корня движка: абсолютный путь, а
	// не литерал packs/ru, который молча исчезает при другом рабочем каталоге.
	got := (&Pipeline{Lang: "ru"}).packDir()
	if !filepath.IsAbs(got) || !strings.HasSuffix(got, filepath.Join("packs", "ru")) {
		t.Fatalf("packDir = %q, want каталог поставки packs/ru от корня движка", got)
	}

	// Состояние хода получает каталог из конфигурации конвейера.
	st := p.newTurnState(TurnInput{PlayerText: "идти"}, time.Now())
	if st.PackDir != configured {
		t.Fatalf("TurnState.PackDir = %q, want %q", st.PackDir, configured)
	}
}
