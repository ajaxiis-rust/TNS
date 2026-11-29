// build.go — сборка карты книги (P12 §5.9, МК-2): оркестратор алгоритма ковки.
// Куски книги → Scan (имена и упоминания) → Describe (описания словарём) →
// ChunkRoles (роли по кускам) → строки book_chunk, book_character,
// book_character_mention и book_character_role. События сборки — начало каста,
// итоги шагов, запись и пропуск повторного прогона — идут в журнал станка
// (источник workshop). Журнал сборки — строка forge_log kind='cast': повтор по
// тем же text_hash и версии словаря карту не пересчитывает.
package cast

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/version"
)

// KindCast — kind строки forge_log о сборке карты книги (писатель forge).
const KindCast = "cast"

// ReasonUnchangedKey — причина пропуска сборки: ключ пересчёта не изменился
// (P12 §5.9 п.6).
const ReasonUnchangedKey = "неизменный ключ"

// buildLang — язык сборки карты: профиль скана, словарь описаний и роли.
const buildLang = "ru"

// buildStatusDone — статус завершённой сборки в forge_log.
const buildStatusDone = "done"

// descriptionsFile — файл словаря описаний в каталоге пака.
const descriptionsFile = "descriptions.json"

// namesFile — файл словаря семей имён в каталоге пака (T-14-28); отсутствие
// файла не ошибка — скан работает без словаря.
const namesFile = "names.txt"

// buildEventSource — источник событий карты в журнале станка: карту книги
// собирает мастерская ковки.
const buildEventSource = "workshop"

// defaultBuildLimit — потолок карты книги: сколько героев пишется по книге.
// Карта — ведущие лица, а не указатель всех заглавных слов прозы: без потолка
// скан отдаёт сотни имён, и описания с ролями считаются по каждому. Потолок —
// данные конфига (P12 §5.9), константа — заводское значение, как
// defaultPromoteLimit.
const defaultBuildLimit = 64

// confirmMentions — порог упоминаний героя для статуса confirmed (P12 §5.9 п.7):
// тот же порог состава сцены (deepread castMinMentions). Герой с меньшим числом
// упоминаний остаётся кандидатом и в мир-фанфик не промоутится.
const confirmMentions = 3

// BuildOptions — вход сборки карты книги: книга реестра, куски с номерами и
// текстом, каталог пака (descriptions.json), версия словаря и клиент
// лемматизации. Lemmatizer nil — скан по заглавным, без лемм и ролей.
type BuildOptions struct {
	BookID      int64
	Chunks      []Chunk
	PackDir     string
	DictVersion string
	Lemmatizer  Lemmatizer
	// Resolver — слот разбора спорных ролей (D-031): ничья маркеров решается
	// им; nil — побеждает первый по алфавиту, а ничья пишется в журнал станка.
	Resolver RoleResolver
	// Names — готовый список имён пака (D-037): подтверждает встреченные имена
	// и добавляет пропущенные; пусто — скан работает только по тексту.
	Names []string
	// Limit — потолок героев карты; 0 — defaultBuildLimit.
	Limit int
	// Now — момент записи в forge_log; пусто — текущее время.
	Now string
	// Logger — журнал станка: начало сборки, итоги шагов, запись карты, пропуск
	// повторного прогона и отказы лемматизатора (источник workshop). nil —
	// события не пишутся.
	Logger *journal.Logger
}

// BuildReport — исход сборки: пропуск по неизменному ключу либо счётчики
// записанного.
type BuildReport struct {
	Skipped    bool
	Reason     string
	Characters int
	Mentions   int
	Roles      int
}

// buildKey — ключ пересчёта карты (P12 §5.9 п.6): книга, текст её кусков и
// версия словарей пака. Строка пишется в forge_log kind='cast' как JSON.
type buildKey struct {
	BookID      int64  `json:"book_id"`
	TextHash    string `json:"text_hash"`
	DictVersion string `json:"dict_version"`
}

// castRow — герой карты с собранными описанием и ролями до записи в базу.
type castRow struct {
	cand   Candidate
	traits map[string]string
	roles  []BookRole
}

