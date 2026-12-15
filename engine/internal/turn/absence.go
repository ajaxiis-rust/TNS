package turn

import (
	"encoding/json"
	"time"

	"tns65/internal/book"
	"tns65/internal/db"
	"tns65/internal/workshop"
)

// Пауза без заморозки (T-03-13, LT-11): в отсутствие игрока мир живёт той же
// скоростью, что и при игре — заморозка запрещена. Часы мира — из T-03-12; обсчёт
// NPC — кодом, без LLM: векторы судьбы дальнего круга (fate.go) и срабатывание
// отложенных событий.

// fatePassMin — период просвета дальнего круга: раз в сутки мира продвигается
// верх ранга и по очереди остальные (LT-12.5).
const fatePassMin = MinutesPerDay

// Статусы отложенного события (полная механика таймера — T-05-10; здесь —
// минимальное срабатывание в паузе).
const (
	deferredPending = "pending"
	deferredFired   = "fired"
)

// deferredFireKind — событие сработавшего отложенного события в events.
const deferredFireKind = "deferred_fired"

// AbsenceReport — итог прогона паузы: сколько векторов судьбы продвинуто и сколько
// отложенных событий сработало.
type AbsenceReport struct {
	FatesAdvanced int
	DeferredFired int
}

// advanceAbsence прогоняет паузу с lastActive до текущего момента по часам clock
// и мировым минутам world. Мир продвигается той же скоростью, что и при игре;
// LLM не вызывается.
func advanceAbsence(h *db.Handle, clock ClockSource, world *WorldClock, lastActive time.Time) (AbsenceReport, error) {
	return advanceAbsenceWithForge(h, nil, clock, world, lastActive)
}

// advanceAbsenceWithForge — прогон паузы с forge-хэндлом для снапшота ГСЧ мира
// (D-194): дожитие NPC идёт через продолжаемый поток удачи.
func advanceAbsenceWithForge(h, forge *db.Handle, clock ClockSource, world *WorldClock, lastActive time.Time) (AbsenceReport, error) {
	var r AbsenceReport
	now := time.Now()
	if clock != nil {
		now = clock.Now()
	}
	elapsed := now.Sub(lastActive)
	if elapsed <= 0 {
		return r, nil
	}

	// Мировая минута — одна функция часов мира (D-053): часы мира идут от штампа
	// рождения; часов нет — минуты Unix источника (мир без штампа).
	worldMin := WorldMinute(world, clock)
	passes := int(elapsed / (time.Duration(fatePassMin) * time.Minute))
	if passes < 1 {
		passes = 1 // короткое отсутствие — один просвет.
	}

	n, err := advanceFates(h, passes, worldMin)
	if err != nil {
		return r, err
	}
	r.FatesAdvanced = n

	// Дожитие NPC дальнего круга (D-194): при прогоне отсутствия на каждое
	// лицо из ранга орбиты — бросок удачи, исход событием luck_roll.
	if order, err := orbitOrder(h); err == nil {
		for _, id := range order {
			if err := luckRoll(h, forge, worldMin, workshop.LuckPointSurvival, id, workshop.LuckSurvivalChance); err != nil {
				return r, err
			}
		}
	}

	fired, err := fireDeferred(h, worldMin)
	if err != nil {
		return r, err
	}
	r.DeferredFired = fired

	// Герой — ближний круг: по возврату его состояние фиксируется в
	// character_state (LT-12.3 касается только NPC вне ближнего круга). След
	// нужен приёмке INT-2: состояние мира после паузы отличается от состояния
	// до паузы.
	if err := markHeroActive(h); err != nil {
		return r, err
	}
	return r, nil
}

// heroActiveStatus — статус героя в character_state после прогона паузы.
const heroActiveStatus = "в игре"

// markHeroActive отмечает героя «в игре» в character_state после возврата.
func markHeroActive(h *db.Handle) error {
	if h == nil {
		return nil
	}
	_, err := h.Exec("character_state",
		`INSERT INTO character_state (character_id, status) VALUES (?, ?)
		 ON CONFLICT(character_id) DO UPDATE SET status = excluded.status`,
		heroCharacterID, heroActiveStatus)
	return err
}

// fireDeferred — срабатывание отложенных событий (LT-12.2): события с дедлайном
// в прошлом фиксируются статусом fired и пишутся в events. Код, без LLM.
// due_day хранит целую мировую минуту дедлайна (единицы часов мира T-03-12).
func fireDeferred(h *db.Handle, worldMin int64) (int, error) {
	if h == nil {
		return 0, nil
	}
	rows, err := h.Query(
		`SELECT id, kind FROM deferred_events WHERE status = ? AND due_day <= ?`,
		deferredPending, worldMin)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	type dueEvent struct {
		id   int64
		kind string
	}
	var due []dueEvent
	for rows.Next() {
		var d dueEvent
		if err := rows.Scan(&d.id, &d.kind); err != nil {
			return 0, err
		}
		due = append(due, d)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	fired := 0
	for _, d := range due {
		if _, err := h.Exec("deferred_events",
			`UPDATE deferred_events SET status = ? WHERE id = ?`, deferredFired, d.id); err != nil {
			return fired, err
		}
		payload, err := json.Marshal(map[string]any{
			"deferred_id": d.id,
			"kind":        d.kind,
			"fired_at":    worldMin,
		})
		if err != nil {
			return fired, err
		}
		if _, err := h.Exec("events",
			`INSERT INTO events (day, kind, payload_json, source) VALUES (?, ?, ?, ?)`,
			book.DayOfWorld(worldMin), deferredFireKind, string(payload), fateSource); err != nil {
			return fired, err
		}
		fired++
	}
	return fired, nil
}

// FireDeferred — единственный вход срабатывания отложенных событий по мировым
// минутам (D-070): пауза и e2e-часы ядра идут этим путём. Возвращает число
// сработавших событий.
func FireDeferred(h *db.Handle, worldMin int64) (int, error) {
	return fireDeferred(h, worldMin)
}
