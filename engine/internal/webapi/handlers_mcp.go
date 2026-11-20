package webapi

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"tns65/internal/db"
	"tns65/internal/deepread"
	"tns65/internal/journal"
	"tns65/internal/paganel"
	"tns65/internal/swarm"
	"tns65/internal/version"
	"tns65/internal/workshop"
)

// Вкладка «MCP» (T-08-08, UI-07): дашборд ковки, книги-источники и кольца
// Паганеля. webapi только запускает ковку и читает состояние; писатель ковки —
// Гефест/Forge, сырьё книг живёт файлами в папке мира, в базы входит только
// выкованное.

const (
	mcpDashPath      = "/api/mcp/dash"
	mcpSourcesPath   = "/api/mcp/sources"
	mcpImportPath    = "/api/mcp/import"
	mcpForgePath     = "/api/mcp/forge"
	mcpForgeStopPath = "/api/mcp/forge/stop"
	mcpReforgePath   = "/api/mcp/reforge"
	mcpSourcePath    = "/api/mcp/source"
	mcpRingsPath     = "/api/mcp/rings"
)

// Статусы карточки книги-источника (UI-07.3): в очереди / куется N% / готова /
// ошибка. Ошибка — сырьё не прошло алгоритм ковки.
const (
	sourceStatusQueued  = "queued"
	sourceStatusForging = "forging"
	sourceStatusDone    = "done"
	sourceStatusError   = "error"
)

// mcpRoot — корень миров; в тестах подменяется t.TempDir().
var mcpRoot = db.WorldsRoot

// mcpHub — WS-хаб для живой рассылки событий вкладки MCP (UI-07.2). Подключается
// при сборке роутера в routes.go.
var mcpHub *Hub

// mcpLogger — журнал станка для однозадачного запуска ковки; подключается при
// сборке сервера в server.go.
var mcpLogger *journal.Logger

// mcpTopic — WS-топик экрана MCP; клиент подписывается на него в app.js.
const mcpTopic = "mcp"

// forgeLaunch — запуск одной ковки через рой (T-05-06, шаг 4): одна ковка —
// один однозадачный запуск swarm-task forge-book. Точка подмены для тестов.
type forgeLaunchFunc func(logger *journal.Logger, spec swarm.Spec, coreVersion string) (swarm.Result, error)

var forgeLaunch forgeLaunchFunc = swarm.Launch

// broadcastMcp рассылает событие изменения MCP-данных подписчикам топика mcp.
func broadcastMcp(slug, eventType string) {
	if mcpHub == nil {
		return
	}
	payload, _ := json.Marshal(map[string]string{"world": slug})
	mcpHub.Broadcast(WSMessage{Topic: mcpTopic, EventType: eventType, Payload: payload})
}

// litDBPath — общая литературная база инстанса world_db/literary.db (МК-6):
// книги, герои, банк и пул имён видны всем мирам, папка мира держит только
// оперативную <slug>.db. Слаг принимается для единообразия вызовов и в пути не
// участвует.
var litDBPath = func(_ string) string {
	return filepath.Join(db.WorldsRoot, "literary.db")
}

// mcpWorldDir возвращает папку мира по слагу.
func mcpWorldDir(slug string) string {
	return filepath.Join(mcpRoot, "worlds", slug)
}

// mcpSourcesDir возвращает папку сырья мира.
func mcpSourcesDir(slug string) string {
	return filepath.Join(mcpWorldDir(slug), "sources")
}

// sourceManifest — состояние сырья книг: имя, формат, статус алгоритма ковки,
// прогресс и счётчики глав/шаблонов. Живёт файлом в папке мира, базы не трогает.
type sourceManifest struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Format        string  `json:"format"`
	Status        string  `json:"status"`
	Progress      float64 `json:"progress"`
	Chapters      int64   `json:"chapters"`
	Templates     int64   `json:"templates"`
	CensorRejects int64   `json:"censor_rejects"`
	DelexReplaces int64   `json:"delex_replaces"`
	// Error — причина отказа алгоритма ковки (IMP-8): пустая строка значит «ошибки
	// нет», непустая уходит в карточку и в журнал станка дословно.
	Error string `json:"error"`
	// Phase — что именно сейчас делает задача роя («чанки», «разбор: сцены»):
	// по одному проценту не видно, на чём стоит книга.
	Phase      string `json:"phase,omitempty"`
	PhaseDone  int64  `json:"phase_done,omitempty"`
	PhaseTotal int64  `json:"phase_total,omitempty"`
	// LLMCalls — сколько раз за прогон звали модель, LLMErrors — сколько
	// вызовов отказало: в карточке видно, шла обработка через модель или
	// словарями, и почему ключ не спас.
	LLMCalls     int64  `json:"llm_calls,omitempty"`
	LLMErrors    int64  `json:"llm_errors,omitempty"`
	LastLLMError string `json:"last_llm_error,omitempty"`
	LastErrorAt  string `json:"last_error_at,omitempty"`
	// Счётчики литературной базы по книге: сколько строк алгоритм ковки уже
	// положил в базу знаний (главы, герои, сцены, места, теги) и сколько глав
	// прошло через модель, а сколько выковано словарями (via_model / no_model).
	// Заполняются чтением литературной базы при отдаче карточек.
	Chunks   int64 `json:"chunks,omitempty"`
	Heroes   int64 `json:"heroes,omitempty"`
	Scenes   int64 `json:"scenes,omitempty"`
	Places   int64 `json:"places,omitempty"`
	Tags     int64 `json:"tags,omitempty"`
	ViaModel int64 `json:"via_model,omitempty"`
	NoModel  int64 `json:"no_model,omitempty"`
}

const sourceManifestName = "sources.json"

// readSourceManifest читает манифест сырья; файла нет — пустой список.
func readSourceManifest(slug string) ([]sourceManifest, error) {
	data, err := os.ReadFile(filepath.Join(mcpSourcesDir(slug), sourceManifestName))
	if errors.Is(err, os.ErrNotExist) {
		return []sourceManifest{}, nil
	}
	if err != nil {
		return nil, err
	}
	var out []sourceManifest
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []sourceManifest{}
	}
	return out, nil
}

