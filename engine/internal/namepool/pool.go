// Package namepool — общий пул имён героев книг (МК-5, T-22-06): имена всех
// книг литературной базы собираются в pool_names, культура имени узнаётся по
// словарю и форме, а мир без книги-источника берёт имя лица из пула по культуре
// мира, предпочитая героев с полным описанием.
package namepool

import (
	"errors"
	"strings"
	"time"

	"tns65/internal/db"
)

// Вес частей описания в рейтинге: описание главнее внешности. Пустое описание
// даёт рейтинг 0 — герой с одной внешностью в выборку не попадает.
const (
	descWeightDescription = 2
	descWeightAppearance  = 1
)

// DescRating — рейтинг описания героя (МК-5): длина описания с весом 2 плюс
// длина внешности с весом 1; пустое описание — 0.
func DescRating(description, appearance string) int {
	desc := len([]rune(strings.TrimSpace(description)))
	if desc == 0 {
		return 0
	}
	return descWeightDescription*desc + descWeightAppearance*len([]rune(strings.TrimSpace(appearance)))
}

// pooledCharacter — строка героя книги, которая переносится в пул имён.
type pooledCharacter struct {
	id          int64
	bookID      int64
	name        string
	description string
	appearance  string
}

// Fill собирает всех героев книг литературной базы в pool_names (МК-5):
// строка на персонажа, повторный запуск обновляет её по character_id и не
// дублирует. Возвращает число записанных имён; хэндл обязан быть писателем forge.
func Fill(lit *db.Handle) (int, error) {
	if lit == nil {
		return 0, errors.New("namepool: нет хэндла литературной базы")
	}
	rows, err := lit.Query(`SELECT id, book_id, name, description, appearance FROM book_character ORDER BY id`)
	if err != nil {
		return 0, err
	}
	var chars []pooledCharacter
	for rows.Next() {
		var c pooledCharacter
		if err := rows.Scan(&c.id, &c.bookID, &c.name, &c.description, &c.appearance); err != nil {
			_ = rows.Close()
			return 0, err
		}
		chars = append(chars, c)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	filled := 0
	err = lit.Tx(db.WriterForge, func(tx *db.Tx) error {
		for _, c := range chars {
			name := strings.TrimSpace(c.name)
			if name == "" {
				continue
			}
			if _, err := tx.Exec("pool_names",
				`INSERT INTO pool_names (name, character_id, book_id, culture, desc_rating, created_at)
				 VALUES (?, ?, ?, ?, ?, ?)
				 ON CONFLICT (character_id) DO UPDATE SET
				     name = excluded.name,
				     book_id = excluded.book_id,
				     culture = excluded.culture,
				     desc_rating = excluded.desc_rating`,
				name, c.id, c.bookID, NameCulture(name), DescRating(c.description, c.appearance), now); err != nil {
				return err
			}
			filled++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return filled, nil
}
