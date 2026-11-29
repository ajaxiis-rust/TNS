package webapi

import (
	"os"
	"path/filepath"
	"strings"
)

// resolveWorld — один ответ на вопрос «есть ли готовый мир с таким слагом» для
// всех хэндлеров (чат, MCP, атлас). Критерий один: оперативная база мира по
// worldDBPath лежит на месте, а рядом стоит метка рождения state=ready. Папка
// без базы, база без метки и битый слаг миром не считаются.
func (sv *Service) resolveWorld(slug string) bool {
	slug = strings.TrimSpace(slug)
	if slug == "" || slug == "." || slug == ".." || strings.ContainsAny(slug, `/\`) || slug != filepath.Base(slug) {
		return false
	}
	dbPath := sv.WorldDB(slug)
	if fi, err := os.Stat(dbPath); err != nil || fi.IsDir() {
		return false
	}
	state, err := os.ReadFile(filepath.Join(filepath.Dir(dbPath), "state"))
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(state)) == "ready"
}