// writeSourceManifest записывает манифест сырья атомарно: временный файл и
// rename, чтобы падение не оставило половину файла.
func writeSourceManifest(slug string, items []sourceManifest) error {
	dir := mcpSourcesDir(slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, sourceManifestName+".tmp")
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, sourceManifestName))
}

// mcpDashResponse — дашборд ковки: очередь и текущая работа плюс статистика
// ковки из literary.db.
type mcpDashResponse struct {
	World   string  `json:"world"`
	Queue   int     `json:"queue"`
	Current float64 `json:"current"`
	Phase   string  `json:"phase,omitempty"`
	// LastError — последняя ошибка обработки: отказ запуска, ковки или вызова
	// модели (ключ есть, а провайдер не ответил). Пусто — ошибок нет.
	LastError     string        `json:"last_error,omitempty"`
	LastErrorBook string        `json:"last_error_book,omitempty"`
	Stats         mcpForgeStats `json:"stats"`
}

type mcpForgeStats struct {
	BooksProcessed int64 `json:"books_processed"`
	ChaptersParsed int64 `json:"chapters_parsed"`
	Templates      int64 `json:"templates"`
	CensorRejects  int64 `json:"censor_rejects"`
	DelexReplaces  int64 `json:"delex_replaces"`
	Errors         int64 `json:"errors"`
}

// mcpSourcesResponse — список карточек книг-источников. Backup — путь снимка
// строк, снятого перед очисткой книги («Обработать заново»); у прочих ответов
// поля нет.
type mcpSourcesResponse struct {
	World   string           `json:"world"`
	Sources []sourceManifest `json:"sources"`
	Backup  string           `json:"backup,omitempty"`
}

// handleMcpDash — GET /api/mcp/dash?world=<slug>: живое состояние ковки.
func handleMcpDash(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.URL.Query().Get("world"))
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}
	world, lit, err := openMcpReaders(slug)
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	defer world.Close()
	defer lit.Close()

	items, err := readSourceManifest(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "source manifest read failed")
		return
	}
	current, err := readCurrentForgeProgress(world, items)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "forge progress read failed")
		return
	}
	stats, err := readForgeStats(lit, items)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "forge stats read failed")
		return
	}
	writeJSON(w, http.StatusOK, mcpDashResponse{
		World:         slug,
		Queue:         countQueuedSources(items),
		Current:       current,
		Phase:         currentForgePhase(items),
		LastError:     lastForgeError(items),
		LastErrorBook: lastForgeErrorBook(items),
		Stats:         stats,
	})
}

// currentForgePhase — фаза книги, которая куётся сейчас: «чанки 12/57»,
// «разбор книги · сцены». Пусто, если работы нет.
func currentForgePhase(items []sourceManifest) string {
	for _, it := range items {
		if it.Status != sourceStatusForging {
			continue
		}
		if it.Phase == "" {
			return ""
		}
		if it.PhaseTotal > 0 {
			return it.Phase + " " + strconv.FormatInt(it.PhaseDone, 10) + "/" + strconv.FormatInt(it.PhaseTotal, 10)
		}
		return it.Phase
	}
	return ""
}

// lastForgeBook — карточка с самой свежей ошибкой: отказ алгоритма ковки главнее
// отказа модели, при равенстве времени — более поздняя запись.
func lastForgeBook(items []sourceManifest) *sourceManifest {
	var best *sourceManifest
	for i := range items {
		it := &items[i]
		if it.Error == "" && it.LastLLMError == "" {
			continue
		}
		if best == nil || it.LastErrorAt > best.LastErrorAt {
			best = it
		}
	}
	return best
}

// lastForgeError — текст последней ошибки обработки для строки дашборда.
func lastForgeError(items []sourceManifest) string {
	it := lastForgeBook(items)
	if it == nil {
		return ""
	}
	if it.Error != "" {
		return it.Error
	}
	if it.LLMErrors > 1 {
		return it.LastLLMError + " (отказов модели: " + strconv.FormatInt(it.LLMErrors, 10) + ")"
	}
	return it.LastLLMError
}

// lastForgeErrorBook — имя книги, к которой относится последняя ошибка.
func lastForgeErrorBook(items []sourceManifest) string {
	it := lastForgeBook(items)
	if it == nil {
		return ""
	}
	return it.Name
}

// openMcpReaders открывает оперативную и литературную базы мира только на чтение.
func openMcpReaders(slug string) (*db.Handle, *db.Handle, error) {
	world, err := db.OpenReaderAs(worldDBPath(slug), db.DBWorld, db.WriterCore, nil)
	if err != nil {
		return nil, nil, err
	}
	lit, err := db.OpenReaderAs(litDBPath(slug), db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		_ = world.Close()
		return nil, nil, err
	}
	return world, lit, nil
}

// countQueuedSources — очередь наполнения в штуках: книги-источники, ждущие
// ковки (статус queued). Ковка не ставит заказов в очередь мастерской.
func countQueuedSources(items []sourceManifest) int {
	n := 0
	for _, it := range items {
		if it.Status == sourceStatusQueued {
			n++
		}
	}
	return n
}

