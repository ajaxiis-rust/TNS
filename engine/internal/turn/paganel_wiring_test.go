package turn

import (
	"context"
	"testing"
	"time"

	"tns65/internal/db"
)

// fakeRouteScout — подставная разведка пути (D-204): считает вызовы и
// запоминает концы движения.
type fakeRouteScout struct {
	calls                int
	fromPlaceID, toPlace int64
}

func (s *fakeRouteScout) FetchTowardEdge(_ context.Context, _ *db.Handle, fromPlaceID, toPlaceID int64) (string, error) {
	s.calls++
	s.fromPlaceID, s.toPlace = fromPlaceID, toPlaceID
	return "", nil
}

// TestTimejumpMoveWiresPaganel — после перемещения стадия timejump зовёт
// запись коридора и разведку пути (T-37-12, D-204): без движения вызовов нет.
func TestTimejumpMoveWiresPaganel(t *testing.T) {
	newStage := func(p *Pipeline, d *TimeDetector, moves *[]CorridorMove, scout *fakeRouteScout) *timejumpStage {
		return &timejumpStage{
			db:       p.DB,
			detector: d,
			corridor: func(_ *db.Handle, move CorridorMove) error {
				*moves = append(*moves, move)
				return nil
			},
			scout: scout,
		}
	}

	t.Run("перемещение без скачка пишет коридор и спрашивает разведку", func(t *testing.T) {
		p, path := newPositionPipeline(t)
		insertHeroPosition(t, p, 1, 10, 10)
		seedPlaces(t, path, []placeCoord{{X: 10, Y: 10}, {X: 10, Y: 10.5}})
		var moves []CorridorMove
		scout := &fakeRouteScout{}
		stage := newStage(p, writeTimeDetector(t, t.TempDir()), &moves, scout)

		st := &TurnState{
			Input:    TurnInput{SessionID: 5, PlayerText: "иду в дом", At: time.Now()},
			Reply:    "Ты входишь в дом.",
			WorldMin: 2 * MinutesPerDay,
			Prepath:  Prepath{Intent: Intent{Name: "перемещение"}},
		}
		if err := stage.Run(context.Background(), st); err != nil {
			t.Fatalf("timejump: %v", err)
		}
		if len(moves) != 1 {
			t.Fatalf("записей коридора = %d, want 1", len(moves))
		}
		mv := moves[0]
		if mv.FromPlaceID != 1 || mv.ToPlaceID != 2 || mv.StartMin != 2*MinutesPerDay {
			t.Fatalf("коридор = %+v, want 1→2, start %d", mv, 2*MinutesPerDay)
		}
		if mv.Days <= 0 || mv.PromisedDays < mv.Days {
			t.Fatalf("дни коридора = (%v, %v), want 0 < Days ≤ PromisedDays", mv.Days, mv.PromisedDays)
		}
		if scout.calls != 1 || scout.fromPlaceID != 1 || scout.toPlace != 2 {
			t.Fatalf("разведка = (calls %d, %d→%d), want 1 вызов 1→2", scout.calls, scout.fromPlaceID, scout.toPlace)
		}
	})

	t.Run("скачок движения учитывает заявленные дни в сроке коридора", func(t *testing.T) {
		p, path := newPositionPipeline(t)
		insertHeroPosition(t, p, 1, 10, 10)
		seedPlaces(t, path, []placeCoord{{X: 10, Y: 10}, {X: 10, Y: 10.5}})
		var moves []CorridorMove
		scout := &fakeRouteScout{}
		stage := newStage(p, writeTimeDetector(t, t.TempDir()), &moves, scout)

		st := &TurnState{
			Input:   TurnInput{SessionID: 6, PlayerText: "спустя три дня", At: time.Now()},
			Reply:   "Ты у ворот.",
			Prepath: Prepath{Intent: Intent{Name: "перемещение"}},
		}
		if err := stage.Run(context.Background(), st); err != nil {
			t.Fatalf("timejump: %v", err)
		}
		if len(moves) != 1 {
			t.Fatalf("записей коридора = %d, want 1", len(moves))
		}
		if moves[0].PromisedDays < 3 {
			t.Fatalf("заявленный срок = %v, want ≥ 3 суток скачка", moves[0].PromisedDays)
		}
		if scout.calls != 1 {
			t.Fatalf("вызовов разведки = %d, want 1", scout.calls)
		}
	})

	t.Run("без намерения перемещения вызовов нет", func(t *testing.T) {
		p, path := newPositionPipeline(t)
		insertHeroPosition(t, p, 1, 10, 10)
		seedPlaces(t, path, []placeCoord{{X: 10, Y: 10}, {X: 10, Y: 10.5}})
		var moves []CorridorMove
		scout := &fakeRouteScout{}
		stage := newStage(p, writeTimeDetector(t, t.TempDir()), &moves, scout)

		st := &TurnState{
			Input: TurnInput{SessionID: 7, PlayerText: "осматриваюсь", At: time.Now()},
			Reply: "Ты осмотрелся.",
		}
		if err := stage.Run(context.Background(), st); err != nil {
			t.Fatalf("timejump: %v", err)
		}
		if len(moves) != 0 || scout.calls != 0 {
			t.Fatalf("без движения: коридоров %d, разведок %d, want 0", len(moves), scout.calls)
		}
	})
}

