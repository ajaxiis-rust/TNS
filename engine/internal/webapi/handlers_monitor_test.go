package webapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"tns65/internal/journal"
)

// seedMonitor подменяет путь журнала станка на временный файл и пишет в него
// content; после теста восстанавливает прежний путь.
func seedMonitor(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "station.log")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	old := testSvc.MonitorJournalPath
	testSvc.MonitorJournalPath = path
	t.Cleanup(func() { testSvc.MonitorJournalPath = old })
	return path
}

func monitorRequest(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	h := newTestHandler(Config{})
	return mcpRequest(t, h.ServeHTTP, method, path, nil, "")
}

// topLevelKeys возвращает порядок ключей верхнего уровня JSON-объекта.
func topLevelKeys(t *testing.T, body string) []string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(body))
	tok, err := dec.Token()
	if err != nil {
		t.Fatalf("decode first token: %v", err)
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		t.Fatalf("first token = %v, want '{'", tok)
	}
	var keys []string
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			t.Fatalf("decode key: %v", err)
		}
		keys = append(keys, keyTok.(string))
		var v any
		if err := dec.Decode(&v); err != nil {
			t.Fatalf("decode value: %v", err)
		}
	}
	return keys
}

// TestMonitorReadOnly — «Проверка» T-08-11: пять блоков в заданном порядке и
// отсутствие управляющих маршрутов раздела.
func TestMonitorReadOnly(t *testing.T) {
	seedMonitor(t, "")

	rr := monitorRequest(t, http.MethodGet, monitorPath)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200; body=%s", monitorPath, rr.Code, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("GET %s: Content-Type = %q, want application/json", monitorPath, ct)
	}

	body := rr.Body.String()
	want := []string{"slots", "roles", "machines", "degradations", "journal_tail"}
	if got := topLevelKeys(t, body); !reflect.DeepEqual(got, want) {
		t.Fatalf("monitor blocks = %v, want %v", got, want)
	}

	var out monitorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.Slots == nil || out.Roles == nil || out.Machines == nil || out.JournalTail == nil {
		t.Fatalf("monitor blocks must be arrays, got %s", body)
	}
	// Очередь машин не измеряется — честная пометка вместо нуля.
	for _, m := range out.Machines {
		if m.Queue != monitorNoData {
			t.Fatalf("machine %s queue = %q, want %q", m.Addr, m.Queue, monitorNoData)
		}
	}

	var methods []string
	for _, spec := range testSvc.routeSpecs() {
		if spec.path == monitorPath {
			methods = append(methods, spec.method)
		}
	}
	if !reflect.DeepEqual(methods, []string{http.MethodGet}) {
		t.Fatalf("/api/monitor methods = %v, want only GET", methods)
	}
}

// TestDegradationCounter — «Проверка» T-08-11: счётчик деградаций хода растёт
// после отказа слота (событие turn.degraded в журнале станка).
func TestDegradationCounter(t *testing.T) {
	path := seedMonitor(t, "")

	rr := monitorRequest(t, http.MethodGet, monitorPath)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200; body=%s", monitorPath, rr.Code, rr.Body.String())
	}
	var out monitorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.Degradations != 0 {
		t.Fatalf("degradations = %d, want 0", out.Degradations)
	}

	appendJournalEvent(t, path, journal.EventTurnDegraded, "slot")

	rr = monitorRequest(t, http.MethodGet, monitorPath)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200; body=%s", monitorPath, rr.Code, rr.Body.String())
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if out.Degradations != 1 {
		t.Fatalf("degradations = %d, want 1 after slot failure", out.Degradations)
	}
}

// TestMonitorRolesAndLimit — «Проверка» FIX-4: блок «Роли» и limit_remaining
// заполняются из журнала вызовов на фикстуре вызова слота.
func TestMonitorRolesAndLimit(t *testing.T) {
	seedMonitor(t, "")
	usagePath := seedProviderCounters(t)
	writeProviderUsage(t, usagePath, strings.Join([]string{
		`{"ts":"2026-11-14T10:00:00Z","role":"weaver","provider":"gemini-flash","calls":1,"duration_ms":120}`,
		`{"ts":"2026-11-14T10:05:00Z","role":"weaver","provider":"gemini-flash","calls":1,"duration_ms":80,"error":"slot degraded","limit_remaining":"1234"}`,
		`{"ts":"2026-11-14T10:06:00Z","role":"editor","calls":1,"duration_ms":40}`,
	}, "\n")+"\n")

	rr := monitorRequest(t, http.MethodGet, monitorPath)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200; body=%s", monitorPath, rr.Code, rr.Body.String())
	}
	var out monitorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}

	roles := map[string]monitorRole{}
	for _, r := range out.Roles {
		roles[r.Name] = r
	}
	weaver, ok := roles["weaver"]
	if !ok {
		t.Fatalf("в блоке «Роли» нет weaver: %s", rr.Body.String())
	}
	if weaver.Calls != 2 || weaver.Errors != 1 {
		t.Fatalf("weaver calls/errors = %d/%d, want 2/1", weaver.Calls, weaver.Errors)
	}
	if weaver.ErrorPercent != 50 {
		t.Fatalf("weaver error_percent = %v, want 50", weaver.ErrorPercent)
	}
	if weaver.AvgResponseMS != 100 {
		t.Fatalf("weaver avg_response_ms = %v, want 100", weaver.AvgResponseMS)
	}
	if weaver.LastCallAt != "2026-11-14T10:05:00Z" {
		t.Fatalf("weaver last_call_at = %q, want 2026-11-14T10:05:00Z", weaver.LastCallAt)
	}
	if editor := roles["editor"]; editor.Calls != 1 || editor.Errors != 0 {
		t.Fatalf("editor calls/errors = %d/%d, want 1/0", editor.Calls, editor.Errors)
	}

	var flash *monitorSlot
	for i := range out.Slots {
		if out.Slots[i].Name == "gemini-flash" {
			flash = &out.Slots[i]
		}
	}
	if flash == nil || flash.LimitRemaining != "1234" {
		t.Fatalf("у слота gemini-flash нет остатка лимита: %+v", out.Slots)
	}
	if !strings.Contains(rr.Body.String(), `"limit_remaining":"1234"`) {
		t.Fatalf("в ответе нет поля limit_remaining: %s", rr.Body.String())
	}
}

