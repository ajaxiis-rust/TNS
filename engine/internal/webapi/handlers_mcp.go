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
// ошибка. Ошибка — сырьё не прошло конвейер.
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
type forgeLaunchFunc func(ctx context.Context, logger *journal.Logger, spec swarm.Spec, coreVersion string) (swarm.Result, error)

var forgeLaunch forgeLaunchFunc = swarm.LaunchContext

// forgeStopWait — сколько ждать возврата обработчика запуска после отмены:
// рой получает SIGTERM (T-23-03), SIGKILL — через свой killDelay.
const forgeStopWait = 15 * time.Second

// forgeRun — идущая ковка (T-23-03): отмена контекста гасит рой, done
// закрывается, когда обработчик запуска вернул текущую карточку в очередь.
type forgeRun struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
}

var activeForge forgeRun

// beginForge регистрирует запуск; false — ковка уже идёт.
func beginForge(cancel context.CancelFunc) bool {
	activeForge.mu.Lock()
	defer activeForge.mu.Unlock()
	if activeForge.cancel != nil {
		return false
	}
	activeForge.cancel = cancel
	activeForge.done = make(chan struct{})
	return true
}

// endForge снимает регистрацию запуска и будит ожидающих стопа.
func endForge() {
	activeForge.mu.Lock()
	done := activeForge.done
	activeForge.cancel = nil
	activeForge.done = nil
	activeForge.mu.Unlock()
	if done != nil {
		close(done)
	}
}

// stopForge отменяет идущую ковку и ждёт возврата обработчика запуска;
// stopped=false, если ковки нет.
func stopForge() bool {
	activeForge.mu.Lock()
	cancel := activeForge.cancel
	done := activeForge.done
	activeForge.mu.Unlock()
	if cancel == nil {
		return false
	}
	cancel()
	select {
	case <-done:
	case <-time.After(forgeStopWait):
	}
	return true
}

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

// sourceManifest — состояние сырья книг: имя, формат, статус конвейера,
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
	// Error — причина отказа конвейера (IMP-8): пустая строка значит «ошибки
	// нет», непустая уходит в карточку и в журнал станка дословно.
	Error string `json:"error"`
	// Phase — текущая фаза ковки («чанки», «карта книги», «разбор книги»):
	// по одному проценту не видно, на чём стоит книга.
	Phase string `json:"phase,omitempty"`
	// LLMCalls/LLMErrors — сколько раз за прогон звали модель и сколько
	// вызовов отказало (T-22-04): в карточке видно, шла обработка через модель
	// или словарями. LastLLMError/LastErrorAt — роль, текст и время последнего
	// отказа: «ключ сохранён, а ковка стоит» объясняется на месте.
	LLMCalls     int64  `json:"llm_calls,omitempty"`
	LLMErrors    int64  `json:"llm_errors,omitempty"`
	LastLLMError string `json:"last_llm_error,omitempty"`
	LastErrorAt  string `json:"last_error_at,omitempty"`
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
	World   string        `json:"world"`
	Queue   int           `json:"queue"`
	Current float64       `json:"current"`
	Phase   string        `json:"phase,omitempty"`
	Stats   mcpForgeStats `json:"stats"`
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
		World:   slug,
		Queue:   countQueuedSources(items),
		Current: current,
		Phase:   currentForgePhase(items),
		Stats:   stats,
	})
}

