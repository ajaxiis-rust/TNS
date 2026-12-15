package webapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"tns65/internal/book"
	"tns65/internal/db"
)

// seedBookChapterStatus вставляет главу в нужном статусе (необработанную в
// содержание не берут).
func seedBookChapterStatus(t *testing.T, path string, day int64, title, status string) int64 {
	t.Helper()
	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	defer core.Close()
	res, err := core.Exec("book_chapters",
		`INSERT INTO book_chapters (day, title, status, kind) VALUES (?, ?, ?, 'chapter')`,
		day, title, status)
	if err != nil {
		t.Fatalf("INSERT book_chapters: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId: %v", err)
	}
	return id
}

// TestWorkspaceToc — «Проверка» T-32-01: дерево глав рабочего пространства —
// содержание книги с видом и статусом главы; необработанная глава в дерево не
// входит, мир и слаг обязательны.
func TestWorkspaceToc(t *testing.T) {
	path := seedBookWorld(t)
	first := seedBookChapter(t, path, 1, "Глава 1", "Текст первой главы.", "Дайджест 1.")
	second := seedBookChapter(t, path, 2, "Глава 2", "Текст второй главы.", "Дайджест 2.")
	seedBookChapterStatus(t, path, 3, "Глава 3", "open")

	rr := bookRequest(t, testSvc.handleBookToc, bookTocPath+"?world=alpha")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200; body=%s", bookTocPath, rr.Code, rr.Body.String())
	}
	var out workspaceTocResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.World != "alpha" {
		t.Fatalf("world = %q, want alpha", out.World)
	}
	if len(out.Chapters) != 2 {
		t.Fatalf("глав в дереве = %d, want 2; body=%s", len(out.Chapters), rr.Body.String())
	}
	want := workspaceChapterTocEntry{ID: first, Title: "Глава 1", Day: 1, Kind: "chapter", Status: "published"}
	if out.Chapters[0] != want {
		t.Fatalf("первая глава = %+v, want %+v", out.Chapters[0], want)
	}
	if out.Chapters[1].ID != second || out.Chapters[1].Title != "Глава 2" {
		t.Fatalf("вторая глава = %+v, want id %d", out.Chapters[1], second)
	}

	if rr := bookRequest(t, testSvc.handleBookToc, bookTocPath); rr.Code != http.StatusBadRequest {
		t.Fatalf("без мира: status = %d, want 400", rr.Code)
	}
	if rr := bookRequest(t, testSvc.handleBookToc, bookTocPath+"?world=nope"); rr.Code != http.StatusNotFound {
		t.Fatalf("неизвестный мир: status = %d, want 404", rr.Code)
	}
}

// TestWorkspaceChapter — «Проверка» T-32-01: текст главы читается из
// действующей издательской версии; необработанной главы и главы без id — отказ.
func TestWorkspaceChapter(t *testing.T) {
	path := seedBookWorld(t)
	chapterID := seedBookChapter(t, path, 1, "Глава 1", "Текст первой главы.", "Дайджест 1.")
	openID := seedBookChapterStatus(t, path, 2, "Глава 2", "closed")

	pathWithID := bookChapterPath + "?world=alpha&id=" + strconv.FormatInt(chapterID, 10)
	rr := bookRequest(t, testSvc.handleBookChapter, pathWithID)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200; body=%s", bookChapterPath, rr.Code, rr.Body.String())
	}
	var out workspaceChapterResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.Text != "Текст первой главы." || out.Title != "Глава 1" || out.Day != 1 || out.Kind != "chapter" {
		t.Fatalf("глава = %+v, want текст, заголовок, day и kind первой главы", out)
	}
	if out.World != "alpha" || out.ChapterID != chapterID {
		t.Fatalf("паспорт = (%q, %d), want (alpha, %d)", out.World, out.ChapterID, chapterID)
	}

	if rr := bookRequest(t, testSvc.handleBookChapter, bookChapterPath+"?world=alpha"); rr.Code != http.StatusBadRequest {
		t.Fatalf("без id: status = %d, want 400", rr.Code)
	}
	if rr := bookRequest(t, testSvc.handleBookChapter, bookChapterPath+"?world=alpha&id=9999"); rr.Code != http.StatusNotFound {
		t.Fatalf("неизвестная глава: status = %d, want 404", rr.Code)
	}
	openPath := bookChapterPath + "?world=alpha&id=" + strconv.FormatInt(openID, 10)
	if rr := bookRequest(t, testSvc.handleBookChapter, openPath); rr.Code != http.StatusNotFound {
		t.Fatalf("необработанная глава: status = %d, want 404", rr.Code)
	}
}