// TestStationNewsPublished — «Проверка» T-37-15: события жизненного цикла
// журнала (подъём/откат/падение дочерних моделей, подключение туннеля и
// Telegram, деградации хода) публикуются в station.news; деградация хода
// по-прежнему идёт и в monitor WS, чужие события в вести не попадают.
func TestStationNewsPublished(t *testing.T) {
	dir := t.TempDir()
	logger, err := journal.New(filepath.Join(dir, "engine.log"))
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}
	hub := NewHub()
	svc := NewService(Deps{Hub: hub, Log: logger})
	srv := httptest.NewServer(svc.httpHandler(Config{}))
	defer srv.Close()

	conn, br := dialTestWS(t, srv.URL, []string{newsTopic, monitorTopic})
	defer conn.Close()

	deadline := time.Now().Add(2 * time.Second)
	for !wsSubscribed(hub, newsTopic) || !wsSubscribed(hub, monitorTopic) {
		if time.Now().After(deadline) {
			t.Fatal("WS client did not subscribe to station.news and monitor")
		}
		time.Sleep(2 * time.Millisecond)
	}

	wantNews := map[string]bool{
		eventTunnelConnect:        true,
		eventTelegramConnect:      true,
		eventModelChildStarted:    true,
		eventModelChildRolledBack: true,
		eventModelChildFail:       true,
		journal.EventTurnDegraded: true,
	}
	for event := range wantNews {
		if err := logger.Event("test", event); err != nil {
			t.Fatalf("journal.Event(%q): %v", event, err)
		}
	}

	readMsg := func() WSMessage {
		if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
			t.Fatalf("SetReadDeadline: %v", err)
		}
		for {
			op, data, err := readWSFrame(br, false)
			if err != nil {
				t.Fatalf("readWSFrame: %v", err)
			}
			if op != opText {
				continue
			}
			var msg WSMessage
			if err := json.Unmarshal(data, &msg); err != nil {
				t.Fatalf("WSMessage JSON: %v", err)
			}
			return msg
		}
	}

	gotNews := map[string]bool{}
	gotMonitor := false
	for len(gotNews) < len(wantNews) || !gotMonitor {
		msg := readMsg()
		switch msg.Topic {
		case newsTopic:
			if !wantNews[msg.EventType] {
				t.Fatalf("unexpected station.news event %q", msg.EventType)
			}
			if gotNews[msg.EventType] {
				t.Fatalf("duplicate station.news event %q", msg.EventType)
			}
			gotNews[msg.EventType] = true
			var p struct {
				Event string `json:"event"`
				Text  string `json:"text"`
			}
			if err := json.Unmarshal(msg.Payload, &p); err != nil {
				t.Fatalf("station.news payload: %v", err)
			}
			if p.Event != msg.EventType || strings.TrimSpace(p.Text) == "" ||
				!strings.Contains(p.Text, msg.EventType) {
				t.Fatalf("station.news payload = %+v, want event and text with %q", p, msg.EventType)
			}
		case monitorTopic:
			if msg.EventType != journal.EventTurnDegraded {
				t.Fatalf("unexpected monitor event %q", msg.EventType)
			}
			gotMonitor = true
		default:
			t.Fatalf("unexpected WS topic %q", msg.Topic)
		}
	}

	if err := logger.Event("supervisor", journal.EventChildOutput); err != nil {
		t.Fatalf("journal.Event(child.output): %v", err)
	}
	if err := conn.SetReadDeadline(time.Now().Add(150 * time.Millisecond)); err != nil {
		t.Fatalf("SetReadDeadline: %v", err)
	}
	if op, data, err := readWSFrame(br, false); err == nil {
		t.Fatalf("non-lifecycle event published: op=%d data=%s", op, data)
	}
}

func appendJournalEvent(t *testing.T, path, event, reason string) {
	t.Helper()
	rec := map[string]any{
		"ts":     "2026-10-28T00:00:00Z",
		"level":  journal.LevelInfo,
		"source": "turn",
		"event":  event,
		"fields": []journal.Field{{Key: "reason", Value: reason}},
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.Write(append(raw, '\n')); err != nil {
		t.Fatal(err)
	}
}