// currentForgePhase — фаза книги, которая куётся сейчас («чанки», «карта
// книги», «разбор книги»). Пусто, если работы нет или фаза ещё не сообщена.
func currentForgePhase(items []sourceManifest) string {
	for _, it := range items {
		if it.Status == sourceStatusForging {
			return it.Phase
		}
	}
	return ""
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
	writeJSON(w, http.StatusOK, mcpSourcesResponse{World: slug, Sources: items})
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

// SetForgeProgress обновляет прогресс карточки сырья мира (P11 §5.6, шаг 5):
// статус forging и процент. Вызывается однозадачной задачей forge-book, чтобы
// вкладка MCP показывала живой прогресс; ошибка записи ковку не гасит.
func SetForgeProgress(slug, name string, progress float64) error {
	items, err := readSourceManifest(slug)
	if err != nil {
		return err
	}
	changed := false
	for i := range items {
		if items[i].Name != name {
			continue
		}
		items[i].Status = sourceStatusForging
		items[i].Progress = progress
		changed = true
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

// SetForgeStage пишет в карточку книги текущую фазу ковки («чанки», «карта
// книги», «разбор книги»): по одному проценту не видно, на чём стоит книга.
// Вызывается задачей ковки из колбэка ForgeBookOptions.Stage; ошибка записи
// ковку не гасит.
func SetForgeStage(slug, name, phase string) error {
	items, err := readSourceManifest(slug)
	if err != nil {
		return err
	}
	changed := false
	for i := range items {
		if items[i].Name != name || items[i].Phase == phase {
			continue
		}
		items[i].Phase = phase
		changed = true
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

// SetForgeSlotStats пишет в карточку книги счётчики слота (T-22-04): вызовы и
// отказы модели, роль, текст и время последнего отказа. Задача ковки зовёт его
// по ходу прогона, чтобы карточка объясняла «ключ сохранён, а ковка стоит» без
// чтения журнала станка; ошибка записи ковку не гасит.
func SetForgeSlotStats(slug, name string, stats workshop.SlotStats) error {
	items, err := readSourceManifest(slug)
	if err != nil {
		return err
	}
	changed := false
	for i := range items {
		if items[i].Name != name {
			continue
		}
		items[i].LLMCalls = stats.Calls
		items[i].LLMErrors = stats.Failures
		if stats.Message != "" {
			msg := stats.Message
			if stats.Role != "" {
				msg = stats.Role + ": " + msg
			}
			items[i].LastLLMError = msg
			if !stats.At.IsZero() {
				items[i].LastErrorAt = stats.At.Format(time.RFC3339)
			}
		}
		changed = true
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

// handleMcpForge — POST /api/mcp/forge: запускает ковку всех книг в очереди.
// Каждая книга — отдельный однозадачный запуск через рой (ForgeBookSpec →
// swarm.LaunchContext), как forge-card (T-05-06); очередь мастерской не трогается.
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
	// T-23-03: у запуска есть контекст — кнопка стопа отменяет его, рой
	// получает SIGTERM, текущая карточка возвращается в очередь.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if !beginForge(cancel) {
		writeError(w, http.StatusConflict, codeConflict, "forge already running")
		return
	}
	defer endForge()
	// IMP-13: миграции схемы доносятся до баз мира до запуска ковки — старый
	// мир получает таблицы новых волн (0006) без перерождения.
	if err := ensureWorldSchema(slug); err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "world open failed")
		return
	}

	items, err := forgeQueuedBooks(ctx, slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, mcpSourcesResponse{World: slug, Sources: items})
}

// forgeQueuedBooks кует книги очереди по одной: каждая — отдельный
// однозадачный запуск роя, карточка переводится в forging до запуска.
// Остановка контекста возвращает текущую карточку в очередь и прекращает
// остаток; отказ запуска уходит в причину карточки. Ошибка — только сбой пути
// исполняемого файла или манифеста; её текст идёт в ответ маршрута.
func forgeQueuedBooks(ctx context.Context, slug string) ([]sourceManifest, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, errors.New("executable path failed")
	}

	items, err := readSourceManifest(slug)
	if err != nil {
		return nil, errors.New("source manifest read failed")
	}

	changed := false
	for i := range items {
		if items[i].Status != sourceStatusQueued {
			continue
		}
		if ctx.Err() != nil {
			// Стоп до начала карточки: она остаётся в очереди.
			break
		}
		items[i].Status = sourceStatusForging
		items[i].Progress = 0
		if err := writeSourceManifest(slug, items); err != nil {
			return nil, errors.New("source manifest write failed")
		}
		spec := workshop.ForgeBookSpec(exe, workshop.ForgeBookPayload{
			InputPath: filepath.Join(mcpSourcesDir(slug), items[i].Name),
			WorldSlug: slug,
		})
		if _, err := forgeLaunch(ctx, mcpLogger, spec, version.Version); err != nil {
			if errors.Is(err, context.Canceled) {
				// Рой остановлен кнопкой: карточка снова в очереди, остаток
				// очереди не запускаем.
				items[i].Status = sourceStatusQueued
				items[i].Progress = 0
				items[i].Error = ""
				changed = true
				break
			}
			items[i].Status = sourceStatusError
			items[i].Progress = 0
			items[i].Error = err.Error()
			logMcpEvent(journal.EventForgeLaunchFailed,
				journal.Field{Key: "name", Value: items[i].Name},
				journal.Field{Key: "reason", Value: err.Error()})
		} else {
			items[i].Status = sourceStatusDone
			items[i].Progress = 1
			items[i].Error = ""
		}
		changed = true
	}
	if changed {
		if err := writeSourceManifest(slug, items); err != nil {
			return nil, errors.New("source manifest write failed")
		}
		broadcastMcp(slug, "forge")
	}
	return items, nil
}

// startForgeQueue запускает очередь в фоне: карточка, поставленная в очередь
// «Обработать заново», куется тем же проходом, что и по кнопке «Запустить
// ковку», и гасится той же кнопкой стопа. Идущая ковка не перебивается.
func startForgeQueue(slug string) {
	ctx, cancel := context.WithCancel(context.Background())
	if !beginForge(cancel) {
		cancel()
		return
	}
	defer endForge()
	defer cancel()
	if _, err := forgeQueuedBooks(ctx, slug); err != nil {
		logMcpEvent(journal.EventForgeLaunchFailed,
			journal.Field{Key: "world", Value: slug},
			journal.Field{Key: "reason", Value: err.Error()})
	}
}

// handleMcpForgeStop — POST /api/mcp/forge/stop?world=<slug> (T-23-03):
// отменяет контекст идущего роя — ребёнок получает SIGTERM, карточки
// возвращаются в очередь. Без идущей ковки кнопка чинит застрявшие
// forging-карточки: любая такая карточка снова в очереди.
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
	stopped := stopForge()
	items, err := readSourceManifest(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "source manifest read failed")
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
		changed = true
	}
	if changed {
		if err := writeSourceManifest(slug, items); err != nil {
			writeError(w, http.StatusInternalServerError, codeInternal, "source manifest write failed")
			return
		}
		broadcastMcp(slug, "forge")
	}
	logMcpEvent(journal.EventForgeStop,
		journal.Field{Key: "world", Value: slug},
		journal.Field{Key: "running", Value: strconv.FormatBool(stopped)})
	writeJSON(w, http.StatusOK, mcpSourcesResponse{World: slug, Sources: items})
}

