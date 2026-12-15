package webapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"tns65/internal/book"
	"tns65/internal/db"
	"tns65/internal/providerroute"
)

// Рабочее пространство (T-32-01): дерево глав книги, текст главы в редакторе и
// выбор бэкенда. Писатель: текст главы — book_text версией игрока
// (book.SaveChapterText, edited_by='player'), выбор бэкенда — маршрут чата
// settings.toml ключом route_chat (тот же механизм, что у
// PUT /api/providers/routes). Резолв мира — как у остальных /api/book/*.

const (
	bookTocPath     = "/api/book/toc"
	bookChapterPath = "/api/book/chapter"
	bookSavePath    = "/api/book/save"
	llmSelectPath   = "/api/llm/select"
)

// workspaceChapterTocEntry — строка дерева глав: содержание книги (book.List)
// плюс вид и статус главы из book_chapters.
type workspaceChapterTocEntry struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Day    int64  `json:"day"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
}

// workspaceTocResponse — оглавление рабочего пространства.
type workspaceTocResponse struct {
	World    string                     `json:"world"`
	Chapters []workspaceChapterTocEntry `json:"chapters"`
}

// workspaceChapterResponse — открытая глава: текст действующей издательской
// версии и её паспорт.
type workspaceChapterResponse struct {
	World     string `json:"world"`
	ChapterID int64  `json:"chapter_id"`
	Title     string `json:"title"`
	Day       int64  `json:"day"`
	Kind      string `json:"kind"`
	Text      string `json:"text"`
}

// workspaceSaveRequest — полный текст главы от игрока.
type workspaceSaveRequest struct {
	World     string `json:"world"`
	ChapterID int64  `json:"chapter_id"`
	Text      string `json:"text"`
}

// workspaceSaveResponse — итог сохранения: номер записанной версии.
type workspaceSaveResponse struct {
	World     string `json:"world"`
	ChapterID int64  `json:"chapter_id"`
	Version   int64  `json:"version"`
}

// chapterKinds — вид и статус глав мира ключом id: book.List отдаёт только
// содержание, дереву нужны паспортные поля.
func chapterKinds(h *db.Handle) (map[int64]struct{ kind, status string }, error) {
	rows, err := h.Query(`SELECT id, kind, status FROM book_chapters`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[int64]struct{ kind, status string }{}
	for rows.Next() {
		var id int64
		var kind, status string
		if err := rows.Scan(&id, &kind, &status); err != nil {
			return nil, err
		}
		out[id] = struct{ kind, status string }{kind: kind, status: status}
	}
	return out, rows.Err()
}

// handleBookToc — GET /api/book/toc?world=<slug>: дерево глав книги.
func (sv *Service) handleBookToc(w http.ResponseWriter, r *http.Request) {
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

	toc, err := book.List(h)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "book toc failed")
		return
	}
	kinds, err := chapterKinds(h)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "book toc failed")
		return
	}

	out := workspaceTocResponse{World: slug, Chapters: make([]workspaceChapterTocEntry, 0, len(toc))}
	for _, e := range toc {
		meta := kinds[e.ChapterID]
		out.Chapters = append(out.Chapters, workspaceChapterTocEntry{
			ID:     e.ChapterID,
			Title:  e.Title,
			Day:    e.Day,
			Kind:   meta.kind,
			Status: meta.status,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// handleBookChapter — GET /api/book/chapter?world=<slug>&id=<N>: текст главы.
func (sv *Service) handleBookChapter(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.URL.Query().Get("world"))
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}
	chapterID, convErr := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("id")), 10, 64)
	if convErr != nil || chapterID <= 0 {
		writeError(w, http.StatusBadRequest, codeBadRequest, "chapter id required")
		return
	}

	h, err := sv.openBookReader(slug)
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	defer h.Close()

	var out workspaceChapterResponse
	err = h.QueryRow(`SELECT title, day, kind FROM book_chapters WHERE id = ?`, chapterID).
		Scan(&out.Title, &out.Day, &out.Kind)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, codeNotFound, "chapter not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "chapter read failed")
		return
	}

	text, err := book.OpenChapterText(h, chapterID)
	if errors.Is(err, book.ErrChapterNotPublished) {
		writeError(w, http.StatusNotFound, codeNotFound, "chapter not published")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "chapter read failed")
		return
	}

	out.World = slug
	out.ChapterID = chapterID
	out.Text = text
	writeJSON(w, http.StatusOK, out)
}

// handleBookSave — POST /api/book/save: полный текст главы версией игрока.
// Публикация — по правилам контура правок (book.SaveChapterText).
func (sv *Service) handleBookSave(w http.ResponseWriter, r *http.Request) {
	var req workspaceSaveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest, "bad save body")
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
	if strings.TrimSpace(req.Text) == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "text required")
		return
	}

	h, err := sv.openBookWriter(slug)
	if err != nil {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}
	defer h.Close()

	version, err := book.SaveChapterText(h, req.ChapterID, req.Text, sv.Embedder)
	if errors.Is(err, book.ErrChapterNotFound) {
		writeError(w, http.StatusNotFound, codeNotFound, "chapter not found")
		return
	}
	if errors.Is(err, book.ErrCensorRejected) {
		writeError(w, http.StatusBadRequest, codeBadRequest, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "chapter save failed")
		return
	}
	writeJSON(w, http.StatusOK, workspaceSaveResponse{
		World:     slug,
		ChapterID: req.ChapterID,
		Version:   version,
	})
}

// handleLLMSelect — POST /api/llm/select: активный бэкенд чата. Провайдер
// ставится первым в маршрут route_chat, локальная запаска идёт последней;
// маршрут читается ядром на старте, поэтому ответ помечает перезапуск.
func (sv *Service) handleLLMSelect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Provider string `json:"provider"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest, "bad select body")
		return
	}
	name := strings.TrimSpace(req.Provider)
	if name == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "provider required")
		return
	}

	route := []string{name}
	if name != providerroute.LocalProvider {
		if _, ok := readProviderCatalog(sv.ProvidersTOMLPath).Provider(name); !ok {
			writeError(w, http.StatusBadRequest, codeBadRequest, "unknown provider")
			return
		}
		route = append(route, providerroute.LocalProvider)
	}

	keys := readSettingsKeys(sv.SettingsTOMLPath)
	keys["route_"+string(providerroute.TaskChat)] = strings.Join(route, ", ")
	if err := writeSettingsKeys(sv.SettingsTOMLPath, keys); err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "settings write failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":           "ok",
		"provider":         name,
		"route":            route,
		"restart_required": true,
	})
}
