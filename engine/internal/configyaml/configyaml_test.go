package configyaml

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestScalar — общие правила значения: обрезка, комментарий, парные кавычки.
func TestScalar(t *testing.T) {
	cases := map[string]string{
		"  42  ":             "42",
		"0.7 # температура":  "0.7",
		`"*.hf.co"`:          "*.hf.co",
		`'значение'`:         "значение",
		`":5002"`:            ":5002",
		`"a # b"`:            "a # b",
		`""`:                 "",
		"plain":              "plain",
		`"*.hf.co" # список`: "*.hf.co",
		"value#comment":      "value",
	}
	for in, want := range cases {
		if got := Scalar(in); got != want {
			t.Fatalf("Scalar(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestParseSection — поля и списки только выбранной секции; вложенность,
// комментарии и кавычки списка разбираются общими правилами.
func TestParseSection(t *testing.T) {
	data := strings.Join([]string{
		"web:",
		"  host: 127.0.0.1",
		"netgate: # сетевой гейт",
		"  allowed_hosts:",
		"    - huggingface.co",
		`    - "*.hf.co"   # зеркала`,
		"    - 'localhost/32'",
		"  other_key: ignored",
		"limits:",
		"  player_message_tokens: 1500",
		"\tworld_description_tokens: \"900\"",
		"",
	}, "\n")

	sec, err := Parse(data, "netgate")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := []string{"huggingface.co", "*.hf.co", "localhost/32"}
	got := sec.List("allowed_hosts")
	if len(got) != len(want) {
		t.Fatalf("allowed_hosts = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("allowed_hosts[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if sec.Field("other_key") != "ignored" {
		t.Fatalf("other_key = %q, want ignored", sec.Field("other_key"))
	}
	if sec.Field("host") != "" {
		t.Fatalf("поле из другой секции: host = %q", sec.Field("host"))
	}

	sec, err = Parse(data, "limits")
	if err != nil {
		t.Fatalf("Parse limits: %v", err)
	}
	if sec.Field("player_message_tokens") != "1500" || sec.Field("world_description_tokens") != "900" {
		t.Fatalf("limits = %+v", sec.Fields)
	}
	if len(sec.List("allowed_hosts")) != 0 {
		t.Fatalf("список чужой секции: %q", sec.List("allowed_hosts"))
	}
}

// TestListStopsAtNextKey — элементы списка относятся к последнему ключу.
func TestListStopsAtNextKey(t *testing.T) {
	data := "s:\n  first:\n    - a\n    - b\n  second: x\n    - c\n"
	sec, err := Parse(data, "s")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := sec.List("first"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("first = %q", got)
	}
	if got := sec.List("second"); len(got) != 1 || got[0] != "c" {
		t.Fatalf("second = %q", got)
	}
}

// TestLoad — чтение файла и ошибка отсутствующего файла.
func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("llm:\n  gen_max_tokens: 256\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sec, err := Load(path, "llm")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if sec.Field("gen_max_tokens") != "256" {
		t.Fatalf("gen_max_tokens = %q", sec.Field("gen_max_tokens"))
	}

	if _, err := Load(filepath.Join(dir, "absent.yaml"), "llm"); err == nil {
		t.Fatal("Load отсутствующего файла не дал ошибку")
	}
}