// TestWorkspaceSave — «Проверка» T-32-01 и T-37-14: полный текст главы проходит
// Цензор правок (орфография/пунктуация — можно, переписывание прозы — брак),
// пишется новой версией игрока с censor_passed=1; пустой текст и
// несуществующая глава отклоняются.
func TestWorkspaceSave(t *testing.T) {
	path := seedBookWorld(t)
	chapterID := seedBookChapter(t, path, 1, "Глава 1", "Текст первой главы.", "Дайджест 1.")

	body := fmt.Sprintf(`{"world":"alpha","chapter_id":%d,"text":"Текст первой главы!"}`, chapterID)
	rr := mcpRequest(t, testSvc.handleBookSave, http.MethodPost, bookSavePath, []byte(body), "application/json")
	if rr.Code != http.StatusOK {
		t.Fatalf("POST %s: status = %d, want 200; body=%s", bookSavePath, rr.Code, rr.Body.String())
	}
	var out workspaceSaveResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.World != "alpha" || out.ChapterID != chapterID || out.Version != 4 {
		t.Fatalf("ответ = %+v, want (alpha, %d, 4)", out, chapterID)
	}

	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	defer core.Close()
	var text, editedBy string
	var published, censorPassed int
	if err := core.QueryRow(
		`SELECT text, edited_by, published, censor_passed FROM book_text WHERE chapter_id = ? AND version = 4`,
		chapterID).Scan(&text, &editedBy, &published, &censorPassed); err != nil {
		t.Fatalf("SELECT book_text v4: %v", err)
	}
	if text != "Текст первой главы!" || editedBy != "player" || published != 0 || censorPassed != 1 {
		t.Fatalf("версия 4 = (%q, %q, %d, %d), want (Текст первой главы!, player, 0, 1)", text, editedBy, published, censorPassed)
	}

	// Переписывание прозы через POST /api/book/save — брак Цензора правок.
	rewriteBody := fmt.Sprintf(`{"world":"alpha","chapter_id":%d,"text":"Новый полный текст главы."}`, chapterID)
	rr = mcpRequest(t, testSvc.handleBookSave, http.MethodPost, bookSavePath, []byte(rewriteBody), "application/json")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("переписывание прозы: status = %d, want 400; body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "только правки орфографии/пунктуации") {
		t.Fatalf("брак Цензора: body=%s, want подсказку", rr.Body.String())
	}
	var maxVersion int64
	if err := core.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM book_text WHERE chapter_id = ?`, chapterID).Scan(&maxVersion); err != nil {
		t.Fatalf("SELECT MAX(version): %v", err)
	}
	if maxVersion != 4 {
		t.Fatalf("MAX(version) после брака = %d, want 4 (брак не пишется)", maxVersion)
	}

	emptyBody := fmt.Sprintf(`{"world":"alpha","chapter_id":%d,"text":"  "}`, chapterID)
	if rr := mcpRequest(t, testSvc.handleBookSave, http.MethodPost, bookSavePath, []byte(emptyBody), "application/json"); rr.Code != http.StatusBadRequest {
		t.Fatalf("пустой текст: status = %d, want 400", rr.Code)
	}
	missingBody := `{"world":"alpha","chapter_id":9999,"text":"Текст."}`
	if rr := mcpRequest(t, testSvc.handleBookSave, http.MethodPost, bookSavePath, []byte(missingBody), "application/json"); rr.Code != http.StatusNotFound {
		t.Fatalf("неизвестная глава: status = %d, want 404", rr.Code)
	}
	if rr := mcpRequest(t, testSvc.handleBookSave, http.MethodPost, bookSavePath, []byte(`{`), "application/json"); rr.Code != http.StatusBadRequest {
		t.Fatalf("битое тело: status = %d, want 400", rr.Code)
	}
}

// TestWorkspaceSaveEpilogue — «Проверка» T-37-14: эпилог (kind='epilogue')
// через POST /api/book/save сохраняется без Цензора правок.
func TestWorkspaceSaveEpilogue(t *testing.T) {
	path := seedBookWorld(t)
	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	ep, err := book.SaveEpilogue(core, "Эпилог", "Старый текст эпилога.")
	if err != nil {
		core.Close()
		t.Fatalf("SaveEpilogue: %v", err)
	}
	if err := core.Close(); err != nil {
		t.Fatalf("Close(core): %v", err)
	}

	body := fmt.Sprintf(`{"world":"alpha","chapter_id":%d,"text":"Совершенно новый текст эпилога игрока."}`, ep.ID)
	rr := mcpRequest(t, testSvc.handleBookSave, http.MethodPost, bookSavePath, []byte(body), "application/json")
	if rr.Code != http.StatusOK {
		t.Fatalf("POST %s (эпилог): status = %d, want 200; body=%s", bookSavePath, rr.Code, rr.Body.String())
	}
	var out workspaceSaveResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.Version != 2 {
		t.Fatalf("версия эпилога = %d, want 2", out.Version)
	}
}

// TestWorkspaceLLMSelect — «Проверка» T-32-01: выбранный бэкенд становится
// первым в маршруте чата, локальная запаска идёт последней, незнакомое имя
// отклоняется.
func TestWorkspaceLLMSelect(t *testing.T) {
	seedSettingsWorld(t)

	rr := mcpRequest(t, testSvc.handleLLMSelect, http.MethodPost, llmSelectPath,
		[]byte(`{"provider":"gemini-flash"}`), "application/json")
	if rr.Code != http.StatusOK {
		t.Fatalf("POST %s: status = %d, want 200; body=%s", llmSelectPath, rr.Code, rr.Body.String())
	}
	var out struct {
		Status  string   `json:"status"`
		Route   []string `json:"route"`
		Restart bool     `json:"restart_required"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.Status != "ok" || !out.Restart {
		t.Fatalf("ответ = %+v, want ok и restart_required", out)
	}
	if got := readSettingsKeys(testSvc.SettingsTOMLPath)["route_chat"]; got != "gemini-flash, local" {
		t.Fatalf("route_chat = %q, want %q", got, "gemini-flash, local")
	}

	if rr := mcpRequest(t, testSvc.handleLLMSelect, http.MethodPost, llmSelectPath,
		[]byte(`{"provider":"local"}`), "application/json"); rr.Code != http.StatusOK {
		t.Fatalf("local: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	if got := readSettingsKeys(testSvc.SettingsTOMLPath)["route_chat"]; got != "local" {
		t.Fatalf("route_chat = %q, want local", got)
	}

	if rr := mcpRequest(t, testSvc.handleLLMSelect, http.MethodPost, llmSelectPath,
		[]byte(`{"provider":"нет-такого"}`), "application/json"); rr.Code != http.StatusBadRequest {
		t.Fatalf("незнакомый провайдер: status = %d, want 400", rr.Code)
	}
	if rr := mcpRequest(t, testSvc.handleLLMSelect, http.MethodPost, llmSelectPath,
		[]byte(`{"provider":""}`), "application/json"); rr.Code != http.StatusBadRequest {
		t.Fatalf("пустой провайдер: status = %d, want 400", rr.Code)
	}
}
