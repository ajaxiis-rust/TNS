package webapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"tns65/internal/book"
	"tns65/internal/db"
	"tns65/internal/textlimit"
)

// Окно «Моя книга» (T-08-07, UI-06): чтение глав, дайджеста, правок Цензора и
// сырого лога, а также выгрузка MD. Писатель: окно и выгрузка базы не пишут;
// правки игрока (T-27-01) пишут хэндлом core — book_text, book_cuts,
// world_lexicon и book_chapters.

const (
	bookWindowPath   = "/api/book/window"
	bookDigestPath   = "/api/book/digest"
	bookCutsPath     = "/api/book/censor-cuts"
	bookExportPath   = "/api/book/export"
	bookEditsPath    = "/api/book/edits"
	exportScopeBook  = "book"
	exportScopeChapt = "chapter"
)

// openBookWriter открывает оперативную базу мира хэндлом core: правки игрока
// пишет Цензор правок тем же писателем, что и книга (T-07-05).
func (sv *Service) openBookWriter(slug string) (*db.Handle, error) {
	return db.OpenWriterAs(sv.WorldDB(slug), db.DBWorld, db.WriterCore, nil)
}

// bookRoot — корень миров для выгрузки; в тестах подменяется t.TempDir().
// openBookReader открывает оперативную базу мира только на чтение.
func (sv *Service) openBookReader(slug string) (*db.Handle, error) {
	return db.OpenReaderAs(sv.WorldDB(slug), db.DBWorld, db.WriterCore, nil)
}

// bookWindowResponse — JSON-контракт окна: данные четырёх вкладок и полосы
// дайджеста. Совпадает с bookWindowDTO, но censor_cuts несёт «было → стало».
type bookWindowResponse struct {
	WindowID    string            `json:"window_id"`
	Tabs        []BookTab         `json:"tabs"`
	DigestState string            `json:"digest_state"`
	Digest      string            `json:"digest,omitempty"`
	ClaimDrift  *float64          `json:"claim_drift,omitempty"`
	Toc         []BookTocEntry    `json:"toc"`
	Chapter     *BookChapter      `json:"chapter"`
	CensorCuts  []bookCutResponse `json:"censor_cuts"`
	RawLog      []BookRawLogEntry `json:"raw_log"`
}

// bookCutResponse — одна правка Цензора «было → стало» (применённая или
// отклонённая).
type bookCutResponse struct {
	ChapterID int64  `json:"chapter_id"`
	Before    string `json:"before,omitempty"`
	After     string `json:"after,omitempty"`
	Reason    string `json:"reason,omitempty"`
	Status    string `json:"status"`
}

// bookDigestResponse — полоса дайджеста окна.
type bookDigestResponse struct {
	World       string   `json:"world"`
	DigestState string   `json:"digest_state"`
	Digest      string   `json:"digest,omitempty"`
	ClaimDrift  *float64 `json:"claim_drift,omitempty"`
}

// bookCutsResponse — вкладка «Правки Цензора».
type bookCutsResponse struct {
	World string            `json:"world"`
	Cuts  []bookCutResponse `json:"cuts"`
}

// bookExportResponse — результат выгрузки MD.
type bookExportResponse struct {
	World  string `json:"world"`
	Scope  string `json:"scope"`
	Format string `json:"format"`
	Path   string `json:"path"`
}

// bookEditsRequest — тело правок игрока: мир, глава и пары «было → стало».
type bookEditsRequest struct {
	World     string        `json:"world"`
	ChapterID int64         `json:"chapter_id"`
	Edits     []bookEditDTO `json:"edits"`
}

// bookEditDTO — одна правка «было → стало».
type bookEditDTO struct {
	Before string `json:"before"`
	After  string `json:"after"`
}

// bookRejectedEditDTO — отклонённая Цензором правка с причиной отказа.
type bookRejectedEditDTO struct {
	Before string `json:"before"`
	After  string `json:"after"`
	Reason string `json:"reason"`
}

// bookEditsResponse — итог правок: применённые и отклонённые Цензором.
type bookEditsResponse struct {
	Applied  []bookEditDTO         `json:"applied"`
	Rejected []bookRejectedEditDTO `json:"rejected"`
}

