package workshop

import (
	"os"
	"path/filepath"
	"testing"
)

// TestEditPackBinary — путь резидента пакета ru из манифеста: относительный
// считается от packs/ru, абсолютный остаётся как есть; поле не задано —
// пустая строка (fail-closed).
func TestEditPackBinary(t *testing.T) {
	root := t.TempDir()
	packDir := filepath.Join(root, "packs", "ru")
	if err := os.MkdirAll(packDir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(packDir, "manifest.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write(`{"lemmatizer": {"binary": "lemmatizer/tns65-lemmaru"}}`)
	if got, want := editPackBinary(root), filepath.Join(packDir, "lemmatizer", "tns65-lemmaru"); got != want {
		t.Fatalf("относительный путь: got %q, want %q", got, want)
	}

	abs := filepath.Join(packDir, "tns65-lemmaru")
	write(`{"lemmatizer": {"binary": "` + abs + `"}}`)
	if got := editPackBinary(root); got != abs {
		t.Fatalf("абсолютный путь: got %q, want %q", got, abs)
	}

	write(`{"lemmatizer": {"kind": "gomorphy"}}`)
	if got := editPackBinary(root); got != "" {
		t.Fatalf("бинарник не задан: got %q, want пустую строку", got)
	}
}

// TestEditPackBinaryNoManifest — каталог пакета без манифеста: пустая строка.
func TestEditPackBinaryNoManifest(t *testing.T) {
	if got := editPackBinary(t.TempDir()); got != "" {
		t.Fatalf("нет манифеста: got %q, want пустую строку", got)
	}
}
