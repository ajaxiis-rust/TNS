// bookcast.go — чтение карты книги для внешних потребителей (D-032). Карта
// собирается записью build.go; здесь — один SQL по book_character и
// book_character_role, чтобы схема карты жила в одном пакете.
package cast

import "tns65/internal/db"

// CastEntry — герой карты книги для полки и карточек: имя, описание
// (свободный текст, при пустом — внешность) и канонические роли по отрезкам.
type CastEntry struct {
	Name        string
	Description string
	Roles       []string
}

// BookCast читает карту книги: герои в порядке id, роли по отрезкам без
// повторов. Ошибка чтения — пустая карта: полка показывает прочитанное, а не
// ломается. Нет хэндла или книги — пустая карта.
func BookCast(lit *db.Handle, bookID int64) []CastEntry {
	if lit == nil || bookID <= 0 {
		return nil
	}
	rows, err := lit.Query(
		`SELECT c.id, c.name, c.description, c.appearance, COALESCE(r.role, '')
		 FROM book_character c
		 LEFT JOIN book_character_role r ON r.character_id = c.id
		 WHERE c.book_id = ?
		 ORDER BY c.id, r.from_chunk, r.id`, bookID)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var out []CastEntry
	idx := map[int64]int{}
	for rows.Next() {
		var id int64
		var name, desc, appearance, role string
		if err := rows.Scan(&id, &name, &desc, &appearance, &role); err != nil {
			continue
		}
		i, ok := idx[id]
		if !ok {
			i = len(out)
			idx[id] = i
			d := desc
			if d == "" {
				d = appearance
			}
			out = append(out, CastEntry{Name: name, Description: d, Roles: []string{}})
		}
		if role != "" {
			out[i].Roles = append(out[i].Roles, role)
		}
	}
	_ = rows.Err() // ошибка чтения гасится: карта отдаёт прочитанное.
	for i := range out {
		out[i].Roles = dedupeRoles(out[i].Roles)
	}
	return out
}

// dedupeRoles убирает повторы ролей, сохраняя порядок первого вхождения.
func dedupeRoles(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if _, dup := seen[s]; dup {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
