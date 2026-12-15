package webapi

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode"

	"tns65/internal/book"
	"tns65/internal/core"
	"tns65/internal/db"
	"tns65/internal/lemmarpc"
	"tns65/internal/models"
	"tns65/internal/psychotype"
	"tns65/internal/turn"
	"tns65/internal/workshop"
)

// seedChatWorld создаёт базу мира alpha по раскладке <root>/worlds/<slug>/<slug>.db,
// кладёт в world_meta заголовок и режим походов, заводит состояние героя и
// подменяет worldDBPath, активный мир и память последней активности.
func seedChatWorld(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	worldDir := filepath.Join(root, "worlds", "alpha")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(worldDir, "alpha.db")
	if err := os.WriteFile(filepath.Join(worldDir, "state"), []byte("ready\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(raw, "world", "shared"); err != nil {
		_ = raw.Close()
		t.Fatal(err)
	}
	_ = raw.Close()

	forge, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatal(err)
	}
	for key, val := range map[string]string{"title": "alpha", "travel_mode": "вымышленная"} {
		rawVal, err := json.Marshal(val)
		if err != nil {
			_ = forge.Close()
			t.Fatal(err)
		}
		if _, err := forge.Exec("world_meta",
			`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, key, string(rawVal)); err != nil {
			_ = forge.Close()
			t.Fatal(err)
		}
	}
	_ = forge.Close()

	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.Exec("character_state",
		`INSERT INTO character_state (character_id, place_id, mood, status) VALUES (0, 1, 'спокоен', 'в игре')`); err != nil {
		_ = core.Close()
		t.Fatal(err)
	}
	_ = core.Close()

	oldHub := testSvc.Hub
	oldPath := testSvc.WorldDB
	testSvc.WorldDB = func(slug string) string {
		return filepath.Join(root, "worlds", slug, slug+".db")
	}
	// Общая литературная база инстанса (МК-6) — в корне временного каталога:
	// тест не пишет в рабочий каталог пакета.
	oldLit := testSvc.LitDB
	testSvc.LitDB = func(string) string { return filepath.Join(root, "literary.db") }
	oldLast := testSvc.lastActive
	testSvc.lastActive = map[string]time.Time{}
	t.Cleanup(func() {
		testSvc.WorldDB = oldPath
		testSvc.LitDB = oldLit
		testSvc.lastActive = oldLast
		testSvc.setActiveSlug("")
		testSvc.Hub = oldHub
		testSvc.Log = nil
	})
	testSvc.setActiveSlug("alpha")
	return path
}

// chatRequest выполняет запрос к хендлеру чата напрямую.
func chatRequest(t *testing.T, h http.HandlerFunc, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	rr := httptest.NewRecorder()
	h(rr, req)
	return rr
}

// chatChunk — порция сцены из WS-топика turn.stream. Черновые порции генерации
// несут stream_id (строки хода ещё нет), turn_id — порции по готовой сцене.
type chatChunk struct {
	StreamID string `json:"stream_id"`
	TurnID   int64  `json:"turn_id"`
	Text     string `json:"text"`
}

// dialTestWS поднимает клиентское WS-подключение к серверу и подписывается на
// топики. Рукопожатие, кадры и маски — общий слой wsframe.
func dialTestWS(t *testing.T, baseURL string, topics []string) (net.Conn, *bufio.Reader) {
	t.Helper()
	u, err := url.Parse(baseURL)
	if err != nil {
		t.Fatal(err)
	}
	host := u.Host
	var dialer net.Dialer
	conn, err := dialer.DialContext(context.Background(), "tcp", host)
	if err != nil {
		t.Fatal(err)
	}

	key, err := wsClientKey()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(conn, wsClientRequest("/ws", host, key)); err != nil {
		t.Fatal(err)
	}

	br := bufio.NewReader(conn)
	status, err := br.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(status, "101") {
		t.Fatalf("ws handshake: %q", status)
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimRight(line, "\r\n") == "" {
			break
		}
	}

	sub, err := json.Marshal(map[string]any{"type": "subscribe", "topics": topics})
	if err != nil {
		t.Fatal(err)
	}
	if err := writeWSFrame(conn, opText, sub, true); err != nil {
		t.Fatal(err)
	}
	return conn, br
}

// collectTurnChunks читает порции топика turn.stream до тайм-аута.
func collectTurnChunks(t *testing.T, conn net.Conn, br *bufio.Reader) []chatChunk {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var out []chatChunk
	for {
		op, data, err := readWSFrame(br, false)
		if err != nil {
			break
		}
		if op != opText {
			continue
		}
		var msg WSMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}
		if msg.Topic != turnStreamTopic || msg.EventType != turnChunkEvent {
			continue
		}
		var c chatChunk
		if err := json.Unmarshal(msg.Payload, &c); err != nil {
			continue
		}
		out = append(out, c)
	}
	return out
}

// TestTurnEndpoint — реплика уходит в конвейер и коммитится строкой turns;
// слеш-команда идёт тем же конвейером.
func TestTurnEndpoint(t *testing.T) {
	path := seedChatWorld(t)

	// Лексикон пакета грузится из st.PackDir (D-093): словарный голос
	// подтверждения активен, без лемматизатора реплика уходит на переспрос.
	oldLemmatizer := testSvc.Lemmatizer
	testSvc.Lemmatizer = chatTestLemmatizer{}
	t.Cleanup(func() { testSvc.Lemmatizer = oldLemmatizer })

	rr := chatRequest(t, testSvc.handleChatTurn, http.MethodPost, chatTurnPath, `{"world":"alpha","text":"Я иду по дороге."}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/turn: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var res struct {
		TurnID int64 `json:"turn_id"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if res.TurnID <= 0 {
		t.Fatalf("turn_id = %d, want > 0", res.TurnID)
	}

	reader, err := db.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	var n int
	if err := reader.QueryRow(`SELECT COUNT(*) FROM turns`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("строк в turns = %d, want 1", n)
	}
	var reply string
	if err := reader.QueryRow(`SELECT reply_text FROM turns WHERE id = ?`, res.TurnID).Scan(&reply); err != nil {
		t.Fatal(err)
	}
	if reply == "" {
		t.Fatal("reply_text пуст")
	}

	rr = chatRequest(t, testSvc.handleChatTurn, http.MethodPost, chatTurnPath, `{"world":"alpha","text":"/статус"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/turn (команда): status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var cmdRes struct {
		TurnID int64 `json:"turn_id"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &cmdRes); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if cmdRes.TurnID <= 0 {
		t.Fatalf("turn_id команды = %d, want > 0", cmdRes.TurnID)
	}
	if err := reader.QueryRow(`SELECT COUNT(*) FROM turns`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("строк в turns после команды = %d, want 2", n)
	}

	if rr := chatRequest(t, testSvc.handleChatTurn, http.MethodPost, chatTurnPath, `{}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("пустое тело: status = %d, want 400", rr.Code)
	}
	if rr := chatRequest(t, testSvc.handleChatTurn, http.MethodPost, chatTurnPath, `{"world":"alpha"}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("без текста: status = %d, want 400", rr.Code)
	}
	if rr := chatRequest(t, testSvc.handleChatTurn, http.MethodPost, chatTurnPath, `{"world":"nope","text":"х"}`); rr.Code != http.StatusNotFound {
		t.Fatalf("несуществующий мир: status = %d, want 404", rr.Code)
	}
}

// TestTurnOpensChapter — «Проверка» T-26-07 (D-018): реплика игрока открывает
// главу книги без Челнока — книга растёт с первого хода.
func TestTurnOpensChapter(t *testing.T) {
	path := seedChatWorld(t)

	rr := chatRequest(t, testSvc.handleChatTurn, http.MethodPost, chatTurnPath, `{"world":"alpha","text":"Я открываю глаза."}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/turn: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}

	reader, err := db.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var id, day int64
	var status, kind string
	if err := reader.QueryRow(`SELECT id, day, status, kind FROM book_chapters`).
		Scan(&id, &day, &status, &kind); err != nil {
		t.Fatalf("SELECT book_chapters: %v", err)
	}
	if status != "open" || day < 1 {
		t.Fatalf("глава после реплики = day %d, status %q, want открытую главу дня", day, status)
	}
}

// TestTurnEndpointTooLong — реплика длиннее лимита отвергается до конвейера
// (IMP-7): 400 с подсказкой, строка хода не появляется.
func TestTurnEndpointTooLong(t *testing.T) {
	path := seedChatWorld(t)

	body, err := json.Marshal(chatTurnRequest{World: "alpha", Text: strings.Repeat("я", 4001)})
	if err != nil {
		t.Fatal(err)
	}
	rr := chatRequest(t, testSvc.handleChatTurn, http.MethodPost, chatTurnPath, string(body))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/turn сверх лимита: status = %d, want 400; body=%s", rr.Code, rr.Body.String())
	}
	var eb errorBody
	if err := json.Unmarshal(rr.Body.Bytes(), &eb); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if eb.Error.Code != codeBadRequest {
		t.Fatalf("код ошибки = %q, want %q", eb.Error.Code, codeBadRequest)
	}
	if !strings.Contains(eb.Error.Message, "длиннее 2000 токенов") || !strings.Contains(eb.Error.Message, "2001") {
		t.Fatalf("подсказка = %q, want лимит 2000 и оценку 2001", eb.Error.Message)
	}

	reader, err := db.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var n int
	if err := reader.QueryRow(`SELECT COUNT(*) FROM turns`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("строк в turns = %d, want 0: ход не должен начинаться", n)
	}
}

// TestChatLastActiveGetter — геттер последней активности мира (T-21-05): без
// реплик — нулевое время, после реплики — момент реплики.
func TestChatLastActiveGetter(t *testing.T) {
	seedChatWorld(t)

	if got := ChatLastActive(testSvc, "alpha"); !got.IsZero() {
		t.Fatalf("без реплик = %v, want нулевое время", got)
	}
	before := testSvc.Clock.Now()
	testSvc.chatTouch("alpha")
	got := ChatLastActive(testSvc, "alpha")
	if got.IsZero() || got.Before(before) || got.After(testSvc.Clock.Now().Add(time.Second)) {
		t.Fatalf("после реплики = %v, want момент между %v и текущим", got, before)
	}
}

// TestChatState — панель мир/герой/система и сводка при возврате до первой
// реплики.
func TestChatState(t *testing.T) {
	seedChatWorld(t)

	// Лексикон из st.PackDir: словарный голос подтверждения требует лемматизатор
	// и реплику с глаголом намерения, иначе ход уходит на переспрос.
	oldLemmatizer := testSvc.Lemmatizer
	testSvc.Lemmatizer = chatTestLemmatizer{}
	t.Cleanup(func() { testSvc.Lemmatizer = oldLemmatizer })

	// Отсутствие превысило порог ночи — при возврате есть сводка.
	testSvc.lastActive["alpha"] = time.Now().Add(-500 * time.Minute)

	rr := chatRequest(t, testSvc.handleChatState, http.MethodGet, chatStatePath+"?world=alpha", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/state: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var out chatStateResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.World != "alpha" {
		t.Fatalf("world = %q, want alpha", out.World)
	}
	if out.WorldState["title"] != "alpha" {
		t.Fatalf("world_state.title = %q, want alpha", out.WorldState["title"])
	}
	if out.Hero.PlaceID != 1 || out.Hero.Mood != "спокоен" {
		t.Fatalf("hero = %+v, want place_id 1 и mood спокоен", out.Hero)
	}
	if out.System.Mode != "normal" {
		t.Fatalf("system.mode = %q, want normal", out.System.Mode)
	}
	if out.ReturnSummary == "" {
		t.Fatal("return_summary пуст при возврате")
	}

	// После первой реплики сводка гаснет, ход попадает в журнал с id сцены.
	rr = chatRequest(t, testSvc.handleChatTurn, http.MethodPost, chatTurnPath, `{"world":"alpha","text":"Я иду по дороге."}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/turn: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	rr = chatRequest(t, testSvc.handleChatState, http.MethodGet, chatStatePath+"?world=alpha", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/state после хода: status = %d, want 200", rr.Code)
	}
	var after chatStateResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &after); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if after.ReturnSummary != "" {
		t.Fatalf("return_summary = %q после первой реплики, want пусто", after.ReturnSummary)
	}
	if len(after.Turns) != 1 {
		t.Fatalf("turns = %d, want 1", len(after.Turns))
	}
	if after.Turns[0].SceneID <= 0 {
		t.Fatalf("scene_id = %d, want > 0 для сигналов", after.Turns[0].SceneID)
	}
}

// TestChatStateReturnNews — возврат отдаёт непустой return_news из журнала
// событий мира (T-03-14, FIX-3): state читает вести последнего возврата, а
// пустой журнал отдаёт пустой массив, не null.
func TestChatStateReturnNews(t *testing.T) {
	path := seedChatWorld(t)

	rr := chatRequest(t, testSvc.handleChatState, http.MethodGet, chatStatePath+"?world=alpha", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/state: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var empty chatStateResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &empty); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if empty.ReturnNews == nil || len(empty.ReturnNews) != 0 {
		t.Fatalf("return_news пустого журнала = %v, want []", empty.ReturnNews)
	}
	if !strings.Contains(rr.Body.String(), `"return_news":[]`) {
		t.Fatalf("return_news в JSON = %s, want []", rr.Body.String())
	}

	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatal(err)
	}
	insert := func(kind, payload string) {
		t.Helper()
		if _, err := core.Exec("events",
			`INSERT INTO events (day, kind, payload_json, source) VALUES (0, ?, ?, 'core')`,
			kind, payload); err != nil {
			_ = core.Close()
			t.Fatalf("insert %s: %v", kind, err)
		}
	}
	// Давний возврат, сводка и текущий возврат: state отдаёт вести последнего.
	insert(turn.NewsEventKind, `{"texts":["Весть: дальний круг мира продвинулся (1)."]}`)
	insert("digest", `{"summary":"Пока тебя не было, мир изменился.","absent_min":540,"deferred_fired":1}`)
	insert(turn.NewsEventKind, `{"texts":["Весть: дальний круг мира продвинулся (1).","Весть: дальний круг мира продвинулся (2)."]}`)
	_ = core.Close()

	rr = chatRequest(t, testSvc.handleChatState, http.MethodGet, chatStatePath+"?world=alpha", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/state после возврата: status = %d, want 200", rr.Code)
	}
	var out chatStateResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	want := []string{
		"Весть: дальний круг мира продвинулся (1).",
		"Весть: дальний круг мира продвинулся (2).",
	}
	if len(out.ReturnNews) != len(want) {
		t.Fatalf("return_news = %v, want %v", out.ReturnNews, want)
	}
	for i := range want {
		if out.ReturnNews[i] != want[i] {
			t.Fatalf("return_news[%d] = %q, want %q", i, out.ReturnNews[i], want[i])
		}
	}

	// Запись старого формата (одна весть в событии) читается как одна весть.
	core, err = db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.Exec("events",
		`INSERT INTO events (day, kind, payload_json, source) VALUES (0, ?, ?, 'core')`,
		turn.NewsEventKind, `{"text":"Весть: старая запись."}`); err != nil {
		_ = core.Close()
		t.Fatal(err)
	}
	_ = core.Close()

	rr = chatRequest(t, testSvc.handleChatState, http.MethodGet, chatStatePath+"?world=alpha", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/state со старой вестью: status = %d, want 200", rr.Code)
	}
	var legacy chatStateResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &legacy); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if len(legacy.ReturnNews) != 1 || legacy.ReturnNews[0] != "Весть: старая запись." {
		t.Fatalf("return_news старой записи = %v, want одну весть", legacy.ReturnNews)
	}
}

// TestChatStateReturnNewsAfterAbsence — возврат после ночного отсутствия:
// ход пишет вести в журнал событий, GET /api/state отдаёт их непустым массивом
// (T-03-14, FIX-3).
func TestChatStateReturnNewsAfterAbsence(t *testing.T) {
	path := seedChatWorld(t)
	testSvc.lastActive["alpha"] = time.Now().Add(-500 * time.Minute)

	// Лицо дальнего круга: за отсутствие продвигается вектор судьбы и по
	// возврату приходит весть.
	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.Exec("characters",
		`INSERT INTO characters (id, name, psychotype, estate, card_json) VALUES (1, '', 'INTJ', 'крестьянин', '{}')`); err != nil {
		_ = core.Close()
		t.Fatal(err)
	}
	_ = core.Close()

	rr := chatRequest(t, testSvc.handleChatTurn, http.MethodPost, chatTurnPath, `{"world":"alpha","text":"Я вернулся."}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/turn: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}

	rr = chatRequest(t, testSvc.handleChatState, http.MethodGet, chatStatePath+"?world=alpha", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/state: status = %d, want 200", rr.Code)
	}
	var out chatStateResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if len(out.ReturnNews) == 0 {
		t.Fatalf("return_news пуст после возврата с вестями; body=%s", rr.Body.String())
	}
	for _, news := range out.ReturnNews {
		if strings.TrimSpace(news) == "" {
			t.Fatalf("return_news содержит пустую весть: %v", out.ReturnNews)
		}
	}
}

// TestChatStateHeroHealthAndPlace — /api/state отдаёт здоровье из слоя состояния
// character_layers и название/тип места из places (W2), только чтением.
func TestChatStateHeroHealthAndPlace(t *testing.T) {
	path := seedChatWorld(t)

	forge, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := forge.Exec("places", `INSERT INTO places (id, name, kind) VALUES (1, 'Таверна', 'город')`); err != nil {
		_ = forge.Close()
		t.Fatal(err)
	}
	_ = forge.Close()

	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(map[string]int{"health": 50})
	if _, err := core.Exec("character_layers",
		`INSERT INTO character_layers (character_id, layer, payload_json) VALUES (0, 'state', ?)`, string(raw)); err != nil {
		_ = core.Close()
		t.Fatal(err)
	}
	_ = core.Close()

	rr := chatRequest(t, testSvc.handleChatState, http.MethodGet, chatStatePath+"?world=alpha", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/state: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var out chatStateResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if !out.Hero.HealthKnown || out.Hero.Health != 50 {
		t.Fatalf("hero health = %d/%v, want 50/true", out.Hero.Health, out.Hero.HealthKnown)
	}
	if out.Hero.Place != "Таверна" || out.Hero.PlaceKind != "город" {
		t.Fatalf("hero place = %q/%q, want Таверна/город", out.Hero.Place, out.Hero.PlaceKind)
	}
}

// TestSceneSignal — сигнал сцены пишется в scene_signals.
func TestSceneSignal(t *testing.T) {
	seedChatWorld(t)

	rr := chatRequest(t, testSvc.handleChatSignal, http.MethodPost, "/api/scene/7/signal", `{"kind":"like"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/scene/7/signal (like): status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	rr = chatRequest(t, testSvc.handleChatSignal, http.MethodPost, "/api/scene/8/signal", `{"kind":"dislike"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/scene/8/signal (dislike): status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}

	reader, err := db.OpenReader(testSvc.WorldDB("alpha"))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	var n int
	if err := reader.QueryRow(`SELECT COUNT(*) FROM scene_signals`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("строк scene_signals = %d, want 2", n)
	}
	var kind string
	if err := reader.QueryRow(`SELECT kind FROM scene_signals WHERE scene_id = 7`).Scan(&kind); err != nil {
		t.Fatal(err)
	}
	if kind != "like" {
		t.Fatalf("kind сцены 7 = %q, want like", kind)
	}

	if rr := chatRequest(t, testSvc.handleChatSignal, http.MethodPost, "/api/scene/7/signal", `{"kind":"neutral"}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("kind=neutral: status = %d, want 400", rr.Code)
	}
	if rr := chatRequest(t, testSvc.handleChatSignal, http.MethodPost, "/api/scene/x/signal", `{"kind":"like"}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("неверный id: status = %d, want 400", rr.Code)
	}
}

// readTurnChunk читает одну порцию топика turn.stream до тайм-аута.
func readTurnChunk(t *testing.T, conn net.Conn, br *bufio.Reader) chatChunk {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	for {
		op, data, err := readWSFrame(br, false)
		if err != nil {
			t.Fatalf("порция по WS turn.stream не пришла: %v", err)
		}
		if op != opText {
			continue
		}
		var msg WSMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}
		if msg.Topic != turnStreamTopic || msg.EventType != turnChunkEvent {
			continue
		}
		var c chatChunk
		if err := json.Unmarshal(msg.Payload, &c); err != nil {
			t.Fatalf("payload порции не JSON: %v", err)
		}
		return c
	}
}

// gatedChunkSlot — слот Ткача с управляемой отдачей: первый чанк уходит сразу,
// остальные — после release. Тест видит доставку до возврата хода.
type gatedChunkSlot struct {
	first   string
	rest    []string
	release chan struct{}
}

func (s *gatedChunkSlot) Stream(_ context.Context, _ string) (<-chan string, error) {
	ch := make(chan string)
	go func() {
		defer close(ch)
		ch <- s.first
		<-s.release
		for _, c := range s.rest {
			ch <- c
		}
	}()
	return ch, nil
}

// generation — склеенная генерация слота без финальных правок конвейера.
func (s *gatedChunkSlot) generation() string {
	return s.first + strings.Join(s.rest, "")
}

// chatTestLemmatizer — лемматизатор теста потока: словоформы движения сводятся
// к леммам лексикона, прочие слова — к нижнему регистру.
type chatTestLemmatizer struct{}

// chatTestLemmas — словоформы движения для гипотезы намерения «перемещение».
var chatTestLemmas = map[string]string{
	"иду": "идти", "идти": "идти", "идёт": "идти", "идет": "идти", "шёл": "идти", "шел": "идти",
	"еду": "ехать", "ехать": "ехать", "плыву": "плыть", "плыть": "плыть",
	"бегу": "бежать", "бежать": "бежать",
}

func (chatTestLemmatizer) Lemmatize(text string) ([]lemmarpc.Token, error) {
	var toks []lemmarpc.Token
	for _, w := range strings.Fields(text) {
		key := strings.Map(func(r rune) rune {
			if unicode.IsPunct(r) {
				return -1
			}
			return r
		}, strings.ToLower(w))
		if key == "" {
			continue
		}
		lemma := chatTestLemmas[key]
		if lemma == "" {
			lemma = key
		}
		toks = append(toks, lemmarpc.Token{Form: w, Lemma: lemma})
	}
	return toks, nil
}

// TestTurnStream — ответ мира доставляется черновыми порциями по ходу хода
// (D-061): чанки приходят до завершения POST, несут stream_id, а финальный
// текст берётся из ответа/состояния; обрыв WS не теряет ход.
func TestTurnStream(t *testing.T) {
	path := seedChatWorld(t)

	// Словари пакета и config.yaml лежат в корне движка: путь Ткача выбирается по
	// намерению реплики, и без лексикона ход уходит на переспрос.
	t.Chdir("../..")
	oldLemmatizer := testSvc.Lemmatizer
	testSvc.Lemmatizer = chatTestLemmatizer{}
	t.Cleanup(func() { testSvc.Lemmatizer = oldLemmatizer })

	slot := &gatedChunkSlot{
		first:   "Он смотрит ",
		rest:    []string{"в твою сторону."},
		release: make(chan struct{}),
	}
	oldSlot := testSvc.Weaver
	testSvc.Weaver = slot
	t.Cleanup(func() { testSvc.Weaver = oldSlot })

	h := newTestHandler(Config{})
	srv := httptest.NewServer(h)
	defer srv.Close()

	conn, br := dialTestWS(t, srv.URL, []string{turnStreamTopic})
	defer conn.Close()

	// Ждём, пока сервер обработает подписку на turn.stream.
	deadline := time.Now().Add(2 * time.Second)
	for !wsSubscribed(testSvc.Hub, turnStreamTopic) {
		if time.Now().After(deadline) {
			t.Fatal("клиент не подписался на turn.stream")
		}
		time.Sleep(2 * time.Millisecond)
	}

	type turnResponse struct {
		resp *http.Response
		body []byte
		err  error
	}
	done := make(chan turnResponse, 1)
	go func() {
		resp, err := srv.Client().Post(srv.URL+chatTurnPath, "application/json",
			strings.NewReader(`{"world":"alpha","text":"Он идёт. Ветер стих. Дорога пуста."}`))
		if err != nil {
			done <- turnResponse{err: err}
			return
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		done <- turnResponse{resp: resp, body: body}
	}()

	// Первая порция — ещё до завершения хода: POST ждёт release слота.
	first := readTurnChunk(t, conn, br)
	if first.StreamID == "" {
		t.Fatalf("у черновой порции нет stream_id: %+v", first)
	}
	if first.TurnID != 0 {
		t.Fatalf("черновая порция несёт turn_id = %d, want 0", first.TurnID)
	}
	if first.Text != slot.first {
		t.Fatalf("первая порция = %q, want %q", first.Text, slot.first)
	}
	select {
	case <-done:
		t.Fatal("ход завершился до доставки чанков")
	case <-time.After(50 * time.Millisecond):
	}

	close(slot.release)
	chunks := []chatChunk{first}
	chunks = append(chunks, collectTurnChunks(t, conn, br)...)
	var joined string
	for _, c := range chunks {
		if c.StreamID != first.StreamID {
			t.Errorf("stream_id порции = %q, want %q", c.StreamID, first.StreamID)
		}
		joined += c.Text
	}
	if joined != slot.generation() {
		t.Fatalf("склеенный поток = %q, want генерацию %q", joined, slot.generation())
	}

	res := <-done
	if res.err != nil {
		t.Fatal(res.err)
	}
	if res.resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/turn: status = %d, want 200; body=%s", res.resp.StatusCode, res.body)
	}
	var turnRes struct {
		TurnID int64 `json:"turn_id"`
	}
	if err := json.Unmarshal(res.body, &turnRes); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if turnRes.TurnID <= 0 {
		t.Fatalf("turn_id = %d, want > 0", turnRes.TurnID)
	}

	reader, err := db.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	var reply string
	if err := reader.QueryRow(`SELECT reply_text FROM turns WHERE id = ?`, turnRes.TurnID).Scan(&reply); err != nil {
		_ = reader.Close()
		t.Fatal(err)
	}
	_ = reader.Close()
	if reply == "" {
		t.Fatal("финальный reply_text пуст")
	}

	// Обрыв WS не теряет ход: переподключение получает текущее состояние.
	_ = conn.Close()
	rr := chatRequest(t, testSvc.handleChatState, http.MethodGet, chatStatePath+"?world=alpha", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/state после обрыва: status = %d, want 200", rr.Code)
	}
	var st chatStateResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &st); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if len(st.Turns) != 1 || st.Turns[0].TurnID != turnRes.TurnID {
		t.Fatalf("turns = %+v, want ход %d", st.Turns, turnRes.TurnID)
	}
	if st.Turns[0].ReplyText != reply {
		t.Fatalf("reply_text состояния = %q, want %q", st.Turns[0].ReplyText, reply)
	}
}

// turnGuardSlot — слот Ткача, который держит ход открытым: Stream сообщает о
// входе и ждёт release, чтобы тест проверил семафор планировщика в живом ходе.
type turnGuardSlot struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (s *turnGuardSlot) Stream(_ context.Context, _ string) (<-chan string, error) {
	ch := make(chan string)
	go func() {
		defer close(ch)
		s.once.Do(func() { close(s.started) })
		ch <- "Он смотрит "
		<-s.release
		ch <- "в твою сторону."
	}()
	return ch, nil
}

// TestTurnHoldsSchedulerGuard — живой ход держит страж планировщика (D-208):
// пока POST /api/turn в конвейере, слот мастерской не выдаётся; после конца
// хода слот освобождается и ковка продолжает работу.
func TestTurnHoldsSchedulerGuard(t *testing.T) {
	seedChatWorld(t)

	t.Chdir("../..")
	oldLemmatizer := testSvc.Lemmatizer
	testSvc.Lemmatizer = chatTestLemmatizer{}
	t.Cleanup(func() { testSvc.Lemmatizer = oldLemmatizer })

	slot := &turnGuardSlot{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
	oldSlot := testSvc.Weaver
	testSvc.Weaver = slot
	t.Cleanup(func() { testSvc.Weaver = oldSlot })

	h := newTestHandler(Config{})
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, chatTurnPath,
			strings.NewReader(`{"world":"alpha","text":"Он идёт. Ветер стих. Дорога пуста."}`))
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rr, req)
		done <- rr
	}()

	var releaseOnce sync.Once
	releaseSlot := func() { releaseOnce.Do(func() { close(slot.release) }) }
	acquired := make(chan func(), 1)
	var probeStarted, probeDone bool
	finished := false
	defer func() {
		releaseSlot()
		if !finished {
			select {
			case <-done:
			case <-time.After(2 * time.Second):
			}
		}
		if probeStarted && !probeDone {
			select {
			case release := <-acquired:
				release()
			case <-time.After(2 * time.Second):
			}
		}
	}()

	select {
	case <-slot.started:
	case <-time.After(2 * time.Second):
		t.Fatal("ход не дошёл до слота Ткача")
	}

	probeStarted = true
	go func() { acquired <- core.DefaultScheduler.AcquireWorkshop() }()

	deadline := time.Now().Add(2 * time.Second)
	for core.DefaultScheduler.WorkshopWaiting() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("задача мастерской не дошла до семафора")
		}
		time.Sleep(time.Millisecond)
	}
	select {
	case release := <-acquired:
		probeDone = true
		release()
		t.Fatal("слот мастерской выдан во время живого хода")
	case <-time.After(100 * time.Millisecond):
	}
	if got := core.DefaultScheduler.WorkshopBusy(); got != 0 {
		t.Fatalf("занятых слотов во время хода = %d, want 0", got)
	}

	releaseSlot()
	rr := <-done
	finished = true
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/turn: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}

	select {
	case release := <-acquired:
		probeDone = true
		release()
	case <-time.After(2 * time.Second):
		t.Fatal("слот мастерской не выдан после конца хода")
	}
	if got := core.DefaultScheduler.WorkshopWaiting(); got != 0 {
		t.Fatalf("ожидающих слот после хода = %d, want 0", got)
	}
	if got := core.DefaultScheduler.WorkshopBusy(); got != 0 {
		t.Fatalf("занятых слотов в конце = %d, want 0", got)
	}
}