// Build собирает карту книги и пишет её в литературную базу хэндлом forge
// (P12 §5.9). Незавершённая сборка повторяется: строки книги перезаписываются
// целиком, forge_log kind='cast' хранит ключ пересчёта — тот же текст с той же
// версией словаря второй раз не разбирается.
func Build(lit *db.Handle, opts BuildOptions) (BuildReport, error) {
	var rep BuildReport
	if lit == nil {
		return rep, errors.New("cast: нет хэндла литературной базы")
	}
	if opts.BookID <= 0 {
		return rep, errors.New("cast: карта книги без книги")
	}
	if len(opts.Chunks) == 0 {
		return rep, errors.New("cast: карта книги без кусков")
	}
	profile, ok := Profile(buildLang)
	if !ok {
		return rep, fmt.Errorf("cast: профиль языка %q не найден", buildLang)
	}
	if opts.Now == "" {
		opts.Now = nowUTC()
	}

	emitEvent(opts.Logger, journal.EventCastStart,
		journal.Field{Key: "book_id", Value: strconv.FormatInt(opts.BookID, 10)},
		journal.Field{Key: "chunks", Value: strconv.Itoa(len(opts.Chunks))})

	key := buildKey{
		BookID:      opts.BookID,
		TextHash:    chunksHash(opts.Chunks),
		DictVersion: opts.DictVersion,
	}
	done, err := builtByKey(lit, key)
	if err != nil {
		return rep, err
	}
	if done {
		rep.Skipped = true
		rep.Reason = ReasonUnchangedKey
		emitEvent(opts.Logger, journal.EventCastSkip,
			journal.Field{Key: "reason", Value: rep.Reason})
		return rep, nil
	}

	chunkIDs, err := ensureChunks(lit, opts.BookID, opts.Chunks)
	if err != nil {
		return rep, err
	}
	families, err := LoadNameFamilies(filepath.Join(opts.PackDir, namesFile))
	if err != nil {
		emitError(opts.Logger, "names", err)
		return rep, err
	}
	cands, err := Scan(opts.Chunks, ScanOptions{
		Lemmatizer:   opts.Lemmatizer,
		Profile:      profile,
		Names:        opts.Names,
		NameFamilies: families,
	})
	if err != nil {
		emitError(opts.Logger, "scan", err)
		return rep, err
	}
	emitEvent(opts.Logger, journal.EventCastScan,
		journal.Field{Key: "candidates", Value: strconv.Itoa(len(cands))})
	limit := opts.Limit
	if limit <= 0 {
		limit = defaultBuildLimit
	}
	cands = topMentions(cands, limit)
	rows, described, err := buildRows(opts, cands)
	if err != nil {
		return rep, err
	}
	emitEvent(opts.Logger, journal.EventCastDescribe,
		journal.Field{Key: "described", Value: strconv.Itoa(described)},
		journal.Field{Key: "roles", Value: strconv.Itoa(roleCount(rows))})

	if err := clearBookCast(lit, opts.BookID); err != nil {
		return rep, err
	}
	for _, row := range rows {
		n, err := writeCastRow(lit, opts.BookID, row, chunkIDs, opts.Now)
		if err != nil {
			return rep, err
		}
		rep.Characters++
		rep.Mentions += n.mentions
		rep.Roles += n.roles
	}
	if err := writeBuildLog(lit, key, opts.Now); err != nil {
		return rep, err
	}
	emitEvent(opts.Logger, journal.EventCastWrite,
		journal.Field{Key: "heroes", Value: strconv.Itoa(rep.Characters)},
		journal.Field{Key: "mentions", Value: strconv.Itoa(rep.Mentions)},
		journal.Field{Key: "roles", Value: strconv.Itoa(rep.Roles)})
	return rep, nil
}

// emitEvent пишет событие карты книги в журнал станка; без журнала — пропуск.
func emitEvent(logger *journal.Logger, event string, fields ...journal.Field) {
	if logger == nil {
		return
	}
	_ = logger.Event(buildEventSource, event, fields...)
}

