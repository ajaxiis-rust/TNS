package turn

// scenetags.go — мост между языком сцены и словарём разбора книги: теги сцены
// для банка берутся из смыслов фразы (категории словарей пакета), а не только
// из имени намерения. Банк хранит записи с ключами book_chunk_tag (nature,
// architecture, appearance…), поэтому без этого моста пересечение тегов всегда
// пусто и Челнок уходит в fallback.

import (
	"context"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"tns65/internal/deepread"
	"tns65/internal/llmparams"
	"tns65/internal/models"
)

// defaultPackLang — язык пакета поставки, когда конвейер его не задал.
const defaultPackLang = "ru"

// defaultSenseEmbedTimeout — потолок задержки одного вызова эмбеддера смыслов
// сцены, когда настройки хода не задали llm.gen_timeout (D-165).
const defaultSenseEmbedTimeout = 5 * time.Second

// packDir — каталог языкового пакета из конфигурации конвейера (D-057); пусто —
// пакет поставки packs/<Lang> от корня движка. Корня нет — пусто: пакет не
// подключён, теги сцены остаются прежними.
func (p *Pipeline) packDir() string {
	if p.PackDir != "" {
		return p.PackDir
	}
	root := p.engineRoot()
	if root == "" {
		return ""
	}
	lang := p.Lang
	if lang == "" {
		lang = defaultPackLang
	}
	return filepath.Join(root, "packs", lang)
}

// sceneTagLayers — словари категорий и смысловой слой пака, загруженные один
// раз на каталог. Пустые слои — пакет недоступен: теги сцены деградируют до
// намерения и настроения.
type sceneTagLayers struct {
	dicts  map[string]*deepread.Dictionary
	senses *deepread.SenseLayer
}

var sceneTagCache sync.Map // map[string]*sceneTagLayers

// sceneTagsFrom — теги сцены: намерение, настроение, семья композиции и ключи
// категорий разбора, найденные в словарях по разбору фразы.
func sceneTagsFrom(packDir string, st *TurnState) []string {
	var tags []string
	if st == nil {
		return tags
	}
	if st.Prepath.Intent.Name != "" {
		tags = append(tags, st.Prepath.Intent.Name)
	}
	if st.Prepath.Mood != "" {
		tags = append(tags, st.Prepath.Mood)
	}
	if st.Composition.FamilyPrimary != "" {
		tags = append(tags, st.Composition.FamilyPrimary)
	}
	return append(tags, sceneCategoryTags(packDir, st)...)
}

// sceneCategoryTags считает ключи категорий словарей пака по сегментам фразы.
// Смысловой слой снимает вклад омонима, решённого в другую категорию; запись
// берётся при любом ненулевом скоре — важна не полоса, а пересечение с тегами
// записи банка.
func sceneCategoryTags(packDir string, st *TurnState) []string {
	layers := loadSceneTagLayers(packDir, st.Embedder)
	if layers == nil || len(layers.dicts) == 0 || len(st.Cut.Segments) == 0 {
		return nil
	}
	chunks := make([]deepread.SalienceChunk, 0, len(st.Cut.Segments))
	for i, seg := range st.Cut.Segments {
		lemmas := segmentLemmas(seg)
		if len(lemmas) == 0 {
			continue
		}
		text := seg.Text
		if strings.TrimSpace(text) == "" {
			text = strings.Join(seg.Lemmas, " ")
		}
		chunks = append(chunks, deepread.SalienceChunk{ID: int64(i + 1), Text: text, Lemmas: lemmas})
	}
	if len(chunks) == 0 {
		return nil
	}
	tagged, err := deepread.TagChunksWithSenses(chunks, layers.dicts, layers.senses, deepread.DefaultSalienceConfig())
	if err != nil {
		return nil
	}
	set := make(map[string]struct{})
	for _, chunk := range tagged {
		for _, tag := range chunk.Tags {
			if tag.Score > 0 {
				set[tag.Key] = struct{}{}
			}
		}
	}
	tags := make([]string, 0, len(set))
	for tag := range set {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	return tags
}

// loadSceneTagLayers читает словари и смыслы пака; ошибка чтения кэшируется как
// пустой слой — ход не деградирует из-за отсутствия пакета. Загрузчик векторов
// хода (D-165) подключает к смыслам векторный счёт в пределах потолка задержки;
// слой с загрузчиком и без него — разные записи кэша.
func loadSceneTagLayers(packDir string, embed models.Embedder) *sceneTagLayers {
	if packDir == "" {
		return &sceneTagLayers{}
	}
	key := packDir
	if embed != nil {
		key += "\x00vec"
	}
	if cached, ok := sceneTagCache.Load(key); ok {
		return cached.(*sceneTagLayers)
	}
	layers := &sceneTagLayers{}
	if dicts, err := deepread.LoadDictionaries(packDir); err == nil {
		layers.dicts = dicts
		embeds := make([]models.Embedder, 0, 1)
		if embed != nil {
			embeds = append(embeds, newSenseEmbedder(embed))
		}
		if senses, err := deepread.LoadSenseLayer(packDir, deepread.DefaultSalienceConfig(), embeds...); err == nil {
			layers.senses = senses
		}
	}
	actual, _ := sceneTagCache.LoadOrStore(key, layers)
	return actual.(*sceneTagLayers)
}

// senseEmbedder ограничивает задержку векторного счёта смыслов на ходе: потолок
// одного вызова — из настроек хода (llm.gen_timeout); зависший эмбеддер
// обрывается по нему, а не держит стадию. Ошибка загрузчика отключает векторный
// счёт смыслов до конца прогона, теги сцены остаются триггерными (D-165).
type senseEmbedder struct {
	emb     models.Embedder
	timeout time.Duration
}

// newSenseEmbedder оборачивает загрузчик векторов хода потолком задержки.
func newSenseEmbedder(emb models.Embedder) models.Embedder {
	timeout := llmparams.Timeout()
	if timeout <= 0 {
		timeout = defaultSenseEmbedTimeout
	}
	return &senseEmbedder{emb: emb, timeout: timeout}
}

// Embed — вызов загрузчика с дедлайном потолка задержки.
func (e *senseEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	callCtx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()
	return e.emb.Embed(callCtx, text)
}

// segmentLemmas — разбор сегмента для словарей: токены лемматизатора с формами
// и частями речи; сегмент без токенов (тестовая фикстура) даёт леммы как есть.
func segmentLemmas(seg Segment) []deepread.Lemma {
	if len(seg.Tokens) > 0 {
		out := make([]deepread.Lemma, 0, len(seg.Tokens))
		for _, tok := range seg.Tokens {
			lemma := strings.ToLower(strings.TrimSpace(tok.Lemma))
			if lemma == "" {
				lemma = strings.ToLower(strings.TrimSpace(tok.Form))
			}
			if lemma == "" {
				continue
			}
			out = append(out, deepread.Lemma{
				Form:   tok.Form,
				Lemma:  lemma,
				POS:    tok.Pos,
				Parses: tok.AllParses(),
			})
		}
		return out
	}
	out := make([]deepread.Lemma, 0, len(seg.Lemmas))
	for _, raw := range seg.Lemmas {
		lemma := strings.ToLower(strings.TrimSpace(raw))
		if lemma == "" {
			continue
		}
		out = append(out, deepread.Lemma{Form: raw, Lemma: lemma})
	}
	return out
}
