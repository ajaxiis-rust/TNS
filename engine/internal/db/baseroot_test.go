package db

import (
	"testing"
)

func TestBaseRootDefault(t *testing.T) {
	if BaseRoot != "base" {
		t.Fatalf("BaseRoot = %q, want %q", BaseRoot, "base")
	}
}

// TestBaseRootParametrized — BaseRoot подменяется для тестов так же, как
// WorldsRoot: рождение в t.TempDir() читает фикстурную базу из подменённого
// каталога поставки.
func TestBaseRootParametrized(t *testing.T) {
	dir := t.TempDir()
	old := BaseRoot
	BaseRoot = dir
	t.Cleanup(func() { BaseRoot = old })

	if BaseRoot != dir {
		t.Fatalf("BaseRoot = %q, want %q", BaseRoot, dir)
	}
}