// emitError пишет отказ шага сборки карты с причиной: ошибка лемматизатора
// видна в журнале станка, а не только в stderr ребёнка ковки.
func emitError(logger *journal.Logger, stage string, err error) {
	emitEvent(logger, journal.EventCastError,
		journal.Field{Key: "stage", Value: stage},
		journal.Field{Key: "error", Value: err.Error()})
}

// roleCount — сколько отрезков ролей собрано по карте до записи.
func roleCount(rows []castRow) int {
	n := 0
	for _, row := range rows {
		n += len(row.roles)
	}
	return n
}

// castCounts — сколько строк карты записал один герой.
type castCounts struct {
	mentions int
	roles    int
}

// buildRows собирает описания и роли кандидатов без записи в базу: словарь
// описаний пака и словарь ролей — данные пакета, слот не нужен (P12 §5.9 п.4-5).
// Возвращает строки и число описанных героев — итог Describe для журнала.
func buildRows(opts BuildOptions, cands []Candidate) ([]castRow, int, error) {
	dict, err := packDescriptions(opts.PackDir)
	if err != nil {
		return nil, 0, err
	}
	// Токенизация — один проход на книгу (D-033): готовые предложения получают
	// и описания, и роли, а не лемматизируются заново на каждом герое.
	sents, err := TokenizeSentences(opts.Chunks, opts.Lemmatizer)
	if err != nil {
		emitError(opts.Logger, "sentences", err)
		return nil, 0, err
	}
	described := make([]Described, 0, len(cands))
	if dict != nil {
		described, err = Describe(sents, cands, dict, DescribeOptions{})
		if err != nil {
			emitError(opts.Logger, "describe", err)
			return nil, 0, err
		}
	}

	roleOpts := RoleOptions{Resolver: opts.Resolver}
	if opts.Resolver == nil {
		roleOpts.OnTie = func(name string, tied []Role) {
			emitEvent(opts.Logger, journal.EventCastTie,
				journal.Field{Key: "hero", Value: name},
				journal.Field{Key: "roles", Value: roleNames(tied)})
		}
	}

	rows := make([]castRow, 0, len(cands))
	for i, c := range cands {
		row := castRow{cand: c}
		if i < len(described) && described[i].Name == c.Name {
			row.traits = described[i].Traits
		}
		crs, err := ChunkRoles(sents, c, DefaultRoleDict(), roleOpts)
		if err != nil {
			emitError(opts.Logger, "roles", err)
			return nil, 0, err
		}
		row.roles = MergeRoles(crs)
		rows = append(rows, row)
	}
	return rows, len(described), nil
}

// roleNames перечисляет роли ничьей через запятую для поля события журнала.
func roleNames(roles []Role) string {
	names := make([]string, len(roles))
	for i, r := range roles {
		names[i] = string(r)
	}
	return strings.Join(names, ",")
}

// writeCastRow пишет героя карты, его упоминания по кускам и роли отрезками.
// Словоформы скана идут в forms, aliases остаётся пустым: эта колонка — результат
// слияния разбора (T-14-19).
func writeCastRow(lit *db.Handle, bookID int64, row castRow, chunkIDs map[int64]int64, now string) (castCounts, error) {
	var counts castCounts
	forms, err := jsonList(row.cand.Aliases)
	if err != nil {
		return counts, fmt.Errorf("cast: словоформы %q: %w", row.cand.Name, err)
	}
	traits, err := jsonList(traitValues(row.traits))
	if err != nil {
		return counts, fmt.Errorf("cast: черты %q: %w", row.cand.Name, err)
	}
	first, last := mentionSpan(row.cand)
	charID, err := InsertCharacter(lit, BookCharacter{
		BookID:      bookID,
		Name:        row.cand.Name,
		Forms:       forms,
		Description: traitsText(row.traits),
		Traits:      traits,
		Confidence:  mentionConfidence(row.cand),
		FirstChunk:  first,
		LastChunk:   last,
		Mentions:    row.cand.Mentions,
		Status:      rowStatus(row.cand),
		CreatedAt:   now,
	})
	if err != nil {
		return counts, fmt.Errorf("cast: герой %q: %w", row.cand.Name, err)
	}
	for _, ord := range sortedOrds(row.cand.ByChunk) {
		chunkID, ok := chunkIDs[ord]
		if !ok {
			continue
		}
		if err := InsertMention(lit, BookMention{
			CharacterID: charID,
			ChunkID:     chunkID,
			Count:       row.cand.ByChunk[ord],
		}); err != nil {
			return counts, fmt.Errorf("cast: упоминание %q в куске %d: %w", row.cand.Name, ord, err)
		}
		counts.mentions++
	}
	for _, r := range row.roles {
		r.CharacterID = charID
		if _, err := InsertRole(lit, r); err != nil {
			return counts, fmt.Errorf("cast: роль %q в кусках %d-%d: %w", row.cand.Name, r.FromChunk, r.ToChunk, err)
		}
		counts.roles++
	}
	return counts, nil
}