// readCurrentForgeProgress — процент текущей работы: прогресс книги в статусе
// forging, иначе прогресс текущего кольца Паганеля (0, если работы нет).
func readCurrentForgeProgress(world *db.Handle, items []sourceManifest) (float64, error) {
	for _, it := range items {
		if it.Status == sourceStatusForging {
			return it.Progress, nil
		}
	}
	var progress sql.NullFloat64
	err := world.QueryRow(
		`SELECT progress FROM rings WHERE status = 'running' ORDER BY id LIMIT 1`).Scan(&progress)
	if errors.Is(err, sql.ErrNoRows) || !progress.Valid {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return progress.Float64, nil
}

// readForgeStats считает статистику ковки из реальных источников: карточки
// книг-источников (манифест сырья), литературная база lit_template и журнал
// ковки fact_check/mismatch (единственный producer записей forge-book).
func readForgeStats(lit *db.Handle, items []sourceManifest) (mcpForgeStats, error) {
	var s mcpForgeStats
	for _, it := range items {
		switch it.Status {
		case sourceStatusDone:
			s.BooksProcessed++
			s.ChaptersParsed += it.Chapters
		case sourceStatusError:
			s.Errors++
		}
		s.CensorRejects += it.CensorRejects
		s.DelexReplaces += it.DelexReplaces
	}
	if err := lit.QueryRow(`SELECT COUNT(*) FROM lit_template`).Scan(&s.Templates); err != nil {
		return s, err
	}
	var mismatches int64
	if err := lit.QueryRow(
		`SELECT COUNT(*) FROM forge_log WHERE kind = 'forge-book' AND task = 'fact_check' AND status = 'mismatch'`).Scan(&mismatches); err != nil {
		return s, err
	}
	s.Errors += mismatches
	return s, nil
}

// handleMcpSources — GET /api/mcp/sources?world=<slug>: карточки книг-источников.
func handleMcpSources(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.URL.Query().Get("world"))
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}
	if !mcpWorldReady(slug) {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	items, err := readSourceManifest(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "source manifest read failed")
		return
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	decorateSourceCounts(slug, items)
	writeJSON(w, http.StatusOK, mcpSourcesResponse{World: slug, Sources: items})
}

// mcpSourceBaseName — имя файла сырья без расширения: оно же shelf_id книги
// реестра, по которому карточка находит строки в литературной базе.
func mcpSourceBaseName(item sourceManifest) string {
	name := item.Name
	if name == "" {
		name = item.ID
	}
	if item.Format != "" {
		name = strings.TrimSuffix(name, "."+item.Format)
	}
	return name
}

// decorateSourceCounts дописывает карточкам счётчики литературной базы: сколько
// строк алгоритм ковки уже положил в базу знаний (чанки, герои, сцены, места, теги) и
// сколько глав прошло через модель, а сколько выковано словарями. Базы нет или
// таблиц ещё нет — счётчики остаются нулями, карточка не ломается.
func decorateSourceCounts(slug string, items []sourceManifest) {
	lit, err := db.OpenReaderAs(litDBPath(slug), db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		return
	}
	defer lit.Close()
	for i := range items {
		base := mcpSourceBaseName(items[i])
		if base == "" {
			continue
		}
		var bookID int64
		if err := lit.QueryRow(`SELECT id FROM book WHERE shelf_id = ?`, base).Scan(&bookID); err != nil {
			continue
		}
		items[i].fillCounts(lit, bookID)
	}
}

// fillCounts читает счётчики книги одним запросом. Разделение глав «через
// модель / словарями» — по заготовкам банка: композиция от модели заполняет
// pattern_secondary/technique/moral_stance, деградация family-only оставляет их
// пустыми.
func (it *sourceManifest) fillCounts(lit *db.Handle, bookID int64) {
	var chunks, heroes, scenes, places, tags, via, off int64
	err := lit.QueryRow(`SELECT
		(SELECT COUNT(*) FROM book_chunk WHERE book_id = ?),
		(SELECT COUNT(*) FROM book_character WHERE book_id = ?),
		(SELECT COUNT(*) FROM book_scene WHERE book_id = ?),
		(SELECT COUNT(*) FROM book_place WHERE book_id = ?),
		(SELECT COUNT(*) FROM book_chunk_tag t JOIN book_chunk c ON c.id = t.chunk_id WHERE c.book_id = ?),
		(SELECT COUNT(*) FROM bank_pool WHERE book_id = ? AND (COALESCE(pattern_secondary, '') <> '' OR COALESCE(technique, '') <> '' OR COALESCE(moral_stance, '') <> '')),
		(SELECT COUNT(*) FROM bank_pool WHERE book_id = ? AND COALESCE(pattern_secondary, '') = '' AND COALESCE(technique, '') = '' AND COALESCE(moral_stance, '') = '')`,
		bookID, bookID, bookID, bookID, bookID, bookID, bookID,
	).Scan(&chunks, &heroes, &scenes, &places, &tags, &via, &off)
	if err != nil {
		return
	}
	it.Chunks, it.Heroes, it.Scenes, it.Places, it.Tags = chunks, heroes, scenes, places, tags
	it.ViaModel, it.NoModel = via, off
}

// handleMcpImport — POST /api/mcp/import (multipart/form-data, поле file):
// принимает скачанный файл книги txt/md/fb2, кладёт его в папку сырья мира.
// Повторный импорт того же файла — отказ с причиной, дублей нет.
func handleMcpImport(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest, "bad multipart body")
		return
	}
	slug := strings.TrimSpace(r.FormValue("world"))
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}
	if !mcpWorldReady(slug) {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest, "file field required")
		return
	}
	defer file.Close()

	name := filepath.Base(header.Filename)
	format, ok := sourceFormat(name)
	if !ok {
		writeError(w, http.StatusBadRequest, codeBadRequest, "unsupported format: only txt, md and fb2 are accepted")
		return
	}

	items, err := readSourceManifest(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "source manifest read failed")
		return
	}
	for _, it := range items {
		if it.Name == name {
			writeError(w, http.StatusConflict, codeConflict, "source already imported: "+name)
			return
		}
	}

	dir := mcpSourcesDir(slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "sources dir failed")
		return
	}
	dst := filepath.Join(dir, name)
	tmp := dst + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "source create failed")
		return
	}
	if _, err := io.Copy(f, file); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		writeError(w, http.StatusInternalServerError, codeInternal, "source write failed")
		return
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		writeError(w, http.StatusInternalServerError, codeInternal, "source write failed")
		return
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		writeError(w, http.StatusInternalServerError, codeInternal, "source write failed")
		return
	}

	card := sourceManifest{
		ID:       name,
		Name:     name,
		Format:   format,
		Status:   sourceStatusQueued,
		Progress: 0,
	}
	// Кодировка сырья (IMP-8): до разбора файл перекодируется в utf-8, иначе
	// fb2 с чужой декларацией и однобайтовые txt не читаются вовсе.
	tc, err := workshop.NormalizeBookFile(dst)
	if err != nil {
		_ = os.Remove(dst)
		card.Status = sourceStatusError
		card.Error = err.Error()
		logSourceError(name, err)
	} else if chapters, parseErr := parseSourceChapters(dst, format); parseErr != nil {
		card.Status = sourceStatusError
		card.Error = parseErr.Error()
		logSourceError(name, parseErr)
	} else {
		card.Chapters = chapters
		logSourceImport(name, format, chapters, tc)
	}
	items = append(items, card)
	if err := writeSourceManifest(slug, items); err != nil {
		_ = os.Remove(dst)
		writeError(w, http.StatusInternalServerError, codeInternal, "source manifest write failed")
		return
	}
	broadcastMcp(slug, "import")
	writeJSON(w, http.StatusOK, mcpSourcesResponse{World: slug, Sources: items})
}

