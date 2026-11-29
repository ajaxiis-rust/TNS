package birth

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/models"
)

// anchorKey — ключ world_meta со ссылкой на нарратив-якорь (T-02-07, шаг 4).
const anchorKey = "anchor_narrative_id"

// Ключи world_meta с лемм-сигналом синопсиса (шаг 2): леммы синопсиса
// (JSON-массив строк) и пересечение лемм с банком literary.db (JSON-массив
// объектов bankHit). Пишутся только при живом лемматизаторе.
const (
	synopsisLemmasKey   = "synopsis_lemmas"
	synopsisBankHitsKey = "synopsis_bank_hits"
)

// anchorLemmaBoost — вес лемм-сигнала поверх косинуса (шаг 2): доля лемм
// синопсиса, найденных в тексте нарратива, добавляется к косинусу.
const anchorLemmaBoost = 0.15

// defaultMatchThreshold — порог косинусной близости якоря по умолчанию (T-02-07, шаг 3).
// 0.65 — по живой калибровке BGE-M3 (work/ANCHOR-CALIBRATION-20261123.md):
// позитивная полоса 0.745–0.898, нерелевантные синопсисы 0.402–0.516, порог 0.5
// пропускал нерелевант как «близкий» без пометки forced.
const defaultMatchThreshold = 0.65

// anchorResult — итог подбора якоря.
type anchorResult struct {
	narrativeID int64
	forced      bool
}

