package turn

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"tns65/internal/db"
)

// committedTurn — ход, который стоп-кран подтверждает и записывает: для проводки
// триггеров колец после коммита (T-26-01).
func committedTurn(heroPlaceID int64) *TurnState {
	return &TurnState{
		Input:     TurnInput{SessionID: 1, PlayerText: "иду к краю", At: time.Now()},
		StartedAt: time.Now(),
		Reply:     "Ты идёшь к краю.",
		Path:      "fallback",
		Confirm:   Confirmation{Decision: DecisionConfirmed},
		Prepath:   Prepath{Frame: SceneFrame{HeroPlaceID: heroPlaceID}, LexiconLoaded: true},
	}
}

// TestRingQueueHook — триггеры колец Паганеля в коммите хода (T-26-01): хук
// ядра получает хэндл мира и место героя; сбой хука ход не валит и виден в
// журнале станка; без проводки коммит не падает.
func TestRingQueueHook(t *testing.T) {
	t.Run("хук получает место героя после коммита", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		var (
			called bool
			gotH   *db.Handle
			gotID  int64
		)
		SetRingQueueHook(func(h *db.Handle, heroPlaceID int64) error {
			called, gotH, gotID = true, h, heroPlaceID
			return nil
		})
		t.Cleanup(func() { SetRingQueueHook(nil) })

		if err := (&commitStage{db: p.DB, logger: p.Logger}).Run(context.Background(), committedTurn(7)); err != nil {
			t.Fatalf("commit: %v", err)
		}
		if !called || gotH != p.DB || gotID != 7 {
			t.Fatalf("хук колец = (called %v, h %p, id %d), want (true, %p, 7)", called, gotH, gotID, p.DB)
		}
	})

	t.Run("сбой хука не валит ход и попадает в журнал", func(t *testing.T) {
		p, logPath := newTestPipeline(t)
		SetRingQueueHook(func(*db.Handle, int64) error {
			return errors.New("очередь колец недоступна")
		})
		t.Cleanup(func() { SetRingQueueHook(nil) })

		if err := (&commitStage{db: p.DB, logger: p.Logger}).Run(context.Background(), committedTurn(3)); err != nil {
			t.Fatalf("commit при сбое хука = %v, want nil", err)
		}
		if n := tableCount(t, p, "turns"); n != 1 {
			t.Fatalf("строк turns = %d, want 1", n)
		}
		var found bool
		for _, line := range readJournalLines(t, logPath) {
			if strings.Contains(line, "ring_queue") {
				found = true
			}
		}
		if !found {
			t.Fatal("сбой триггера колец не записан событием ring_queue")
		}
	})

	t.Run("без проводки коммит идёт без триггеров", func(t *testing.T) {
		p, logPath := newTestPipeline(t)
		SetRingQueueHook(nil)

		if err := (&commitStage{db: p.DB, logger: p.Logger}).Run(context.Background(), committedTurn(0)); err != nil {
			t.Fatalf("commit без хука = %v, want nil", err)
		}
		for _, line := range readJournalLines(t, logPath) {
			if strings.Contains(line, "ring_queue") {
				t.Fatalf("событие ring_queue без проводки: %s", line)
			}
		}
	})
}
