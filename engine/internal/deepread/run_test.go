package deepread_test

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"tns65/internal/db"
	"tns65/internal/deepread"
	"tns65/internal/prompts"
	"tns65/internal/testkit"
)

// TestRunPipeline — приёмка T-14-13: полный прогон разбора книги пишет все пять
// таблиц разбора и векторы literary (персонажи, сцены, якоря), повторный прогон
// по неизменному ключу новых строк не даёт, сводка в forge_log kind='deepread'
// сходится с содержимым таблиц.
func TestRunPipeline(t *testing.T) {
	root := findEngineRoot()
	if root == "" {
		t.Fatal("корень движка не найден")
	}
	packDir := filepath.Join(root, "packs", "ru")
	if residentBinary(t, packDir) == "" {
		t.Skip("бинарник резидента лемматизатора недоступен")
	}

	lit, bookID := newTestLiterary(t)
	world := newTestWorld(t)

	texts := []string{
		"Золотой дворец стоял на холме. Иван молчал от страха.",
		"Золотого дворца сияли окна. Иван ждал.",
		"Иван вышел из дворца. Он шёл тихо и задумчиво.",
		"Спустя день Тёмный лес шумел вокруг. Марья бежала.",
		"Тёмный лес молчал. Марья стояла тихо.",
		"Марья слушала лес. Она думала задумчиво.",
		"Спустя два дня Золотой дворец опустел. Иван вернулся тихо.",
		"Золотой дворец затих. Иван и Марья молчали задумчиво.",
	}
	chunkIDs := insertSceneChunks(t, lit, world, bookID, texts)

	// Карта персонажей: окна Ивана и Марьи не пересекаются — слияния нет.
	insertRunCharacter(t, lit, bookID, "Иван", map[int]int64{0: 2, 1: 3, 2: 1}, chunkIDs)
	insertRunCharacter(t, lit, bookID, "Марья", map[int]int64{3: 2, 4: 3, 5: 1}, chunkIDs)

	chunks := make([]deepread.RunChunk, len(texts))
	for i, id := range chunkIDs {
		chunks[i] = deepread.RunChunk{ID: id, Ord: i, Chapter: "1", Text: texts[i]}
	}

	slot := testkit.NewFakeSlot()
	first, err := deepread.RunPipeline(lit, world, deepread.RunInput{
		BookID:     bookID,
		Chunks:     chunks,
		PackDir:    packDir,
		ConfigPath: filepath.Join(root, "config.yaml"),
		Slot:       slot,
		Now:        "2026-11-14T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("RunPipeline: %v", err)
	}
	if first.Skipped {
		t.Fatalf("первый прогон пропущен: %s", first.Reason)
	}

	// Пять таблиц разбора: теги, места, сцены, стиль, staging.
	tagRows := countRows(t, lit, `SELECT COUNT(*) FROM book_chunk_tag`)
	if tagRows != len(texts)*len(deepread.DictionaryKeys) {
		t.Errorf("строк book_chunk_tag = %d, want %d (чанк × ключ словаря)", tagRows, len(texts)*len(deepread.DictionaryKeys))
	}
	if n := countRows(t, lit, `SELECT COUNT(*) FROM book_place WHERE book_id = ?`, bookID); n == 0 {
		t.Error("book_place: мест нет")
	}
	if n := countRows(t, lit, `SELECT COUNT(*) FROM book_scene WHERE book_id = ?`, bookID); n == 0 {
		t.Error("book_scene: сцен нет")
	}
	if n := countRows(t, lit, `SELECT COUNT(*) FROM book_style WHERE book_id = ?`, bookID); n != 1 {
		t.Errorf("строк book_style = %d, want 1", n)
	}
	if n := countRows(t, lit, `SELECT COUNT(*) FROM dict_staging WHERE book_id = ?`, bookID); n == 0 {
		t.Error("dict_staging: кандидатов нет")
	}

	// Векторы литературной базы: персонажи, сцены, якоря словарей.
	for _, table := range []string{deepread.CharacterVectorTable, "book_scene", deepread.DictAnchorTable} {
		if n := countVectors(t, lit, table); n == 0 {
			t.Errorf("векторов owner_table=%q нет", table)
		}
	}

	// Сводка сходится с содержимым таблиц и вызовами слота.
	summary := readRunSummary(t, lit)
	if summary.Chunks != len(texts) {
		t.Errorf("сводка: чанков %d, want %d", summary.Chunks, len(texts))
	}
	if summary.Scenes != countRows(t, lit, `SELECT COUNT(*) FROM book_scene WHERE book_id = ?`, bookID) {
		t.Errorf("сводка: сцен %d, таблица %d", summary.Scenes,
			countRows(t, lit, `SELECT COUNT(*) FROM book_scene WHERE book_id = ?`, bookID))
	}
	if summary.Characters != countRows(t, lit, `SELECT COUNT(*) FROM book_character WHERE book_id = ?`, bookID) {
		t.Errorf("сводка: персонажей %d, таблица %d", summary.Characters,
			countRows(t, lit, `SELECT COUNT(*) FROM book_character WHERE book_id = ?`, bookID))
	}
	if summary.Staging != countRows(t, lit, `SELECT COUNT(*) FROM dict_staging WHERE book_id = ?`, bookID) {
		t.Errorf("сводка: кандидатов staging %d, таблица %d", summary.Staging,
			countRows(t, lit, `SELECT COUNT(*) FROM dict_staging WHERE book_id = ?`, bookID))
	}
	bandTotal := 0
	for _, bands := range summary.Bands {
		for _, n := range bands {
			bandTotal += n
		}
	}
	if bandTotal != tagRows {
		t.Errorf("сводка: полосы %d, таблица book_chunk_tag %d", bandTotal, tagRows)
	}
	if summary.SlotCalls != slot.Calls() {
		t.Errorf("сводка: вызовов слота %d, слот вызван %d", summary.SlotCalls, slot.Calls())
	}
	if summary.Bands[deepread.KeyErotic] == nil {
		t.Error("сводка: нет полос категории erotic")
	}

	// Повторный прогон по неизменному ключу: пропуск и ни одной новой строки.
	before := countRows(t, lit, `SELECT COUNT(*) FROM book_chunk_tag`) +
		countRows(t, lit, `SELECT COUNT(*) FROM book_place`) +
		countRows(t, lit, `SELECT COUNT(*) FROM book_scene`) +
		countRows(t, lit, `SELECT COUNT(*) FROM book_style`) +
		countRows(t, lit, `SELECT COUNT(*) FROM dict_staging`) +
		countVectors(t, lit, deepread.CharacterVectorTable) +
		countVectors(t, lit, "book_scene") +
		countVectors(t, lit, deepread.DictAnchorTable)
	second, err := deepread.RunPipeline(lit, world, deepread.RunInput{
		BookID:     bookID,
		Chunks:     chunks,
		PackDir:    packDir,
		ConfigPath: filepath.Join(root, "config.yaml"),
		Slot:       slot,
	})
	if err != nil {
		t.Fatalf("RunPipeline (повтор): %v", err)
	}
	if !second.Skipped || second.Reason != deepread.ReasonUnchangedKey {
		t.Fatalf("повторный прогон: skipped=%v, reason=%q", second.Skipped, second.Reason)
	}
	after := countRows(t, lit, `SELECT COUNT(*) FROM book_chunk_tag`) +
		countRows(t, lit, `SELECT COUNT(*) FROM book_place`) +
		countRows(t, lit, `SELECT COUNT(*) FROM book_scene`) +
		countRows(t, lit, `SELECT COUNT(*) FROM book_style`) +
		countRows(t, lit, `SELECT COUNT(*) FROM dict_staging`) +
		countVectors(t, lit, deepread.CharacterVectorTable) +
		countVectors(t, lit, "book_scene") +
		countVectors(t, lit, deepread.DictAnchorTable)
	if after != before {
		t.Errorf("повторный прогон добавил строк: было %d, стало %d", before, after)
	}
	if n := countRunSummaries(t, lit); n != 1 {
		t.Errorf("сводок kind='deepread' в forge_log = %d, want 1", n)
	}
}

// TestRunPipelineWindows — врезка окон (T-22-09): RunPipeline отдаёт эмбеддер
// окнам персонажей, вектор персонажа строится по тексту окна, а не чанка; фазы
// Stage доходят до задачи роя по порядку слоёв.
func TestRunPipelineWindows(t *testing.T) {
	root := findEngineRoot()
	if root == "" {
		t.Fatal("корень движка не найден")
	}
	packDir := filepath.Join(root, "packs", "ru")
	if residentBinary(t, packDir) == "" {
		t.Skip("бинарник резидента лемматизатора недоступен")
	}

	lit, bookID := newTestLiterary(t)
	world := newTestWorld(t)

	// Два абзаца в чанке: окно упоминания — первый абзац, а не весь чанк.
	texts := []string{
		"Иван молчал.\nДворец стоял на холме.",
		"Марья бежала.\nЛес шумел вокруг.",
	}
	chunkIDs := insertSceneChunks(t, lit, world, bookID, texts)
	insertRunCharacter(t, lit, bookID, "Иван", map[int]int64{0: 2}, chunkIDs)
	insertRunCharacter(t, lit, bookID, "Марья", map[int]int64{1: 2}, chunkIDs)

	configPath := filepath.Join(t.TempDir(), "config.yaml")
	data := "deepread:\n  alias_auto_merge: true\n  window_chars: 600\n  window_paragraphs: 1\n"
	if err := os.WriteFile(configPath, []byte(data), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	chunks := make([]deepread.RunChunk, len(texts))
	for i, id := range chunkIDs {
		chunks[i] = deepread.RunChunk{ID: id, Ord: i, Chapter: "1", Text: texts[i]}
	}

	emb := newWindowEmbed()
	var phases []string
	report, err := deepread.RunPipeline(lit, world, deepread.RunInput{
		BookID:     bookID,
		Chunks:     chunks,
		PackDir:    packDir,
		ConfigPath: configPath,
		Slot:       testkit.NewFakeSlot(),
		Now:        "2026-11-29T00:00:00Z",
		Stage:      func(name string) { phases = append(phases, name) },
		Embedder:   emb,
	})
	if err != nil {
		t.Fatalf("RunPipeline: %v", err)
	}

	wantPhases := []string{
		"словари и леммы",
		"персонажи",
		"сцены",
		"стиль книги",
		"словарные кандидаты",
		"спорные места",
	}
	if strings.Join(phases, "|") != strings.Join(wantPhases, "|") {
		t.Errorf("фазы Stage = %v, want %v", phases, wantPhases)
	}

	// Окна ушли в эмбеддер своим текстом: прогон без врезки эмбеддер окон не
	// получает вовсе, и в списке остаются только тексты смыслового слоя.
	for _, window := range []string{"Иван молчал.", "Марья бежала."} {
		if !hasText(emb.texts, window) {
			t.Errorf("эмбеддер не получил текст окна %q: %v", window, emb.texts)
		}
	}

	// Вектор героя — центроид окна: тот же эмбеддер отдельным вызовом.
	var characterID int64
	if err := lit.QueryRow(`SELECT id FROM book_character WHERE book_id = ? AND name = ?`,
		bookID, "Иван").Scan(&characterID); err != nil {
		t.Fatalf("SELECT персонажа: %v", err)
	}
	var blob []byte
	if err := lit.QueryRow(`SELECT vec FROM vectors WHERE owner_table = ? AND owner_id = ?`,
		deepread.CharacterVectorTable, characterID).Scan(&blob); err != nil {
		t.Fatalf("SELECT вектор персонажа: %v", err)
	}
	want, err := emb.base.Embed(context.Background(), "Иван молчал.")
	if err != nil {
		t.Fatalf("Embed окна: %v", err)
	}
	if len(blob) != len(want)*4 {
		t.Fatalf("BLOB вектора %d байт, want %d", len(blob), len(want)*4)
	}
	for i := range want {
		got := math.Float32frombits(binary.LittleEndian.Uint32(blob[i*4:]))
		if got != want[i] {
			t.Fatalf("компонент вектора %d = %g, want %g: вектор построен не по окну", i, got, want[i])
		}
	}

	if report.Summary.Characters != 2 {
		t.Errorf("персонажей в сводке %d, want 2", report.Summary.Characters)
	}
}

// hasText проверяет текст в списке.
func hasText(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

// promptRecorder — слот, запоминающий промпты: по ним видно, чью таблицу
// шаблонов получил прогон.
type promptRecorder struct {
	mu      sync.Mutex
	prompts []string
}

// Generate записывает промпт и отвечает пустой строкой: ответ разбору не нужен.
func (s *promptRecorder) Generate(_ context.Context, _, prompt string) (string, error) {
	s.mu.Lock()
	s.prompts = append(s.prompts, prompt)
	s.mu.Unlock()
	return "", nil
}

// snapshot отдаёт копию записанных промптов.
func (s *promptRecorder) snapshot() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.prompts...)
}

// TestRunPipelinePromptTables — T-24-05: прогон получает таблицу промптов
// снимком, параллельные прогоны разных паков не видят чужих шаблонов, общая
// таблица процесса остаётся прежней.
func TestRunPipelinePromptTables(t *testing.T) {
	root := findEngineRoot()
	if root == "" {
		t.Fatal("корень движка не найден")
	}
	packDir := filepath.Join(root, "packs", "ru")
	if residentBinary(t, packDir) == "" {
		t.Skip("бинарник резидента лемматизатора недоступен")
	}

	texts := []string{
		"Золотой дворец стоял на холме. Иван молчал от страха.",
		"Золотого дворца сияли окна. Иван ждал.",
		"Иван вышел из дворца. Он шёл тихо и задумчиво.",
		"Спустя день Тёмный лес шумел вокруг. Марья бежала.",
		"Тёмный лес молчал. Марья стояла тихо.",
		"Марья слушала лес. Она думала задумчиво.",
		"Спустя два дня Золотой дворец опустел. Иван вернулся тихо.",
		"Золотой дворец затих. Иван и Марья молчали задумчиво.",
	}
	markers := []string{"PACK-A", "PACK-B"}
	slots := []*promptRecorder{{}, {}}
	litDBs := make([]*db.Handle, len(markers))
	worlds := make([]*db.Handle, len(markers))
	inputs := make([]deepread.RunInput, len(markers))
	for i := range markers {
		lit, bookID := newTestLiterary(t)
		world := newTestWorld(t)
		chunkIDs := insertSceneChunks(t, lit, world, bookID, texts)
		insertRunCharacter(t, lit, bookID, "Иван", map[int]int64{0: 2, 1: 3, 2: 1}, chunkIDs)
		insertRunCharacter(t, lit, bookID, "Марья", map[int]int64{3: 2, 4: 3, 5: 1}, chunkIDs)
		chunks := make([]deepread.RunChunk, len(texts))
		for j, id := range chunkIDs {
			chunks[j] = deepread.RunChunk{ID: id, Ord: j, Chapter: "1", Text: texts[j]}
		}
		litDBs[i], worlds[i] = lit, world
		inputs[i] = deepread.RunInput{
			BookID:     bookID,
			Chunks:     chunks,
			PackDir:    packDir,
			ConfigPath: filepath.Join(root, "config.yaml"),
			Slot:       slots[i],
			Prompts: prompts.Table{
				"dispute":       markers[i] + "\n{questions}",
				"sense_dispute": markers[i] + "\n{questions}",
			},
			Now: "2026-11-29T00:00:00Z",
		}
	}

	// Общая таблица процесса: прогоны её не должны переписывать.
	prompts.Set(map[string]string{"dispute": "PROCESS\n{questions}", "sense_dispute": "PROCESS\n{questions}"})
	t.Cleanup(func() { prompts.Set(nil) })

	var wg sync.WaitGroup
	errs := make(chan error, len(inputs))
	for i := range inputs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := deepread.RunPipeline(litDBs[i], worlds[i], inputs[i]); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("RunPipeline: %v", err)
	}

	for i := range markers {
		got := slots[i].snapshot()
		if len(got) == 0 {
			t.Fatalf("прогон %s не задал слоту ни одного вопроса", markers[i])
		}
		other := markers[1-i]
		for _, prompt := range got {
			if !strings.Contains(prompt, markers[i]) {
				t.Fatalf("прогон %s не увидел свой шаблон: %q", markers[i], prompt)
			}
			if strings.Contains(prompt, other) || strings.Contains(prompt, "PROCESS") {
				t.Fatalf("прогон %s увидел чужой шаблон: %q", markers[i], prompt)
			}
		}
	}
	if got := prompts.Text("dispute", ""); got != "PROCESS\n{questions}" {
		t.Fatalf("общая таблица промптов изменилась прогоном: %q", got)
	}
}

