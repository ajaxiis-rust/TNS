package webapi

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Коды ошибок — единый контракт ошибок (T-08-02, шаг 4): HTTP-код плюс тело
// {"error":{"code":…,"message":…}}.
const (
	codeNotFound         = "not_found"
	codeMethodNotAllowed = "method_not_allowed"
	codeBadRequest       = "bad_request"
	codeConflict         = "conflict"
	codeInternal         = "internal"
)

// errorBody — тело ошибки по единому контракту.
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Fields  []errorField `json:"fields,omitempty"`
}

// errorField — поле формы и причина отказа (анкета рождения). UI подсвечивает
// поле и показывает причину рядом с ним.
type errorField struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

// writeJSON пишет JSON-ответ с Content-Type.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError пишет ошибку по единому контракту (T-08-02, шаг 4).
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

// writeFieldError пишет ошибку полей: сообщение плюс перечень field/reason,
// чтобы форма могла подсветить конкретные поля (анкета рождения).
func writeFieldError(w http.ResponseWriter, status int, code, message string, fields []errorField) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message, Fields: fields}})
}

// routeSpec — строка таблицы маршрутов: метод, путь и обработчик.
type routeSpec struct {
	method string
	path   string
	handle http.HandlerFunc
}

// routeSpecs — единственный источник маршрутов роутера. ROUTES.md и
// TestRouteTable сверяются с этим списком дословно (T-08-02, шаг 3): задача P7,
// добавляющая маршрут, правит только этот список, ROUTES.md и тест сверки.
func (sv *Service) routeSpecs() []routeSpec {
	specs := []routeSpec{
		{method: http.MethodGet, path: "/api/health", handle: handleHealth},
		{method: http.MethodGet, path: "/", handle: sv.serveIndex},
		{method: http.MethodGet, path: "/static/", handle: sv.staticServe},
		{method: http.MethodGet, path: "/ws", handle: sv.Hub.serveHTTP},
		{method: http.MethodGet, path: "/api/world", handle: sv.handleWorldReadonly},
		{method: http.MethodPut, path: "/api/world/tunables", handle: sv.handleWorldTunables},
		{method: http.MethodPost, path: "/api/turn", handle: sv.handleChatTurn},
		{method: http.MethodPost, path: finalePath, handle: sv.handleFinale},
		{method: http.MethodPost, path: chelnokPath, handle: sv.handleChelnok},
		{method: http.MethodGet, path: "/api/state", handle: sv.handleChatState},
		{method: http.MethodPost, path: "/api/scene/", handle: sv.handleChatSignal},
		{method: http.MethodGet, path: bookWindowPath, handle: sv.handleBookWindow},
		{method: http.MethodGet, path: bookClaimPath, handle: sv.handleBookClaim},
		{method: http.MethodPost, path: bookClaimApprovePath, handle: sv.handleBookClaimApprove},
		{method: http.MethodGet, path: bookDigestPath, handle: sv.handleBookDigest},
		{method: http.MethodGet, path: bookCutsPath, handle: sv.handleBookCuts},
		{method: http.MethodGet, path: bookExportPath, handle: sv.handleBookExport},
		{method: http.MethodPost, path: bookEditsPath, handle: sv.handleBookEdits},
		{method: http.MethodGet, path: bookTocPath, handle: sv.handleBookToc},
		{method: http.MethodGet, path: bookChapterPath, handle: sv.handleBookChapter},
		{method: http.MethodPost, path: bookSavePath, handle: sv.handleBookSave},
		{method: http.MethodPost, path: llmSelectPath, handle: sv.handleLLMSelect},
		{method: http.MethodGet, path: "/atlas.html", handle: sv.handleAtlasScreen},
		{method: http.MethodGet, path: "/history.html", handle: sv.handleHistoryScreen},
		{method: http.MethodGet, path: "/mcp.html", handle: sv.handleMcpScreen},
		{method: http.MethodGet, path: "/api/atlas/worlds", handle: sv.handleAtlasList},
		{method: http.MethodGet, path: "/api/atlas/worlds/map", handle: sv.handleMapViewport},
		{method: http.MethodGet, path: "/api/atlas/worlds/graph", handle: sv.handleRelationGraph},
		{method: http.MethodGet, path: "/api/atlas/birth", handle: handleAtlasBirthOptions},
		{method: http.MethodPost, path: "/api/atlas/worlds/birth", handle: sv.handleAtlasBirth},
		{method: http.MethodPost, path: "/api/atlas/worlds/active", handle: sv.handleAtlasSwitch},
		{method: http.MethodPost, path: "/api/atlas/worlds/replay", handle: sv.handleAtlasReplay},
		{method: http.MethodDelete, path: "/api/atlas/worlds/delete", handle: sv.handleAtlasDelete},
		{method: http.MethodPost, path: "/api/atlas/worlds/forge", handle: sv.handleAtlasForge},
		{method: http.MethodGet, path: "/api/mcp/dash", handle: sv.handleMcpDash},
		{method: http.MethodGet, path: "/api/mcp/sources", handle: sv.handleMcpSources},
		{method: http.MethodPost, path: "/api/mcp/import", handle: sv.handleMcpImport},
		{method: http.MethodPost, path: "/api/mcp/forge", handle: sv.handleMcpForge},
		{method: http.MethodPost, path: "/api/mcp/forge/stop", handle: sv.handleMcpForgeStop},
		{method: http.MethodPost, path: "/api/mcp/reforge", handle: sv.handleMcpReforge},
		{method: http.MethodDelete, path: "/api/mcp/source/", handle: sv.handleMcpSourceDelete},
		{method: http.MethodGet, path: "/api/mcp/rings", handle: sv.handleMcpRings},
		{method: http.MethodGet, path: "/api/mcp/coeffs", handle: sv.handleMcpCoeffsGet},
		{method: http.MethodPut, path: "/api/mcp/coeffs", handle: sv.handleMcpCoeffsPut},
		{method: http.MethodGet, path: "/api/mcp/lemmatizer", handle: sv.handleMcpLemmatizerGet},
		{method: http.MethodPut, path: "/api/mcp/lemmatizer", handle: sv.handleMcpLemmatizerPut},
		{method: http.MethodGet, path: "/settings.html", handle: sv.handleSettingsScreen},
		{method: http.MethodGet, path: "/wizard.html", handle: sv.handleWizardScreen},
		{method: http.MethodGet, path: "/api/settings", handle: sv.handleSettingsGet},
		{method: http.MethodPut, path: "/api/settings/bindings", handle: sv.handleSettingsBindings},
		{method: http.MethodPost, path: "/api/settings/bindings/forget", handle: sv.handleSettingsBindingForget},
		{method: http.MethodPut, path: "/api/settings/config", handle: sv.handleSettingsConfig},
		{method: http.MethodPut, path: "/api/settings/keys", handle: sv.handleSettingsKeys},
		{method: http.MethodPut, path: "/api/settings/channel", handle: sv.handleSettingsChannel},
		{method: http.MethodPost, path: "/api/settings/models/install", handle: sv.handleSettingsModelInstall},
		{method: http.MethodPost, path: "/api/settings/models/adopt", handle: sv.handleSettingsModelAdopt},
		{method: http.MethodGet, path: "/api/settings/models/status", handle: sv.handleSettingsModelStatus},
		{method: http.MethodPost, path: "/api/settings/models/rollback", handle: sv.handleSettingsModelRollback},
		{method: http.MethodDelete, path: "/api/settings/models/delete", handle: sv.handleSettingsModelDelete},
		{method: http.MethodGet, path: "/api/settings/llama/detect", handle: sv.handleLlamaDetectGet},
		{method: http.MethodPost, path: "/api/settings/llama/detect", handle: sv.handleLlamaDetectPost},
		{method: http.MethodPost, path: "/api/settings/llama/scan", handle: sv.handleLlamaScan},
		{method: http.MethodPost, path: "/api/settings/llama/install", handle: sv.handleLlamaInstall},
		{method: http.MethodGet, path: "/api/first-run", handle: sv.handleFirstRunGet},
		{method: http.MethodPut, path: "/api/first-run/step", handle: sv.handleFirstRunStep},
		{method: http.MethodGet, path: "/api/providers", handle: sv.handleProviders},
		{method: http.MethodGet, path: "/api/providers/routes", handle: sv.handleProviderRoutesGet},
		{method: http.MethodPut, path: "/api/providers/routes", handle: sv.handleProviderRoutesPut},
		{method: http.MethodGet, path: "/api/providers/models", handle: sv.handleProviderModels},
		{method: http.MethodPut, path: "/api/providers/model", handle: sv.handleProviderModelSave},
		{method: http.MethodGet, path: "/api/monitor", handle: sv.handleMonitor},
		{method: http.MethodGet, path: "/api/library", handle: sv.handleLibraryList},
		{method: http.MethodPost, path: "/api/library/import", handle: sv.handleLibraryImport},
		{method: http.MethodDelete, path: "/api/library/books/", handle: sv.handleLibraryDelete},
	}
	return append(specs, sv.e2eRoutes()...)
}