// handleMcpReforge — POST /api/mcp/reforge?world=<slug>[&id=<карточка>]: без id
// карточки с ошибкой, у которых файл сырья на месте, возвращаются в очередь
// (IMP-8). Ковку не запускает: «Перековать» ставит книгу обратно в очередь,
// ковку жмёт отдельная кнопка. Карточка без файла остаётся с ошибкой. С id —
// «Обработать заново» готовой книги (МК-3), см. handleMcpReprocess.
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
	// «Запустить ковку», уже в фоне.
	go startForgeQueue(slug)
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

	sourcePath := filepath.Join(mcpSourcesDir(slug), card.Name)
	bookID, err := bookRecordID(lit, sourcePath)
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
	logIDs, err := bookForgeLogIDs(lit, bookID, bookTextHash(sourcePath))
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

// bookRecordID — строка реестра книги карточки: имя книги, как его берёт
// RunForgeBook (заголовок входа, у txt его нет — имя файла сырья). Книги в
// реестре нет — 0: чистить нечего.
func bookRecordID(lit *db.Handle, sourcePath string) (int64, error) {
	name := filepath.Base(sourcePath)
	if parsed, err := workshop.ParseBookInput(sourcePath); err == nil && parsed.Meta.Title != "" {
		name = parsed.Meta.Title
	}
	var id int64
	err := lit.QueryRow(
		`SELECT id FROM book WHERE name = ? AND status != ? ORDER BY id LIMIT 1`,
		name, workshop.BookStatusPlayer).Scan(&id)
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
// book_id в JSON (карта книги) и запись разбора с ключом текста книги. Без
// последней повторный разбор пропустится как «неизменный ключ», и слои книги
// не пересчитаются.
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
