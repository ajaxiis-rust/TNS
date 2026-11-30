package models

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tns65/internal/journal"
	"tns65/internal/netgate"
)

// allowLoopback вносит loopback в белый список гейта на время теста: подставной
// провайдер живёт на httptest-сервере 127.0.0.1 и проходит только через гейт.
func allowLoopback(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfg, []byte("netgate:\n  allowed_hosts:\n    - 127.0.0.1/32\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := netgate.Load(cfg); err != nil {
		t.Fatalf("netgate.Load: %v", err)
	}
}

func TestProviderContract(t *testing.T) {
	t.Run("журнал вызовов слота — роль, ошибка и время", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "usage.jsonl")
		rec := CallRecord{
			TS:             "2026-11-14T10:00:00Z",
			Role:           "weaver",
			Provider:       "gemini-flash",
			Calls:          1,
			DurationMS:     120,
			Error:          "slot degraded",
			LimitRemaining: "9",
		}
		if err := AppendCall(path, rec); err != nil {
			t.Fatalf("AppendCall: %v", err)
		}
		calls := ReadCalls(path)
		if len(calls) != 1 || calls[0] != rec {
			t.Fatalf("записи журнала = %+v, want %+v", calls, rec)
		}
		if err := AppendCall("", rec); err != nil {
			t.Fatalf("AppendCall с пустым путём: %v", err)
		}
	})

	t.Run("gemini — остаток лимита из заголовков ответа", func(t *testing.T) {
		allowLoopback(t)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("X-RateLimit-Remaining-Requests", "7")
			_, _ = w.Write([]byte("Ответ\n"))
		}))
		defer srv.Close()

		c, err := NewProviderClient(srv.URL, "", "")
		if err != nil {
			t.Fatalf("NewProviderClient: %v", err)
		}
		c.SetProvider("gemini-flash")
		ch, err := c.Stream(context.Background(), "промпт")
		if err != nil {
			t.Fatalf("Stream: %v", err)
		}
		for range ch {
		}
		if got := c.LimitRemaining(); got != "7" {
			t.Fatalf("остаток лимита = %q, want 7", got)
		}
		if got := c.ProviderName(); got != "gemini-flash" {
			t.Fatalf("провайдер = %q, want gemini-flash", got)
		}
	})

	t.Run("разделённые ошибки", func(t *testing.T) {
		if !errors.Is(classifyDoErr(netgate.ErrDeniedHost), netgate.ErrDeniedHost) {
			t.Fatalf("ошибка гейта не сохранена: %v", classifyDoErr(netgate.ErrDeniedHost))
		}
		if !errors.Is(classifyDoErr(errors.New("conn refused")), ErrNetwork) {
			t.Fatalf("ошибка сети не обёрнута в ErrNetwork")
		}

		allowLoopback(t)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		c, err := NewProviderClient(srv.URL, "", "")
		if err != nil {
			t.Fatalf("NewProviderClient: %v", err)
		}
		if _, err := c.Stream(context.Background(), "промпт"); !errors.Is(err, ErrProviderRefused) {
			t.Fatalf("статус 500 не классифицирован как отказ провайдера: %v", err)
		}

		paid := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusPaymentRequired)
		}))
		defer paid.Close()

		pc, err := NewProviderClient(paid.URL, "", "")
		if err != nil {
			t.Fatalf("NewProviderClient: %v", err)
		}
		if _, err := pc.Stream(context.Background(), "промпт"); !errors.Is(err, ErrProviderOutOfCredit) {
			t.Fatalf("статус 402 не классифицирован как кончившиеся средства: %v", err)
		}
	})

	t.Run("отмена по контексту", func(t *testing.T) {
		allowLoopback(t)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fl, _ := w.(http.Flusher)
			_, _ = w.Write([]byte("первый\n"))
			if fl != nil {
				fl.Flush()
			}
			<-r.Context().Done()
		}))
		defer srv.Close()

		c, err := NewProviderClient(srv.URL, "", "")
		if err != nil {
			t.Fatalf("NewProviderClient: %v", err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		ch, err := c.Stream(ctx, "промпт")
		if err != nil {
			t.Fatalf("Stream: %v", err)
		}
		if got := <-ch; got != "первый" {
			t.Fatalf("первый чанк = %q, ожидался %q", got, "первый")
		}
		cancel()
		for range ch {
		}
	})
}