// handleBookWindow — GET /api/book/window?world=<slug>: данные окна «Моя книга».
func (sv *Service) handleBookWindow(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.URL.Query().Get("world"))
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}

	h, err := sv.openBookReader(slug)
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	defer h.Close()

	win, err := book.OpenWindow(h, book.EntryHistoryTab)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "book window failed")
		return
	}

	cuts, err := readBookCuts(h)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "censor cuts failed")
		return
	}

	out := bookWindowResponse{
		WindowID:    book.BookWindowID,
		Tabs:        tabsDTO(win.Tabs),
		DigestState: string(win.DigestState),
		Digest:      win.Digest,
		ClaimDrift:  win.ClaimDrift,
		Toc:         tocDTO(win.Toc),
		CensorCuts:  cuts,
		RawLog:      rawLogDTO(win.RawLog),
	}
	if win.Chapter != nil {
		out.Chapter = &BookChapter{
			ChapterID: win.Chapter.ChapterID,
			Day:       win.Chapter.Day,
			Title:     win.Chapter.Title,
			Text:      win.Chapter.Text,
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// handleBookDigest — GET /api/book/digest?world=<slug>: полоса дайджеста окна.
func (sv *Service) handleBookDigest(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.URL.Query().Get("world"))
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}

	h, err := sv.openBookReader(slug)
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	defer h.Close()

	win, err := book.OpenWindow(h, book.EntryHistoryTab)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "book window failed")
		return
	}
	writeJSON(w, http.StatusOK, bookDigestResponse{
		World:       slug,
		DigestState: string(win.DigestState),
		Digest:      win.Digest,
		ClaimDrift:  win.ClaimDrift,
	})
}

// handleBookCuts — GET /api/book/censor-cuts?world=<slug>: правки Цензора.
func (sv *Service) handleBookCuts(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.URL.Query().Get("world"))
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}

	h, err := sv.openBookReader(slug)
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	defer h.Close()

	cuts, err := readBookCuts(h)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "censor cuts failed")
		return
	}
	writeJSON(w, http.StatusOK, bookCutsResponse{World: slug, Cuts: cuts})
}

// handleBookExport — GET /api/book/export?world=<slug>&format=md&scope=book|chapter
// [&chapter=N]: выгрузка главы или всей книги в MD файлами <slug>-book.md и
// <slug>-chapter-<N>.md в <root>/worlds/<slug>/export/.
func (sv *Service) handleBookExport(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.URL.Query().Get("world"))
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}
	format := book.Format(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = book.FormatMarkdown
	}
	if format != book.FormatMarkdown {
		writeError(w, http.StatusBadRequest, codeBadRequest, "format not supported")
		return
	}
	scope := strings.TrimSpace(r.URL.Query().Get("scope"))
	if scope == "" {
		scope = exportScopeBook
	}
	if scope != exportScopeBook && scope != exportScopeChapt {
		writeError(w, http.StatusBadRequest, codeBadRequest, "scope must be book or chapter")
		return
	}

	h, err := sv.openBookReader(slug)
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	defer h.Close()

	var filePath string
	if scope == exportScopeChapt {
		n, convErr := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("chapter")))
		if convErr != nil || n < 1 {
			writeError(w, http.StatusBadRequest, codeBadRequest, "chapter number required")
			return
		}
		filePath, err = book.ExportChapter(h, sv.BookRoot, format, n)
	} else {
		filePath, err = book.ExportBook(h, sv.BookRoot, format)
	}
	if err != nil {
		switch {
		case errors.Is(err, book.ErrExportFormat), errors.Is(err, book.ErrChapterNotPublished):
			writeError(w, http.StatusBadRequest, codeBadRequest, err.Error())
		case errors.Is(err, book.ErrExportNoChapters):
			writeError(w, http.StatusBadRequest, codeBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, codeInternal, "export failed")
		}
		return
	}

	writeJSON(w, http.StatusOK, bookExportResponse{
		World:  slug,
		Scope:  scope,
		Format: string(format),
		Path:   filepath.Base(filePath),
	})
}

