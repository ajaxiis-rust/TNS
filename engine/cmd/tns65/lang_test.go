package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTestLangPack создаёт минимальный пакет с одним пулом и неверным пином:
// manifest.json в корне, файл stoplist.txt рядом.
func writeTestLangPack(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "stoplist.txt"), []byte("hello\nи\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	body := `{
  "id": "ru",
  "name": "Русский",
  "lang": "ru",
  "version": "1.0.0",
  "lemmatizer": {"kind": "gomorphy", "binary": "lemmatizer/tns65-lemmaru", "dict": "packs/ru/lemmatizer"},
  "files": {"stoplist.txt": "` + strings.Repeat("0", 64) + `"}
}
`
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestRunLangBuildRollback — подкоманды build и rollback (D-120): версия
// собирается из пула, указатель current ходит назад после отката.
func TestRunLangBuildRollback(t *testing.T) {
	dir := writeTestLangPack(t)

	if err := runLang([]string{"build", "--pack", dir, "--timeout", "1m", "1.1.0", "stoplist.txt"}); err != nil {
		t.Fatalf("lang build: %v", err)
	}
	got := string(mustReadFile(t, filepath.Join(dir, "versions", "1.1.0", "stoplist.txt")))
	if want := "hello\nи\n"; got != want {
		t.Fatalf("содержимое версии: %q, want %q", got, want)
	}
	if cur := strings.TrimSpace(string(mustReadFile(t, filepath.Join(dir, "current")))); cur != "1.1.0" {
		t.Fatalf("current = %q, want 1.1.0", cur)
	}

	if err := runLang([]string{"build", "--pack", dir, "1.2.0", "stoplist.txt"}); err != nil {
		t.Fatalf("lang build второй версии: %v", err)
	}
	if err := runLang([]string{"rollback", "--pack", dir}); err != nil {
		t.Fatalf("lang rollback: %v", err)
	}
	if cur := strings.TrimSpace(string(mustReadFile(t, filepath.Join(dir, "current")))); cur != "1.1.0" {
		t.Fatalf("current после отката = %q, want 1.1.0", cur)
	}
}

// TestRunLangPin — подкоманда pin (D-124): сверка без записи, пересчёт суммы,
// повторная сверка проходит.
func TestRunLangPin(t *testing.T) {
	dir := writeTestLangPack(t)

	if err := runLang([]string{"pin", "--pack", dir, "--check"}); err == nil {
		t.Fatal("lang pin --check: неверный пин обязан не сойтись")
	}
	if err := runLang([]string{"pin", "--pack", dir}); err != nil {
		t.Fatalf("lang pin: %v", err)
	}
	if err := runLang([]string{"pin", "--pack", dir, "--check"}); err != nil {
		t.Fatalf("lang pin --check после пересчёта: %v", err)
	}
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
