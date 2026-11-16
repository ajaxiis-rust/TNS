package namepool_test

import (
	"testing"

	"tns65/internal/namepool"
)

// TestNameCulture — культура имени (МК-5): словарь частых имён и форма фамилии;
// нераспознанное имя — пусто.
func TestNameCulture(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"Иван", namepool.CultureRU},
		{"  петров ", namepool.CultureRU},
		{"Дмитрий", namepool.CultureRU},
		{"Волков", namepool.CultureRU},
		{"Джон", namepool.CultureEN},
		{"Джонсон", namepool.CultureEN},
		{"Пьер", namepool.CultureFR},
		{"Гюго", namepool.CultureFR},
		{"Ханс", namepool.CultureDE},
		{"Хуан", namepool.CultureES},
		{"Марко", namepool.CultureIT},
		{"Чжан", namepool.CultureZH},
		{"Танака", namepool.CultureJP},
		{"Абракадабр", ""},
		{"", ""},
	}
	for _, c := range cases {
		if got := namepool.NameCulture(c.name); got != c.want {
			t.Errorf("NameCulture(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}

// TestWorldCulture — культура мира по описанию (МК-5): страна раньше прочих
// задаёт культуру, страна не указана — пусто.
func TestWorldCulture(t *testing.T) {
	cases := []struct {
		title, description, synopsis string
		want                         string
	}{
		{"Мир", "Древняя Русь накануне нашествия", "", namepool.CultureRU},
		{"Пепел", "Действие идёт в Париже", "", namepool.CultureFR},
		{"Новый свет", "", "Америка 1920-х", namepool.CultureUS},
		{"Туман", "Шотландия, замок на скале", "", namepool.CultureEN},
		{"Император", "Китай эпохи Цин", "", namepool.CultureZH},
		{"Сёгун", "Япония, эпоха Эдо", "", namepool.CultureJP},
		{"Мир", "Америка и Русь столкнулись", "", namepool.CultureUS},
		{"Безымянный", "просто мир без стран", "", ""},
		{"", "", "", ""},
	}
	for _, c := range cases {
		if got := namepool.WorldCulture(c.title, c.description, c.synopsis); got != c.want {
			t.Errorf("WorldCulture(%q, %q, %q) = %q, want %q", c.title, c.description, c.synopsis, got, c.want)
		}
	}
}
