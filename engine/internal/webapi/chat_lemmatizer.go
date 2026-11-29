package webapi

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// instanceRoot повторяет резолв цензора: каталог с go.mod, а в развёрнутой папке
// без go.mod — рабочий каталог, рядом с которым лежат base/, packs/, state/.
func instanceRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// chatPackLemmatizerBinary читает manifest.json пакета lang и возвращает путь
// бинарника лемматизатора; пусто — пакета или записи нет.
func chatPackLemmatizerBinary(root, lang string) string {
	packDir := filepath.Join(root, "packs", lang)
	raw, err := os.ReadFile(filepath.Join(packDir, "manifest.json"))
	if err != nil {
		return ""
	}
	var m struct {
		Lemmatizer struct {
			Binary string `json:"binary"`
		} `json:"lemmatizer"`
	}
	if err := json.Unmarshal(raw, &m); err != nil || m.Lemmatizer.Binary == "" {
		return ""
	}
	name := m.Lemmatizer.Binary
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(packDir, filepath.FromSlash(name))
}
