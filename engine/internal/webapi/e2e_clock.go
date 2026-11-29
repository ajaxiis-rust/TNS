//go:build e2e

package webapi

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"tns65/internal/book"
	"tns65/internal/db"
	"tns65/internal/testkit"
	"tns65/internal/turn"
)

// e2eClock — фейковые часы ядра (T-09-02); nil — фейковые часы не подключены.
var e2eClock *testkit.Clock

// SetE2EClock подключает фейковые часы ядра; их же берёт сервер хода (chatClock).
func SetE2EClock(c *testkit.Clock) {
	e2eClock = c
	chatClock = c
}

// e2eRoutes — маршруты только e2e-сборки: контрольный сдвиг часов.
func e2eRoutes() []routeSpec {
	return []routeSpec{
		{method: http.MethodPost, path: "/api/e2e/clock", handle: handleE2EClock},
	}
}

// e2eClockRequest — тело POST /api/e2e/clock: сдвиг часов в секундах.
type e2eClockRequest struct {
	AdvanceSeconds int64 `json:"advance_seconds"`
}

// handleE2EClock сдвигает фейковые часы и прогоняет таймер отложенных событий
// движка (INT-2: исполнитель — код таймера, не модель). Реального ожидания нет.
func handleE2EClock(w http.ResponseWriter, r *http.Request) {
	if e2eClock == nil {
		writeError(w, http.StatusNotFound, codeNotFound, "e2e clock not enabled")
		return
	}
	var req e2eClockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.AdvanceSeconds <= 0 {
		writeError(w, http.StatusBadRequest, codeBadRequest, "advance_seconds required")
		return
	}
	e2eClock.Advance(time.Duration(req.AdvanceSeconds) * time.Second)
	fired := fireDueWorlds()
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "deferred_fired": fired})
}

// fireDueWorlds срабатывает отложенные события всех миров по текущим часам:
// мировая минута — turn.WorldMinute от штампа рождения world_meta, исполнение —
// turn.FireDeferred, тот же путь, что у паузы (D-070).
func fireDueWorlds() int {
	entries, err := os.ReadDir(filepath.Join(db.WorldsRoot, "worlds"))
	if err != nil {
		return 0
	}
	total := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		h, err := db.OpenWriterAs(worldDBPath(e.Name()), db.DBWorld, db.WriterCore, chatLogger)
		if err != nil {
			continue
		}
		worldMin := e2eWorldMinute(h)
		if n, err := turn.FireDeferred(h, worldMin); err == nil {
			total += n
		}
		_ = h.Close()
	}
	return total
}

// e2eWorldMinute — мировая минута мира по фейковым часам ядра. Штамп рождения
// world_meta годен, пока часы не раньше рождения: тогда мировая минута — часы
// мира от world_started_at. Фейковые часы testkit стоят на Unix-эпохе, то есть
// до рождения мира, и часовая шкала выродилась бы в ноль: контракт due_day в
// e2e — минуты Unix, их и отдаёт turn.WorldMinute без часов мира (INT-2).
func e2eWorldMinute(h *db.Handle) int64 {
	if startMin, born, ok := book.WorldStartedAt(h); ok && !born.After(chatClock.Now()) {
		return turn.WorldMinute(turn.NewWorldClockAt(startMin, born, chatClock), chatClock)
	}
	return turn.WorldMinute(nil, chatClock)
}