// TestGeminiStreamJSON — клиент разбирает оба вида потока Gemini: JSON-массив
// streamGenerateContent и обычные строки подставного провайдера.
func TestGeminiStreamJSON(t *testing.T) {
	t.Run("поток gemini — массивы ответов, переносы строк и префикс data:", func(t *testing.T) {
		allowLoopback(t)
		stream := "[\n" +
			`{"candidates":[{"content":{"parts":[{"text":"Пе"}]}}]}` + "\n" +
			",\n" +
			` {"candidates":[{"content":{"parts":[{"text":"рвый"}]}}]}` + "\n" +
			"]\n" +
			"data: [\n" +
			`{"candidates":[{"content":{"parts":[{"text":" ответ"}]}}]}` + "\n" +
			"]\n" +
			`[{"candidates":[{"content":{"parts":[{"text":" целиком"}]}}]}]` + "\n"
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			fl, _ := w.(http.Flusher)
			for _, line := range strings.SplitAfter(stream, "\n") {
				if line == "" {
					continue
				}
				_, _ = w.Write([]byte(line))
				if fl != nil {
					fl.Flush()
				}
			}
		}))
		defer srv.Close()

		c, err := NewProviderClient(srv.URL, "", "")
		if err != nil {
			t.Fatalf("NewProviderClient: %v", err)
		}
		ch, err := c.Stream(context.Background(), "промпт")
		if err != nil {
			t.Fatalf("Stream: %v", err)
		}
		var got strings.Builder
		for chunk := range ch {
			got.WriteString(chunk)
		}
		if want := "Первый ответ целиком"; got.String() != want {
			t.Fatalf("собранный текст = %q, ожидался %q", got.String(), want)
		}
	})

	t.Run("поток gemini — все части кандидатов по порядку", func(t *testing.T) {
		allowLoopback(t)
		stream := `[{"candidates":[{"content":{"parts":[{"text":"а"},{"text":"б"}]}},{"content":{"parts":[{"text":"в"}]}}]}]` + "\n"
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(stream))
		}))
		defer srv.Close()

		c, err := NewProviderClient(srv.URL, "", "")
		if err != nil {
			t.Fatalf("NewProviderClient: %v", err)
		}
		ch, err := c.Stream(context.Background(), "промпт")
		if err != nil {
			t.Fatalf("Stream: %v", err)
		}
		var chunks []string
		for chunk := range ch {
			chunks = append(chunks, chunk)
		}
		if want := []string{"а", "б", "в"}; strings.Join(chunks, "") != strings.Join(want, "") || len(chunks) != len(want) {
			t.Fatalf("чанки = %q, ожидались %q", chunks, want)
		}
	})

	t.Run("поток gemini — data: с первой строки", func(t *testing.T) {
		allowLoopback(t)
		stream := "data: " + `[{"candidates":[{"content":{"parts":[{"text":"да"}]}}]}]` + "\n"
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(stream))
		}))
		defer srv.Close()

		c, err := NewProviderClient(srv.URL, "", "")
		if err != nil {
			t.Fatalf("NewProviderClient: %v", err)
		}
		ch, err := c.Stream(context.Background(), "промпт")
		if err != nil {
			t.Fatalf("Stream: %v", err)
		}
		var got strings.Builder
		for chunk := range ch {
			got.WriteString(chunk)
		}
		if want := "да"; got.String() != want {
			t.Fatalf("собранный текст = %q, ожидался %q", got.String(), want)
		}
	})

	t.Run("поток gemini — текстовые строки не ломаются", func(t *testing.T) {
		allowLoopback(t)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("первый\nвторой\n"))
		}))
		defer srv.Close()

		c, err := NewProviderClient(srv.URL, "", "")
		if err != nil {
			t.Fatalf("NewProviderClient: %v", err)
		}
		ch, err := c.Stream(context.Background(), "промпт")
		if err != nil {
			t.Fatalf("Stream: %v", err)
		}
		var chunks []string
		for chunk := range ch {
			chunks = append(chunks, chunk)
		}
		if want := []string{"первый", "второй"}; strings.Join(chunks, "|") != strings.Join(want, "|") {
			t.Fatalf("чанки = %q, ожидались %q", chunks, want)
		}
	})
}

