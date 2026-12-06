package turn

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"tns65/internal/book"
	"tns65/internal/db"
)

// Движение телесных статов героя по часам мира (T-33-01, B-07.1, LT-10.1):
// слой state рождается в birth, а дальше статы двигаются кодом за прошедшие
// мировые часы, без LLM. Слой пишет writer core тем же DELETE+INSERT, что и
// профиль психотипа; отметка applied_min в слое делает движение идемпотентным
// по мировому времени.

const (
	// bodyStatsEventKind — вид события мира о резком изменении здоровья (T-33-01).
	bodyStatsEventKind = "body_stats"

	// Скорости нужд за мировой час (B-07.1): голод и усталость растут на 1,
	// жажда — на 2, мочевой и кишечник — на 1.
	bodyStatsHungerPerHour  = 1
	bodyStatsThirstPerHour  = 2
	bodyStatsFatiguePerHour = 1
	bodyStatsBladderPerHour = 1
	bodyStatsBowelPerHour   = 1

	// Пороги нужд: с comfortNeed тает комфорт, со spiritNeed — дух, с
	// healthNeed — здоровье.
	bodyStatsComfortNeed = 50
	bodyStatsSpiritNeed  = 70
	bodyStatsHealthNeed  = 80

	// bodyStatsRestNeed — нужда ниже порога, при которой комфорт и дух
	// восстанавливаются в покое.
	bodyStatsRestNeed = 30

	// bodyStatsEventDelta — |Δ здоровья| за одно применение, при котором мир
	// фиксирует событие body_stats.
	bodyStatsEventDelta = 15

	// Пороги строки телесного состояния для рамки сцены: здоровье ниже 50 или
	// усталость от 60 — тело говорит о себе.
	bodyStatsLineHealth  = 50
	bodyStatsLineFatigue = 60
)

// heroStateMove — payload слоя state героя с мировой минутой прошлого
// применения движения; восемь статов — поля базового heroStateLayer.
type heroStateMove struct {
	heroStateLayer
	AppliedMin int64 `json:"applied_min"`
}

// stats — восемь статов из слоя в рабочий набор.
func (s heroStateMove) stats() HeroBodyStats {
	return HeroBodyStats{
		Health:  s.Health,
		Hunger:  s.Hunger,
		Thirst:  s.Thirst,
		Fatigue: s.Fatigue,
		Comfort: s.Comfort,
		Spirit:  s.Spirit,
		Bladder: s.Bladder,
		Bowel:   s.Bowel,
	}
}

// heroStateMoveOf собирает слой state из статов и мировой минуты применения.
func heroStateMoveOf(st HeroBodyStats, appliedMin int64) heroStateMove {
	return heroStateMove{
		heroStateLayer: heroStateLayer{
			Health:  st.Health,
			Hunger:  st.Hunger,
			Thirst:  st.Thirst,
			Fatigue: st.Fatigue,
			Comfort: st.Comfort,
			Spirit:  st.Spirit,
			Bladder: st.Bladder,
			Bowel:   st.Bowel,
		},
		AppliedMin: appliedMin,
	}
}

// bodyStatsEvent — payload события body_stats: здоровье после применения,
// прирост, нужды и прошедшие мировые часы.
type bodyStatsEvent struct {
	Health   int   `json:"health"`
	Delta    int   `json:"delta"`
	Hunger   int   `json:"hunger"`
	Thirst   int   `json:"thirst"`
	Fatigue  int   `json:"fatigue"`
	Hours    int64 `json:"hours"`
	WorldMin int64 `json:"world_min"`
}

// bodyStatsStage — стадия движения телесных статов героя по часам мира
// (T-33-01): после коммита хода читает слой state и applied_min, двигает статы
// за прошедшие мировые часы, пишет слой writer core и событие body_stats при
// резком падении здоровья.
type bodyStatsStage struct {
	db *db.Handle
}

func (*bodyStatsStage) Name() string { return "body_stats" }

func (s *bodyStatsStage) Run(_ context.Context, st *TurnState) error {
	if s.db == nil {
		return nil
	}
	state, ok, err := readHeroStateMove(s.db)
	if err != nil || !ok {
		return nil
	}
	before := state.stats()
	hours := bodyStatsHours(state.AppliedMin, st.WorldMin)
	if hours <= 0 {
		// Минута не сменилась: движения нет, но рамка сцены видит текущее тело.
		st.BodyState = bodyStateLine(before)
		return nil
	}
	next := advanceBodyStats(before, hours)
	// Сбой записи ход не валит: ход уже закоммичен, статы — украшение
	// следующего хода, а не его условие.
	_ = writeHeroStateMove(s.db, heroStateMoveOf(next, state.AppliedMin+hours*60))
	st.BodyState = bodyStateLine(next)
	if delta := next.Health - before.Health; delta <= -bodyStatsEventDelta {
		_ = writeBodyStatsEvent(s.db, before, next, hours, st.WorldMin)
	}
	return nil
}

