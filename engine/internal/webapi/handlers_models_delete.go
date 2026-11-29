package webapi

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"

	"tns65/internal/journal"
)

// settingsModelsDeletePath — удаление установленной модели роли (T-13-03).
const settingsModelsDeletePath = "/api/settings/models/delete"

// handleSettingsModelDelete — DELETE /api/settings/models/delete: снимает
// модель роли — файлы, манифест и задание реестра загрузок (MD-08.1, MD-08.4).
// Активная загрузка роли — 409, неустановленная роль — 404: иначе повторное
// удаление молча проходило бы.
func (sv *Service) handleSettingsModelDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest, "bad delete body")
		return
	}
	role := strings.TrimSpace(req.Role)
	if role == "" || modelDirName(role) != role {
		writeError(w, http.StatusBadRequest, codeBadRequest, "role required")
		return
	}
	if sv.modelDownloading(role) {
		writeError(w, http.StatusConflict, codeConflict, "model download already running")
		return
	}
	dir := sv.modelDir(role)
	if !modelInstalledDir(dir) {
		writeError(w, http.StatusNotFound, codeNotFound, "model not installed")
		return
	}
	// Файлы снимаются только с погашенного ребёнка: иначе llama-server держит
	// открытым удаляемый файл.
	sv.stopModelChildRole(role)
	removed, err := removeModelFiles(dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, codeInternal, "model delete failed")
		return
	}
	sv.clearModelJob(role)
	sv.logModelDeleted(role, removed)
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "removed": removed})
}

// modelDownloading сообщает, что роль занята активной загрузкой.
func (sv *Service) modelDownloading(role string) bool {
	j, ok := sv.modelJob(role)
	return ok && j.Status == "downloading"
}

// modelInstalledDir сообщает, что в каталоге роли лежит манифест-указатель
// или манифест старой раскладки current.json.
func modelInstalledDir(dir string) bool {
	if _, ok := readModelManifest(dir); ok {
		return true
	}
	_, ok := readLegacyManifest(dir)
	return ok
}

// clearModelJob снимает задание роли из реестра загрузок.
func (sv *Service) clearModelJob(role string) {
	sv.modelJobsMu.Lock()
	delete(sv.modelJobs, role)
	sv.modelJobsMu.Unlock()
}

// removeModelFiles снимает каталог роли целиком и возвращает имена снятых
// файлов: по ним карточка показывает, что удалено.
func removeModelFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	removed := make([]string, 0, len(entries))
	for _, e := range entries {
		removed = append(removed, e.Name())
	}
	if err := os.RemoveAll(dir); err != nil {
		return nil, err
	}
	return removed, nil
}

// stopModelChildRole гасит ребёнка роли перед удалением файлов; роль без
// запущенного ребёнка или без подключённого хука — no-op.
func (sv *Service) stopModelChildRole(role string) {
	name := sv.ModelChildName(role)
	if name == "" || sv.ModelChildStop == nil {
		return
	}
	if err := sv.ModelChildStop(name); err != nil {
		sv.logModelChildEvent(role, "model.child.stop_fail", err.Error())
		return
	}
	sv.logModelChildEvent(role, "model.child.stopped", "")
}

// logModelChildEvent пишет событие жизненного цикла ребёнка роли в журнал.
func (sv *Service) logModelChildEvent(role, event, errMsg string) {
	if sv.Log == nil {
		return
	}
	fields := []journal.Field{{Key: "role", Value: role}}
	if errMsg != "" {
		fields = append(fields, journal.Field{Key: "error", Value: errMsg})
	}
	_ = sv.Log.Event("model", event, fields...)
}

// logModelDeleted пишет событие удаления модели в штатный журнал движка.
func (sv *Service) logModelDeleted(role string, removed []string) {
	if sv.Log == nil {
		return
	}
	fields := []journal.Field{
		{Key: "role", Value: role},
		{Key: "files", Value: strconv.Itoa(len(removed))},
	}
	_ = sv.Log.Event("model", "model.deleted", fields...)
}

// fillModelCardSizes дописывает размер файла в карточки статус-листа: менеджер
// видит имя файла и размер без полной сверки sha256 (T-13-03, шаг 2).
func (sv *Service) fillModelCardSizes(models []modelStatus) []modelStatus {
	for i := range models {
		dir := sv.modelDir(models[i].Role)
		if m, ok := readModelManifest(dir); ok {
			models[i].Size = m.Size
			continue
		}
		if m, ok := readLegacyManifest(dir); ok {
			models[i].Size = m.Size
		}
	}
	return models
}
