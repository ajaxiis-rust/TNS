package paganel

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"tns65/internal/db"
)

// blockingSlot — слот ковки, ждущий отмены контекста (зависший вызов модели).
type blockingSlot struct{}

func (blockingSlot) Generate(ctx context.Context, _, _ string) (string, error) {
	<-ctx.Done()
	return "", ctx.Err()
}

// deadlineSlot — слот ковки, запоминающий, был ли у контекста дедлайн.
type deadlineSlot struct{ deadline bool }

func (s *deadlineSlot) Generate(ctx context.Context, _, _ string) (string, error) {
	_, s.deadline = ctx.Deadline()
	return `{"places":[],"paths":[]}`, nil
}

// TestForgeRingTimeout — вызов модели ковки идёт под context.WithTimeout из
// llm.gen_timeout (D-004): зависший вызов обрывается по дедлайну, нулевой
// тайм-аут — контекст без дедлайна.
func TestForgeRingTimeout(t *testing.T) {
	t.Run("зависший вызов обрывается по тайм-ауту", func(t *testing.T) {
		forge := openForgeTimeoutWorld(t)
		fr := newForgeRing(forge, blockingSlot{}, nil, 20*time.Millisecond)

		start := time.Now()
		_, err := fr.Forge()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Forge при зависшем слоте = %v, want context.DeadlineExceeded", err)
		}
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Fatalf("Forge ждал %v, want обрыв около тайм-аута", elapsed)
		}
	})

	t.Run("нулевой тайм-аут — контекст без дедлайна", func(t *testing.T) {
		forge := openForgeTimeoutWorld(t)
		slot := &deadlineSlot{}
		fr := newForgeRing(forge, slot, nil, 0)

		if _, err := fr.Forge(); err != nil {
			t.Fatalf("Forge: %v", err)
		}
		if slot.deadline {
			t.Fatal("при нулевом тайм-ауте у контекста есть дедлайн, want нет")
		}
	})
}

// openForgeTimeoutWorld — пустая база мира и хэндл forge для ковки.
func openForgeTimeoutWorld(t *testing.T) *db.Handle {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world(alpha).db")
	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(raw, "world", "shared"); err != nil {
		raw.Close()
		t.Fatalf("Migrate: %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	h, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(forge): %v", err)
	}
	t.Cleanup(func() { h.Close() })
	return h
}