// bodyStatsHours — целые мировые часы между прошлым применением и текущей
// мировой минутой; при обратном ходе часов движения нет.
func bodyStatsHours(appliedMin, nowMin int64) int64 {
	if nowMin <= appliedMin {
		return 0
	}
	return (nowMin - appliedMin) / 60
}

// advanceBodyStats двигает восемь статов за hours мировых часов (кламп
// [0,100]): нужды растут, комфорт и дух тают при высоких нуждах и
// восстанавливаются в покое, здоровье тает при голоде или жажде от порога.
// Здоровье само не восстанавливается — лечит мир, а не часы.
func advanceBodyStats(st HeroBodyStats, hours int64) HeroBodyStats {
	h := int(hours)
	next := st
	next.Hunger = clampBodyStat(st.Hunger + h*bodyStatsHungerPerHour)
	next.Thirst = clampBodyStat(st.Thirst + h*bodyStatsThirstPerHour)
	next.Fatigue = clampBodyStat(st.Fatigue + h*bodyStatsFatiguePerHour)
	next.Bladder = clampBodyStat(st.Bladder + h*bodyStatsBladderPerHour)
	next.Bowel = clampBodyStat(st.Bowel + h*bodyStatsBowelPerHour)

	// Пороги берутся по статам на начало применения: нужда, перешедшая порог
	// за эти часы, действует со следующего применения.
	switch {
	case st.Hunger >= bodyStatsComfortNeed || st.Thirst >= bodyStatsComfortNeed || st.Fatigue >= bodyStatsLineFatigue:
		next.Comfort = clampBodyStat(st.Comfort - h)
	case st.Hunger < bodyStatsRestNeed && st.Thirst < bodyStatsRestNeed:
		next.Comfort = clampBodyStat(st.Comfort + h)
	}

	switch {
	case st.Hunger >= bodyStatsSpiritNeed || st.Thirst >= bodyStatsSpiritNeed:
		next.Spirit = clampBodyStat(st.Spirit - h)
	case st.Hunger < bodyStatsRestNeed && st.Thirst < bodyStatsRestNeed && st.Comfort >= bodyStatsComfortNeed:
		next.Spirit = clampBodyStat(st.Spirit + h)
	}

	if st.Hunger >= bodyStatsHealthNeed || st.Thirst >= bodyStatsHealthNeed {
		next.Health = clampBodyStat(st.Health - h)
	}
	return next
}

// clampBodyStat зажимает стат тела к [0,100].
func clampBodyStat(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// bodyStateLine — строка телесного состояния для рамки сцены (T-33-01): пусто,
// пока здоровье не ниже 50 и усталость ниже 60.
func bodyStateLine(st HeroBodyStats) string {
	if st.Health >= bodyStatsLineHealth && st.Fatigue < bodyStatsLineFatigue {
		return ""
	}
	return fmt.Sprintf("Тело: здоровье %d из 100, усталость %d из 100, голод %d, жажда %d.",
		st.Health, st.Fatigue, st.Hunger, st.Thirst)
}

// readHeroStateMove читает слой state героя с отметкой прошлого применения;
// false — слоя нет (статы неизвестны).
func readHeroStateMove(h *db.Handle) (heroStateMove, bool, error) {
	var raw string
	err := h.QueryRow(
		`SELECT payload_json FROM character_layers WHERE character_id = ? AND layer = ?`,
		heroCharacterID, stateLayer).Scan(&raw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return heroStateMove{}, false, nil
		}
		return heroStateMove{}, false, err
	}
	var st heroStateMove
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return heroStateMove{}, false, err
	}
	return st, true, nil
}

// writeHeroStateMove перекрывает слой state героя (DELETE+INSERT, как профиль).
func writeHeroStateMove(h *db.Handle, st heroStateMove) error {
	raw, err := json.Marshal(st)
	if err != nil {
		return err
	}
	if _, err := h.Exec("character_layers",
		`DELETE FROM character_layers WHERE character_id = ? AND layer = ?`,
		heroCharacterID, stateLayer); err != nil {
		return err
	}
	_, err = h.Exec("character_layers",
		`INSERT INTO character_layers (character_id, layer, payload_json) VALUES (?, ?, ?)`,
		heroCharacterID, stateLayer, string(raw))
	return err
}

// writeBodyStatsEvent пишет событие мира body_stats при резком изменении
// здоровья; source — core (карта писателей T-01-07).
func writeBodyStatsEvent(h *db.Handle, before, after HeroBodyStats, hours, worldMin int64) error {
	payload, err := json.Marshal(bodyStatsEvent{
		Health:   after.Health,
		Delta:    after.Health - before.Health,
		Hunger:   after.Hunger,
		Thirst:   after.Thirst,
		Fatigue:  after.Fatigue,
		Hours:    hours,
		WorldMin: worldMin,
	})
	if err != nil {
		return err
	}
	_, err = h.Exec("events",
		`INSERT INTO events (day, kind, payload_json, source) VALUES (?, ?, ?, ?)`,
		book.DayOfWorld(worldMin), bodyStatsEventKind, string(payload), eventSourceCore)
	return err
}