// logMcpEvent пишет событие журнала станка; журнала нет — событие пропускается.
func logMcpEvent(event string, fields ...journal.Field) {
	if mcpLogger == nil {
		return
	}
	_ = mcpLogger.Event("webapi", event, fields...)
}

// logSourceImport — событие импорта книги (IMP-8): имя, формат, главы и из
// какой кодировки каким методом перекодировано сырьё.
func logSourceImport(name, format string, chapters int64, tc workshop.Transcode) {
	fields := []journal.Field{
		{Key: "name", Value: name},
		{Key: "format", Value: format},
		{Key: "chapters", Value: strconv.FormatInt(chapters, 10)},
		{Key: "encoding", Value: tc.Source},
		{Key: "method", Value: tc.Method},
	}
	if tc.Score > 0 {
		fields = append(fields, journal.Field{Key: "score", Value: strconv.FormatFloat(tc.Score, 'f', 2, 64)})
	}
	logMcpEvent(journal.EventSourceImport, fields...)
}

// logSourceError — событие отказа импорта книги с причиной (IMP-8): причина
// уходит и в карточку, и в журнал станка.
func logSourceError(name string, err error) {
	logMcpEvent(journal.EventSourceError,
		journal.Field{Key: "name", Value: name},
		journal.Field{Key: "reason", Value: err.Error()})
}

// parseSourceChapters считает главы книги сразу при импорте через вход ковки
// (T-05-06): txt напрямую чанкером, fb2 вставкой перед чанкером. Отказ разбора
// возвращается причиной в карточку (IMP-8), а не теряется молча.
func parseSourceChapters(path, format string) (int64, error) {
	if format != "txt" && format != "fb2" {
		return 0, nil
	}
	parsed, err := workshop.ParseBookInput(path)
	if err != nil {
		return 0, err
	}
	return int64(len(parsed.Chunks)), nil
}

// sourceFormat возвращает формат карточки по расширению (txt/md/fb2).
func sourceFormat(name string) (string, bool) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt":
		return "txt", true
	case ".md":
		return "md", true
	case ".fb2":
		return "fb2", true
	default:
		return "", false
	}
}

// ForgeState — состояние карточки сырья от задачи роя: фаза, прогресс внутри
// фазы и последняя ошибка модели. Задачу выполняет ребёнок роя, поэтому
// состояние едет через манифест сырья, а вкладка MCP читает его оттуда.
type ForgeState struct {
	Status       string
	Progress     float64
	Phase        string
	PhaseDone    int64
	PhaseTotal   int64
	LLMCalls     int64
	LLMErrors    int64
	LastLLMError string
	LastErrorAt  string
}

// SetForgeState обновляет карточку сырья мира (P11 §5.6, шаг 5; P11-UI):
// статус, процент, фазу и ошибку модели. Вызывается однозадачной задачей
// forge-book, чтобы вкладка MCP показывала живой прогресс; ошибка записи ковку
// не гасит.
func SetForgeState(slug, name string, st ForgeState) error {
	items, err := readSourceManifest(slug)
	if err != nil {
		return err
	}
	changed := false
	for i := range items {
		if items[i].Name != name {
			continue
		}
		before := items[i]
		if st.Status != "" {
			items[i].Status = st.Status
		}
		if st.Progress > 0 || st.Status == sourceStatusForging {
			items[i].Progress = st.Progress
		}
		items[i].Phase = st.Phase
		items[i].PhaseDone = st.PhaseDone
		items[i].PhaseTotal = st.PhaseTotal
		items[i].LLMCalls = st.LLMCalls
		items[i].LLMErrors = st.LLMErrors
		items[i].LastLLMError = st.LastLLMError
		items[i].LastErrorAt = st.LastErrorAt
		if items[i].LastLLMError != "" && items[i].LastErrorAt == "" {
			items[i].LastErrorAt = time.Now().UTC().Format(time.RFC3339)
		}
		changed = items[i] != before
	}
	if !changed {
		return nil
	}
	if err := writeSourceManifest(slug, items); err != nil {
		return err
	}
	broadcastMcp(slug, "forge")
	return nil
}

// SetForgeProgress обновляет прогресс карточки сырья мира (P11 §5.6, шаг 5):
// статус forging и процент. Оставлен обёрткой над SetForgeState для вызовов,
// которым нужен только процент.
func SetForgeProgress(slug, name string, progress float64) error {
	return SetForgeState(slug, name, ForgeState{
		Status:   sourceStatusForging,
		Progress: progress,
	})
}

// forgeActive не даёт запустить вторую очередь книг поверх идущей: книги уже
// помечены forging, и второй обход взял бы их повторно.
var forgeActive atomic.Bool

// forgeStopMu/forgeStopCancel — отмена идущей очереди ковки. Кнопка
// «Остановить» на вкладке MCP отменяет контекст: рой гасит ребёнка, а очередь
// возвращает взятые книги в статус queued.
var (
	forgeStopMu     sync.Mutex
	forgeStopCancel context.CancelFunc
)

// stopForgeQueue отменяет идущую очередь; false — ковка не шла.
func stopForgeQueue() bool {
	forgeStopMu.Lock()
	cancel := forgeStopCancel
	forgeStopMu.Unlock()
	if cancel == nil {
		return false
	}
	cancel()
	return true
}