// insertRunCharacter пишет героя карты и его упоминания по чанкам.
func insertRunCharacter(t *testing.T, lit *db.Handle, bookID int64, name string, mentions map[int]int64, chunkIDs []int64) {
	t.Helper()
	var first, last, total int64
	for ord, count := range mentions {
		if first == 0 || chunkIDs[ord] < first {
			first = chunkIDs[ord]
		}
		if chunkIDs[ord] > last {
			last = chunkIDs[ord]
		}
		total += count
	}
	res, err := lit.Exec("book_character",
		`INSERT INTO book_character (book_id, name, aliases, confidence, first_chunk, last_chunk, mentions, status, created_at) VALUES (?, ?, '[]', 0.5, ?, ?, ?, 'candidate', '2026-01-01T00:00:00Z')`,
		bookID, name, first, last, total)
	if err != nil {
		t.Fatalf("INSERT book_character %s: %v", name, err)
	}
	characterID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("book_character LastInsertId: %v", err)
	}
	for ord, count := range mentions {
		if err := insertMention(lit, characterID, chunkIDs[ord], count); err != nil {
			t.Fatalf("INSERT mention %s: %v", name, err)
		}
	}
}

// countRows — число строк запроса.
func countRows(t *testing.T, h *db.Handle, query string, args ...any) int {
	t.Helper()
	var n int
	if err := h.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("COUNT (%s): %v", query, err)
	}
	return n
}

