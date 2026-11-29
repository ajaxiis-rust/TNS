package workshop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"tns65/internal/journal"
)

// TestConfigSectionSameParse — общий разбор одинаково читает одну и ту же
// секцию под именами style и horoscope: отступ, значение и хвостовой
// комментарий дают равные карты.
func TestConfigSectionSameParse(t *testing.T) {
	body := "  field: 42  # хвостовой комментарий\n  empty:\n"
	styleFields, err := parseConfigSection("style:\n"+body, "style", "field", "empty")
	if err != nil {
		t.Fatalf("parseConfigSection(style): %v", err)
	}
	horoFields, err := parseConfigSection("horoscope:\n"+body, "horoscope", "field", "empty")
	if err != nil {
		t.Fatalf("parseConfigSection(horoscope): %v", err)
	}
	if !reflect.DeepEqual(styleFields, horoFields) {
		t.Fatalf("разбор секций различается: style=%v, horoscope=%v", styleFields, horoFields)
	}
	if styleFields["field"] != "42" || styleFields["empty"] != "" {
		t.Fatalf("поля секции = %v, want field=42, empty=\"\"", styleFields)
	}
}

// TestConfigLoadersSharedParse — оба загрузчика терпят комментарий у имени
// топ-ключа и после значения.
func TestConfigLoadersSharedParse(t *testing.T) {
	style, err := parseStyleSection("style: # секция\n  sample_count: 5  # реплик\n  sample_token_limit: 900\n")
	if err != nil {
		t.Fatalf("parseStyleSection: %v", err)
	}
	if style.SampleCount != 5 || style.SampleTokenLimit != 900 {
		t.Fatalf("style = %+v, want sample_count=5, sample_token_limit=900", style)
	}
	horo, err := parseHoroscopeSection("horoscope: # секция\n  match_threshold: 0.9  # порог\n")
	if err != nil {
		t.Fatalf("parseHoroscopeSection: %v", err)
	}
	if horo.MatchThreshold != 0.9 {
		t.Fatalf("horoscope = %+v, want match_threshold=0.9", horo)
	}
}

// TestConfigUnknownKeyJournal — неизвестный ключ секции виден в журнале пакета
// и в значение не попадает.
func TestConfigUnknownKeyJournal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "engine.log")
	logger, err := journal.New(path)
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}
	SetLogger(logger)
	defer SetLogger(nil)

	style, err := parseStyleSection("style:\n  sample_count: 5\n  legacy_count: 3\n")
	if err != nil {
		t.Fatalf("parseStyleSection: %v", err)
	}
	if style.SampleCount != 5 {
		t.Fatalf("style.SampleCount = %d, want 5", style.SampleCount)
	}
	if _, err := parseHoroscopeSection("horoscope:\n  match_threshold: 0.9\n  legacy_threshold: 0.1\n"); err != nil {
		t.Fatalf("parseHoroscopeSection: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read journal: %v", err)
	}
	type record struct {
		Event  string          `json:"event"`
		Fields []journal.Field `json:"fields"`
	}
	want := map[string]bool{"style/legacy_count": false, "horoscope/legacy_threshold": false}
	for _, line := range splitJournalLines(data) {
		var rec record
		if err := json.Unmarshal(line, &rec); err != nil {
			t.Fatalf("строка журнала не JSON: %v\n%s", err, line)
		}
		if rec.Event != configUnknownKeyEvent {
			continue
		}
		var section, key string
		for _, f := range rec.Fields {
			switch f.Key {
			case "section":
				section = f.Value
			case "key":
				key = f.Value
			}
		}
		want[section+"/"+key] = true
	}
	for pair, seen := range want {
		if !seen {
			t.Errorf("в журнале нет предупреждения о ключе %s", pair)
		}
	}
}

// splitJournalLines разбивает файл журнала на непустые JSON-строки.
func splitJournalLines(data []byte) [][]byte {
	var out [][]byte
	start := 0
	for i, b := range data {
		if b != '\n' {
			continue
		}
		if i > start {
			out = append(out, data[start:i])
		}
		start = i + 1
	}
	if start < len(data) {
		out = append(out, data[start:])
	}
	return out
}