// forgeQueuedBooks берёт в работу книги в статусе forging по одной: запуск,
// запись исхода в манифест, рассылка. Ошибка запуска несёт дословную причину
// от ребёнка (swarm.Launch добавляет последнюю строку его stderr). Отмена
// контекста (кнопка «Остановить») гасит ребёнка и возвращает карточки в
// очередь — повторная ковка продолжит с уже выкованных чанков.
func forgeQueuedBooks(ctx context.Context, slug, exe string) {
	for {
		if ctx.Err() != nil {
			requeueForgingSources(slug)
			return
		}
		items, err := readSourceManifest(slug)
		if err != nil {
			return
		}
		idx := -1
		for i := range items {
			if items[i].Status == sourceStatusForging {
				idx = i
				break
			}
		}
		if idx < 0 {
			return
		}
		name := items[idx].Name
		spec := workshop.ForgeBookSpec(exe, workshop.ForgeBookPayload{
			InputPath: filepath.Join(mcpSourcesDir(slug), name),
			WorldSlug: slug,
		})
		spec.Context = ctx
		_, launchErr := forgeLaunch(mcpLogger, spec, version.Version)
		if ctx.Err() != nil {
			requeueForgingSources(slug)
			return
		}
		// Ребёнок писал в манифест фазу и ошибки модели во время работы —
		// перечитываем, иначе его счётчики затрутся старой копией.
		if fresh, rerr := readSourceManifest(slug); rerr == nil {
			items = fresh
		}
		idx = manifestIndex(items, name)
		if idx < 0 {
			continue // карточку удалили, пока книга куётся
		}
		if launchErr != nil {
			items[idx].Status = sourceStatusError
			items[idx].Progress = 0
			items[idx].Phase = ""
			items[idx].PhaseDone = 0
			items[idx].PhaseTotal = 0
			items[idx].Error = launchErr.Error()
			logMcpEvent(journal.EventForgeLaunchFailed,
				journal.Field{Key: "name", Value: name},
				journal.Field{Key: "reason", Value: launchErr.Error()})
		} else {
			items[idx].Status = sourceStatusDone
			items[idx].Progress = 1
			items[idx].Phase = ""
			items[idx].PhaseDone = 0
			items[idx].PhaseTotal = 0
			items[idx].Error = ""
		}
		if err := writeSourceManifest(slug, items); err != nil {
			return
		}
		broadcastMcp(slug, "forge")
	}
}

// requeueForgingSources возвращает взятые в работу карточки в очередь после
// остановки: файл сырья на месте, повторный запуск продолжит с уже выкованных
// чанков.
func requeueForgingSources(slug string) {
	items, err := readSourceManifest(slug)
	if err != nil {
		return
	}
	changed := false
	for i := range items {
		if items[i].Status != sourceStatusForging {
			continue
		}
		items[i].Status = sourceStatusQueued
		items[i].Progress = 0
		items[i].Error = ""
		items[i].Phase = ""
		items[i].PhaseDone = 0
		items[i].PhaseTotal = 0
		changed = true
	}
	if !changed {
		return
	}
	if err := writeSourceManifest(slug, items); err != nil {
		return
	}
	broadcastMcp(slug, "forge")
}

// manifestIndex — позиция карточки по имени; -1, если карточки больше нет.
func manifestIndex(items []sourceManifest, name string) int {
	for i := range items {
		if items[i].Name == name {
			return i
		}
	}
	return -1
}

