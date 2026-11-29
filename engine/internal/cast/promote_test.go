package cast_test

import (
	"fmt"
	"testing"

	"tns65/internal/cast"
)

// TestPromoteTopConfirmed — «Проверка» T-12-25 (промоушен): топ-16 подтверждённых
// героев по частоте упоминаний; кандидаты и сверхлимитные не попадают.
func TestPromoteTopConfirmed(t *testing.T) {
	lit := newLit(t)
	defer lit.Close()
	bookID := insertBook(t, lit, "Гарри Поттер и философский камень")

	insert := func(name string, mentions int64, status string) {
		t.Helper()
		if _, err := cast.InsertCharacter(lit, cast.BookCharacter{
			BookID:   bookID,
			Name:     name,
			Mentions: mentions,
			Status:   status,
		}); err != nil {
			t.Fatalf("InsertCharacter(%s): %v", name, err)
		}
	}
	for i := 1; i <= 20; i++ {
		insert(fmt.Sprintf("Герой %02d", i), int64(i), cast.StatusConfirmed)
	}
	// Кандидат с большим числом упоминаний в промоушен не попадает.
	insert("Случайный кандидат", 1000, cast.StatusCandidate)

	top, err := cast.PromoteTopConfirmed(lit, bookID, 16)
	if err != nil {
		t.Fatalf("PromoteTopConfirmed: %v", err)
	}
	if len(top) != 16 {
		t.Fatalf("промоушен = %d героев, want 16", len(top))
	}
	if top[0].Name != "Герой 20" {
		t.Errorf("первый = %q, want «Герой 20» (чаще всех упоминается)", top[0].Name)
	}
	if top[15].Name != "Герой 05" {
		t.Errorf("последний = %q, want «Герой 05»", top[15].Name)
	}
	for _, c := range top {
		if c.Status != cast.StatusConfirmed {
			t.Errorf("в промоушен попал не подтверждённый: %+v", c)
		}
	}

	// Дефолтный потолок: n<=0 даёт те же 16.
	topDefault, err := cast.PromoteTopConfirmed(lit, bookID, 0)
	if err != nil {
		t.Fatalf("PromoteTopConfirmed(0): %v", err)
	}
	if len(topDefault) != 16 {
		t.Errorf("дефолтный промоушен = %d героев, want 16", len(topDefault))
	}
}

// TestPromoteTopConfirmedEmpty — подтверждённых нет: пустой результат без ошибки
// (ковка без карты не ломает открытие мира).
func TestPromoteTopConfirmedEmpty(t *testing.T) {
	lit := newLit(t)
	defer lit.Close()
	bookID := insertBook(t, lit, "Гарри Поттер и философский камень")

	top, err := cast.PromoteTopConfirmed(lit, bookID, 16)
	if err != nil {
		t.Fatalf("PromoteTopConfirmed(пусто): %v", err)
	}
	if len(top) != 0 {
		t.Errorf("промоушен без подтверждённых = %d героев, want 0", len(top))
	}
}

// TestDescriptionByName — «Проверка» T-12-25 (пустая карточка): описание героя
// по имени, регистронезависимо, кириллица; описание при пустом — внешность.
func TestDescriptionByName(t *testing.T) {
	lit := newLit(t)
	defer lit.Close()
	bookID := insertBook(t, lit, "Гарри Поттер и философский камень")

	if _, err := cast.InsertCharacter(lit, cast.BookCharacter{
		BookID:      bookID,
		Name:        "Снейп",
		Description: "мастер зелий",
		Status:      cast.StatusConfirmed,
	}); err != nil {
		t.Fatalf("InsertCharacter(Снейп): %v", err)
	}
	if _, err := cast.InsertCharacter(lit, cast.BookCharacter{
		BookID:     bookID,
		Name:       "Дамблдор",
		Appearance: "седой старик",
		Status:     cast.StatusConfirmed,
	}); err != nil {
		t.Fatalf("InsertCharacter(Дамблдор): %v", err)
	}

	if d, ok, err := cast.DescriptionByName(lit, bookID, "снейп"); err != nil || !ok || d != "мастер зелий" {
		t.Errorf("DescriptionByName(снейп) = (%q, %v, %v), want («мастер зелий», true, nil)", d, ok, err)
	}
	if d, ok, err := cast.DescriptionByName(lit, bookID, "Снейп"); err != nil || !ok || d != "мастер зелий" {
		t.Errorf("DescriptionByName(Снейп) = (%q, %v, %v), want («мастер зелий», true, nil)", d, ok, err)
	}
	if d, ok, err := cast.DescriptionByName(lit, bookID, "Дамблдор"); err != nil || !ok || d != "седой старик" {
		t.Errorf("DescriptionByName(Дамблдор) = (%q, %v, %v), want («седой старик», true, nil)", d, ok, err)
	}
	if _, ok, err := cast.DescriptionByName(lit, bookID, "Гарри"); err != nil || ok {
		t.Errorf("DescriptionByName(Гарри) = (_, %v, %v), want (false, nil): героя нет", ok, err)
	}
}

