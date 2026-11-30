package webapi

import (
	"encoding/json"
	"os"
	"path/filepath"
)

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
