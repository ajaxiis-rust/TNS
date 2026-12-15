package webapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tns65/internal/journal"
)

// TestStartTelegramNotConfigured — без токена или chat_id StartTelegram
// возвращает ErrTelegramNotConfigured и ничего не запускает.
func TestStartTelegramNotConfigured(t *testing.T) {
	testSvc.botRunning.Store(false)
	defer testSvc.botRunning.Store(false)

	cases := []TunnelConfig{
		{Edge: "region1.v2.argotunnel.com", Local: "http://127.0.0.1:8720"},
		{Edge: "region1.v2.argotunnel.com", Local: "http://127.0.0.1:8720", TelegramToken: "tok"},
		{Edge: "region1.v2.argotunnel.com", Local: "http://127.0.0.1:8720", TelegramChatID: "42"},
	}
	for _, cfg := range cases {
		if err := testSvc.StartTelegram(context.Background(), cfg, nil); !errors.Is(err, ErrTelegramNotConfigured) {
			t.Fatalf("testSvc.StartTelegram(%+v) err = %v, want ErrTelegramNotConfigured", cfg, err)
		}
	}
	if testSvc.botRunning.Load() {
		t.Fatal("testSvc.botRunning = true after unconfigured StartTelegram, want false")
	}
}

// TestStartTelegramLifecycle — бот стартует на фейковых Telegram- и loopback-
// серверах, пишет одно событие telegram.connect, поднимает флаг testSvc.botRunning и
// снимает его при отмене контекста.
func TestStartTelegramLifecycle(t *testing.T) {
	tgCh := make(chan requestCapture, 16)
	tgSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		select {
		case tgCh <- requestCapture{method: r.Method, path: r.URL.Path, body: string(b)}:
		default:
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": []telegramUpdate{}})
	}))
	defer tgSrv.Close()

	loopSrv := httptest.NewServer(accessLog(testSvc.newRouter(), nil))
	defer loopSrv.Close()

	dir := t.TempDir()
	logger, err := journal.New(filepath.Join(dir, "engine.log"))
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}

	cfg := TunnelConfig{
		Edge:           "region1.v2.argotunnel.com",
		Local:          loopSrv.URL,
		TelegramToken:  "tok",
		TelegramChatID: "42",
	}

	oldFactory := testSvc.NewBot
	testSvc.NewBot = func(cfg TunnelConfig, logger *journal.Logger) *TelegramBot {
		return &TelegramBot{
			cfg:          cfg,
			logger:       logger,
			telegramBase: tgSrv.URL,
			localBase:    loopSrv.URL,
			telegram:     tgSrv.Client(),
			local:        loopSrv.Client(),
			dial:         (&net.Dialer{}).DialContext,
		}
	}
	defer func() { testSvc.NewBot = oldFactory }()

	testSvc.botRunning.Store(false)
	defer testSvc.botRunning.Store(false)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := testSvc.StartTelegram(ctx, cfg, logger); err != nil {
		t.Fatalf("StartTelegram: %v", err)
	}
	if !testSvc.botRunning.Load() {
		t.Fatal("testSvc.botRunning = false after StartTelegram, want true")
	}

	// Poll должен выполнить хотя бы один getUpdates к фейковому Telegram.
	deadline := time.Now().Add(2 * time.Second)
	for !telegramSawPath(tgCh, "/bottok/getUpdates") {
		if time.Now().After(deadline) {
			t.Fatal("Poll did not reach fake Telegram getUpdates")
		}
		time.Sleep(2 * time.Millisecond)
	}

	// Одно событие telegram.connect на старт канала.
	events := readJournalEvents(t, filepath.Join(dir, "engine.log"))
	connects := 0
	for _, ev := range events {
		if ev.Event == eventTelegramConnect {
			connects++
		}
	}
	if connects != 1 {
		t.Fatalf("telegram.connect events = %d, want 1", connects)
	}

	cancel()
	deadline = time.Now().Add(2 * time.Second)
	for testSvc.botRunning.Load() {
		if time.Now().After(deadline) {
			t.Fatal("testSvc.botRunning stayed true after cancel")
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// TestStationNewsToTelegram — «Проверка» T-37-15: событие жизненного цикла
// журнала станка публикуется в station.news и пересылается ботом в Telegram.
func TestStationNewsToTelegram(t *testing.T) {
	hub := NewHub()
	dir := t.TempDir()
	logger, err := journal.New(filepath.Join(dir, "engine.log"))
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}

	tgCh := make(chan requestCapture, 16)
	tgSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "sendMessage") {
			b, _ := io.ReadAll(r.Body)
			select {
			case tgCh <- requestCapture{method: r.Method, path: r.URL.Path, body: string(b)}:
			default:
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": []telegramUpdate{}})
	}))
	defer tgSrv.Close()

	var loopSrv *httptest.Server
	svc := NewService(Deps{
		Hub: hub,
		Log: logger,
		NewBot: func(cfg TunnelConfig, l *journal.Logger) *TelegramBot {
			return &TelegramBot{
				cfg:          cfg,
				logger:       l,
				telegramBase: tgSrv.URL,
				localBase:    loopSrv.URL,
				telegram:     tgSrv.Client(),
				local:        loopSrv.Client(),
				dial:         (&net.Dialer{}).DialContext,
			}
		},
	})
	loopSrv = httptest.NewServer(svc.httpHandler(Config{}))
	defer loopSrv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := TunnelConfig{Local: loopSrv.URL, TelegramToken: "tok", TelegramChatID: "42"}
	if err := svc.StartTelegram(ctx, cfg, logger); err != nil {
		t.Fatalf("StartTelegram: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for !wsSubscribed(hub, newsTopic) {
		if time.Now().After(deadline) {
			t.Fatal("bot did not subscribe to station.news")
		}
		time.Sleep(2 * time.Millisecond)
	}

	if err := logger.Event("supervisor", journal.EventTurnDegraded,
		journal.Field{Key: "reason", Value: "slot"}); err != nil {
		t.Fatalf("journal.Event: %v", err)
	}

	select {
	case got := <-tgCh:
		vals, err := url.ParseQuery(got.body)
		if err != nil {
			t.Fatalf("parse telegram form: %v", err)
		}
		if text := vals.Get("text"); !strings.Contains(text, journal.EventTurnDegraded) {
			t.Fatalf("telegram news text = %q, want event %q", text, journal.EventTurnDegraded)
		}
		if vals.Get("chat_id") != "42" {
			t.Fatalf("telegram chat_id = %q, want 42", vals.Get("chat_id"))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("station news not forwarded to telegram")
	}
}

// telegramSawPath неблокирующе вычитывает канал и сообщает, была ли запись с
// заданным путём запроса.
func telegramSawPath(ch chan requestCapture, path string) bool {
	for {
		select {
		case r := <-ch:
			if r.path == path {
				return true
			}
		default:
			return false
		}
	}
}
