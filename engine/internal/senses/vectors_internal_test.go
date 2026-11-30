package senses

// vectors_internal_test — тесты неэкспортируемых сборки окна и эвристики имён
// (D-162, D-167): окно берётся из токенов, а не из исходной строки.

import "testing"

// TestWindowTextFromTokens — окно собирается из форм токенов абзаца в тех же
// координатах, что триггерное окно: чужие абзацы и повторные разборы омонима в
// окно не попадают, пустая форма заменяется леммой.
func TestWindowTextFromTokens(t *testing.T) {
	tokens := []Token{
		{Form: "замок", Lemma: "замок", POS: "NOUN", Line: 1, Index: 0},
		{Form: "замок", Lemma: "замок", POS: "VERB", Line: 1, Index: 0},
		{Form: "ров", Lemma: "ров", POS: "NOUN", Line: 1, Index: 1},
		{Form: "—", Lemma: "—", POS: "PUNCT", Line: 1, Index: 2},
		{Form: "решётка", Lemma: "решётка", POS: "NOUN", Line: 1, Index: 3},
		{Form: "", Lemma: "стена", POS: "NOUN", Line: 1, Index: 4},
		{Form: "рыцарь", Lemma: "рыцарь", POS: "NOUN", Line: 2, Index: 0},
	}
	if got, want := windowText(tokens, 0), "ров — решётка стена"; got != want {
		t.Fatalf("окно %q, ожидалось %q", got, want)
	}

	// Позиция вне среза — окно не собралось.
	if got := windowText(tokens, len(tokens)); got != "" {
		t.Fatalf("окно за срезом %q, ожидалась пустая строка", got)
	}
}

// TestHasProperNoun — имена собственные (D-167): двоеточие, тире и открывающая
// кавычка начинают предложение и не делают слово с заглавной буквы именем;
// запятая — не начинают.
func TestHasProperNoun(t *testing.T) {
	cases := []struct {
		text string
		want bool
	}{
		{"замок стоит у реки", false},
		{"Столица спит", false},
		{"дворец: Столица спит", false},
		{"дворец — Столица спит", false},
		{"он сказал: «Столица», и все уснули", false},
		{"дворец, Столица спит", true},
		{"он видел «Москва» вдали", true},
	}
	for _, c := range cases {
		if got := hasProperNoun(c.text); got != c.want {
			t.Errorf("hasProperNoun(%q) = %v, ожидалось %v", c.text, got, c.want)
		}
	}
}
