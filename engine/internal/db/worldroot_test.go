package db

import (
	"path/filepath"
	"testing"
)

// TestWorldDBPath — единое правило «слаг → путь базы мира» (D-106): корень
// миров подставляется явно, пустой — берётся WorldsRoot.
func TestWorldDBPath(t *testing.T) {
	oldRoot := WorldsRoot
	WorldsRoot = filepath.Join("tmp", "world_db")
	t.Cleanup(func() { WorldsRoot = oldRoot })

	if got, want := WorldDBPath("data", "alpha"), filepath.Join("data", "worlds", "alpha", "alpha.db"); got != want {
		t.Fatalf("WorldDBPath(явный корень) = %q, want %q", got, want)
	}
	if got, want := WorldDBPath("", "alpha"), filepath.Join(WorldsRoot, "worlds", "alpha", "alpha.db"); got != want {
		t.Fatalf("WorldDBPath(пустой корень) = %q, want %q", got, want)
	}
}