// TestCommitMarksPlacesKnown — коммит подтверждённого хода сообщает карте
// место героя (с учётом сдвига события) и места сцены днём мира (D-205);
// неподтверждённый ход карту не трогает (стоп-кран).
func TestCommitMarksPlacesKnown(t *testing.T) {
	t.Run("подтверждённый ход отмечает место героя и места сцены", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		st := committedTurn(7)
		st.WorldMin = 2 * MinutesPerDay
		st.Position = HeroPosition{Shifted: true, PlaceID: 9}
		st.Bindings = []Binding{
			{PlaceID: 5, Token: TokenPlace},
			{PlaceID: 5, Token: TokenPlace},
			{PlaceID: 6, Token: TokenPlace},
			{CharacterID: 3, Token: TokenNPCName},
		}
		var (
			called   bool
			heroID   int64
			sceneIDs []int64
			day      int
		)
		stage := &commitStage{db: p.DB, logger: p.Logger, placesKnown: func(_ *db.Handle, hero int64, ids []int64, d int) error {
			called, heroID, sceneIDs, day = true, hero, ids, d
			return nil
		}}
		if err := stage.Run(context.Background(), st); err != nil {
			t.Fatalf("commit: %v", err)
		}
		if !called {
			t.Fatal("хук известности мест не вызван")
		}
		if heroID != 9 {
			t.Fatalf("место героя = %d, want 9 (сдвиг события)", heroID)
		}
		if len(sceneIDs) != 2 || sceneIDs[0] != 5 || sceneIDs[1] != 6 {
			t.Fatalf("места сцены = %v, want [5 6] без дублей", sceneIDs)
		}
		if day != 3 {
			t.Fatalf("день известности = %d, want 3", day)
		}
	})

	t.Run("неподтверждённый ход карту не пополняет", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		st := committedTurn(7)
		st.Confirm = Confirmation{Decision: DecisionReask}
		st.Bindings = []Binding{{PlaceID: 5, Token: TokenPlace}}
		called := false
		stage := &commitStage{db: p.DB, logger: p.Logger, placesKnown: func(*db.Handle, int64, []int64, int) error {
			called = true
			return nil
		}}
		if err := stage.Run(context.Background(), st); err != nil {
			t.Fatalf("commit: %v", err)
		}
		if called {
			t.Fatal("неподтверждённый ход вызвал запись карты")
		}
		if n := tableCount(t, p, "turns"); n != 0 {
			t.Fatalf("строк turns = %d, want 0", n)
		}
	})
}