func TestPresetDefault(t *testing.T) {
	if DefaultProvider != ProviderLocal {
		t.Fatalf("DefaultProvider = %q, ожидался %q", DefaultProvider, ProviderLocal)
	}
	if DefaultWeaverURL != "http://127.0.0.1:5001" {
		t.Fatalf("DefaultWeaverURL = %q, ожидался http://127.0.0.1:5001", DefaultWeaverURL)
	}
	if p := ProviderByName("deepseek"); p != Provider("deepseek") {
		t.Fatalf("имя внешнего провайдера = %q, ожидалось без подмены на local", p)
	}
	if p := ProviderByName("  "); p != ProviderLocal {
		t.Fatalf("пустое имя = %q, ожидался local", p)
	}

	cfg, err := LoadSlotsConfig(filepath.Join("..", "..", "config.yaml"))
	if err != nil {
		t.Fatalf("LoadSlotsConfig(engine/config.yaml): %v", err)
	}
	if cfg.Default != ProviderLocal {
		t.Fatalf("slots.default = %q, ожидался local", cfg.Default)
	}
	if cfg.GeminiHost == "" {
		t.Fatalf("slots.gemini_host пуст")
	}
}

func TestProviderDeniedHost(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "journal.log")
	logger, err := journal.New(logPath)
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}

	cfg := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfg, []byte("netgate:\n  allowed_hosts:\n    - generativelanguage.googleapis.com\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := netgate.Load(cfg); err != nil {
		t.Fatalf("netgate.Load: %v", err)
	}
	netgate.SetLogger(logger)

	c, err := NewProviderClient("https://evil.example", "", "")
	if err != nil {
		t.Fatalf("NewProviderClient: %v", err)
	}
	if _, err := c.Stream(context.Background(), "промпт"); !errors.Is(err, netgate.ErrDeniedHost) {
		t.Fatalf("err = %v, ожидался netgate.ErrDeniedHost", err)
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read journal: %v", err)
	}
	if !strings.Contains(string(data), "netgate.deny") || !strings.Contains(string(data), "evil.example") {
		t.Fatalf("в журнале нет записи netgate.deny с хостом evil.example:\n%s", data)
	}
}

// TestGeminiKeyRejected — 401/403 Gemini классифицируются как отказ ключа:
// провайдер выбывает из маршрута до перезапуска, как у OpenAI-совместимого
// входа (D-130).
func TestGeminiKeyRejected(t *testing.T) {
	allowLoopback(t)
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		}))
		c, err := NewProviderClient(srv.URL, "", "")
		if err != nil {
			t.Fatalf("NewProviderClient: %v", err)
		}
		_, err = c.Stream(context.Background(), "промпт")
		srv.Close()
		if !errors.Is(err, ErrProviderKeyRejected) {
			t.Fatalf("статус %d = %v, ожидался ErrProviderKeyRejected", status, err)
		}
		var se *ProviderStatusError
		if !errors.As(err, &se) || se.Status != status {
			t.Fatalf("статус %d не сохранён в поле ошибки: %v", status, err)
		}
	}
}

// TestProviderStatusErrorFields — статус и Retry-After живут в поле ошибки:
// роутер не разбирает текст сообщения (D-142, D-143).
func TestProviderStatusErrorFields(t *testing.T) {
	allowLoopback(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	c, err := NewProviderClient(srv.URL, "", "")
	if err != nil {
		t.Fatalf("NewProviderClient: %v", err)
	}
	_, err = c.Stream(context.Background(), "промпт")
	var se *ProviderStatusError
	if !errors.As(err, &se) {
		t.Fatalf("ошибка = %v, ожидалась ProviderStatusError", err)
	}
	if se.Status != http.StatusTooManyRequests {
		t.Fatalf("статус в ошибке = %d, ожидалось 429", se.Status)
	}
	if se.RetryAfter != 2*time.Minute {
		t.Fatalf("Retry-After в ошибке = %v, ожидалось 2m", se.RetryAfter)
	}
}

// TestParseRetryAfter — заголовок Retry-After: секунды и HTTP-дата; мусор и
// пустое значение — ноль, окно карантина остаётся заводским.
func TestParseRetryAfter(t *testing.T) {
	cases := []struct {
		in   string
		want time.Duration
	}{
		{"", 0},
		{"0", 0},
		{"-5", 0},
		{"90", 90 * time.Second},
		{"вчера", 0},
	}
	for _, c := range cases {
		if got := parseRetryAfter(c.in); got != c.want {
			t.Errorf("parseRetryAfter(%q) = %v, ожидалось %v", c.in, got, c.want)
		}
	}
	// HTTP-дата: срок считается от текущего момента, допуск — несколько секунд.
	at := time.Now().Add(time.Hour).UTC().Format(http.TimeFormat)
	if got := parseRetryAfter(at); got < 59*time.Minute || got > time.Hour {
		t.Errorf("parseRetryAfter(дата) = %v, ожидалось около часа", got)
	}
}