// handleBookEdits — POST /api/book/edits: правки игрока выбранной главы.
// Каждая правка проходит Цензор правок; применённые пишут новую версию главы,
// отклонённые возвращаются с причиной. Перед правками публикуется версия
// Редактора — editSource читает только published=1 (T-27-01).
func (sv *Service) handleBookEdits(w http.ResponseWriter, r *http.Request) {
	var req bookEditsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest, "bad edits body")
		return
	}
	slug := strings.TrimSpace(req.World)
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}
	if req.ChapterID <= 0 {
		writeError(w, http.StatusBadRequest, codeBadRequest, "chapter_id required")
		return
	}
	if len(req.Edits) == 0 {
		writeError(w, http.StatusBadRequest, codeBadRequest, "edits required")
		return
	}

	edits := make([]book.PlayerEdit, 0, len(req.Edits))
	for _, e := range req.Edits {
		for _, text := range []string{e.Before, e.After} {
			if err := textlimit.Check(textlimit.KindPlayerMessage, text, sv.Limits.PlayerMessage); err != nil {
				writeError(w, http.StatusBadRequest, codeBadRequest, err.Error())
				return
			}
		}
		edits = append(edits, book.PlayerEdit{Before: e.Before, After: e.After})
	}

	h, err := sv.openBookWriter(slug)
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	defer h.Close()

	if err := publishEditorVersion(h, req.ChapterID); err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "chapter publish failed")
		return
	}

	res, err := book.ApplyPlayerEdits(h, req.ChapterID, edits, sv.Embedder)
	if err != nil {
		if errors.Is(err, book.ErrNoPublished) {
			writeError(w, http.StatusConflict, codeConflict, "chapter has no published version")
			return
		}
		writeError(w, http.StatusInternalServerError, codeInternal, "book edits failed")
		return
	}

	reasons, err := rejectedEditReasons(h, req.ChapterID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "censor cuts failed")
		return
	}
	out := bookEditsResponse{
		Applied:  make([]bookEditDTO, 0, len(res.Applied)),
		Rejected: make([]bookRejectedEditDTO, 0, len(res.Rejected)),
	}
	for _, e := range res.Applied {
		out.Applied = append(out.Applied, bookEditDTO{Before: e.Before, After: e.After})
	}
	for _, e := range res.Rejected {
		out.Rejected = append(out.Rejected, bookRejectedEditDTO{
			Before: e.Before,
			After:  e.After,
			Reason: reasons[e.After],
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// publishEditorVersion публикует версию Редактора, если она новее действующей
// версии главы: правки игрока начинаются только с published=1. Действующая
// версия не старше — мост ничего не меняет (идемпотентность). Версии Редактора
// нет — мост ничего не делает, отказ вернёт ApplyPlayerEdits (ErrNoPublished).
func publishEditorVersion(h *db.Handle, chapterID int64) error {
	var editorVersion int64
	err := h.QueryRow(
		`SELECT version FROM book_text WHERE chapter_id = ? AND edited_by = 'editor' ORDER BY version DESC LIMIT 1`,
		chapterID).Scan(&editorVersion)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	var publishedVersion sql.NullInt64
	if err := h.QueryRow(
		`SELECT MAX(version) FROM book_text WHERE chapter_id = ? AND published = 1`,
		chapterID).Scan(&publishedVersion); err != nil {
		return err
	}
	if publishedVersion.Valid && publishedVersion.Int64 >= editorVersion {
		return nil
	}
	return book.Publish(h, chapterID, editorVersion)
}

// rejectedEditReasons читает причины отклонённых правок главы из book_cuts:
// ключ — текст after, повторная запись того же текста берёт последнюю причину.
func rejectedEditReasons(h *db.Handle, chapterID int64) (map[string]string, error) {
	rows, err := h.Query(
		`SELECT cut_text, reason FROM book_cuts WHERE chapter_id = ? AND status = 'rejected' ORDER BY id`,
		chapterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]string{}
	for rows.Next() {
		var text, reason string
		if err := rows.Scan(&text, &reason); err != nil {
			return nil, err
		}
		out[text] = reason
	}
	return out, rows.Err()
}

// readBookCuts читает правки Цензора из book_cuts в порядке поступления. Текст
// «было → стало» разбивается по стрелке; если стрелки нет, правка целиком идёт
// в After (статус rejected хранит только результат отклонённой правки).
func readBookCuts(h *db.Handle) ([]bookCutResponse, error) {
	rows, err := h.Query(`SELECT chapter_id, cut_text, reason, status FROM book_cuts ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]bookCutResponse, 0)
	for rows.Next() {
		var c bookCutResponse
		var text string
		if err := rows.Scan(&c.ChapterID, &text, &c.Reason, &c.Status); err != nil {
			return nil, err
		}
		before, after, ok := strings.Cut(text, "→")
		if ok {
			c.Before = strings.TrimSpace(before)
			c.After = strings.TrimSpace(after)
		} else {
			c.After = text
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func tabsDTO(tabs []book.WindowTab) []BookTab {
	out := make([]BookTab, 0, len(tabs))
	for _, t := range tabs {
		out = append(out, BookTab{ID: t.ID, Label: t.Label})
	}
	return out
}

func tocDTO(toc []book.TocEntry) []BookTocEntry {
	out := make([]BookTocEntry, 0, len(toc))
	for _, e := range toc {
		out = append(out, BookTocEntry{ChapterID: e.ChapterID, Day: e.Day, Title: e.Title})
	}
	return out
}

func rawLogDTO(raw []book.RawLogEntry) []BookRawLogEntry {
	out := make([]BookRawLogEntry, 0, len(raw))
	for _, r := range raw {
		out = append(out, BookRawLogEntry{Kind: r.Kind, Text: r.Text})
	}
	return out
}
