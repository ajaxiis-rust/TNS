package turn

import (
	"context"
	"database/sql"
	"errors"

	"tns65/internal/db"
)

// Сдвиг положения героя событием (T-03-15, LT-17, W-08): положение героя в живом
// ходе приблизительное — достаточно для срабатываний; событие (буря и т.п.)
// сдвигает его кодом. Новые координаты пишутся одной транзакцией db.Tx(core, …)
// с ответом хода; places со стороны хода не пишется (карта писателей: places —
// forge).

// PositionShift — сдвиг положения героя по событию хода: дельты координат и,
// если задан, новый place_id (0 — место не меняется).
type PositionShift struct {
	DX      float64
	DY      float64
	PlaceID int64
}

// HeroPosition — приблизительное положение героя в памяти хода.
type HeroPosition struct {
	PlaceID int64
	X       float64
	Y       float64
	Shifted bool // координаты сдвинуты событием и пишутся коммитом с ответом.
}

// positionStage — стадия сдвига положения (T-03-15, «Правится» stages.go): читает
// текущее положение героя и применяет сдвиг события хода. Сама в базу не пишет —
// координаты фиксирует коммит одной транзакцией с ответом.
type positionStage struct {
	db *db.Handle
}

func (*positionStage) Name() string { return "position" }

func (s *positionStage) Run(_ context.Context, st *TurnState) error {
	if st.PositionShift == nil {
		return nil
	}
	cur, err := readHeroPosition(s.db)
	if err != nil {
		return err
	}
	st.Position = applyPositionShift(cur, *st.PositionShift)
	return nil
}

// applyPositionShift возвращает новое положение героя после сдвига события.
func applyPositionShift(cur HeroPosition, shift PositionShift) HeroPosition {
	out := HeroPosition{
		PlaceID: cur.PlaceID,
		X:       cur.X + shift.DX,
		Y:       cur.Y + shift.DY,
		Shifted: true,
	}
	if shift.PlaceID != 0 {
		out.PlaceID = shift.PlaceID
	}
	return out
}

// readHeroPosition читает положение героя из character_state — единственный
// источник истины (T-06-04). Отсутствие строки даёт нулевое положение.
func readHeroPosition(h *db.Handle) (HeroPosition, error) {
	var p HeroPosition
	if h == nil {
		return p, nil
	}
	err := h.QueryRow(
		`SELECT COALESCE(place_id, 0), COALESCE(x, 0), COALESCE(y, 0)
		 FROM character_state WHERE character_id = ?`, heroCharacterID).
		Scan(&p.PlaceID, &p.X, &p.Y)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return HeroPosition{}, nil
		}
		return HeroPosition{}, err
	}
	return p, nil
}

// writeHeroPosition обновляет состояние героя одной строкой character_state:
// место из рамки сцены, настроение реплики и — при сдвиге события — новые
// x/y/place_id. Строку героя заводит, если её ещё нет.
func writeHeroPosition(tx *db.Tx, st *TurnState) error {
	if st.Position.Shifted {
		_, err := tx.Exec("character_state",
			`INSERT INTO character_state (character_id, place_id, x, y, mood) VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT(character_id) DO UPDATE SET place_id = excluded.place_id,
				x = excluded.x, y = excluded.y, mood = excluded.mood`,
			heroCharacterID, st.Position.PlaceID, st.Position.X, st.Position.Y, st.Prepath.Mood)
		return err
	}
	_, err := tx.Exec("character_state",
		`INSERT INTO character_state (character_id, place_id, mood) VALUES (?, ?, ?)
		 ON CONFLICT(character_id) DO UPDATE SET place_id = excluded.place_id, mood = excluded.mood`,
		heroCharacterID, st.Prepath.Frame.HeroPlaceID, st.Prepath.Mood)
	return err
}