// countVectors — число векторов owner_table.
func countVectors(t *testing.T, h *db.Handle, ownerTable string) int {
	t.Helper()
	return countRows(t, h, `SELECT COUNT(*) FROM vectors WHERE owner_table = ?`, ownerTable)
}

// readRunSummary читает последнюю сводку разбора из forge_log.
func readRunSummary(t *testing.T, lit *db.Handle) deepread.Summary {
	t.Helper()
	rows, err := lit.Query(`SELECT task FROM forge_log WHERE kind = ? ORDER BY id DESC`, deepread.KindDeepread)
	if err != nil {
		t.Fatalf("SELECT forge_log: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			t.Fatalf("Scan forge_log: %v", err)
		}
		var summary deepread.Summary
		if err := json.Unmarshal([]byte(raw), &summary); err != nil || summary.Bands == nil {
			continue
		}
		return summary
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("forge_log rows: %v", err)
	}
	t.Fatal("сводка kind='deepread' в forge_log не найдена")
	return deepread.Summary{}
}

// countRunSummaries считает строки forge_log kind='deepread' со сводкой.
func countRunSummaries(t *testing.T, lit *db.Handle) int {
	t.Helper()
	rows, err := lit.Query(`SELECT task FROM forge_log WHERE kind = ?`, deepread.KindDeepread)
	if err != nil {
		t.Fatalf("SELECT forge_log: %v", err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			t.Fatalf("Scan forge_log: %v", err)
		}
		var summary deepread.Summary
		if err := json.Unmarshal([]byte(raw), &summary); err == nil && summary.Bands != nil {
			n++
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("forge_log rows: %v", err)
	}
	return n
}

// TestRunPipelineRelayersOnKey — T-26-03 (D-039): готовность слоёв привязана к
// ключу пересчёта, а не к числу строк. Правка куска перезаписывает хеш строки
// book_chunk и переписывает теги, сцены и стиль; смена модели эмбеддинга
// пересчитывает центроиды; повторный прогон с тем же ключом после обрыва
// продолжает слои (докрутка), а не считает старые строки новой книгой.
func TestRunPipelineRelayersOnKey(t *testing.T) {
	root := findEngineRoot()
	if root == "" {
		t.Fatal("корень движка не найден")
	}
	packDir := filepath.Join(root, "packs", "ru")
	if residentBinary(t, packDir) == "" {
		t.Skip("бинарник резидента лемматизатора недоступен")
	}

	lit, bookID := newTestLiterary(t)
	world := newTestWorld(t)

	texts := []string{
		"Золотой дворец стоял на холме. Иван молчал от страха.",
		"Золотого дворца сияли окна. Иван ждал.",
		"Иван вышел из дворца. Он шёл тихо и задумчиво.",
		"Спустя день Тёмный лес шумел вокруг. Марья бежала.",
		"Тёмный лес молчал. Марья стояла тихо.",
		"Марья слушала лес. Она думала задумчиво.",
		"Спустя два дня Золотой дворец опустел. Иван вернулся тихо.",
		"Золотой дворец затих. Иван и Марья молчали задумчиво.",
	}
	chunkIDs := insertKeyChunks(t, lit, world, bookID, texts)
	insertRunCharacter(t, lit, bookID, "Иван", map[int]int64{0: 2, 1: 3, 2: 1}, chunkIDs)
	insertRunCharacter(t, lit, bookID, "Марья", map[int]int64{3: 2, 4: 3, 5: 1}, chunkIDs)

	configA := writeRunConfig(t, "model-a")
	chunks := runChunksByOrd(texts)
	run := func(configPath, now string) deepread.RunReport {
		t.Helper()
		report, err := deepread.RunPipeline(lit, world, deepread.RunInput{
			BookID:     bookID,
			Chunks:     chunks,
			PackDir:    packDir,
			ConfigPath: configPath,
			Slot:       testkit.NewFakeSlot(),
			Now:        now,
		})
		if err != nil {
			t.Fatalf("RunPipeline (%s): %v", now, err)
		}
		return report
	}

	if first := run(configA, "2026-11-29T00:00:00Z"); first.Skipped {
		t.Fatalf("первый прогон пропущен: %s", first.Reason)
	}
	tagsBefore := scalarInt(t, lit, `SELECT COALESCE(MAX(rowid), 0) FROM book_chunk_tag`)
	if tagsBefore == 0 {
		t.Fatal("первый прогон не написал теги")
	}
	if got := scalarText(t, lit, `SELECT COALESCE(MIN(created_at), '') FROM vectors WHERE owner_table = ?`,
		deepread.SceneVectorTable); got != "2026-11-29T00:00:00Z" {
		t.Fatalf("первый прогон: векторы сцен created_at %q", got)
	}

	// Правка куска: прогон по тому же ord замечает расхождение хеша и
	// переписывает слои, а не оставляет старые строки готовыми.
	edited := append([]string(nil), texts...)
	edited[0] = "Золотой дворец погас на холме. Иван молчал от страха."
	chunks = runChunksByOrd(edited)
	if second := run(configA, "2026-11-29T01:00:00Z"); second.Skipped {
		t.Fatalf("после правки куска прогон пропущен: %s", second.Reason)
	}
	if got, want := scalarText(t, lit, `SELECT text_hash FROM book_chunk WHERE id = ?`, chunkIDs[0]),
		deepread.TextHash(edited[0]); got != want {
		t.Errorf("text_hash правленого куска = %q, want %q", got, want)
	}
	if got := scalarInt(t, lit, `SELECT COALESCE(MIN(rowid), 0) FROM book_chunk_tag`); got <= tagsBefore {
		t.Errorf("теги не переписаны: min rowid %d при прежнем максимуме %d", got, tagsBefore)
	}
	if got := scalarText(t, lit, `SELECT COALESCE(MIN(created_at), '') FROM vectors WHERE owner_table = ?`,
		deepread.SceneVectorTable); got != "2026-11-29T01:00:00Z" {
		t.Errorf("сцены не переписаны: векторы сцен created_at %q", got)
	}
	if got := scalarText(t, lit, `SELECT computed_at FROM book_style WHERE book_id = ?`, bookID); got != "2026-11-29T01:00:00Z" {
		t.Errorf("стиль не переписан: computed_at %q", got)
	}

	// Обрыв после слоёв: в журнале осталась только running-отметка ключа,
	// строки done и сводки нет. Прогон по тому же ключу идёт докруткой.
	marker := newestRunTask(t, lit)
	if _, err := lit.Exec("forge_log", `DELETE FROM forge_log WHERE kind = ?`, deepread.KindDeepread); err != nil {
		t.Fatalf("очистка forge_log: %v", err)
	}
	if _, err := lit.Exec("forge_log",
		`INSERT INTO forge_log (kind, task, status, started_at, finished_at, log_path, package_version) VALUES (?, ?, 'running', '2026-11-29T01:00:00Z', '', '', '')`,
		deepread.KindDeepread, marker); err != nil {
		t.Fatalf("INSERT отметки прогона: %v", err)
	}
	tagsAfter := scalarInt(t, lit, `SELECT COALESCE(MAX(rowid), 0) FROM book_chunk_tag`)
	if third := run(configA, "2026-11-29T02:00:00Z"); third.Skipped {
		t.Fatalf("прогон после обрыва пропущен: %s", third.Reason)
	}
	if got := scalarInt(t, lit, `SELECT COALESCE(MAX(rowid), 0) FROM book_chunk_tag`); got != tagsAfter {
		t.Errorf("докрутка переписала теги: max rowid %d, было %d", got, tagsAfter)
	}
	if got := scalarText(t, lit, `SELECT COALESCE(MIN(created_at), '') FROM vectors WHERE owner_table = ?`,
		deepread.SceneVectorTable); got != "2026-11-29T01:00:00Z" {
		t.Errorf("докрутка переписала сцены: векторы сцен created_at %q", got)
	}
	if got := scalarText(t, lit, `SELECT computed_at FROM book_style WHERE book_id = ?`, bookID); got != "2026-11-29T01:00:00Z" {
		t.Errorf("докрутка переписала стиль: computed_at %q", got)
	}
	if n := countRows(t, lit, `SELECT COUNT(*) FROM forge_log WHERE kind = ? AND status = 'running'`, deepread.KindDeepread); n != 0 {
		t.Errorf("отметок running после успешного прогона = %d, want 0", n)
	}

	// Смена модели эмбеддинга — новый ключ: центроиды и стиль пересчитываются.
	configB := writeRunConfig(t, "model-b")
	if fourth := run(configB, "2026-11-29T03:00:00Z"); fourth.Skipped {
		t.Fatalf("после смены модели эмбеддинга прогон пропущен: %s", fourth.Reason)
	}
	if got := scalarText(t, lit, `SELECT MIN(created_at) FROM vectors WHERE owner_table = ?`,
		deepread.CharacterVectorTable); got != "2026-11-29T03:00:00Z" {
		t.Errorf("центроиды не пересчитаны: created_at %q", got)
	}
	if got := scalarText(t, lit, `SELECT computed_at FROM book_style WHERE book_id = ?`, bookID); got != "2026-11-29T03:00:00Z" {
		t.Errorf("стиль не переписан после смены модели: computed_at %q", got)
	}
}

// insertKeyChunks раскладывает чанки книги с настоящим хешем текста: прогон
// находит строку по (book_id, ord) и сверяет text_hash.
func insertKeyChunks(t *testing.T, lit, world *db.Handle, bookID int64, texts []string) []int64 {
	t.Helper()
	ids := insertSceneChunks(t, lit, world, bookID, texts)
	for i, id := range ids {
		if _, err := lit.Exec("book_chunk",
			`UPDATE book_chunk SET text_hash = ? WHERE id = ?`, deepread.TextHash(texts[i]), id); err != nil {
			t.Fatalf("UPDATE book_chunk.text_hash %d: %v", i, err)
		}
	}
	return ids
}

// runChunksByOrd — чанки прогона без готовых id: строки book_chunk ищутся по
// номеру, поэтому прогон сверяет хеш текста с базой.
func runChunksByOrd(texts []string) []deepread.RunChunk {
	chunks := make([]deepread.RunChunk, len(texts))
	for i, text := range texts {
		chunks[i] = deepread.RunChunk{Ord: i, Chapter: "1", Text: text}
	}
	return chunks
}

// writeRunConfig пишет файл конфигурации с моделью эмбеддинга: смена модели
// меняет ключ пересчёта разбора.
func writeRunConfig(t *testing.T, model string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("llm:\n  embed_model: "+model+"\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(config): %v", err)
	}
	return path
}

