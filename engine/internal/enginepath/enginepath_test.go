package enginepath

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRootFrom — подъём находит ближайший вверх go.mod, а выше корня ФС ошибка.
func TestRootFrom(t *testing.T) {
	top := t.TempDir()
	deep := filepath.Join(top, "a", "b", "c")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(top, "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	got, err := RootFrom(deep)
	if err != nil {
		t.Fatalf("RootFrom(%q): %v", deep, err)
	}
	if got != top {
		t.Fatalf("RootFrom(%q) = %q, want %q", deep, got, top)
	}

	// Вложенный go.mod ближе к старту — выигрывает он, а не верхний.
	inner := filepath.Join(top, "a")
	if err := os.WriteFile(filepath.Join(inner, "go.mod"), []byte("module y\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if got, err := RootFrom(deep); err != nil || got != inner {
		t.Fatalf("RootFrom(%q) = %q, %v; want %q", deep, got, err, inner)
	}
}

// TestRootFromMissing — без go.mod на всём пути вверх возвращается ошибка и
// пустой корень; поставку без go.mod вызывающий считает от своего каталога.
func TestRootFromMissing(t *testing.T) {
	dir := t.TempDir()
	for cur := dir; ; cur = filepath.Dir(cur) {
		if _, err := os.Stat(filepath.Join(cur, "go.mod")); err == nil {
			t.Skipf("выше %q лежит go.mod — проверка «не найден» невозможна", dir)
		}
		if filepath.Dir(cur) == cur {
			break
		}
	}
	got, err := RootFrom(dir)
	if err == nil {
		t.Fatalf("RootFrom(%q) = %q без ошибки", dir, got)
	}
	if got != "" {
		t.Fatalf("RootFrom(%q) = %q, want пусто", dir, got)
	}
}

// TestRoot — вызов из пакета находит корень движка: go.mod лежит на два уровня
// выше каталога пакета, повторный вызов отдаёт тот же кэш.
func TestRoot(t *testing.T) {
	root, err := Root()
	if err != nil {
		t.Fatalf("Root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("корень %q без go.mod: %v", root, err)
	}
	again, err := Root()
	if err != nil || again != root {
		t.Fatalf("повторный Root = %q, %v; want %q", again, err, root)
	}
}
