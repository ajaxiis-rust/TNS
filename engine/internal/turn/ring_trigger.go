package turn

import "tns65/internal/db"

// Триггеры колец Паганеля в живом ходе (T-26-01, D-001): после коммита хода
// кольцо ставится в очередь rings, если герой у края карты или место героя за
// краем. Сам разбор края живёт в internal/paganel; turn его не импортирует —
// paganel через providerroute зависит от turn, импорт дал бы цикл. Реализацию
// подключает ядро (cmd/tns65) через SetRingQueueHook.

// RingQueueHook ставит кольцо Паганеля в очередь по хэндлу мира и месту героя;
// сбой хука ход не валит — коммит пишет его событием стадии.
type RingQueueHook func(h *db.Handle, heroPlaceID int64) error

// ringQueueHook — проводка триггеров колец из ядра; nil — ковка не подключена.
var ringQueueHook RingQueueHook

// SetRingQueueHook подключает триггеры колец Паганеля к коммиту хода (T-26-01);
// nil отключает их.
func SetRingQueueHook(hook RingQueueHook) {
	ringQueueHook = hook
}

// queueRingTriggers ставит кольцо после коммита хода (T-26-01): герой ближе
// порога к краю или его место за краем. Хук не подключён — пропуск.
func queueRingTriggers(h *db.Handle, heroPlaceID int64) error {
	if ringQueueHook == nil {
		return nil
	}
	return ringQueueHook(h, heroPlaceID)
}