// handleMcpForge — POST /api/mcp/forge: ставит книги из очереди в работу и
// отвечает сразу. Сама ковка идёт фоном: раньше запрос висел до конца книги, и
// вкладка MCP не показывала ни прогресса, ни ошибки до самого финала.
func handleMcpForge(w http.ResponseWriter, r *http.Request) {
	var req struct {
		World string `json:"world"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest, "bad forge body")
		return
	}
	slug := strings.TrimSpace(req.World)
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}
	if !mcpWorldReady(slug) {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	// IMP-13: миграции схемы доносятся до баз мира до запуска ковки — старый
	// мир получает таблицы новых волн (0006) без перерождения.
	if err := ensureWorldSchema(slug); err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "world open failed")
		return
	}

	items, _, err := startForgeQueue(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "forge start failed")
		return
	}
	writeJSON(w, http.StatusOK, mcpSourcesResponse{World: slug, Sources: items})
}

// startForgeQueue берёт карточки из очереди в работу и запускает фоновую ковку:
// одна ковка — один однозадачный запуск роя. Возвращает манифест с уже снятыми
// в работу карточками и число взятых книг.
func startForgeQueue(slug string) ([]sourceManifest, int, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, 0, err
	}
	items, err := readSourceManifest(slug)
	if err != nil {
		return nil, 0, err
	}
	queued := 0
	for i := range items {
		if items[i].Status != sourceStatusQueued {
			continue
		}
		items[i].Status = sourceStatusForging
		items[i].Progress = 0
		items[i].Error = ""
		items[i].Phase = ""
		items[i].PhaseDone = 0
		items[i].PhaseTotal = 0
		items[i].LLMErrors = 0
		items[i].LastLLMError = ""
		items[i].LastErrorAt = ""
		queued++
	}
	if queued == 0 {
		return items, 0, nil
	}
	if err := writeSourceManifest(slug, items); err != nil {
		return nil, 0, err
	}
	broadcastMcp(slug, "forge")
	if forgeActive.CompareAndSwap(false, true) {
		ctx, cancel := context.WithCancel(context.Background())
		forgeStopMu.Lock()
		forgeStopCancel = cancel
		forgeStopMu.Unlock()
		go func() {
			defer func() {
				forgeStopMu.Lock()
				if forgeStopCancel != nil {
					forgeStopCancel = nil
				}
				forgeStopMu.Unlock()
				cancel()
				forgeActive.Store(false)
			}()
			forgeQueuedBooks(ctx, slug, exe)
		}()
	}
	return items, queued, nil
}

// handleMcpForgeStop — POST /api/mcp/forge/stop?world=<slug>: останавливает
// идущую обработку книг. Ребёнок роя получает SIGTERM, взятые в работу карточки
// возвращаются в очередь; «Начать обработку» продолжит с выкованного.
func handleMcpForgeStop(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.URL.Query().Get("world"))
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}
	if !mcpWorldReady(slug) {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	stopped := stopForgeQueue()
	if !stopped {
		// Очередь не шла, но в манифесте могли остаться карточки forging от
		// прерванного запуска (станок погасили посреди ковки): возвращаем их в
		// очередь, иначе «Начать обработку» их не возьмёт.
		requeueForgingSources(slug)
	}
	logMcpEvent(journal.EventForgeStopped,
		journal.Field{Key: "world", Value: slug},
		journal.Field{Key: "stopped", Value: strconv.FormatBool(stopped)})
	// Очередь вернёт карточки в статус queued в своей горутине; UI увидит это
	// по рассылке и опросу дашборда.
	items, err := readSourceManifest(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "source manifest read failed")
		return
	}
	writeJSON(w, http.StatusOK, mcpSourcesResponse{World: slug, Sources: items})
}

// handleMcpReforge — POST /api/mcp/reforge?world=<slug>[&id=<карточка>]: без id
// карточки с ошибкой, у которых файл сырья на месте, возвращаются в очередь
// (IMP-8). Ковку не запускает: «Перековать» ставит книгу обратно в очередь,
// ковку жмёт отдельная кнопка. Карточка без файла остаётся с ошибкой. С id —
// «Обработать заново» готовой книги (МК-3): см. handleMcpReprocess.
func handleMcpReforge(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.URL.Query().Get("world"))
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}
	if !mcpWorldReady(slug) {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	if id := strings.TrimSpace(r.URL.Query().Get("id")); id != "" {
		handleMcpReprocess(w, slug, id)
		return
	}
	items, err := readSourceManifest(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "source manifest read failed")
		return
	}
	changed := false
	for i := range items {
		if items[i].Status != sourceStatusError {
			continue
		}
		if _, err := os.Stat(filepath.Join(mcpSourcesDir(slug), items[i].Name)); err != nil {
			continue
		}
		items[i].Status = sourceStatusQueued
		items[i].Progress = 0
		items[i].Error = ""
		changed = true
	}
	if changed {
		if err := writeSourceManifest(slug, items); err != nil {
			writeError(w, http.StatusInternalServerError, codeInternal, "source manifest write failed")
			return
		}
		broadcastMcp(slug, "reforge")
	}
	writeJSON(w, http.StatusOK, mcpSourcesResponse{World: slug, Sources: items})
}

// handleMcpReprocess — «Обработать заново» готовой книги (МК-3): выкованное по
// книге очищается в обеих базах со снимком строк, карточка идёт в очередь и
// ковка запускается. Без очистки повторная ковка идемпотентна по origin
// (forge-book:<id>:<n>) и по ключу разбора: модель не зовётся, строки не
// перезаписываются.
func handleMcpReprocess(w http.ResponseWriter, slug, id string) {
	items, err := readSourceManifest(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "source manifest read failed")
		return
	}
	idx := manifestIndexByKey(items, id)
	if idx < 0 {
		writeError(w, http.StatusNotFound, codeNotFound, "source not found")
		return
	}
	if items[idx].Status != sourceStatusDone {
		writeError(w, http.StatusConflict, codeConflict, "source is not done")
		return
	}
	if err := ensureWorldSchema(slug); err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "world open failed")
		return
	}
	backup, err := clearForgedBook(slug, items[idx])
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "book cleanup failed")
		return
	}
	card := &items[idx]
	card.Status = sourceStatusQueued
	card.Progress = 0
	card.Error = ""
	card.Phase = ""
	card.PhaseDone = 0
	card.PhaseTotal = 0
	card.LLMCalls = 0
	card.LLMErrors = 0
	card.LastLLMError = ""
	card.LastErrorAt = ""
	if err := writeSourceManifest(slug, items); err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "source manifest write failed")
		return
	}
	broadcastMcp(slug, "reprocess")
	writeJSON(w, http.StatusOK, mcpSourcesResponse{World: slug, Sources: items, Backup: backup})
	// Ответ ушёл с карточкой в очереди: дальше её берёт та же очередь, что и
	// «Начать обработку».
	if _, _, err := startForgeQueue(slug); err != nil {
		logMcpEvent(journal.EventForgeLaunchFailed,
			journal.Field{Key: "name", Value: card.Name},
			journal.Field{Key: "reason", Value: err.Error()})
	}
}

// manifestIndexByKey — позиция карточки по id или имени; -1, если карточки нет.
func manifestIndexByKey(items []sourceManifest, key string) int {
	for i := range items {
		if items[i].ID == key || items[i].Name == key {
			return i
		}
	}
	return -1
}

// reprocessBackupsDir — каталог снимков очистки книги в папке мира.
const reprocessBackupsDir = "backups"

// mcpBankOwnerTable — owner_table векторов чанков книги в мире: владелец
// вектора — строка bank_pool (писатель ковки workshop/forge_book.go).
const mcpBankOwnerTable = "bank_pool"

// reprocessSnapshot — снимок строк книги до очистки: таблица → строки со
// значениями колонок. Блобы (векторы) сохранены base64.
type reprocessSnapshot struct {
	World     string                      `json:"world"`
	Card      string                      `json:"card"`
	BookID    int64                       `json:"book_id"`
	CreatedAt string                      `json:"created_at"`
	Literary  map[string][]map[string]any `json:"literary"`
	WorldDB   map[string][]map[string]any `json:"world_db"`
}

// clearForgedBook очищает выкованное по книге в обеих базах: литературная
// теряет записи банка книги, чанки с тегами, сцены, места, стиль и героев с
// упоминаниями и ролями, мир — векторы записей банка. Записи forge_log книги
// тоже уходят: без этого повторная ковка пропустит сборку карты и разбор по
// неизменному ключу. Сначала пишется timestamped-снимок затронутых строк, потом
// идёт удаление; ошибка снимка очистку останавливает. Возвращает путь снимка;
// книги в реестре нет — чистить нечего (пустой путь, без ошибки).
func clearForgedBook(slug string, card sourceManifest) (string, error) {
	lit, err := db.OpenWriterAs(litDBPath(slug), db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		return "", err
	}
	defer lit.Close()
	world, err := db.OpenWriterAs(worldDBPath(slug), db.DBWorld, db.WriterCore, nil)
	if err != nil {
		return "", err
	}
	defer world.Close()

	bookID, err := bookRecordID(lit, mcpSourceBaseName(card))
	if err != nil {
		return "", err
	}
	if bookID <= 0 {
		return "", nil
	}
	bankIDs, err := bookBankIDs(lit, bookID)
	if err != nil {
		return "", err
	}
	logIDs, err := bookForgeLogIDs(lit, bookID, bookTextHash(filepath.Join(mcpSourcesDir(slug), card.Name)))
	if err != nil {
		return "", err
	}

	snapshot := reprocessSnapshot{
		World:     slug,
		Card:      card.Name,
		BookID:    bookID,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Literary:  map[string][]map[string]any{},
		WorldDB:   map[string][]map[string]any{},
	}
	for _, q := range literarySnapshotQueries(bookID, logIDs) {
		if err := snapshotRows(lit, snapshot.Literary, q.table, q.query, q.args...); err != nil {
			return "", err
		}
	}
	if len(bankIDs) > 0 {
		if err := snapshotRows(world, snapshot.WorldDB, "vectors",
			`SELECT * FROM vectors WHERE owner_table = ? AND owner_id IN (`+placeholders(len(bankIDs))+`)`,
			append([]any{mcpBankOwnerTable}, int64Args(bankIDs)...)...); err != nil {
			return "", err
		}
	}
	path, err := writeReprocessSnapshot(slug, bookID, snapshot)
	if err != nil {
		return "", err
	}
	// Векторы уходят первыми: если литературная база откажет на удалении,
	// повторная ковка допишет недостающие векторы к уцелевшим записям банка.
	if err := deleteBookVectors(world, bankIDs); err != nil {
		return "", err
	}
	if err := deleteBookRows(lit, bookID, logIDs); err != nil {
		return "", err
	}
	return path, nil
}

// bookRecordID — строка реестра книги по имени файла сырья: shelf_id карточки
// (main.go ставит его после ковки).
func bookRecordID(lit *db.Handle, base string) (int64, error) {
	if base == "" {
		return 0, nil
	}
	var id int64
	err := lit.QueryRow(`SELECT id FROM book WHERE shelf_id = ?`, base).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return id, nil
}

// bookBankIDs — номера записей банка книги: по ним чистятся векторы мира.
func bookBankIDs(lit *db.Handle, bookID int64) ([]int64, error) {
	rows, err := lit.Query(`SELECT id FROM bank_pool WHERE book_id = ?`, bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// bookForgeLogIDs — строки forge_log, которые принадлежат книге: записи с её
// book_id в JSON (карта книги, сборка карты) и запись разбора с ключом текста
// книги. Без последней повторный разбор пропустится как «неизменный ключ», и
// слои книги не пересчитаются.
func bookForgeLogIDs(lit *db.Handle, bookID int64, textHash string) ([]int64, error) {
	rows, err := lit.Query(`SELECT id, kind, task FROM forge_log`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		var kind, task string
		if err := rows.Scan(&id, &kind, &task); err != nil {
			return nil, err
		}
		var rec struct {
			BookID int64 `json:"book_id"`
			Key    struct {
				TextHash string `json:"text_hash"`
			} `json:"key"`
		}
		if err := json.Unmarshal([]byte(task), &rec); err != nil {
			continue // task не JSON-объект (теги шагов, сводки) — к книге не относится
		}
		if rec.BookID > 0 && rec.BookID == bookID {
			ids = append(ids, id)
			continue
		}
		if kind == deepread.KindDeepread && textHash != "" && rec.Key.TextHash == textHash {
			ids = append(ids, id)
		}
	}
	return ids, rows.Err()
}

// bookTextHash — ключ текста книги для строки разбора: куски файла сырья
// склеены через пустую строку, как их склеивает разбор. Файл не разобрался —
// пустой ключ, строка разбора по книге не находится и остаётся.
func bookTextHash(path string) string {
	parsed, err := workshop.ParseBookInput(path)
	if err != nil {
		return ""
	}
	parts := make([]string, len(parsed.Chunks))
	for i, chunk := range parsed.Chunks {
		parts[i] = chunk.Text
	}
	return deepread.TextHash(strings.Join(parts, "\n\n"))
}

// snapshotQuery — выборка строк одной таблицы для снимка.
type snapshotQuery struct {
	table string
	query string
	args  []any
}

// literarySnapshotQueries — строки литературной базы, которые снимет очистка
// книги. Сама строка реестра остаётся и попадает в снимок для опоры.
func literarySnapshotQueries(bookID int64, logIDs []int64) []snapshotQuery {
	qs := []snapshotQuery{
		{"book", `SELECT * FROM book WHERE id = ?`, []any{bookID}},
		{"bank_pool", `SELECT * FROM bank_pool WHERE book_id = ?`, []any{bookID}},
		{"book_chunk", `SELECT * FROM book_chunk WHERE book_id = ?`, []any{bookID}},
		{"book_chunk_tag", `SELECT t.* FROM book_chunk_tag t JOIN book_chunk c ON c.id = t.chunk_id WHERE c.book_id = ?`, []any{bookID}},
		{"book_scene", `SELECT * FROM book_scene WHERE book_id = ?`, []any{bookID}},
		{"book_place", `SELECT * FROM book_place WHERE book_id = ?`, []any{bookID}},
		{"book_style", `SELECT * FROM book_style WHERE book_id = ?`, []any{bookID}},
		{"book_character", `SELECT * FROM book_character WHERE book_id = ?`, []any{bookID}},
		{"book_character_mention", `SELECT m.* FROM book_character_mention m JOIN book_character c ON c.id = m.character_id WHERE c.book_id = ?`, []any{bookID}},
		{"book_character_role", `SELECT r.* FROM book_character_role r JOIN book_character c ON c.id = r.character_id WHERE c.book_id = ?`, []any{bookID}},
	}
	if len(logIDs) > 0 {
		qs = append(qs, snapshotQuery{
			"forge_log",
			`SELECT * FROM forge_log WHERE id IN (` + placeholders(len(logIDs)) + `)`,
			int64Args(logIDs),
		})
	}
	return qs
}

// snapshotRows кладёт строки запроса в снимок под именем таблицы; блобы
// сохраняются base64, чтобы снимок остался JSON.
func snapshotRows(h *db.Handle, dst map[string][]map[string]any, table, query string, args ...any) error {
	rows, err := h.Query(query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return err
	}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return err
		}
		row := make(map[string]any, len(cols))
		for i, col := range cols {
			if raw, ok := vals[i].([]byte); ok {
				row[col] = base64.StdEncoding.EncodeToString(raw)
				continue
			}
			row[col] = vals[i]
		}
		dst[table] = append(dst[table], row)
	}
	return rows.Err()
}

// writeReprocessSnapshot пишет снимок в папку мира: файл с датой и номером книги
// в имени, каталог создаётся.
func writeReprocessSnapshot(slug string, bookID int64, snapshot reprocessSnapshot) (string, error) {
	dir := filepath.Join(mcpWorldDir(slug), reprocessBackupsDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("%s-book%d.json", time.Now().UTC().Format("20060102T150405Z"), bookID))
	raw, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// deleteBookVectors убирает векторы чанков книги из мира.
func deleteBookVectors(world *db.Handle, bankIDs []int64) error {
	if len(bankIDs) == 0 {
		return nil
	}
	return world.Tx(db.WriterCore, func(tx *db.Tx) error {
		_, err := tx.Exec("vectors",
			`DELETE FROM vectors WHERE owner_table = ? AND owner_id IN (`+placeholders(len(bankIDs))+`)`,
			append([]any{mcpBankOwnerTable}, int64Args(bankIDs)...)...)
		return err
	})
}

// deleteBookRows удаляет выкованное по книге одной транзакцией литературной
// базы: сначала строки, на которые ссылаются другие (теги, упоминания, роли,
// сцены), затем места, стиль, герои, чанки и записи банка.
func deleteBookRows(lit *db.Handle, bookID int64, logIDs []int64) error {
	steps := []snapshotQuery{
		{"book_chunk_tag", `DELETE FROM book_chunk_tag WHERE chunk_id IN (SELECT id FROM book_chunk WHERE book_id = ?)`, []any{bookID}},
		{"book_character_mention", `DELETE FROM book_character_mention WHERE character_id IN (SELECT id FROM book_character WHERE book_id = ?)`, []any{bookID}},
		{"book_character_role", `DELETE FROM book_character_role WHERE character_id IN (SELECT id FROM book_character WHERE book_id = ?)`, []any{bookID}},
		{"book_scene", `DELETE FROM book_scene WHERE book_id = ?`, []any{bookID}},
		{"book_place", `DELETE FROM book_place WHERE book_id = ?`, []any{bookID}},
		{"book_style", `DELETE FROM book_style WHERE book_id = ?`, []any{bookID}},
		{"book_character", `DELETE FROM book_character WHERE book_id = ?`, []any{bookID}},
		{"book_chunk", `DELETE FROM book_chunk WHERE book_id = ?`, []any{bookID}},
		{"bank_pool", `DELETE FROM bank_pool WHERE book_id = ?`, []any{bookID}},
	}
	return lit.Tx(db.WriterForge, func(tx *db.Tx) error {
		for _, step := range steps {
			if _, err := tx.Exec(step.table, step.query, step.args...); err != nil {
				return err
			}
		}
		if len(logIDs) == 0 {
			return nil
		}
		_, err := tx.Exec("forge_log",
			`DELETE FROM forge_log WHERE id IN (`+placeholders(len(logIDs))+`)`, int64Args(logIDs)...)
		return err
	})
}

// placeholders — список «?,?,?» под число аргументов IN.
func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

// int64Args — аргументы запроса из номеров строк.
func int64Args(ids []int64) []any {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return args
}

// handleMcpSourceDelete — DELETE /api/mcp/source/{id}?world=<slug>: удаляет
// файл сырья и его карточку; выкованное в базах не трогает.
func handleMcpSourceDelete(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.URL.Query().Get("world"))
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}
	if !mcpWorldReady(slug) {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	id := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, mcpSourcePath+"/"))
	if id == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "source id required")
		return
	}

	items, err := readSourceManifest(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "source manifest read failed")
		return
	}
	idx := -1
	for i := range items {
		if items[i].ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		writeError(w, http.StatusNotFound, codeNotFound, "source not found")
		return
	}
	name := items[idx].Name
	if err := os.Remove(filepath.Join(mcpSourcesDir(slug), name)); err != nil && !errors.Is(err, os.ErrNotExist) {
		writeError(w, http.StatusInternalServerError, codeInternal, "source remove failed")
		return
	}
	items = append(items[:idx], items[idx+1:]...)
	if err := writeSourceManifest(slug, items); err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "source manifest write failed")
		return
	}
	broadcastMcp(slug, "delete")
	writeJSON(w, http.StatusOK, mcpSourcesResponse{World: slug, Sources: items})
}

// handleMcpRings — GET /api/mcp/rings?world=<slug>: журнал колец Паганеля и
// статистика draft → baked. Только чтение, переключателей в контракте нет.
func handleMcpRings(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.URL.Query().Get("world"))
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}
	h, err := db.OpenReaderAs(worldDBPath(slug), db.DBWorld, db.WriterCore, nil)
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	defer h.Close()

	j, err := paganel.CollectRingJournal(h)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "ring journal read failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"world":   slug,
		"journal": j,
	})
}

// mcpWorldReady сообщает, существует ли мир с таким слагом: под ним есть папка
// worlds/<slug>/. Записей в базу нет — проверка только по раскладке каталога.
func mcpWorldReady(slug string) bool {
	_, err := os.Stat(filepath.Join(mcpRoot, "worlds", slug))
	return err == nil
}

// handleMcpScreen — GET /mcp.html: экран вкладки MCP из источника статики
// (диск web/ или embed, IMP-12). app.js загружает вкладку через fetch("/mcp.html").
func handleMcpScreen(w http.ResponseWriter, _ *http.Request) {
	serveScreen(w, "mcp.html", "mcp screen not found")
}
