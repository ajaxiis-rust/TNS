package birth

import (
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/lemmarpc"
	"tns65/internal/models"
	"tns65/internal/testkit"
)

func TestAnchorNearest(t *testing.T) {
	dir := t.TempDir()
	embed := testkit.NewFakeEmbed()
	ctx := context.Background()
	synVec := synopsisVec(t, embed)

	// Два нарратива: близкий (косинус 1.0) и далёкий (косинус -1.0).
	baseDB := writeAnchorBaseDB(t, filepath.Join(dir, "base.db"), [][]float32{synVec, negate(synVec)})

	got, err := selectAnchor(ctx, embed, baseDB, validAncketa().Lang, validAncketa().Synopsis, 0)
	if err != nil {
		t.Fatalf("selectAnchor: %v", err)
	}
	if got.forced {
		t.Fatal("forced = true, want false (есть близкий нарратив)")
	}
	if got.narrativeID != 1 {
		t.Fatalf("якорь = %d, want 1 (ближайший нарратив)", got.narrativeID)
	}

	// Сквозной путь: якорь записан в world_meta ровно один раз.
	res, err := Birth(validAncketa(), Config{WorldsRoot: dir, BaseDBPath: baseDB, Embed: embed})
	if err != nil {
		t.Fatalf("Birth: %v", err)
	}
	ids := anchorIDs(t, res.WorldDB)
	if len(ids) != 1 {
		t.Fatalf("якорей в world_meta: %d, want 1", len(ids))
	}
	if ids[0] != 1 {
		t.Fatalf("якорь в world_meta = %d, want 1", ids[0])
	}
}

func TestAnchorForced(t *testing.T) {
	dir := t.TempDir()
	embed := testkit.NewFakeEmbed()
	ctx := context.Background()
	synVec := synopsisVec(t, embed)

	// Набор без близких: косинусы -1.0 и ≈0.3 — оба ниже порога 0.5.
	far1 := negate(synVec)
	far2 := combine(synVec, orthUnit(synVec), 0.3, 0.95)
	baseDB := writeAnchorBaseDB(t, filepath.Join(dir, "base.db"), [][]float32{far1, far2})

	got, err := selectAnchor(ctx, embed, baseDB, validAncketa().Lang, validAncketa().Synopsis, 0)
	if err != nil {
		t.Fatalf("selectAnchor: %v", err)
	}
	if !got.forced {
		t.Fatal("forced = false, want true (близких нет)")
	}
	if got.narrativeID != 2 {
		t.Fatalf("якорь = %d, want 2 (ближайший из далёких)", got.narrativeID)
	}

	// Пометка forced=true попадает в журнал рождения.
	logPath := filepath.Join(dir, "journal.log")
	logger, err := journal.New(logPath)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Birth(validAncketa(), Config{WorldsRoot: dir, BaseDBPath: baseDB, Embed: embed, Logger: logger})
	if err != nil {
		t.Fatalf("Birth: %v", err)
	}
	if ids := anchorIDs(t, res.WorldDB); len(ids) != 1 || ids[0] != 2 {
		t.Fatalf("якорь в world_meta = %v, want [2]", ids)
	}
	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	log := string(raw)
	if !strings.Contains(log, journal.EventAnchorForced) {
		t.Fatalf("журнал не содержит пометку %q: %s", journal.EventAnchorForced, log)
	}
	if !strings.Contains(log, `"key":"forced","value":"true"`) {
		t.Fatalf("журнал не содержит forced=true: %s", log)
	}
}

