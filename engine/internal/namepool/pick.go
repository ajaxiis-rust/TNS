package namepool

import (
	"strings"

	"tns65/internal/db"
)

// Pick выбирает имя лица из общего пула имён книг (МК-5): герои нужной культуры
// по рейтингу описания (полное описание раньше краткого), занятые имена и герои
// без описания пропускаются. Пустая культура мира — отбор без культуры. Пул
// исчерпан — ok=false без ошибки: имя остаётся назначаться позже.
func Pick(lit *db.Handle, worldCulture string, taken map[string]bool) (string, int64, bool) {
	if lit == nil {
		return "", 0, false
	}
	rows, err := lit.Query(
		`SELECT name, character_id, culture FROM pool_names WHERE desc_rating > 0 ORDER BY desc_rating DESC, id ASC`)
	if err != nil {
		return "", 0, false
	}
	defer func() { _ = rows.Close() }()

	want := cultureGroup(worldCulture)
	for rows.Next() {
		var name, culture string
		var characterID int64
		if err := rows.Scan(&name, &characterID, &culture); err != nil {
			return "", 0, false
		}
		name = strings.TrimSpace(name)
		if name == "" || taken[name] {
			continue
		}
		if want != "" && cultureGroup(culture) != want {
			continue
		}
		return name, characterID, true
	}
	return "", 0, false
}

// cultureGroup сводит культуру к группе имён: США и Британия дают английские
// имена, поэтому us и en взаимозаменяемы.
func cultureGroup(culture string) string {
	c := strings.ToLower(strings.TrimSpace(culture))
	if c == CultureUS {
		return CultureEN
	}
	return c
}
