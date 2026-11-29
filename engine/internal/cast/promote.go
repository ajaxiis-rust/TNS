// Промоушен героев книги в мир (P12 §5.9 п.7, T-12-25): топ подтверждённых
// попадает в characters мира-фанфика, протагониста выделяет частотность
// упоминаний. Описание героя подставляется в пустую карточку по имени (LT-06.2).
package cast

import (
	"errors"
	"strings"

	"tns65/internal/db"
)

// StatusConfirmed — герой подтверждён (P12 §5.9 п.7): прошёл порог упоминаний
// или пришёл готовым списком имён; кандидат по умолчанию — StatusCandidate.
const StatusConfirmed = "confirmed"

// defaultPromoteLimit — потолок промоушена: топ-16 подтверждённых в мир-фанфик
// (P12 §5.9 п.7). Пачка остаётся 96 карточек, именные герои — отдельный слой.
const defaultPromoteLimit = 16

// PromoteTopConfirmed возвращает топ-n подтверждённых героев книги по частоте
// упоминаний; ничьи решаются confidence и id — результат детерминирован. n <= 0
// — дефолт defaultPromoteLimit.
func PromoteTopConfirmed(lit *db.Handle, bookID int64, n int) ([]BookCharacter, error) {
	if lit == nil {
		return nil, errors.New("cast: нет хэндла литературной базы")
	}
	if bookID <= 0 {
		return nil, errors.New("cast: промоушен без книги")
	}
	if n <= 0 {
		n = defaultPromoteLimit
	}

	rows, err := lit.Query(
		`SELECT id, book_id, name, aliases, forms, appearance, description, traits, confidence, first_chunk, last_chunk, mentions, status, created_at
		 FROM book_character WHERE book_id = ? AND status = ? ORDER BY mentions DESC, confidence DESC, id ASC LIMIT ?`,
		bookID, StatusConfirmed, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []BookCharacter
	for rows.Next() {
		var c BookCharacter
		if err := rows.Scan(&c.ID, &c.BookID, &c.Name, &c.Aliases, &c.Forms, &c.Appearance, &c.Description,
			&c.Traits, &c.Confidence, &c.FirstChunk, &c.LastChunk, &c.Mentions, &c.Status, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// DescriptionByName возвращает описание героя по имени в книге bookID
// (LT-06.2, T-12-25): описание, при пустом — внешность. Сверка регистронезависима
// и в Go (SQLite lower() не знает кириллицы). Запрос узкий: чужие книги не
// читаются (D-034). bookID <= 0 — книга-источник не привязана, поиск идёт по
// всей библиотеке (старое поведение миров без source_book_id). Героя нет или имя
// пустое — ("", false, nil); сбой чтения — ("", false, err), чтобы он не выглядел
// как «героя нет» (D-034). Подстановка декоративная: ошибку решает вызывающий,
// ход из-за неё не валится.
func DescriptionByName(lit *db.Handle, bookID int64, name string) (string, bool, error) {
	if lit == nil || name == "" {
		return "", false, nil
	}
	want := strings.ToLower(strings.TrimSpace(name))
	query := `SELECT name, description, appearance FROM book_character`
	var args []any
	if bookID > 0 {
		query += ` WHERE book_id = ?`
		args = []any{bookID}
	}
	query += ` ORDER BY id`
	rows, err := lit.Query(query, args...)
	if err != nil {
		return "", false, err
	}
	defer rows.Close()
	for rows.Next() {
		var n, desc, appearance string
		if err := rows.Scan(&n, &desc, &appearance); err != nil {
			return "", false, err
		}
		if strings.ToLower(strings.TrimSpace(n)) != want {
			continue
		}
		if desc != "" {
			return desc, true, nil
		}
		return appearance, appearance != "", nil
	}
	if err := rows.Err(); err != nil {
		return "", false, err
	}
	return "", false, nil
}

// DescriptionText возвращает текстовое описание героя для карточки: свободное
// описание, при пустом — внешность.
func (c BookCharacter) DescriptionText() string {
	if c.Description != "" {
		return c.Description
	}
	return c.Appearance
}
