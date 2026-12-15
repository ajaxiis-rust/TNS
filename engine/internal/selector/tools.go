package selector

import (
	"database/sql"
	"encoding/json"
	"errors"

	"tns65/internal/db"
)

// HeroCharacterID — идентификатор героя в мире (character_id 0): его нити
// Пилы читаются из saw_state и попадают в заказ гороскопа.
const HeroCharacterID int64 = 0

// Виды событий мира, сбивающих фазу Пилы извне (D-199): смерть персонажа,
// разрыв связи, неожиданная весть. past_hero и hero_tools — фактические виды
// событий живого мира; death, bond_break, news — канонические имена сбоя.
const (
	PhaseEventDeath     = "death"
	PhaseEventBondBreak = "bond_break"
	PhaseEventNews      = "news"
	eventKindPastHero   = "past_hero"
	eventKindHeroTools  = "hero_tools"
	toolKindBond        = "bond"
)

// sawEventsLayer — слой character_layers с курсором обработанных событий:
// LastEventID не даёт повторно сбивать фазу на том же событии мира.
const sawEventsLayer = "saw_events"

// sawEventsCursor — содержимое слоя saw_events.
type sawEventsCursor struct {
	LastEventID int64 `json:"last_event_id"`
}

// State — снимок состояния Пилы из saw_state (D-199): значения нитей, сумма с
// насыщением и признак пика. Уходит в payload заказа гороскопа, чтобы
// мастерская готовила сцену к назревающему пику заранее.
type State struct {
	Threads map[int64]float64 `json:"threads"`
	Total   float64           `json:"total"`
	Peak    bool              `json:"peak"`
}

// LoadState читает текущее состояние Пилы героя charID из saw_state.
func LoadState(h *db.Handle, charID int64) (State, error) {
	st := State{Threads: map[int64]float64{}}
	if h == nil {
		return st, nil
	}
	rows, err := h.Query(`SELECT thread_id, value FROM saw_state WHERE character_id = ? ORDER BY thread_id`, charID)
	if err != nil {
		return State{}, err
	}
	defer rows.Close()
	var sum float64
	for rows.Next() {
		var id int64
		var v float64
		if err := rows.Scan(&id, &v); err != nil {
			return State{}, err
		}
		v = clamp01(v)
		st.Threads[id] = v
		sum += v
	}
	if err := rows.Err(); err != nil {
		return State{}, err
	}
	st.Total = clamp01(sum)
	st.Peak = st.Total >= DefaultSawConfig().Peak
	return st, nil
}

// StateJSON — состояние Пилы одной строкой JSON для payload заказа гороскопа;
// сбой чтения даёт пустую строку и не валит постановку заказа.
func StateJSON(h *db.Handle, charID int64) string {
	st, err := LoadState(h, charID)
	if err != nil {
		return ""
	}
	raw, err := json.Marshal(st)
	if err != nil {
		return ""
	}
	return string(raw)
}

// ApplyWorldEvents детектирует новые события мира после курсора и на каждое
// событие-сбой фазы зовёт PhaseBreak: смерть персонажа (past_hero/death),
// разрыв связи (bond_break или снятие связи событием hero_tools) и
// неожиданную весть (news). Возвращает число сбоев фазы. Курсор хранится
// слоем saw_events; без базы события не читаются.
func (s *Saw) ApplyWorldEvents() (int, error) {
	if s == nil || s.db == nil {
		return 0, nil
	}
	cur, err := readSawEventsCursor(s.db, s.charID)
	if err != nil {
		return 0, err
	}
	rows, err := s.db.Query(`SELECT id, kind, payload_json FROM events WHERE id > ? ORDER BY id`, cur.LastEventID)
	if err != nil {
		return 0, err
	}
	type worldEvent struct {
		id      int64
		kind    string
		payload string
	}
	var events []worldEvent
	for rows.Next() {
		var ev worldEvent
		if err := rows.Scan(&ev.id, &ev.kind, &ev.payload); err != nil {
			_ = rows.Close()
			return 0, err
		}
		events = append(events, ev)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	_ = rows.Close()

	breaks := 0
	lastID := cur.LastEventID
	var firstErr error
	for _, ev := range events {
		lastID = ev.id
		if !phaseBreakEvent(ev.kind, ev.payload) {
			continue
		}
		breaks++
		if err := s.PhaseBreak(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if lastID != cur.LastEventID {
		if err := writeSawEventsCursor(s.db, s.charID, lastID); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return breaks, firstErr
}

// phaseBreakEvent определяет событие-сбой фазы по виду и payload: смерть
// (past_hero/death), разрыв связи (bond_break или снятие bond в hero_tools),
// неожиданная весть (news).
func phaseBreakEvent(kind, payload string) bool {
	switch kind {
	case PhaseEventDeath, eventKindPastHero, PhaseEventBondBreak, PhaseEventNews:
		return true
	case eventKindHeroTools:
		var ev struct {
			Remove []struct {
				Kind string `json:"kind"`
			} `json:"remove"`
		}
		if json.Unmarshal([]byte(payload), &ev) != nil {
			return false
		}
		for _, tool := range ev.Remove {
			if tool.Kind == toolKindBond {
				return true
			}
		}
	}
	return false
}

// readSawEventsCursor читает курсор обработанных событий; слоя нет — ноль.
func readSawEventsCursor(h *db.Handle, charID int64) (sawEventsCursor, error) {
	var raw string
	err := h.QueryRow(
		`SELECT payload_json FROM character_layers WHERE character_id = ? AND layer = ?`,
		charID, sawEventsLayer).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return sawEventsCursor{}, nil
	}
	if err != nil {
		return sawEventsCursor{}, err
	}
	var cur sawEventsCursor
	if err := json.Unmarshal([]byte(raw), &cur); err != nil {
		return sawEventsCursor{}, err
	}
	return cur, nil
}

// writeSawEventsCursor перекрывает слой saw_events курсором lastEventID.
func writeSawEventsCursor(h *db.Handle, charID, lastEventID int64) error {
	raw, err := json.Marshal(sawEventsCursor{LastEventID: lastEventID})
	if err != nil {
		return err
	}
	if _, err := h.Exec("character_layers",
		`DELETE FROM character_layers WHERE character_id = ? AND layer = ?`,
		charID, sawEventsLayer); err != nil {
		return err
	}
	_, err = h.Exec("character_layers",
		`INSERT INTO character_layers (character_id, layer, payload_json) VALUES (?, ?, ?)`,
		charID, sawEventsLayer, string(raw))
	return err
}
