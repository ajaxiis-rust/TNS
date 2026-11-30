package langpack

import (
	"fmt"
	"path/filepath"
	"sort"
)

// Pin пересчитывает sha256-пины файлов манифеста пакета (D-124): суммы
// считаются через Manifest и JSON-библиотеку, не по тексту файла.
// names пуст — все файлы манифеста; check — только сверка без записи.
// Возвращает имена, чьи пины обновлены (в режиме check — не совпали).
func Pin(packDir string, names []string, check bool) ([]string, error) {
	manifestPath := filepath.Join(packDir, "manifest.json")
	m, err := LoadManifest(manifestPath)
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		names = make([]string, 0, len(m.Files))
		for name := range m.Files {
			names = append(names, name)
		}
		sort.Strings(names)
	}

	sums := make(map[string]string, len(names))
	for _, name := range names {
		if _, ok := m.Files[name]; !ok {
			return nil, fmt.Errorf("langpack: pin: %s нет в manifest.json", name)
		}
		sum, err := sha256File(filepath.Join(packDir, filepath.FromSlash(name)))
		if err != nil {
			return nil, fmt.Errorf("langpack: pin: %s: %w", name, err)
		}
		sums[name] = sum
	}

	var changed []string
	for _, name := range names {
		if m.Files[name] == sums[name] {
			continue
		}
		changed = append(changed, name)
		if !check {
			m.Files[name] = sums[name]
		}
	}
	if check || len(changed) == 0 {
		return changed, nil
	}
	if err := writeManifest(manifestPath, m); err != nil {
		return nil, err
	}
	return changed, nil
}