// scalarInt — одно целое значение запроса.
func scalarInt(t *testing.T, h *db.Handle, query string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := h.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("SELECT (%s): %v", query, err)
	}
	return n
}

// scalarText — одно текстовое значение запроса.
func scalarText(t *testing.T, h *db.Handle, query string, args ...any) string {
	t.Helper()
	var s string
	if err := h.QueryRow(query, args...).Scan(&s); err != nil {
		t.Fatalf("SELECT (%s): %v", query, err)
	}
	return s
}

// newestRunTask — task последней строки разбора с ключом (RunRecord): по нему
// тест воспроизводит обрыв прогона после слоёв.
func newestRunTask(t *testing.T, lit *db.Handle) string {
	t.Helper()
	rows, err := lit.Query(
		`SELECT task FROM forge_log WHERE kind = ? AND status = 'done' ORDER BY id DESC`, deepread.KindDeepread)
	if err != nil {
		t.Fatalf("SELECT forge_log: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			t.Fatalf("Scan forge_log: %v", err)
		}
		var rec struct {
			Key struct {
				TextHash string `json:"text_hash"`
			} `json:"key"`
		}
		if err := json.Unmarshal([]byte(raw), &rec); err != nil || rec.Key.TextHash == "" {
			continue
		}
		return raw
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("forge_log rows: %v", err)
	}
	t.Fatal("строка разбора с ключом в forge_log не найдена")
	return ""
}
