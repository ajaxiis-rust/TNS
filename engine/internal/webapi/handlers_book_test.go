package webapi

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tns65/internal/book"
	"tns65/internal/db"
	"tns65/internal/testkit"
)

// seedBookWorld создаёт базу мира alpha по раскладке <root>/worlds/<slug>/<slug>.db,
// кладёт в world_meta слаг и синопсис, подменяет worldDBPath и bookRoot.
func seedBookWorld(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	worldDir := filepath.Join(root, "worlds", "alpha")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(worldDir, "alpha.db")

	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(raw, "world", "shared"); err != nil {
		raw.Close()
		t.Fatalf("Migrate(world, shared): %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("Close(raw): %v", err)
	}

	forge, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(forge): %v", err)
	}
	writeWorldMetaJSON := func(key, value string) {
		rawVal, err := json.Marshal(value)
		if err != nil {
			_ = forge.Close()
			t.Fatalf("json.Marshal(%s): %v", key, err)
		}
		if _, err := forge.Exec("world_meta",
			`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, key, string(rawVal)); err != nil {
			_ = forge.Close()
			t.Fatalf("INSERT world_meta %s: %v", key, err)
		}
	}
	writeWorldMetaJSON("slug", "alpha")
	writeWorldMetaJSON("synopsis", "Герой ищет дорогу домой.")
	if err := forge.Close(); err != nil {
		t.Fatalf("Close(forge): %v", err)
	}

	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	t.Cleanup(func() { _ = core.Close() })

	oldPath := testSvc.WorldDB
	testSvc.WorldDB = func(slug string) string {
		return filepath.Join(root, "worlds", slug, slug+".db")
	}
	oldRoot := testSvc.BookRoot
	testSvc.BookRoot = root
	t.Cleanup(func() {
		testSvc.WorldDB = oldPath
		testSvc.BookRoot = oldRoot
	})
	return path
}

// seedBookChapter вставляет обработанную (published) главу с действующим текстом
// и дайджестом. day — порядковый номер главы, n-ый среди обработанных.
func seedBookChapter(t *testing.T, path string, day int64, title, text, digest string) int64 {
	t.Helper()
	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	defer core.Close()

	res, err := core.Exec("book_chapters",
		`INSERT INTO book_chapters (day, title, status, kind, digest) VALUES (?, ?, 'published', 'chapter', ?)`,
		day, title, digest)
	if err != nil {
		t.Fatalf("INSERT book_chapters: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId: %v", err)
	}
	if _, err := core.Exec("book_text",
		`INSERT INTO book_text (chapter_id, version, text, edited_by, published, censor_passed) VALUES (?, 3, ?, 'player', 1, 1)`,
		id, text); err != nil {
		t.Fatalf("INSERT book_text: %v", err)
	}
	return id
}

// seedBookCut вставляет строку book_cuts (правка Цензора).
func seedBookCut(t *testing.T, path string, chapterID int64, cutText, reason, status string) {
	t.Helper()
	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	defer core.Close()
	if _, err := core.Exec("book_cuts",
		`INSERT INTO book_cuts (chapter_id, cut_text, reason, status) VALUES (?, ?, ?, ?)`,
		chapterID, cutText, reason, status); err != nil {
		t.Fatalf("INSERT book_cuts: %v", err)
	}
}

func bookRequest(t *testing.T, h http.HandlerFunc, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rr := httptest.NewRecorder()
	h(rr, req)
	return rr
}

// TestBookWindow — окно «Моя книга»: четыре вкладки, содержание и последняя
// обработанная глава (T-08-07, шаг 7).
func TestBookWindow(t *testing.T) {
	path := seedBookWorld(t)
	seedBookChapter(t, path, 1, "Глава 1", "Текст первой главы.", "Дайджест 1.")
	seedBookChapter(t, path, 2, "Глава 2", "Текст второй главы.", "Дайджест 2.")

	rr := bookRequest(t, testSvc.handleBookWindow, bookWindowPath+"?world=alpha")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200; body=%s", bookWindowPath, rr.Code, rr.Body.String())
	}
	var out bookWindowResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.WindowID != "book" {
		t.Fatalf("window_id = %q, want book", out.WindowID)
	}
	if len(out.Tabs) != 4 {
		t.Fatalf("tabs = %d, want 4", len(out.Tabs))
	}
	if len(out.Toc) != 2 {
		t.Fatalf("toc = %d, want 2", len(out.Toc))
	}
	if out.Chapter == nil || out.Chapter.Title != "Глава 2" {
		t.Fatalf("chapter = %+v, want последнюю главу «Глава 2»", out.Chapter)
	}
	if out.DigestState != "digest" || out.Digest != "Дайджест 2." {
		t.Fatalf("digest = (%q, %q), want (digest, Дайджест 2.)", out.DigestState, out.Digest)
	}
}

// seedBookClaim пишет заявку книги с вектором смысла (owner_table='book_claim')
// писателем core и возвращает её id.
func seedBookClaim(t *testing.T, path, text string, status book.ClaimStatus, embed *testkit.FakeEmbed) int64 {
	t.Helper()
	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	defer core.Close()
	claim, err := book.SaveClaim(context.Background(), core, embed, text, status)
	if err != nil {
		t.Fatalf("SaveClaim(%s): %v", status, err)
	}
	return claim.ID
}

// seedBookChapterVector пишет вектор смысла опубликованной главы
// (owner_table='book_chapters') — вход зазора «заявка ↔ книга».
func seedBookChapterVector(t *testing.T, path string, chapterID int64, text string, embed *testkit.FakeEmbed) {
	t.Helper()
	vec, err := embed.Embed(context.Background(), text)
	if err != nil {
		t.Fatalf("Embed главы: %v", err)
	}
	buf := make([]byte, len(vec)*4)
	for i, v := range vec {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(v))
	}
	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	defer core.Close()
	if _, err := core.Exec("vectors",
		`INSERT INTO vectors (owner_table, owner_id, model, dim, lang, source_text, vec, created_at)
		 VALUES ('book_chapters', ?, 'bge-m3', 1024, 'ru', ?, ?, '2026-01-01T00:00:00Z')`,
		chapterID, text, buf); err != nil {
		t.Fatalf("INSERT vectors главы: %v", err)
	}
}

// TestBookClaim — «Проверка» T-37-13: предложение заявки просматривается,
// утверждается и правится; утверждённая заявка даёт зазор «заявка ↔ книга» в
// полосе дайджеста окна.
func TestBookClaim(t *testing.T) {
	path := seedBookWorld(t)
	embed := testkit.NewFakeEmbed()
	oldEmbed := testSvc.Embedder
	testSvc.Embedder = embed
	t.Cleanup(func() { testSvc.Embedder = oldEmbed })

	chapterText := "Текст первой главы."
	ch := seedBookChapter(t, path, 1, "Глава 1", chapterText, "Дайджест 1.")
	seedBookChapterVector(t, path, ch, chapterText, embed)
	proposalText := "Герой ищет дорогу домой. Путь его лежит через кольцо гор."
	propID := seedBookClaim(t, path, proposalText, book.ClaimProposed, embed)

	// GET /api/book/claim: предложение видно, действующей заявки и зазора нет.
	rr := bookRequest(t, testSvc.handleBookClaim, bookClaimPath+"?world=alpha")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200; body=%s", bookClaimPath, rr.Code, rr.Body.String())
	}
	var view bookClaimResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &view); err != nil {
		t.Fatalf("bad JSON: %v (body=%s)", err, rr.Body.String())
	}
	if view.World != "alpha" {
		t.Fatalf("world = %q, want alpha", view.World)
	}
	if view.Claim != nil {
		t.Fatalf("claim = %+v, want nil до утверждения", view.Claim)
	}
	if view.Proposal == nil || view.Proposal.ID != propID || view.Proposal.Text != proposalText || view.Proposal.Status != "proposed" {
		t.Fatalf("proposal = %+v, want предложение %d", view.Proposal, propID)
	}
	if view.ClaimDrift != nil {
		t.Fatalf("claim_drift = %v, want nil без утверждённой заявки", *view.ClaimDrift)
	}

	// POST /api/book/claim/approve: предложение утверждается, зазор появляется.
	body := fmt.Sprintf(`{"world":"alpha","claim_id":%d}`, propID)
	rr = bookPost(t, testSvc.handleBookClaimApprove, bookClaimApprovePath, body)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST %s: status = %d, want 200; body=%s", bookClaimApprovePath, rr.Code, rr.Body.String())
	}
	var approved bookClaimResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &approved); err != nil {
		t.Fatalf("bad JSON: %v (body=%s)", err, rr.Body.String())
	}
	if approved.Claim == nil || approved.Claim.ID != propID || approved.Claim.Text != proposalText || approved.Claim.Status != "approved" {
		t.Fatalf("claim = %+v, want утверждённое предложение %d", approved.Claim, propID)
	}
	if approved.Proposal != nil {
		t.Fatalf("proposal = %+v, want nil после утверждения", approved.Proposal)
	}
	if approved.ClaimDrift == nil || *approved.ClaimDrift < 0 {
		t.Fatalf("claim_drift = %v, want зазор >= 0", approved.ClaimDrift)
	}

	// Полоса дайджеста окна показывает зазор утверждённой заявки.
	rr = bookRequest(t, testSvc.handleBookDigest, bookDigestPath+"?world=alpha")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200; body=%s", bookDigestPath, rr.Code, rr.Body.String())
	}
	var digest bookDigestResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &digest); err != nil {
		t.Fatalf("bad JSON digest: %v", err)
	}
	if digest.ClaimDrift == nil || *digest.ClaimDrift != *approved.ClaimDrift {
		t.Fatalf("digest claim_drift = %v, want %v", digest.ClaimDrift, *approved.ClaimDrift)
	}

	// Правка текста: пишет новую утверждённую заявку с вектором смысла.
	editedText := "Герой возвращается домой. Дорога ведёт через лес."
	body = fmt.Sprintf(`{"world":"alpha","claim_id":%d,"text":%q}`, propID, editedText)
	rr = bookPost(t, testSvc.handleBookClaimApprove, bookClaimApprovePath, body)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST %s (правка): status = %d, want 200; body=%s", bookClaimApprovePath, rr.Code, rr.Body.String())
	}
	var edited bookClaimResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &edited); err != nil {
		t.Fatalf("bad JSON: %v (body=%s)", err, rr.Body.String())
	}
	if edited.Claim == nil || edited.Claim.ID == propID || edited.Claim.Text != editedText || edited.Claim.Status != "approved" {
		t.Fatalf("claim = %+v, want новую утверждённую заявку %q", edited.Claim, editedText)
	}
	if edited.Claim.VectorID <= 0 {
		t.Fatalf("vector_id = %d, want > 0", edited.Claim.VectorID)
	}
	if edited.Proposal != nil {
		t.Fatalf("proposal = %+v, want nil после правки", edited.Proposal)
	}
	if edited.ClaimDrift == nil || *edited.ClaimDrift < 0 {
		t.Fatalf("claim_drift = %v, want зазор >= 0 после правки", edited.ClaimDrift)
	}

	// Заявка игрока без предложения: текст пишется сразу утверждённым.
	writtenText := "Новая заявка игрока. Второе предложение."
	body = fmt.Sprintf(`{"world":"alpha","text":%q}`, writtenText)
	rr = bookPost(t, testSvc.handleBookClaimApprove, bookClaimApprovePath, body)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST %s (текст игрока): status = %d, want 200; body=%s", bookClaimApprovePath, rr.Code, rr.Body.String())
	}
	var written bookClaimResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &written); err != nil {
		t.Fatalf("bad JSON: %v (body=%s)", err, rr.Body.String())
	}
	if written.Claim == nil || written.Claim.Text != writtenText || written.Claim.Status != "approved" {
		t.Fatalf("claim = %+v, want утверждённую заявку игрока %q", written.Claim, writtenText)
	}

	// Отказы: тело, мир, текст, id и отсутствие мира.
	if rr := bookRequest(t, testSvc.handleBookClaim, bookClaimPath); rr.Code != http.StatusBadRequest {
		t.Fatalf("GET без слага: status = %d, want 400", rr.Code)
	}
	if rr := bookRequest(t, testSvc.handleBookClaim, bookClaimPath+"?world=nope"); rr.Code != http.StatusNotFound {
		t.Fatalf("GET несуществующего мира: status = %d, want 404", rr.Code)
	}
	cases := []struct {
		name string
		body string
		want int
	}{
		{"bad json", `{`, http.StatusBadRequest},
		{"no world", fmt.Sprintf(`{"claim_id":%d}`, propID), http.StatusBadRequest},
		{"nothing to approve", `{"world":"alpha"}`, http.StatusBadRequest},
		{"too many sentences", `{"world":"alpha","text":"Раз. Два. Три. Четыре."}`, http.StatusBadRequest},
		{"unknown claim", `{"world":"alpha","claim_id":9999}`, http.StatusNotFound},
		{"no world file", `{"world":"nope","text":"Одна заявка."}`, http.StatusNotFound},
	}
	for _, c := range cases {
		if rr := bookPost(t, testSvc.handleBookClaimApprove, bookClaimApprovePath, c.body); rr.Code != c.want {
			t.Errorf("%s: status = %d, want %d; body=%s", c.name, rr.Code, c.want, rr.Body.String())
		}
	}
}

// TestBookDigest — «Проверка» T-08-07: полоса дайджеста последней обработанной
// главы; без обработанных глав — no_digest и пустой текст.
func TestBookDigest(t *testing.T) {
	path := seedBookWorld(t)

	rr := bookRequest(t, testSvc.handleBookDigest, bookDigestPath+"?world=alpha")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200; body=%s", bookDigestPath, rr.Code, rr.Body.String())
	}
	var empty bookDigestResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &empty); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if empty.World != "alpha" {
		t.Fatalf("world = %q, want alpha", empty.World)
	}
	if empty.DigestState != "no_digest" {
		t.Fatalf("digest_state = %q, want no_digest", empty.DigestState)
	}
	if empty.Digest != "" {
		t.Fatalf("digest = %q, want пусто", empty.Digest)
	}

	digest := "Первое предложение. Второе предложение. Третье предложение. Четвёртое предложение. Пятое предложение. Шестое предложение."
	seedBookChapter(t, path, 1, "Глава 1", "Текст первой главы.", digest)

	rr = bookRequest(t, testSvc.handleBookDigest, bookDigestPath+"?world=alpha")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200; body=%s", bookDigestPath, rr.Code, rr.Body.String())
	}
	var got bookDigestResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if got.DigestState != "digest" {
		t.Fatalf("digest_state = %q, want digest", got.DigestState)
	}
	if got.Digest != digest {
		t.Fatalf("digest = %q, want %q", got.Digest, digest)
	}

	// Пустой слаг — 400; мира нет — 404.
	if rr := bookRequest(t, testSvc.handleBookDigest, bookDigestPath); rr.Code != http.StatusBadRequest {
		t.Fatalf("GET без слага: status = %d, want 400", rr.Code)
	}
	if rr := bookRequest(t, testSvc.handleBookDigest, bookDigestPath+"?world=nope"); rr.Code != http.StatusNotFound {
		t.Fatalf("GET несуществующего мира: status = %d, want 404", rr.Code)
	}
}

// TestCensorCuts — «Проверка» T-08-07: правки Цензора «было → стало»,
// применённые и отклонённые, в порядке поступления.
func TestCensorCuts(t *testing.T) {
	path := seedBookWorld(t)
	ch := seedBookChapter(t, path, 1, "Глава 1", "Текст.", "Дайджест.")
	seedBookCut(t, path, ch, "ёлку. → ёлку…", "пунктуация", "applied")
	seedBookCut(t, path, ch, "красный быстрый автомобиль", "замена или перестановка слова", "rejected")

	rr := bookRequest(t, testSvc.handleBookCuts, bookCutsPath+"?world=alpha")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200; body=%s", bookCutsPath, rr.Code, rr.Body.String())
	}
	var out bookCutsResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.World != "alpha" {
		t.Fatalf("world = %q, want alpha", out.World)
	}
	if len(out.Cuts) != 2 {
		t.Fatalf("cuts = %d, want 2 (%+v)", len(out.Cuts), out.Cuts)
	}

	if out.Cuts[0].Status != "applied" || out.Cuts[0].Before != "ёлку." || out.Cuts[0].After != "ёлку…" {
		t.Fatalf("cut[0] = %+v, want applied «ёлку. → ёлку…»", out.Cuts[0])
	}
	if out.Cuts[1].Status != "rejected" || out.Cuts[1].Before != "" || out.Cuts[1].After != "красный быстрый автомобиль" {
		t.Fatalf("cut[1] = %+v, want rejected с текстом результата", out.Cuts[1])
	}

	// Пустой слаг — 400; мира нет — 404.
	if rr := bookRequest(t, testSvc.handleBookCuts, bookCutsPath); rr.Code != http.StatusBadRequest {
		t.Fatalf("GET без слага: status = %d, want 400", rr.Code)
	}
	if rr := bookRequest(t, testSvc.handleBookCuts, bookCutsPath+"?world=nope"); rr.Code != http.StatusNotFound {
		t.Fatalf("GET несуществующего мира: status = %d, want 404", rr.Code)
	}
}

// TestBookExport — «Проверка» T-08-07: выгрузка MD главы и книги с именами
// <slug>-chapter-<N>.md и <slug>-book.md.
func TestBookExport(t *testing.T) {
	path := seedBookWorld(t)
	seedBookChapter(t, path, 1, "Глава 1", "Текст первой главы.", "Дайджест 1.")
	seedBookChapter(t, path, 2, "Глава 2", "Текст второй главы.", "Дайджест 2.")

	rr := bookRequest(t, testSvc.handleBookExport, bookExportPath+"?world=alpha&format=md&scope=chapter&chapter=1")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s (chapter): status = %d, want 200; body=%s", bookExportPath, rr.Code, rr.Body.String())
	}
	var chRes bookExportResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &chRes); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if chRes.Path != "alpha-chapter-1.md" {
		t.Fatalf("path = %q, want alpha-chapter-1.md", chRes.Path)
	}
	chFile := filepath.Join(testSvc.BookRoot, "worlds", "alpha", "export", "alpha-chapter-1.md")
	data, err := os.ReadFile(chFile)
	if err != nil {
		t.Fatalf("ReadFile главы: %v", err)
	}
	if !strings.Contains(string(data), "# Глава 1") {
		t.Fatalf("файл главы без заголовка: %q", data)
	}

	rr = bookRequest(t, testSvc.handleBookExport, bookExportPath+"?world=alpha&format=md&scope=book")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s (book): status = %d, want 200; body=%s", bookExportPath, rr.Code, rr.Body.String())
	}
	var bookRes bookExportResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &bookRes); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if bookRes.Path != "alpha-book.md" {
		t.Fatalf("path = %q, want alpha-book.md", bookRes.Path)
	}
	bookFile := filepath.Join(testSvc.BookRoot, "worlds", "alpha", "export", "alpha-book.md")
	data, err = os.ReadFile(bookFile)
	if err != nil {
		t.Fatalf("ReadFile книги: %v", err)
	}
	for _, heading := range []string{"# Глава 1", "# Глава 2"} {
		if !strings.Contains(string(data), heading) {
			t.Fatalf("в книге нет заголовка %q: %q", heading, data)
		}
	}

	// Другой формат и неверная гранулярность — 400.
	if rr := bookRequest(t, testSvc.handleBookExport, bookExportPath+"?world=alpha&format=docx&scope=book"); rr.Code != http.StatusBadRequest {
		t.Fatalf("GET docx: status = %d, want 400", rr.Code)
	}
	if rr := bookRequest(t, testSvc.handleBookExport, bookExportPath+"?world=alpha&format=md&scope=nope"); rr.Code != http.StatusBadRequest {
		t.Fatalf("GET scope=nope: status = %d, want 400", rr.Code)
	}
	if rr := bookRequest(t, testSvc.handleBookExport, bookExportPath+"?world=alpha&format=md&scope=chapter"); rr.Code != http.StatusBadRequest {
		t.Fatalf("GET chapter без номера: status = %d, want 400", rr.Code)
	}
}

// seedBookEditorChapter вставляет главу с версией Редактора (edited_by='editor',
// published=0) и без действующей издательской версии — вход правок игрока.
func seedBookEditorChapter(t *testing.T, path string, day int64, title, text, digest string) int64 {
	t.Helper()
	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	defer core.Close()

	res, err := core.Exec("book_chapters",
		`INSERT INTO book_chapters (day, title, status, kind, digest) VALUES (?, ?, 'closed', 'chapter', ?)`,
		day, title, digest)
	if err != nil {
		t.Fatalf("INSERT book_chapters: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId: %v", err)
	}
	if _, err := core.Exec("book_text",
		`INSERT INTO book_text (chapter_id, version, text, edited_by, published) VALUES (?, 2, ?, 'editor', 0)`,
		id, text); err != nil {
		t.Fatalf("INSERT book_text: %v", err)
	}
	return id
}

// bookPost отправляет POST на маршрут книги с JSON-телом.
func bookPost(t *testing.T, h http.HandlerFunc, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h(rr, req)
	return rr
}

// TestBookEditsApply — «Проверка» T-27-01: правка игрока применяется к версии
// главы, а версия Редактора публикуется мостом до правок (источник editSource).
func TestBookEditsApply(t *testing.T) {
	path := seedBookWorld(t)
	ch := seedBookEditorChapter(t, path, 1, "Глава 1",
		"Иван пришёл. превед олдбанский. Ночь опустилась на город.", "Глава закрыта сном.")

	body := fmt.Sprintf(`{"world":"alpha","chapter_id":%d,"edits":[{"before":"олдбанский","after":"олбанский"}]}`, ch)
	rr := bookPost(t, testSvc.handleBookEdits, bookEditsPath, body)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST %s: status = %d, want 200; body=%s", bookEditsPath, rr.Code, rr.Body.String())
	}
	var out bookEditsResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v (body=%s)", err, rr.Body.String())
	}
	if len(out.Applied) != 1 || out.Applied[0].Before != "олдбанский" || out.Applied[0].After != "олбанский" {
		t.Fatalf("applied = %+v, want одну правку", out.Applied)
	}
	if len(out.Rejected) != 0 {
		t.Fatalf("rejected = %+v, want пусто", out.Rejected)
	}

	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	defer core.Close()

	var editorPublished int
	if err := core.QueryRow(
		`SELECT published FROM book_text WHERE chapter_id = ? AND edited_by = 'editor'`, ch).
		Scan(&editorPublished); err != nil {
		t.Fatalf("SELECT published версии Редактора: %v", err)
	}
	if editorPublished != 1 {
		t.Fatalf("версия Редактора published = %d, want 1 (мост публикации)", editorPublished)
	}
	var playerText string
	if err := core.QueryRow(
		`SELECT text FROM book_text WHERE chapter_id = ? AND edited_by = 'player' ORDER BY version DESC LIMIT 1`, ch).
		Scan(&playerText); err != nil {
		t.Fatalf("SELECT текста правок игрока: %v", err)
	}
	if !strings.Contains(playerText, "олбанский") || strings.Contains(playerText, "олдбанский") {
		t.Fatalf("текст правок игрока = %q, want применённую правку", playerText)
	}
}

// TestBookEditsRejected — отклонённая Цензором правка возвращается с причиной и
// в книгу не попадает.
func TestBookEditsRejected(t *testing.T) {
	path := seedBookWorld(t)
	ch := seedBookChapter(t, path, 1, "Глава 1", "Иван пришёл домой. Ночь тиха.", "Дайджест.")

	body := fmt.Sprintf(`{"world":"alpha","chapter_id":%d,"edits":[{"before":"Иван пришёл","after":"Гастон пришёл"}]}`, ch)
	rr := bookPost(t, testSvc.handleBookEdits, bookEditsPath, body)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST %s: status = %d, want 200; body=%s", bookEditsPath, rr.Code, rr.Body.String())
	}
	var out bookEditsResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v (body=%s)", err, rr.Body.String())
	}
	if len(out.Applied) != 0 {
		t.Fatalf("applied = %+v, want пусто", out.Applied)
	}
	if len(out.Rejected) != 1 {
		t.Fatalf("rejected = %+v, want одну отклонённую правку", out.Rejected)
	}
	if out.Rejected[0].Reason == "" {
		t.Fatal("rejected без причины Цензора")
	}
	if out.Rejected[0].After != "Гастон пришёл" {
		t.Fatalf("rejected[0] = %+v, want текст правки", out.Rejected[0])
	}
}

// TestBookEditsPublishBridge — глава с версией Редактора публикуется мостом до
// правок: отклонённая правка всё равно проходит без ErrNoPublished.
func TestBookEditsPublishBridge(t *testing.T) {
	path := seedBookWorld(t)
	ch := seedBookEditorChapter(t, path, 1, "Глава 1", "Иван пришёл домой.", "Дайджест.")

	body := fmt.Sprintf(`{"world":"alpha","chapter_id":%d,"edits":[{"before":"Иван пришёл","after":"Гастон пришёл"}]}`, ch)
	rr := bookPost(t, testSvc.handleBookEdits, bookEditsPath, body)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST %s: status = %d, want 200 без ErrNoPublished; body=%s", bookEditsPath, rr.Code, rr.Body.String())
	}
	var out bookEditsResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v (body=%s)", err, rr.Body.String())
	}
	if len(out.Rejected) != 1 {
		t.Fatalf("rejected = %+v, want одну отклонённую правку", out.Rejected)
	}

	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	defer core.Close()
	var version int64
	if err := core.QueryRow(
		`SELECT version FROM book_text WHERE chapter_id = ? AND published = 1`, ch).Scan(&version); err != nil {
		t.Fatalf("SELECT published версии: %v", err)
	}
	if version != 2 {
		t.Fatalf("published версия = %d, want 2 (версия Редактора)", version)
	}
}

// TestBookEditsBadRequest — отказы маршрута правок: тело, мир, глава, пустые
// правки и глава без версии для правок.
func TestBookEditsBadRequest(t *testing.T) {
	path := seedBookWorld(t)
	ch := seedBookChapter(t, path, 1, "Глава 1", "Текст.", "Дайджест.")

	cases := []struct {
		name string
		body string
		want int
	}{
		{"bad json", `{`, http.StatusBadRequest},
		{"no world", fmt.Sprintf(`{"chapter_id":%d,"edits":[{"before":"а","after":"б"}]}`, ch), http.StatusBadRequest},
		{"no chapter", `{"world":"alpha","edits":[{"before":"а","after":"б"}]}`, http.StatusBadRequest},
		{"no edits", fmt.Sprintf(`{"world":"alpha","chapter_id":%d}`, ch), http.StatusBadRequest},
		{"no world file", `{"world":"nope","chapter_id":1,"edits":[{"before":"а","after":"б"}]}`, http.StatusNotFound},
	}
	for _, c := range cases {
		if rr := bookPost(t, testSvc.handleBookEdits, bookEditsPath, c.body); rr.Code != c.want {
			t.Errorf("%s: status = %d, want %d; body=%s", c.name, rr.Code, c.want, rr.Body.String())
		}
	}

	// Глава без версии текста: править нечего — конфликт, а не отказ тела.
	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	defer core.Close()
	res, err := core.Exec("book_chapters",
		`INSERT INTO book_chapters (day, title, status, kind) VALUES (9, 'Пустая', 'closed', 'chapter')`)
	if err != nil {
		t.Fatalf("INSERT book_chapters: %v", err)
	}
	emptyID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId: %v", err)
	}
	body := fmt.Sprintf(`{"world":"alpha","chapter_id":%d,"edits":[{"before":"а","after":"б"}]}`, emptyID)
	if rr := bookPost(t, testSvc.handleBookEdits, bookEditsPath, body); rr.Code != http.StatusConflict {
		t.Fatalf("глава без версии: status = %d, want 409; body=%s", rr.Code, rr.Body.String())
	}
}