// routeLines — канонические строки "METHOD PATH" для сверки с ROUTES.md.
func (sv *Service) routeLines() []string {
	specs := sv.routeSpecs()
	out := make([]string, len(specs))
	for i, s := range specs {
		out[i] = s.method + " " + s.path
	}
	return out
}

// handleHealth — GET /api/health: живой JSON-ответ (T-08-02, шаг 7).
func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// router — диспетчер маршрутов: статика по путям экранов и JSON /api/...
// (T-08-02, шаг 5).
type router struct {
	routes []routeSpec
}

func (sv *Service) newRouter() *router {
	return &router{routes: sv.routeSpecs()}
}

// ServeHTTP находит маршрут по методу и пути: неверный метод — 405, неизвестный
// путь — 404, обе ошибки по единому контракту.
func (rt *router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pathMatched := false
	for _, spec := range rt.routes {
		if !pathMatch(spec.path, r.URL.Path) {
			continue
		}
		pathMatched = true
		if r.Method == spec.method {
			spec.handle(w, r)
			return
		}
	}
	if pathMatched {
		writeError(w, http.StatusMethodNotAllowed, codeMethodNotAllowed, "method not allowed")
		return
	}
	writeError(w, http.StatusNotFound, codeNotFound, "route not found")
}

// pathMatch — точное совпадение или префикс для каталога (путь длиннее "/" и
// оканчивается "/").
func pathMatch(pattern, path string) bool {
	if len(pattern) > 1 && strings.HasSuffix(pattern, "/") {
		return strings.HasPrefix(path, pattern)
	}
	return path == pattern
}
