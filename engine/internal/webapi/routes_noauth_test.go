package webapi

import (
	"strings"
	"testing"
)

// TestNoAuth — аутентификации и скрытой админ-зоны нет: в таблице маршрутов нет
// входа, выхода и админки, а роутер не вызывает проверок доступа (D-069).
func TestNoAuth(t *testing.T) {
	for _, s := range routeSpecs(NewHub()) {
		if strings.Contains(s.path, "login") || strings.Contains(s.path, "logout") ||
			strings.Contains(s.path, "/admin") || strings.Contains(s.path, "/auth") {
			t.Fatalf("route %s %s implies auth/admin zone", s.method, s.path)
		}
	}
}