// TestDescriptionByNameBookScope — «Проверка» T-24-04 (D-034): справка ищет
// героя только в книге bookID и не читает чужие книги.
func TestDescriptionByNameBookScope(t *testing.T) {
	lit := newLit(t)
	defer lit.Close()
	bookA := insertBook(t, lit, "Книга А")
	bookB := insertBook(t, lit, "Книга Б")

	for _, c := range []cast.BookCharacter{
		{BookID: bookA, Name: "Снейп", Description: "мастер зелий", Status: cast.StatusConfirmed},
		{BookID: bookB, Name: "Снейп", Description: "директор школы", Status: cast.StatusConfirmed},
		{BookID: bookA, Name: "Дамблдор", Description: "седой старик", Status: cast.StatusConfirmed},
	} {
		if _, err := cast.InsertCharacter(lit, c); err != nil {
			t.Fatalf("InsertCharacter(%s/%d): %v", c.Name, c.BookID, err)
		}
	}

	if d, ok, err := cast.DescriptionByName(lit, bookA, "снейп"); err != nil || !ok || d != "мастер зелий" {
		t.Errorf("справка книги А = (%q, %v, %v), want («мастер зелий», true, nil)", d, ok, err)
	}
	if d, ok, err := cast.DescriptionByName(lit, bookB, "Снейп"); err != nil || !ok || d != "директор школы" {
		t.Errorf("справка книги Б = (%q, %v, %v), want («директор школы», true, nil)", d, ok, err)
	}
	// Герой есть только в книге А — справка книги Б его не находит.
	if d, ok, err := cast.DescriptionByName(lit, bookB, "Дамблдор"); err != nil || ok {
		t.Errorf("справка книги Б = (%q, %v, %v), want (false, nil): чужого героя нет", d, ok, err)
	}
}

// TestDescriptionByNameReadError — «Проверка» T-24-04 (D-034): сбой чтения
// литературной базы возвращается ошибкой, а не выглядит как «героя нет».
func TestDescriptionByNameReadError(t *testing.T) {
	lit := newLit(t)
	bookID := insertBook(t, lit, "Книга А")
	if err := lit.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if d, ok, err := cast.DescriptionByName(lit, bookID, "Снейп"); err == nil || ok || d != "" {
		t.Fatalf("сбой чтения = (%q, %v, %v), want («», false, err)", d, ok, err)
	}
}

// TestPromoteKeepsForms — «Проверка» T-24-04 (D-035): промоушен читает
// словоформы героя из базы, а не приходит с пустым Forms.
func TestPromoteKeepsForms(t *testing.T) {
	lit := newLit(t)
	defer lit.Close()
	bookID := insertBook(t, lit, "Гарри Поттер и философский камень")

	if _, err := cast.InsertCharacter(lit, cast.BookCharacter{
		BookID:   bookID,
		Name:     "Снейп",
		Forms:    `["Снейп","Снейпа"]`,
		Mentions: 5,
		Status:   cast.StatusConfirmed,
	}); err != nil {
		t.Fatalf("InsertCharacter(Снейп): %v", err)
	}

	top, err := cast.PromoteTopConfirmed(lit, bookID, 16)
	if err != nil {
		t.Fatalf("PromoteTopConfirmed: %v", err)
	}
	if len(top) != 1 {
		t.Fatalf("промоушен = %d героев, want 1", len(top))
	}
	if top[0].Forms != `["Снейп","Снейпа"]` {
		t.Errorf("Forms промоушена = %q, want «[\"Снейп\",\"Снейпа\"]»", top[0].Forms)
	}
}