// TestAnchorLangFilter — базы теперь свои на язык (base.<lang>.db): векторы
// чужого языка не участвуют в подборе якоря.
func TestAnchorLangFilter(t *testing.T) {
	dir := t.TempDir()
	embed := testkit.NewFakeEmbed()
	vec := synopsisVec(t, embed)

	baseDB := filepath.Join(dir, "base.en.db")
	w, err := db.OpenWriter(baseDB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Exec(testkit.BaseSchema()); err != nil {
		t.Fatal(err)
	}
	res, err := w.Exec(`INSERT INTO narratives (name, arc_summary, lang, created_at) VALUES (?,?,?,?)`,
		"n1", "arc 1", "en", "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Exec(`INSERT INTO vectors (owner_table, owner_id, model, dim, lang, source_text, vec, created_at) VALUES (?,?,?,?,?,?,?,?)`,
		"narratives", id, "bge-m3", models.EmbedDim, "en", "arc 1", float32Blob(vec), "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	// Вектор есть, но язык чужой — векторов языка анкеты нет, отказ.
	if _, err := selectAnchor(context.Background(), embed, baseDB, "ru", validAncketa().Synopsis, 0); err == nil {
		t.Fatal("selectAnchor с чужим языком ошибку не вернул")
	}
	got, err := selectAnchor(context.Background(), embed, baseDB, "en", validAncketa().Synopsis, 0)
	if err != nil {
		t.Fatalf("selectAnchor: %v", err)
	}
	if got.narrativeID != 1 || got.forced {
		t.Fatalf("якорь = %+v, want narrativeID=1 forced=false", got)
	}
}

func TestAnchorNoLLM(t *testing.T) {
	dir := t.TempDir()
	embed := testkit.NewFakeEmbed()
	slot := testkit.NewFakeSlot() // слот генерации: подбор якоря его не должен вызывать.
	baseDB := testBaseDB(t, dir)

	res, err := Birth(validAncketa(), Config{WorldsRoot: dir, BaseDBPath: baseDB, Embed: embed})
	if err != nil {
		t.Fatalf("Birth: %v", err)
	}
	if embed.Calls() != 1 {
		t.Fatalf("вызовов эмбеддера: %d, want 1 (только синопсис)", embed.Calls())
	}
	if slot.Calls() != 0 {
		t.Fatalf("вызовов слота генерации: %d, want 0", slot.Calls())
	}
	if ids := anchorIDs(t, res.WorldDB); len(ids) != 1 {
		t.Fatalf("якорей в world_meta: %d, want 1", len(ids))
	}
}

// testBaseDB — фикстурная base.db с одним нарративом и вектором dim=1024
// (T-02-07, шаг 2): юнит-тесты рождения не зависят от запечённого сида T-01-16.
func testBaseDB(t *testing.T, dir string) string {
	t.Helper()
	vec := make([]float32, models.EmbedDim)
	vec[0] = 1
	return writeAnchorBaseDB(t, filepath.Join(dir, "base.db"), [][]float32{vec})
}

// writeAnchorBaseDB создаёт base.db с нарративами и их векторами из vecs и
// возвращает путь. Векторы обязаны иметь dim=1024.
func writeAnchorBaseDB(t *testing.T, path string, vecs [][]float32) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	w, err := db.OpenWriter(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Exec(testkit.BaseSchema()); err != nil {
		_ = w.Close()
		t.Fatal(err)
	}
	for i, v := range vecs {
		if len(v) != models.EmbedDim {
			t.Fatalf("вектор фикстуры %d dim=%d, want %d", i+1, len(v), models.EmbedDim)
		}
		res, err := w.Exec(`INSERT INTO narratives (name, arc_summary, lang, created_at) VALUES (?,?,?,?)`,
			fmt.Sprintf("n%d", i+1), fmt.Sprintf("arc %d", i+1), "ru", "2026-01-01T00:00:00Z")
		if err != nil {
			t.Fatal(err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Exec(`INSERT INTO vectors (owner_table, owner_id, model, dim, lang, source_text, vec, created_at) VALUES (?,?,?,?,?,?,?,?)`,
			"narratives", id, "bge-m3", models.EmbedDim, "ru", fmt.Sprintf("arc %d", i+1), float32Blob(v), "2026-01-01T00:00:00Z"); err != nil {
			_ = w.Close()
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	writeFixtureSHA256(t, path)
	return path
}

// anchorIDs читает значения якоря из world_meta.
func anchorIDs(t *testing.T, worldDB string) []int64 {
	t.Helper()
	d := openReader(t, worldDB)
	rows, err := d.Query(`SELECT value FROM world_meta WHERE "key" = ?`, anchorKey)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			t.Fatal(err)
		}
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			t.Fatalf("значение якоря %q не число: %v", raw, err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return ids
}

// synopsisVec — вектор синопсиса анкеты через подставной эмбеддер; dim=1024.
func synopsisVec(t *testing.T, embed models.Embedder) []float32 {
	t.Helper()
	vec, err := embed.Embed(context.Background(), validAncketa().Synopsis)
	if err != nil {
		t.Fatal(err)
	}
	if len(vec) != models.EmbedDim {
		t.Fatalf("вектор синопсиса dim=%d, want %d", len(vec), models.EmbedDim)
	}
	return vec
}

func float32Blob(v []float32) []byte {
	buf := make([]byte, len(v)*4)
	for i, f := range v {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(f))
	}
	return buf
}

func negate(v []float32) []float32 {
	out := make([]float32, len(v))
	for i, f := range v {
		out[i] = -f
	}
	return out
}

// orthUnit — единичный вектор, ортогональный v.
func orthUnit(v []float32) []float32 {
	n := len(v)
	out := make([]float32, n)
	i := 0
	for i < n && v[i] == 0 {
		i++
	}
	j := i + 1
	if j >= n {
		j = 0
	}
	out[i] = v[j]
	out[j] = -v[i]
	return normalize(out)
}

// combine — нормированная сумма wa*a + wb*b.
func combine(a, b []float32, wa, wb float32) []float32 {
	out := make([]float32, len(a))
	for i := range a {
		out[i] = wa*a[i] + wb*b[i]
	}
	return normalize(out)
}

func normalize(v []float32) []float32 {
	var sumSq float64
	for _, f := range v {
		sumSq += float64(f) * float64(f)
	}
	norm := float32(math.Sqrt(sumSq))
	if norm == 0 {
		v[0] = 1
		return v
	}
	for i := range v {
		v[i] /= norm
	}
	return v
}

// TestAnchorLemmaBoost — шаг 2: нарратив с леммами синопсиса в стихе
// выигрывает у чуть более близкого по косинусу, но без пересечения лемм.
func TestAnchorLemmaBoost(t *testing.T) {
	dir := t.TempDir()
	embed := testkit.NewFakeEmbed()
	ctx := context.Background()
	synVec := synopsisVec(t, embed)
	lemmas := []string{"тьма", "свет", "источник"}

	// id1 — косинус 0.90, лемм синопсиса в текстах нет;
	// id2 — косинус 0.85, но леммы синопсиса есть в стихе.
	baseDB := writeLemmaBaseDB(t, filepath.Join(dir, "base.db"), []lemmaNarrative{
		{name: "n1", arc: "поход через степь", vector: combine(synVec, orthUnit(synVec), 0.90, 0.43589)},
		{name: "n2", arc: "поиск", verse: "над долиной встаёт тьма, гаснет свет и молчит источник",
			vector: combine(synVec, orthUnit(synVec), 0.85, 0.52678)},
	})

	got, err := selectAnchorWithLemmas(ctx, embed, baseDB, validAncketa().Lang, validAncketa().Synopsis, 0, nil)
	if err != nil {
		t.Fatalf("selectAnchor без лемм: %v", err)
	}
	if got.narrativeID != 1 {
		t.Fatalf("без лемм якорь = %d, want 1 (ближайший по косинусу)", got.narrativeID)
	}

	got, err = selectAnchorWithLemmas(ctx, embed, baseDB, validAncketa().Lang, validAncketa().Synopsis, 0, lemmas)
	if err != nil {
		t.Fatalf("selectAnchor с леммами: %v", err)
	}
	if got.narrativeID != 2 {
		t.Fatalf("с леммами якорь = %d, want 2 (пересечение лемм)", got.narrativeID)
	}
	if got.forced {
		t.Fatal("forced = true, want false: косинус лучшего кандидата выше порога")
	}
}

// fakeSynopsisLemmatizer — подставной лемматизатор синопсиса (шаг 2): лемма —
// слово в нижнем регистре. Поле err — отказ лемматизации.
type fakeSynopsisLemmatizer struct{ err error }

func (f fakeSynopsisLemmatizer) Lemmatize(text string) ([]lemmarpc.Token, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make([]lemmarpc.Token, 0)
	for _, w := range strings.Fields(text) {
		w = strings.ToLower(strings.Trim(w, ".,;:!?«»()"))
		if w == "" {
			continue
		}
		out = append(out, lemmarpc.Token{Form: w, Lemma: w})
	}
	return out, nil
}

// TestAnchorSynopsisLemmas — шаг 2: рождение с живым лемматизатором пишет
// world_meta.synopsis_lemmas и synopsis_bank_hits; без лемматизатора и при его
// отказе якорь назначается как раньше, ключей лемм нет.
func TestAnchorSynopsisLemmas(t *testing.T) {
	dir := t.TempDir()

	// Банк литературной базы: запись с леммами синопсиса — пересечение обязано
	// попасть в world_meta. Путь совпадает с b.literaryDB: <WorldsRoot>/literary.db.
	litDB := filepath.Join(dir, "literary.db")
	lw, err := db.OpenWriter(litDB)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(lw, "literary", "shared"); err != nil {
		_ = lw.Close()
		t.Fatal(err)
	}
	if _, err := lw.Exec(`INSERT INTO bank_pool (kind, text, lang, tags, trust_level, origin, created_at) VALUES (?,?,?,?,?,?,?)`,
		"drama", "Видит тьмы предел и ищет света край", "ru", "[]", 2, "тест", "2026-01-01T00:00:00Z"); err != nil {
		_ = lw.Close()
		t.Fatal(err)
	}
	if err := lw.Close(); err != nil {
		t.Fatal(err)
	}

	res, err := Birth(validAncketa(), Config{
		WorldsRoot: dir,
		BaseDBPath: testBaseDB(t, dir),
		Embed:      testkit.NewFakeEmbed(),
		Lemmatizer: fakeSynopsisLemmatizer{},
	})
	if err != nil {
		t.Fatalf("Birth: %v", err)
	}
	d := openReader(t, res.WorldDB)
	var lemmas []string
	if err := json.Unmarshal([]byte(metaValue(t, d, synopsisLemmasKey)), &lemmas); err != nil {
		t.Fatalf("разбор synopsis_lemmas: %v", err)
	}
	if len(lemmas) == 0 {
		t.Fatal("synopsis_lemmas пуст при живом лемматизаторе")
	}
	var hits []bankHit
	if err := json.Unmarshal([]byte(metaValue(t, d, synopsisBankHitsKey)), &hits); err != nil {
		t.Fatalf("разбор synopsis_bank_hits: %v", err)
	}
	if len(hits) != 1 || hits[0].Kind != "drama" {
		t.Fatalf("synopsis_bank_hits = %+v, want одна запись банка drama", hits)
	}
	if got := strings.Join(hits[0].Lemmas, ","); got != "света,ищет,тьмы" {
		t.Fatalf("леммы пересечения банка = %q, want %q", got, "света,ищет,тьмы")
	}
	if ids := anchorIDs(t, res.WorldDB); len(ids) != 1 || ids[0] == 0 {
		t.Fatalf("якорь = %v, want ровно один непустой", ids)
	}

	for _, l := range []Lemmatizer{nil, fakeSynopsisLemmatizer{err: errors.New("нет словаря")}} {
		dir := t.TempDir()
		res, err := Birth(validAncketa(), Config{
			WorldsRoot: dir,
			BaseDBPath: testBaseDB(t, dir),
			Embed:      testkit.NewFakeEmbed(),
			Lemmatizer: l,
		})
		if err != nil {
			t.Fatalf("Birth без лемм-сигнала: %v", err)
		}
		d := openReader(t, res.WorldDB)
		if !metaValueAbsent(t, d, synopsisLemmasKey) || !metaValueAbsent(t, d, synopsisBankHitsKey) {
			t.Fatal("ключи лемм записаны без лемматизатора")
		}
		if ids := anchorIDs(t, res.WorldDB); len(ids) != 1 || ids[0] == 0 {
			t.Fatalf("якорь без лемм = %v, want ровно один непустой", ids)
		}
	}
}

// lemmaNarrative — нарратив фикстуры с лемм-сигналом: тексты и вектор.
type lemmaNarrative struct {
	name   string
	arc    string
	verse  string
	vector []float32
}

// writeLemmaBaseDB создаёт base.db с нарративами заданных текстов и векторов
// dim=1024: фикстура лемм-сигнала не зависит от запечённого сида.
func writeLemmaBaseDB(t *testing.T, path string, narratives []lemmaNarrative) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	w, err := db.OpenWriter(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Exec(testkit.BaseSchema()); err != nil {
		_ = w.Close()
		t.Fatal(err)
	}
	for i, n := range narratives {
		if len(n.vector) != models.EmbedDim {
			_ = w.Close()
			t.Fatalf("вектор фикстуры %d dim=%d, want %d", i+1, len(n.vector), models.EmbedDim)
		}
		res, err := w.Exec(`INSERT INTO narratives (name, arc_summary, lang, created_at) VALUES (?,?,?,?)`,
			n.name, n.arc, validAncketa().Lang, "2026-01-01T00:00:00Z")
		if err != nil {
			_ = w.Close()
			t.Fatal(err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			_ = w.Close()
			t.Fatal(err)
		}
		if n.verse != "" {
			if _, err := w.Exec(`INSERT INTO verses (narrative_id, text, lang, ord) VALUES (?,?,?,?)`,
				id, n.verse, validAncketa().Lang, 1); err != nil {
				_ = w.Close()
				t.Fatal(err)
			}
		}
		if _, err := w.Exec(`INSERT INTO vectors (owner_table, owner_id, model, dim, lang, source_text, vec, created_at) VALUES (?,?,?,?,?,?,?,?)`,
			"narratives", id, "bge-m3", models.EmbedDim, validAncketa().Lang, n.name, float32Blob(n.vector), "2026-01-01T00:00:00Z"); err != nil {
			_ = w.Close()
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	writeFixtureSHA256(t, path)
	return path
}

// metaValueAbsent — ключа world_meta нет (проверка деградации без лемм).
func metaValueAbsent(t *testing.T, d *sql.DB, key string) bool {
	t.Helper()
	var raw string
	err := d.QueryRow(`SELECT value FROM world_meta WHERE "key" = ?`, key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return true
	}
	if err != nil {
		t.Fatalf("world_meta %s: %v", key, err)
	}
	return false
}