// ensureChunks ставит куски книги в book_chunk по (book_id, ord) и возвращает
// карту ord → id: строка есть — берётся как есть, иначе заводится с хешем
// текста. Сам текст в базе не дублируется (B-03.7).
func ensureChunks(lit *db.Handle, bookID int64, chunks []Chunk) (map[int64]int64, error) {
	ids := make(map[int64]int64, len(chunks))
	for _, c := range chunks {
		row, err := ChunkByOrd(lit, bookID, c.Ord)
		if err == nil {
			ids[c.Ord] = row.ID
			continue
		}
		if !errors.Is(err, ErrChunkNotFound) {
			return nil, err
		}
		id, err := InsertChunk(lit, BookChunk{
			BookID:   bookID,
			Ord:      c.Ord,
			Chapter:  c.Chapter,
			TextHash: textHash(c.Text),
		})
		if err != nil {
			return nil, err
		}
		ids[c.Ord] = id
	}
	return ids, nil
}

// clearBookCast убирает прежнюю карту книги перед пересборкой: упоминания и
// роли ссылаются на героев, поэтому идут первыми. Книга без карты — не ошибка.
func clearBookCast(lit *db.Handle, bookID int64) error {
	for _, table := range []string{"book_character_mention", "book_character_role"} {
		if _, err := lit.Exec(table,
			`DELETE FROM `+table+` WHERE character_id IN (SELECT id FROM book_character WHERE book_id = ?)`,
			bookID); err != nil {
			return fmt.Errorf("cast: очистка карты книги %d: %w", bookID, err)
		}
	}
	if _, err := lit.Exec("book_character", `DELETE FROM book_character WHERE book_id = ?`, bookID); err != nil {
		return fmt.Errorf("cast: очистка карты книги %d: %w", bookID, err)
	}
	return nil
}

// builtByKey сообщает, собрана ли карта книги тем же ключом пересчёта: строки
// forge_log kind='cast' читаются от новых к старым, берётся первая по книге.
func builtByKey(lit *db.Handle, key buildKey) (bool, error) {
	rows, err := lit.Query(
		`SELECT task FROM forge_log WHERE kind = ? AND status = ? ORDER BY id DESC`,
		KindCast, buildStatusDone)
	if err != nil {
		return false, fmt.Errorf("cast: журнал сборки книги %d: %w", key.BookID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var task string
		if err := rows.Scan(&task); err != nil {
			return false, fmt.Errorf("cast: журнал сборки книги %d: %w", key.BookID, err)
		}
		var prev buildKey
		if err := json.Unmarshal([]byte(task), &prev); err != nil {
			continue
		}
		if prev.BookID == key.BookID {
			return prev == key, nil
		}
	}
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("cast: журнал сборки книги %d: %w", key.BookID, err)
	}
	return false, nil
}

// writeBuildLog пишет строку forge_log kind='cast' с ключом пересчёта и
// версией движка: журнал и есть признак собранной карты.
func writeBuildLog(lit *db.Handle, key buildKey, now string) error {
	raw, err := json.Marshal(key)
	if err != nil {
		return fmt.Errorf("cast: запись сборки книги %d: %w", key.BookID, err)
	}
	if _, err := lit.Exec("forge_log",
		`INSERT INTO forge_log (kind, task, status, started_at, finished_at, log_path, package_version) VALUES (?, ?, ?, ?, ?, '', ?)`,
		KindCast, string(raw), buildStatusDone, now, now, version.Version); err != nil {
		return fmt.Errorf("cast: запись сборки книги %d: %w", key.BookID, err)
	}
	return nil
}

