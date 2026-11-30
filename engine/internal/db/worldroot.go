package db

import "path/filepath"

// WorldsRoot — корень рабочих данных мира (world_db/): оперативная и
// литературная базы живут в worlds/<slug>/, модели — в models/ (T-01-16).
// Базы языков — не рабочие данные, а поставка разработчика: замороженная
// база языка base.<lang>.db лежит в каталоге base/ рядом с бинарниками,
// только чтение, см. BaseRoot (T-10-02). Переменная параметризует корень,
// чтобы тесты рождения работали в t.TempDir().
var WorldsRoot = "world_db"

// WorldDBPath — путь к оперативной базе мира по корню миров и слагу:
// <root>/worlds/<slug>/<slug>.db (B-01.1). Пустой root — db.WorldsRoot.
func WorldDBPath(root, slug string) string {
	if root == "" {
		root = WorldsRoot
	}
	return filepath.Join(root, "worlds", slug, slug+".db")
}
