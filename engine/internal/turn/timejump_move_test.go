package turn

import (
	"context"
	"testing"
	"time"
)

// TestMoveWithoutTimeJump — перемещение к известному месту без скачка времени
// (D-193, канон п.22): намерение «перемещение» без декларации времени сдвигает
// положение героя к известному месту; без намерения сдвига нет.
func TestMoveWithoutTimeJump(t *testing.T) {
	p, path := newPositionPipeline(t)
	insertHeroPosition(t, p, 1, 10, 10)
	seedPlaces(t, path, []placeCoord{{X: 10, Y: 10}, {X: 10, Y: 10.5}})
	d := writeTimeDetector(t, t.TempDir())
	stage := &timejumpStage{db: p.DB, detector: d}

	st := &TurnState{
		Input:   TurnInput{SessionID: 5, PlayerText: "иду в дом", At: time.Now()},
		Reply:   "Ты входишь в дом.",
		Prepath: Prepath{Intent: Intent{Name: "перемещение"}},
	}
	if err := stage.Run(context.Background(), st); err != nil {
		t.Fatalf("timejump: %v", err)
	}
	if st.PositionShift == nil {
		t.Fatal("перемещение без скачка времени не заполнило PositionShift")
	}
	if st.PositionShift.PlaceID != 2 {
		t.Fatalf("place_id сдвига = %d, want 2 (известное место)", st.PositionShift.PlaceID)
	}
	if st.PositionShift.DX != 0 || st.PositionShift.DY != 0.5 {
		t.Fatalf("сдвиг = (%v, %v), want (0, 0.5)", st.PositionShift.DX, st.PositionShift.DY)
	}
	if err := (&positionStage{db: p.DB}).Run(context.Background(), st); err != nil {
		t.Fatalf("position: %v", err)
	}
	if !st.Position.Shifted || st.Position.PlaceID != 2 || st.Position.X != 10 || st.Position.Y != 10.5 {
		t.Fatalf("положение после перемещения = %+v, want place_id 2, (10, 10.5)", st.Position)
	}

	t.Run("без намерения перемещения сдвига нет", func(t *testing.T) {
		p, path := newPositionPipeline(t)
		insertHeroPosition(t, p, 1, 10, 10)
		seedPlaces(t, path, []placeCoord{{X: 10, Y: 10}, {X: 10, Y: 10.5}})
		stage := &timejumpStage{db: p.DB, detector: writeTimeDetector(t, t.TempDir())}
		st := &TurnState{
			Input: TurnInput{SessionID: 6, PlayerText: "осматриваюсь", At: time.Now()},
			Reply: "Ты осмотрелся.",
		}
		if err := stage.Run(context.Background(), st); err != nil {
			t.Fatalf("timejump: %v", err)
		}
		if st.PositionShift != nil {
			t.Fatalf("без намерения движения дал сдвиг %+v", *st.PositionShift)
		}
	})
}