// packDescriptions читает словарь описаний пака; пака нет или словаря в нём нет
// — nil: карта собирается без описаний, ковка книги не рвётся.
func packDescriptions(packDir string) (*DescribeDict, error) {
	if packDir == "" {
		return nil, nil
	}
	dict, err := LoadDescriptions(filepath.Join(packDir, descriptionsFile))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	return dict, nil
}

// chunksHash — sha256 номеров, глав и текстов кусков в hex: ключ пересчёта
// меняется вместе с любым куском книги.
func chunksHash(chunks []Chunk) string {
	h := sha256.New()
	for _, c := range chunks {
		fmt.Fprintf(h, "%d\x00%s\x00%s\x00", c.Ord, c.Chapter, c.Text)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// textHash — sha256 текста куска в hex, тот же вид, что text_hash карты.
func textHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// rowStatus — статус героя карты: порог упоминаний или готовый список имён
// подтверждает героя, остальные пишутся кандидатами — в characters мира идёт
// только топ подтверждённых.
func rowStatus(c Candidate) string {
	if c.Mentions >= confirmMentions || c.Imported {
		return StatusConfirmed
	}
	return StatusCandidate
}

// mentionConfidence — уверенность героя: доля упоминаний с атрибуцией реплики.
// Герой, которому принадлежат реплики, весомее имени из перечисления.
func mentionConfidence(c Candidate) float64 {
	if c.Mentions <= 0 {
		return 0
	}
	return float64(c.Speech) / float64(c.Mentions)
}

// traitValues разворачивает оси описания в устойчивый список значений: оси по
// алфавиту, чтобы повторная сборка того же текста давала тот же JSON.
func traitValues(traits map[string]string) []string {
	if len(traits) == 0 {
		return nil
	}
	out := make([]string, 0, len(traits))
	for _, axis := range sortedKeys(traits) {
		out = append(out, traits[axis])
	}
	return out
}

// traitsText разворачивает оси описания в свободный текст карточки героя.
func traitsText(traits map[string]string) string {
	if len(traits) == 0 {
		return ""
	}
	parts := make([]string, 0, len(traits))
	for _, axis := range sortedKeys(traits) {
		parts = append(parts, axis+" — "+traits[axis])
	}
	return strings.Join(parts, "; ")
}

// jsonList пишет список строк JSON-массивом; пустой список — пустой массив,
// как дефолт DDL.
func jsonList(items []string) (string, error) {
	if items == nil {
		items = []string{}
	}
	raw, err := json.Marshal(items)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// topMentions оставляет limit ведущих героев: по упоминаниям, затем по имени —
// повторная сборка того же текста даёт тот же состав карты.
func topMentions(cands []Candidate, limit int) []Candidate {
	if limit <= 0 || len(cands) <= limit {
		return cands
	}
	sorted := append([]Candidate(nil), cands...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Mentions != sorted[j].Mentions {
			return sorted[i].Mentions > sorted[j].Mentions
		}
		return sorted[i].Name < sorted[j].Name
	})
	return sorted[:limit]
}

// mentionSpan возвращает первый и последний куски героя. Границы берутся из
// карты упоминаний: в Candidate.FirstChunk ноль означает «упоминаний нет», и
// герой, впервые названный в куске 0, иначе потерял бы начало.
func mentionSpan(c Candidate) (int64, int64) {
	ords := sortedOrds(c.ByChunk)
	if len(ords) == 0 {
		return c.FirstChunk, c.LastChunk
	}
	return ords[0], ords[len(ords)-1]
}

// sortedOrds — номера кусков карты упоминаний по возрастанию.
func sortedOrds(byChunk map[int64]int64) []int64 {
	out := make([]int64, 0, len(byChunk))
	for ord := range byChunk {
		out = append(out, ord)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// sortedKeys — ключи карты по алфавиту: повторная сборка даёт тот же порядок осей.
func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
