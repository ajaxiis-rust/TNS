package paganel_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tns65/internal/journal"
	"tns65/internal/paganel"
)

// TestLoadPaganelConfig — один разбор секции paganel (D-002): все ключи секции
// читаются вместе, включая build_budget; отсутствующий ключ — значение по
// умолчанию; неизвестный ключ уходит предупреждением.
func TestLoadPaganelConfig(t *testing.T) {
	t.Run("секция читается одним разбором целиком", func(t *testing.T) {
		path := writePaganelConfig(t, `paganel: # настройки Паганеля
  enabled: false
  build_budget: 4
  scout_enabled: true
  scout_budget: 7
  scout_timeout: 12s
  key_ref: scout-key
`)
		cfg, err := paganel.LoadPaganelConfig(path)
		if err != nil {
			t.Fatalf("LoadPaganelConfig: %v", err)
		}
		if cfg.Enabled || cfg.BuildBudget != 4 {
			t.Fatalf("enabled/build_budget = %v/%d, want false/4", cfg.Enabled, cfg.BuildBudget)
		}
		if !cfg.Scout.Enabled || cfg.Scout.Budget != 7 || cfg.Scout.Timeout != 12*time.Second || cfg.Scout.KeyRef != "scout-key" {
			t.Fatalf("разведка = %+v, want enabled budget=7 timeout=12s key_ref=scout-key", cfg.Scout)
		}
	})

	t.Run("нет секции — значения по умолчанию", func(t *testing.T) {
		cfg, err := paganel.LoadPaganelConfig(writePaganelConfig(t, "web:\n  port: 8720\n"))
		if err != nil {
			t.Fatalf("LoadPaganelConfig: %v", err)
		}
		if want := paganel.DefaultPaganelConfig(); cfg != want {
			t.Fatalf("cfg = %+v, want %+v", cfg, want)
		}
	})

	t.Run("дефолты совпадают с engine/config.yaml", func(t *testing.T) {
		cfg, err := paganel.LoadPaganelConfig(filepath.Join("..", "..", "config.yaml"))
		if err != nil {
			t.Fatalf("LoadPaganelConfig(engine/config.yaml): %v", err)
		}
		if !cfg.Enabled {
			t.Fatal("engine/config.yaml paganel.enabled = false, want true")
		}
		if cfg.BuildBudget != paganel.BuildBudgetDefault {
			t.Fatalf("build_budget = %d, want %d", cfg.BuildBudget, paganel.BuildBudgetDefault)
		}
		if cfg.Scout.Enabled {
			t.Fatal("engine/config.yaml scout_enabled = true, want false (дефолт — выключено)")
		}
		if cfg.Scout.Budget != paganel.ScoutBudgetDefault {
			t.Fatalf("scout_budget = %d, want %d", cfg.Scout.Budget, paganel.ScoutBudgetDefault)
		}
		if cfg.Scout.Timeout != paganel.ScoutTimeoutDefault {
			t.Fatalf("scout_timeout = %v, want %v", cfg.Scout.Timeout, paganel.ScoutTimeoutDefault)
		}
		if cfg.Scout.KeyRef == "" {
			t.Fatal("key_ref разведки пуст, want ссылку на ключ в settings.toml")
		}
	})

	t.Run("build_budget не число — отказ", func(t *testing.T) {
		if _, err := paganel.LoadPaganelConfig(writePaganelConfig(t, "paganel:\n  build_budget: много\n")); err == nil {
			t.Fatal("нечисловой build_budget принят, want отказ")
		}
	})

	t.Run("отрицательный build_budget — отказ", func(t *testing.T) {
		if _, err := paganel.LoadPaganelConfig(writePaganelConfig(t, "paganel:\n  build_budget: -1\n")); err == nil {
			t.Fatal("отрицательный build_budget принят, want отказ")
		}
	})
}

// TestPaganelUnknownKey — неизвестный ключ секции виден в журнале пакета и в
// настройки не попадает (D-002).
func TestPaganelUnknownKey(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "paganel.log")
	logger, err := journal.New(logPath)
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}
	paganel.SetLogger(logger)
	defer paganel.SetLogger(nil)

	cfg, err := paganel.LoadPaganelConfig(writePaganelConfig(t, `paganel:
  enabled: true
  legacy_budget: 3
`))
	if err != nil {
		t.Fatalf("LoadPaganelConfig: %v", err)
	}
	if !cfg.Enabled || cfg.BuildBudget != paganel.BuildBudgetDefault {
		t.Fatalf("cfg = %+v, want enabled и дефолтный build_budget", cfg)
	}

	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("чтение журнала: %v", err)
	}
	found := false
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if line == "" {
			continue
		}
		event, fields := decodeJournalLine(t, []byte(line))
		if event == "paganel.config_unknown_key" && fields["section"] == "paganel" && fields["key"] == "legacy_budget" {
			found = true
		}
	}
	if !found {
		t.Fatalf("в журнале нет предупреждения о неизвестном ключе legacy_budget:\n%s", raw)
	}
}

// writePaganelConfig пишет временный config.yaml с телом body.
func writePaganelConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("WriteFile(config.yaml): %v", err)
	}
	return path
}

// decodeJournalLine разбирает одну строку журнала станка.
func decodeJournalLine(t *testing.T, line []byte) (string, map[string]string) {
	t.Helper()
	var rec struct {
		Event  string          `json:"event"`
		Fields []journal.Field `json:"fields"`
	}
	if err := json.Unmarshal(line, &rec); err != nil {
		t.Fatalf("строка журнала не JSON: %v\n%s", err, line)
	}
	fields := make(map[string]string, len(rec.Fields))
	for _, f := range rec.Fields {
		fields[f.Key] = f.Value
	}
	return rec.Event, fields
}