// countingEmbedder — подставной эмбеддер: считает вызовы и отдаёт вектор
// размерности смысла, чтобы хендлер-тест видел проводку без сервера :5002.
type countingEmbedder struct {
	mu    sync.Mutex
	calls int
}

func (e *countingEmbedder) Embed(context.Context, string) ([]float32, error) {
	e.mu.Lock()
	e.calls++
	e.mu.Unlock()
	return make([]float32, models.EmbedDim), nil
}

func (e *countingEmbedder) Calls() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.calls
}

// TestTurnEndpointEmbedder — установленный SetChatEmbedder доходит до конвейера:
// резка векторизует реплику, сегменты и ранние слова в живом ходу.
func TestTurnEndpointEmbedder(t *testing.T) {
	seedChatWorld(t)

	emb := &countingEmbedder{}
	old := testSvc.Embedder
	testSvc.Embedder = emb
	defer func() { testSvc.Embedder = old }()

	oldLemmatizer := testSvc.Lemmatizer
	testSvc.Lemmatizer = chatTestLemmatizer{}
	t.Cleanup(func() { testSvc.Lemmatizer = oldLemmatizer })

	rr := chatRequest(t, testSvc.handleChatTurn, http.MethodPost, chatTurnPath, `{"world":"alpha","text":"Я иду по дороге. Тихо."}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/turn: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var res struct {
		TurnID int64 `json:"turn_id"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if res.TurnID <= 0 {
		t.Fatalf("turn_id = %d, want > 0", res.TurnID)
	}
	if n := emb.Calls(); n == 0 {
		t.Fatal("конвейер не получил эмбеддер: вызовов Embed = 0")
	}
}

// TestChatHoroscopeTopicChange — гороскоп по смене темы (T-21-07, W-13.1): ход без
// смены темы сцены заказ не дублирует, смена места героя ставит один заказ
// horoscope на новую сцену.
func TestChatHoroscopeTopicChange(t *testing.T) {
	path := seedChatWorld(t)

	oldLemmatizer := testSvc.Lemmatizer
	testSvc.Lemmatizer = chatTestLemmatizer{}
	t.Cleanup(func() { testSvc.Lemmatizer = oldLemmatizer })

	orders := func() []workshop.HoroscopePayload {
		t.Helper()
		reader, err := db.OpenReader(path)
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		rows, err := reader.Query(`SELECT payload_json FROM workshop_queue WHERE kind = ? ORDER BY id`,
			string(workshop.KindHoroscope))
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []workshop.HoroscopePayload
		for rows.Next() {
			var raw string
			if err := rows.Scan(&raw); err != nil {
				t.Fatal(err)
			}
			var p workshop.HoroscopePayload
			if err := json.Unmarshal([]byte(raw), &p); err != nil {
				t.Fatalf("payload заказа horoscope не JSON: %v", err)
			}
			out = append(out, p)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}

	lastScene := func() int64 {
		t.Helper()
		reader, err := db.OpenReader(path)
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		var id int64
		if err := reader.QueryRow(`SELECT id FROM scenes ORDER BY id DESC LIMIT 1`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}

	turn := func() {
		t.Helper()
		rr := chatRequest(t, testSvc.handleChatTurn, http.MethodPost, chatTurnPath, `{"world":"alpha","text":"Я иду по дороге."}`)
		if rr.Code != http.StatusOK {
			t.Fatalf("POST /api/turn: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
		}
	}

	turn()
	got := orders()
	if len(got) != 1 {
		t.Fatalf("заказов horoscope после первого хода = %d, want 1", len(got))
	}
	if scene := lastScene(); got[0].SceneID != scene {
		t.Fatalf("сцена заказа = %d, want текущая %d", got[0].SceneID, scene)
	}
	// Состояние Пилы (saw_state, D-199) уходит в payload заказа гороскопа.
	if !strings.Contains(got[0].SawState, `"total"`) {
		t.Fatalf("payload гороскопа без saw_state: %q", got[0].SawState)
	}

	// Повтор в том же месте тему не меняет — заказа не прибавляется.
	turn()
	if n := len(orders()); n != 1 {
		t.Fatalf("заказов horoscope без смены темы = %d, want 1", n)
	}

	// Смена места героя — смена темы сцены: один заказ на новую сцену.
	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = core.Exec("character_state", `UPDATE character_state SET place_id = 2 WHERE character_id = 0`)
	_ = core.Close()
	if err != nil {
		t.Fatal(err)
	}

	turn()
	got = orders()
	if len(got) != 2 {
		t.Fatalf("заказов horoscope после смены темы = %d, want 2", len(got))
	}
	if scene := lastScene(); got[1].SceneID != scene {
		t.Fatalf("сцена нового заказа = %d, want текущая %d", got[1].SceneID, scene)
	}
	if got[1].SceneID == got[0].SceneID {
		t.Fatalf("новый заказ на ту же сцену %d, want на новую", got[0].SceneID)
	}

	// Повтор после перековки снова не дублирует.
	turn()
	if n := len(orders()); n != 2 {
		t.Fatalf("заказов horoscope после повтора = %d, want 2", n)
	}
}

// horoscopeEmbed — подставной эмбеддер сверки с гороскопом: единичный вектор
// заданной оси, чтобы косинус с пробой ветки был точным (T-21-08).
type horoscopeEmbed struct{ axis int }

func (e horoscopeEmbed) Embed(context.Context, string) ([]float32, error) {
	v := make([]float32, models.EmbedDim)
	v[e.axis] = 1
	return v, nil
}

// axisBlob кодирует единичный вектор оси в BLOB little-endian (D-17.2).
func axisBlob(dim, axis int) []byte {
	buf := make([]byte, dim*4)
	binary.LittleEndian.PutUint32(buf[axis*4:], math.Float32bits(1))
	return buf
}

// TestChatSceneHoroscope — сверка ранних векторов с гороскопом сцены (T-21-08,
// W-13.7): совпадение отдаёт готовую bank_ref-ветку без кандидата, промах
// ставит ветку кандидатом в оседание (W-13.6).
func TestChatSceneHoroscope(t *testing.T) {
	worldPath := seedChatWorld(t)

	litRaw, err := db.OpenWriter(testSvc.LitDB("alpha"))
	if err != nil {
		t.Fatalf("OpenWriter(literary): %v", err)
	}
	if err := db.Migrate(litRaw, "literary"); err != nil {
		_ = litRaw.Close()
		t.Fatalf("Migrate(literary): %v", err)
	}
	if err := litRaw.Close(); err != nil {
		t.Fatalf("Close(literary raw): %v", err)
	}

	const bankText = "Стражник преграждает путь."
	lit, err := db.OpenWriterAs(testSvc.LitDB("alpha"), db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(literary): %v", err)
	}
	if _, err := lit.Exec("bank_pool",
		`INSERT INTO bank_pool (id, kind, text, lang, tags, trust_level, origin, created_at) VALUES (12, 'drama', ?, 'ru', '', 2, 'forge', '2026-01-01T00:00:00Z')`,
		bankText); err != nil {
		_ = lit.Close()
		t.Fatalf("INSERT bank_pool: %v", err)
	}
	issue := workshop.HoroscopeOutput{
		Branches: []workshop.HoroscopeBranch{
			{ID: "neg", Kind: "bank_ref", Ref: "bank://12", Theme: "опасность", ProbeText: "герой отступает"},
		},
		Forecast: "echo",
	}
	issueRaw, err := json.Marshal(issue)
	if err != nil {
		_ = lit.Close()
		t.Fatalf("marshal issue: %v", err)
	}
	const sceneID = 7
	res, err := lit.Exec("horoscope_issue",
		`INSERT INTO horoscope_issue (scene_id, issue_json, created_at) VALUES (?, ?, ?)`,
		int64(sceneID), string(issueRaw), "2026-01-01T00:00:00Z")
	if err != nil {
		_ = lit.Close()
		t.Fatalf("INSERT horoscope_issue: %v", err)
	}
	issueID, err := res.LastInsertId()
	if err != nil {
		_ = lit.Close()
		t.Fatalf("horoscope_issue id: %v", err)
	}
	_ = lit.Close()

	world, err := db.OpenWriterAs(worldPath, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	// Проба ветки — ось 1; сцена 7 принадлежит ходу 5.
	if _, err := world.Exec("vectors",
		`INSERT INTO vectors (owner_table, owner_id, model, dim, lang, source_text, vec, created_at) VALUES ('horoscope_issue', ?, 'bge-m3', 1024, 'ru', 'герой отступает', ?, '2026-01-01T00:00:00Z')`,
		issueID, axisBlob(models.EmbedDim, 1)); err != nil {
		t.Fatalf("INSERT vectors: %v", err)
	}
	if _, err := world.Exec("scenes",
		`INSERT INTO scenes (id, session_id, day, status, prose, turn_id) VALUES (?, 1, 1, 'open', '', 5)`,
		int64(sceneID)); err != nil {
		t.Fatalf("INSERT scenes: %v", err)
	}

	litReader := testSvc.openChatLiterary("alpha")
	if litReader == nil {
		t.Fatal("литературная база не открылась")
	}
	defer litReader.Close()

	old := testSvc.Embedder
	defer func() { testSvc.Embedder = old }()

	// Совпадение: реплика на оси пробы — отдана готовая запись банка, кандидата нет.
	testSvc.Embedder = horoscopeEmbed{axis: 1}
	branch, err := testSvc.sceneHoroscopeReply(context.Background(), world, litReader, 5, 1, "герой отступает")
	if err != nil {
		t.Fatalf("sceneHoroscopeReply (совпадение): %v", err)
	}
	if branch != bankText {
		t.Fatalf("ветка = %q, want %q", branch, bankText)
	}
	if n := sedimentOrders(t, world); n != 0 {
		t.Fatalf("кандидатов оседания при совпадении = %d, want 0", n)
	}

	// Промах не форсируется: ветка вне прогноза уходит кандидатом в оседание.
	testSvc.Embedder = horoscopeEmbed{axis: 0}
	branch, err = testSvc.sceneHoroscopeReply(context.Background(), world, litReader, 5, 1, "герой идёт вперёд")
	if err != nil {
		t.Fatalf("sceneHoroscopeReply (промах): %v", err)
	}
	if branch != "" {
		t.Fatalf("промах отдал ветку %q", branch)
	}
	if n := sedimentOrders(t, world); n != 1 {
		t.Fatalf("кандидатов оседания при промахе = %d, want 1", n)
	}
	var raw string
	if err := world.QueryRow(`SELECT payload_json FROM workshop_queue WHERE kind = ?`,
		string(workshop.KindSediment)).Scan(&raw); err != nil {
		t.Fatalf("payload заказа sediment: %v", err)
	}
	var c turn.SedimentCandidate
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		t.Fatalf("payload заказа sediment не JSON: %v", err)
	}
	if c.TurnID != 5 || c.SessionID != 1 || c.Kind != turn.BranchHoroscope {
		t.Fatalf("кандидат = %+v, want turn 5, session 1, kind %q", c, turn.BranchHoroscope)
	}
}

// sedimentOrders считает заказы оседания в очереди мастерской.
func sedimentOrders(t *testing.T, h *db.Handle) int {
	t.Helper()
	var n int
	if err := h.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE kind = ?`,
		string(workshop.KindSediment)).Scan(&n); err != nil {
		t.Fatalf("COUNT(workshop_queue sediment): %v", err)
	}
	return n
}

// seedChatPrologue пишет пролог мира в world_meta хэндлом forge — так его
// кладёт рождение мира (15 полей анкеты, B-02.4).
func seedChatPrologue(t *testing.T, path, prologue string) {
	t.Helper()
	h, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	raw, err := json.Marshal(prologue)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES ('prologue', ?)`, string(raw)); err != nil {
		t.Fatalf("INSERT world_meta.prologue: %v", err)
	}
}

// seedChatBank создаёт литературную базу мира с записью банка рутины (bank_pool
// пишет только хэндл forge) и подменяет путь литературной базы на неё.
func seedChatBank(t *testing.T, entries ...struct{ text, tags string }) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "literary.db")

	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(raw, "literary"); err != nil {
		_ = raw.Close()
		t.Fatal(err)
	}
	_ = raw.Close()

	lit, err := db.OpenWriterAs(path, db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if _, err := lit.Exec("bank_pool",
			`INSERT INTO bank_pool (kind, text, lang, tags, trust_level, origin, created_at)
			 VALUES ('routine', ?, 'ru', ?, 2, 'seed', '2026-01-01T00:00:00Z')`,
			e.text, e.tags); err != nil {
			_ = lit.Close()
			t.Fatalf("INSERT bank_pool: %v", err)
		}
	}
	_ = lit.Close()

	oldLit := testSvc.LitDB
	testSvc.LitDB = func(string) string { return path }
	t.Cleanup(func() { testSvc.LitDB = oldLit })
}

// TestChatStatePrologue — шаг 3.1: пролог мира приходит в GET /api/state и после
// первого хода остаётся тем же — чат ставит его первым сообщением всегда; без
// пролога чат не падает.
func TestChatStatePrologue(t *testing.T) {
	path := seedChatWorld(t)

	oldLemmatizer := testSvc.Lemmatizer
	testSvc.Lemmatizer = chatTestLemmatizer{}
	t.Cleanup(func() { testSvc.Lemmatizer = oldLemmatizer })

	rr := chatRequest(t, testSvc.handleChatState, http.MethodGet, chatStatePath+"?world=alpha", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/state без пролога: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var empty chatStateResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &empty); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if empty.Prologue != "" {
		t.Fatalf("prologue = %q без пролога, want пусто", empty.Prologue)
	}
	if strings.Contains(rr.Body.String(), `"prologue"`) {
		t.Fatalf("state без пролога содержит prologue: %s", rr.Body.String())
	}

	const prologue = "Тихое утро. Ты просыпаешься в доме у реки."
	seedChatPrologue(t, path, prologue)

	rr = chatRequest(t, testSvc.handleChatState, http.MethodGet, chatStatePath+"?world=alpha", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/state: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var out chatStateResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.Prologue != prologue {
		t.Fatalf("prologue = %q, want %q", out.Prologue, prologue)
	}
	if len(out.Turns) != 0 {
		t.Fatalf("turns = %d до первой реплики, want 0", len(out.Turns))
	}

	// Пролог — первое сообщение и после хода он остаётся тем же в state.
	rr = chatRequest(t, testSvc.handleChatTurn, http.MethodPost, chatTurnPath, `{"world":"alpha","text":"Я иду по дороге."}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/turn: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	rr = chatRequest(t, testSvc.handleChatState, http.MethodGet, chatStatePath+"?world=alpha", "")
	var after chatStateResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &after); err != nil {
		t.Fatalf("bad JSON после хода: %v", err)
	}
	if after.Prologue != prologue {
		t.Fatalf("prologue после хода = %q, want %q", after.Prologue, prologue)
	}
	if len(after.Turns) != 1 {
		t.Fatalf("turns после хода = %d, want 1", len(after.Turns))
	}
}

// TestChelnokBank — шаг 3.2: по тишине Челнок отвечает записью банка рутины по
// тегу сцены (настроение героя) и слот генерации не вызывает.
func TestChelnokBank(t *testing.T) {
	seedChatWorld(t) // настроение героя — «спокоен»
	seedChatBank(t,
		struct{ text, tags string }{"Ты сидишь у окна. День ровный.", "ярость"},
		struct{ text, tags string }{"Ты в постели. Всё тихо, утро бережёт сон.", "спокоен"},
	)

	rr := chatRequest(t, testSvc.handleChelnok, http.MethodPost, chelnokPath, `{"world":"alpha"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/chelnok: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var out chelnokResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.Source != chelnokSourceBank {
		t.Fatalf("source = %q, want %q", out.Source, chelnokSourceBank)
	}
	if want := "Ты в постели. Всё тихо, утро бережёт сон."; out.Text != want {
		t.Fatalf("text = %q, want запись банка %q", out.Text, want)
	}
}

// TestChelnokBankBindsFacts — запись банка приходит формой с токенами, биндер
// Челнока закрывает их фактами мира (D-111): место героя из places.
func TestChelnokBankBindsFacts(t *testing.T) {
	worldPath := seedChatWorld(t) // настроение героя — «спокоен», место 1
	forge, err := db.OpenWriterAs(worldPath, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := forge.Exec("places", `INSERT INTO places (id, name, kind) VALUES (1, 'Тихая гавань', 'город')`); err != nil {
		_ = forge.Close()
		t.Fatalf("INSERT places: %v", err)
	}
	_ = forge.Close()
	seedChatBank(t, struct{ text, tags string }{"Ветер стихает у [PLACE].", "спокоен"})

	rr := chatRequest(t, testSvc.handleChelnok, http.MethodPost, chelnokPath, `{"world":"alpha"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/chelnok: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var out chelnokResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if want := "Ветер стихает у Тихая гавань."; out.Text != want {
		t.Fatalf("text = %q, want форму с подставленным местом %q", out.Text, want)
	}

	// Выдача Челнока растит usage_count записи хэндлом forge (D-113).
	lit, err := db.OpenReaderAs(testSvc.LitDB("alpha"), db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenReaderAs(literary): %v", err)
	}
	defer lit.Close()
	var usage int
	if err := lit.QueryRow(`SELECT usage_count FROM bank_pool`).Scan(&usage); err != nil {
		t.Fatalf("SELECT usage_count: %v", err)
	}
	if usage != 1 {
		t.Fatalf("usage_count записи = %d, want 1 (счётчик выдач банка)", usage)
	}
}

// seedChatWakeup выковывает пробуждение открытой главы мира (book.ForgeWakeup) и
// возвращает главу и текст заготовки — так пробуждение кладёт мастерская (CB-01.2).
func seedChatWakeup(t *testing.T, path string) (book.Chapter, string) {
	t.Helper()
	h, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()

	ch, err := book.OpenChapter(h, 1, "2026-01-01T07:00:00Z")
	if err != nil {
		t.Fatalf("book.OpenChapter: %v", err)
	}
	const wake = "Утро встаёт над тихим портом. Воздух свеж, вода держит свет."
	if err := book.ForgeWakeup(h, ch.ID, wake, "2026-01-01T07:00:00Z"); err != nil {
		t.Fatalf("book.ForgeWakeup: %v", err)
	}
	return ch, wake
}

// TestChelnokWakeup — шаг 3.2: без готового банка Челнок подаёт нейтральное
// пробуждение главы готовым помощником книги (book.DeliverWakeup, п.13) и своего
// текста не выдумывает; пустой слаг и чужой мир — отказ.
func TestChelnokWakeup(t *testing.T) {
	path := seedChatWorld(t)
	oldLit := testSvc.LitDB
	testSvc.LitDB = func(string) string { return filepath.Join(t.TempDir(), "missing.db") }
	t.Cleanup(func() { testSvc.LitDB = oldLit })

	// Заготовки главы нет: книга пробуждение не подаёт, пустой ответ без выдумки.
	rr := chatRequest(t, testSvc.handleChelnok, http.MethodPost, chelnokPath, `{"world":"alpha"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/chelnok: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	var out chelnokResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.Source != chelnokSourceWakeup {
		t.Fatalf("source = %q, want %q", out.Source, chelnokSourceWakeup)
	}
	if out.Text != "" {
		t.Fatalf("text = %q без выкованного пробуждения, want пусто", out.Text)
	}

	// Пробуждение выковано: Челнок отдаёт его текст и помечает подачу.
	ch, wake := seedChatWakeup(t, path)
	rr = chatRequest(t, testSvc.handleChelnok, http.MethodPost, chelnokPath, `{"world":"alpha"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/chelnok с пробуждением: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON с пробуждением: %v", err)
	}
	if out.Text != wake {
		t.Fatalf("text = %q, want пробуждение главы %q", out.Text, wake)
	}
	if book.HasHooks(out.Text) {
		t.Fatalf("нейтральное пробуждение несёт крючок: %q", out.Text)
	}
	h, err := db.OpenReaderAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	var delivered string
	if err := h.QueryRow(`SELECT COALESCE(delivered_at, '') FROM wakeups WHERE chapter_id = ?`,
		ch.ID).Scan(&delivered); err != nil {
		t.Fatalf("чтение wakeups: %v", err)
	}
	if delivered == "" {
		t.Fatal("подача пробуждения не помечена delivered_at — book.DeliverWakeup не вызван")
	}

	if rr = chatRequest(t, testSvc.handleChelnok, http.MethodPost, chelnokPath, `{"world":""}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/chelnok без мира: status = %d, want 400", rr.Code)
	}
	if rr = chatRequest(t, testSvc.handleChelnok, http.MethodPost, chelnokPath, `{"world":"ghost"}`); rr.Code != http.StatusNotFound {
		t.Fatalf("POST /api/chelnok чужого мира: status = %d, want 404", rr.Code)
	}
}

// TestTurnWritesPsychotypeMatrix — живой ход получает forge-хэндл (D-056):
// подстройка психотипа пишет весовую матрицу в world_meta, а не только профиль.
func TestTurnWritesPsychotypeMatrix(t *testing.T) {
	path := seedChatWorld(t)

	metrics := make(map[string]float64, 14)
	for _, name := range []string{
		"extraversion", "sociability", "expressiveness", "initiative",
		"intuition", "abstractness", "foresight", "imagination",
		"rationality", "logic", "analysis",
		"orderliness", "decisiveness", "structure",
	} {
		metrics[name] = 0
	}
	rawLayer, err := json.Marshal(map[string]any{
		"axes":    map[string]float64{"E/I": 0.4, "N/S": -0.2, "T/F": 0.3, "J/P": -0.1},
		"metrics": metrics,
		"voice":   map[string]string{"voice": "низкий", "language": "ru"},
	})
	if err != nil {
		t.Fatal(err)
	}
	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.Exec("character_layers",
		`INSERT INTO character_layers (character_id, layer, payload_json) VALUES (0, 'profile', ?)`,
		string(rawLayer)); err != nil {
		_ = core.Close()
		t.Fatal(err)
	}
	_ = core.Close()

	// Бросок подстройки детерминирован: вопрос срабатывает наверняка.
	oldDraw := testSvc.DriftDraw
	testSvc.DriftDraw = func() float64 { return 0 }
	t.Cleanup(func() { testSvc.DriftDraw = oldDraw })

	rr := chatRequest(t, testSvc.handleChatTurn, http.MethodPost, chatTurnPath, `{"world":"alpha","text":"Куда идти?"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/turn: status = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}

	reader, err := db.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	var raw string
	if err := reader.QueryRow(`SELECT value FROM world_meta WHERE "key" = ?`, psychotype.MetaKey).Scan(&raw); err != nil {
		t.Fatalf("матрица психотипа не записана: %v", err)
	}
	var matrix map[string]float64
	if err := json.Unmarshal([]byte(raw), &matrix); err != nil {
		t.Fatalf("матрица не JSON: %v", err)
	}
	if got := matrix["analysis"]; math.Abs(got-0.525) > 1e-9 {
		t.Errorf("вес analysis = %v, want 0.525", got)
	}
	if got := matrix["structure"]; math.Abs(got-0.5) > 1e-9 {
		t.Errorf("вес structure = %v, want 0.5", got)
	}
}

// TestChatWorldClock — часы мира собираются из штампа рождения world_meta
// (D-053): мировая минута идёт 1:1 от рождения; штампа нет — часов мира нет.
func TestChatWorldClock(t *testing.T) {
	path := seedChatWorld(t)

	fh, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(forge): %v", err)
	}
	born := time.Now().UTC().Add(-2 * time.Hour).Format(time.RFC3339)
	for key, value := range map[string]string{"world_start_min": "0", "world_started_at": born} {
		if _, err := fh.Exec("world_meta",
			`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, key, value); err != nil {
			_ = fh.Close()
			t.Fatalf("INSERT world_meta %s: %v", key, err)
		}
	}
	clock := testSvc.chatWorldClock(fh)
	if clock == nil {
		_ = fh.Close()
		t.Fatal("часы мира не собраны из штампа рождения")
	}
	if got := clock.Now(); got < 115 || got > 125 {
		_ = fh.Close()
		t.Fatalf("мировая минута = %d, want ≈120 (два часа от рождения)", got)
	}

	// Мир без штампа рождения — часов мира нет: шкала не выдумывается.
	if _, err := fh.Exec("world_meta",
		`DELETE FROM world_meta WHERE "key" IN ('world_start_min', 'world_started_at')`); err != nil {
		_ = fh.Close()
		t.Fatalf("DELETE world_meta: %v", err)
	}
	if got := testSvc.chatWorldClock(fh); got != nil {
		_ = fh.Close()
		t.Fatalf("часы мира без штампа = %+v, want nil", got)
	}
	if err := fh.Close(); err != nil {
		t.Fatalf("Close(forge): %v", err)
	}
}
