package webapi

import (
	"net/http"
	"testing"
)

// testSvc — сервис тестов пакета: один на процесс, как прежние глобусы.
// Создаётся TestMain; тесты подменяют поля вместо глобальных переменных.
var testSvc *Service

// newTestService возвращает сервис тестов для подмен полей.
func newTestService(t *testing.T) *Service {
	t.Helper()
	return testSvc
}

// newTestHandler собирает обработчик над сервисом тестов. Восстановление
// активного мира повторяется здесь, как при сборке сервера в проде.
func newTestHandler(cfg Config) http.Handler {
	testSvc.restoreActiveWorld()
	return testSvc.httpHandler(cfg)
}