// anchor — шаг цепочки рождения: подбор нарратива-якоря по векторам и запись
// ссылки в world_meta хэндлом forge (карта писателей T-01-07). Леммы синопсиса
// (шаг 2) добавляются к подбору и пишутся в world_meta вместе с пересечением
// с банком литературной базы.
func (b *builder) anchor() error {
	lemmas := b.synopsisLemmas()
	res, err := selectAnchorWithLemmas(context.Background(), b.embedder, b.baseDBPath, b.a.Lang, b.a.Synopsis, b.matchThreshold, lemmas)
	if err != nil {
		return err
	}
	if res.forced {
		b.logAnchorForced(res.narrativeID)
	}

	h, err := db.OpenWriterAs(b.worldDB, db.DBWorld, db.WriterForge, b.logger)
	if err != nil {
		return err
	}
	defer h.Close()
	if _, err := h.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES (?, ?)`,
		anchorKey, strconv.FormatInt(res.narrativeID, 10)); err != nil {
		return err
	}
	return writeLemmaMeta(h, b.literaryDB, b.a.Lang, lemmas)
}

// synopsisLemmas лемматизирует синопсис лемматизатором рождения (шаг 2). Нет
// лемматизатора или он отказал — пусто: якорь ищется как раньше (B-14,
// деградация без отказа). Дубли лемм схлопываются, порядок токенов сохраняется.
func (b *builder) synopsisLemmas() []string {
	if b.lemmatizer == nil {
		return nil
	}
	tokens, err := b.lemmatizer.Lemmatize(b.a.Synopsis)
	if err != nil {
		return nil
	}
	seen := make(map[string]struct{}, len(tokens))
	out := make([]string, 0, len(tokens))
	for _, t := range tokens {
		lemma := strings.ToLower(strings.TrimSpace(t.Lemma))
		if lemma == "" {
			continue
		}
		if _, ok := seen[lemma]; ok {
			continue
		}
		seen[lemma] = struct{}{}
		out = append(out, lemma)
	}
	return out
}

// writeLemmaMeta пишет леммы синопсиса и пересечение с банком literary.db в
// world_meta тем же хэндлом forge (шаг 2). Без лемм ключи не пишутся —
// поведение рождения прежнее.
func writeLemmaMeta(h *db.Handle, literaryDB, lang string, lemmas []string) error {
	if len(lemmas) == 0 {
		return nil
	}
	rawLemmas, err := json.Marshal(lemmas)
	if err != nil {
		return fmt.Errorf("birth: собрать леммы синопсиса: %w", err)
	}
	if _, err := h.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES (?, ?)`,
		synopsisLemmasKey, string(rawLemmas)); err != nil {
		return err
	}
	rawHits, err := json.Marshal(readBankHits(literaryDB, lang, lemmas))
	if err != nil {
		return fmt.Errorf("birth: собрать пересечение лемм с банком: %w", err)
	}
	_, err = h.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES (?, ?)`,
		synopsisBankHitsKey, string(rawHits))
	return err
}

// logAnchorForced пишет пометку forced=true в журнал рождения (B-10, шаг 3).
func (b *builder) logAnchorForced(id int64) {
	if b.logger == nil {
		return
	}
	_ = b.logger.Event("birth", journal.EventAnchorForced,
		journal.Field{Key: "narrative_id", Value: strconv.FormatInt(id, 10)},
		journal.Field{Key: "forced", Value: "true"})
}

// selectAnchor — подбор якоря по чистому косинусу (без лемм-сигнала): прежний
// вход бенча T-17-03 и юнит-тестов. Леммы — selectAnchorWithLemmas.
func selectAnchor(ctx context.Context, embedder models.Embedder, baseDBPath, lang, synopsis string, threshold float64) (anchorResult, error) {
	return selectAnchorWithLemmas(ctx, embedder, baseDBPath, lang, synopsis, threshold, nil)
}

// selectAnchorWithLemmas выбирает нарратив-якорь по косинусной близости
// векторов смысла синопсиса и нарративов базы языка. Близкий — косинус ≥
// threshold; при отсутствии близкого берётся принудительно ближайший с
// пометкой forced (B-10). Леммы синопсиса (шаг 2) добавляют кандидату буст за
// совпадение с текстом нарратива: name, arc_summary, verses.text.
func selectAnchorWithLemmas(ctx context.Context, embedder models.Embedder, baseDBPath, lang, synopsis string, threshold float64, lemmas []string) (anchorResult, error) {
	if threshold <= 0 {
		threshold = defaultMatchThreshold
	}
	synVec, err := embedder.Embed(ctx, synopsis)
	if err != nil {
		return anchorResult{}, fmt.Errorf("birth: эмбеддинг синопсиса: %w", err)
	}

	vecs, err := readNarrativeVectors(baseDBPath, lang)
	if err != nil {
		return anchorResult{}, err
	}
	if len(vecs) == 0 {
		// Пустая база языка base.<lang>.db — дефект запекания T-01-16; отдельной ветки нет (шаг 3).
		return anchorResult{}, fmt.Errorf("birth: в базе языка base.<lang>.db нет векторов нарративов")
	}

	texts, err := readNarrativeTexts(baseDBPath, lang)
	if err != nil {
		return anchorResult{}, err
	}

	best := int64(0)
	bestScore := math.Inf(-1)
	bestSim := math.Inf(-1)
	for id, vec := range vecs {
		if len(vec) != len(synVec) {
			return anchorResult{}, fmt.Errorf("birth: размерность вектора нарратива %d: %d, want %d", id, len(vec), len(synVec))
		}
		sim := cosine(synVec, vec)
		if sim > bestSim {
			bestSim = sim
		}
		// Пометка forced — по чистому косинусу: лемм-сигнал переранжирует
		// кандидатов, но близость косинуса от него не зависит.
		score := sim + anchorLemmaBoost*lemmaShare(lemmas, texts[id])
		// Равные оценки разрешаются меньшим id: порядок обхода map нестабилен.
		if score > bestScore || (score == bestScore && (best == 0 || id < best)) {
			bestScore = score
			best = id
		}
	}
	return anchorResult{narrativeID: best, forced: bestSim < threshold}, nil
}

// readNarrativeTexts читает тексты нарративов языка (name, arc_summary,
// verses.text) — по ним ищется лемм-сигнал синопсиса (шаг 2).
func readNarrativeTexts(baseDBPath, lang string) (map[int64]string, error) {
	d, err := db.OpenReader(baseDBPath)
	if err != nil {
		return nil, fmt.Errorf("birth: открыть базу языка base.<lang>.db для чтения: %w", err)
	}
	defer d.Close()

	rows, err := d.Query(`SELECT n.id, n.name, n.arc_summary,
		COALESCE((SELECT group_concat(v.text, ' ') FROM verses v WHERE v.narrative_id = n.id AND v.lang = ?), '')
		FROM narratives n WHERE n.lang = ?`, lang, lang)
	if err != nil {
		return nil, fmt.Errorf("birth: читать тексты нарративов: %w", err)
	}
	defer rows.Close()

	out := make(map[int64]string)
	for rows.Next() {
		var id int64
		var name, summary, verses string
		if err := rows.Scan(&id, &name, &summary, &verses); err != nil {
			return nil, fmt.Errorf("birth: разбор текста нарратива: %w", err)
		}
		out[id] = name + "\n" + summary + "\n" + verses
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// lemmaShare — доля уникальных лемм синопсиса, найденных в тексте нарратива.
func lemmaShare(lemmas []string, text string) float64 {
	if len(lemmas) == 0 || text == "" {
		return 0
	}
	words := wordSet(text)
	hits := 0
	for _, lemma := range lemmas {
		if _, ok := words[lemma]; ok {
			hits++
		}
	}
	return float64(hits) / float64(len(lemmas))
}

// wordSet — множество слов текста в нижнем регистре (лемма синопсиса ищется
// словом, а не подстрокой).
func wordSet(text string) map[string]struct{} {
	out := make(map[string]struct{})
	for _, w := range strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		out[strings.ToLower(w)] = struct{}{}
	}
	return out
}

// bankHit — запись bank_pool литературной базы, в тексте которой нашлись леммы
// синопсиса (шаг 2, synopsis_bank_hits).
type bankHit struct {
	ID     int64    `json:"id"`
	Kind   string   `json:"kind"`
	Lemmas []string `json:"lemmas"`
}

// readBankHits ищет пересечение лемм синопсиса с банком literary.db (шаг 2):
// якорь остаётся из базы языка (B-08.1), банк только фиксируется в world_meta.
// Литературной базы или банка нет — пустой список, рождение не падает.
func readBankHits(literaryDBPath, lang string, lemmas []string) []bankHit {
	hits := make([]bankHit, 0)
	if literaryDBPath == "" || len(lemmas) == 0 {
		return hits
	}
	d, err := db.OpenReader(literaryDBPath)
	if err != nil {
		return hits
	}
	defer d.Close()

	rows, err := d.Query(`SELECT id, kind, text FROM bank_pool WHERE lang = ? ORDER BY id`, lang)
	if err != nil {
		return hits
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var kind, text string
		if err := rows.Scan(&id, &kind, &text); err != nil {
			return hits
		}
		words := wordSet(text)
		matched := make([]string, 0)
		for _, lemma := range lemmas {
			if _, ok := words[lemma]; ok {
				matched = append(matched, lemma)
			}
		}
		if len(matched) > 0 {
			hits = append(hits, bankHit{ID: id, Kind: kind, Lemmas: matched})
		}
	}
	return hits
}

// readNarrativeVectors читает векторы нарративов языка из базы только на
// чтение: в базе языка секция одна, фильтр lang страхует от смешанной базы.
func readNarrativeVectors(baseDBPath, lang string) (map[int64][]float32, error) {
	d, err := db.OpenReader(baseDBPath)
	if err != nil {
		return nil, fmt.Errorf("birth: открыть базу языка base.<lang>.db для чтения: %w", err)
	}
	defer d.Close()

	rows, err := d.Query(`SELECT owner_id, vec FROM vectors WHERE owner_table = 'narratives' AND lang = ?`, lang)
	if err != nil {
		return nil, fmt.Errorf("birth: читать векторы нарративов: %w", err)
	}
	defer rows.Close()

	out := make(map[int64][]float32)
	for rows.Next() {
		var id int64
		var blob []byte
		if err := rows.Scan(&id, &blob); err != nil {
			return nil, fmt.Errorf("birth: разбор вектора нарратива: %w", err)
		}
		if len(blob)%4 != 0 {
			return nil, fmt.Errorf("birth: вектор нарратива %d: длина %d не кратна 4", id, len(blob))
		}
		vec := make([]float32, len(blob)/4)
		for i := range vec {
			vec[i] = math.Float32frombits(binary.LittleEndian.Uint32(blob[i*4:]))
		}
		out[id] = vec
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// cosine — косинусная близость двух векторов одинаковой размерности.
func cosine(a, b []float32) float64 {
	var dot, na, nb float64
	for i := range a {
		ai := float64(a[i])
		bi := float64(b[i])
		dot += ai * bi
		na += ai * ai
		nb += bi * bi
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}
