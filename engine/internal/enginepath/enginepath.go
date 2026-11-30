// Package enginepath находит корень движка — ближайший каталог с go.mod на
// пути вверх от заданного. Один подъём на процесс (D-181): копии цикла в
// цензоре, разборе, маршрутизаторе, конвейере, мастерской, веб-API и
// лемматизаторе ходят сюда.
package enginepath

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Корень от рабочего каталога не меняется за процесс: обход каталогов
// выполняется один раз.
var (
	rootOnce sync.Once
	root     string
	rootErr  error
)

// Root возвращает корень движка — ближайший каталог с go.mod на пути вверх от
// рабочего каталога. Ошибка — go.mod не найден (развёрнутая поставка) или
// рабочий каталог недоступен: довод в этом случае выбирает вызывающий.
func Root() (string, error) {
	rootOnce.Do(func() {
		dir, err := os.Getwd()
		if err != nil {
			rootErr = fmt.Errorf("enginepath: рабочий каталог: %w", err)
			return
		}
		root, rootErr = RootFrom(dir)
	})
	return root, rootErr
}

// RootFrom поднимается от каталога dir к родителям до каталога с go.mod без
// кэша — для фолбэка от каталога бинарника и для тестов.
func RootFrom(dir string) (string, error) {
	start := dir
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("enginepath: go.mod не найден от %s", start)
		}
		dir = parent
	}
}
