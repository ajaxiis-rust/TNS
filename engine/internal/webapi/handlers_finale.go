package webapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"tns65/internal/turn"
)

// finalePath — POST /api/turn/finale: выбор игрока в меню открытого финала
// (D-052). Меню показывает стадия finale конвейера; хэндлер только применяет
// выбор к базе мира.
const finalePath = "/api/turn/finale"

// finaleNotWaiting — ошибка ChooseFinale, когда меню не открыто (сцена прощания
// не выдана или выбор уже сделан): повторный выбор не применяется.
const finaleNotWaiting = "turn: открытый финал не ждёт выбора"

// finaleRequest — тело выбора финала: путь и необязательные эпилог и метка пика.
type finaleRequest struct {
	World    string `json:"world"`
	Path     string `json:"path"`
	Epilogue string `json:"epilogue"`
	Peak     string `json:"peak"`
}

// finaleResponse — состояние финала после применения выбора.
type finaleResponse struct {
	Status string          `json:"status"`
	Finale turn.FinaleMenu `json:"finale"`
}

// handleFinale — POST /api/turn/finale: принять финал (эпилог книги и метка
// пика), переиграть или открыть новый мир. Пишет тем же хэндлом core, что и ход.
func (sv *Service) handleFinale(w http.ResponseWriter, r *http.Request) {
	var req finaleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest, "bad finale body")
		return
	}
	slug := strings.TrimSpace(req.World)
	if slug == "" {
		writeError(w, http.StatusBadRequest, codeBadRequest, "world slug required")
		return
	}
	path := turn.FinalePath(strings.TrimSpace(req.Path))
	switch path {
	case turn.FinaleAccept, turn.FinaleReplay, turn.FinaleNewWorld:
	default:
		writeError(w, http.StatusBadRequest, codeBadRequest, "path must be accept, replay or new_world")
		return
	}
	if !sv.resolveWorld(slug) {
		writeError(w, http.StatusNotFound, codeNotFound, "world not found")
		return
	}

	h, err := sv.openChatWriter(slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "world open failed")
		return
	}
	defer h.Close()

	// now пусто — метка пика берёт текущее время (ChooseFinale).
	menu, err := turn.ChooseFinale(h, path, req.Epilogue, req.Peak, "")
	if err != nil {
		if err.Error() == finaleNotWaiting {
			writeError(w, http.StatusConflict, codeConflict, "finale is not waiting for a choice")
			return
		}
		writeError(w, http.StatusInternalServerError, codeInternal, "finale choice failed")
		return
	}
	writeJSON(w, http.StatusOK, finaleResponse{Status: "ok", Finale: menu})
}
