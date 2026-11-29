package webapi

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// seedResolveWorld кладёт оперативную базу и метку готовности мира alpha по
// раскладке worlds/<slug>/<slug>.db и подменяет worldDBPath на неё.
func seedResolveWorld(t *testing.T, state string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "worlds", "alpha")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "alpha.db"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if state != "" {
		if err := os.WriteFile(filepath.Join(dir, "state"), []byte(state+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old := testSvc.WorldDB
	testSvc.WorldDB = func(slug string) string {
		return filepath.Join(root, "worlds", slug, slug+".db")
	}
	t.Cleanup(func() { testSvc.WorldDB = old })
	return root
}

// TestResolveWorldOneCriterion — мир существует только при одной раскладке:
// оперативная база на месте и метка рождения state=ready.
func TestResolveWorldOneCriterion(t *testing.T) {
	seedResolveWorld(t, "ready")
	if !testSvc.resolveWorld("alpha") {
		t.Fatal("resolveWorld(alpha) = false, want true для готового мира")
	}

	dir := filepath.Dir(testSvc.WorldDB("alpha"))
	if err := os.WriteFile(filepath.Join(dir, "state"), []byte("birthing\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if testSvc.resolveWorld("alpha") {
		t.Fatal("resolveWorld(alpha) = true для мира без state=ready")
	}

	if err := os.Remove(filepath.Join(dir, "state")); err != nil {
		t.Fatal(err)
	}
	if testSvc.resolveWorld("alpha") {
		t.Fatal("resolveWorld(alpha) = true без метки рождения")
	}

	if err := os.Remove(testSvc.WorldDB("alpha")); err != nil {
		t.Fatal(err)
	}
	if testSvc.resolveWorld("alpha") {
		t.Fatal("resolveWorld(alpha) = true без оперативной базы")
	}

	for _, bad := range []string{"", "   ", "..", "../alpha", "a/b"} {
		if testSvc.resolveWorld(bad) {
			t.Fatalf("resolveWorld(%q) = true, want false", bad)
		}
	}
}

// TestResolveWorldHandlersAgree — чат, MCP и атлас дают на один слаг один ответ:
// готовый мир принимают все три, несуществующий — отвергают все три.
func TestResolveWorldHandlersAgree(t *testing.T) {
	path := seedChatWorld(t)
	root := filepath.Dir(filepath.Dir(filepath.Dir(path)))
	oldRoot := testSvc.MCPRoot
	testSvc.MCPRoot = root
	t.Cleanup(func() { testSvc.MCPRoot = oldRoot })

	h := newTestHandler(Config{})

	if rr := chatRequest(t, testSvc.handleChatState, http.MethodGet, "/api/state?world=alpha", ""); rr.Code != http.StatusOK {
		t.Fatalf("чат: GET /api/state alpha = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	if rr := mcpRequest(t, testSvc.handleMcpSources, http.MethodGet, "/api/mcp/sources?world=alpha", nil, ""); rr.Code != http.StatusOK {
		t.Fatalf("MCP: GET /api/mcp/sources alpha = %d, want 200; body=%s", rr.Code, rr.Body.String())
	}
	if rr := atlasRequest(t, h, http.MethodPost, atlasActivePath, `{"world":"alpha"}`); rr.Code != http.StatusOK {
		t.Fatalf("атлас: POST %s alpha = %d, want 200; body=%s", atlasActivePath, rr.Code, rr.Body.String())
	}

	if rr := chatRequest(t, testSvc.handleChatState, http.MethodGet, "/api/state?world=nope", ""); rr.Code == http.StatusOK {
		t.Fatal("чат принял несуществующий мир")
	}
	if rr := mcpRequest(t, testSvc.handleMcpSources, http.MethodGet, "/api/mcp/sources?world=nope", nil, ""); rr.Code == http.StatusOK {
		t.Fatal("MCP принял несуществующий мир")
	}
	if rr := atlasRequest(t, h, http.MethodPost, atlasActivePath, `{"world":"nope"}`); rr.Code == http.StatusOK {
		t.Fatal("атлас принял несуществующий мир")
	}
}
