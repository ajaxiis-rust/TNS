package deepread

// window.go — текст окна упоминания персонажа (W-25.1, T-14-14): окно — абзацы
// чанка с упоминанием героя, а не весь чанк. Пока окном был чанк, у всех героев
// одного чанка выходил один вектор (косинус 1.0) и слияние алиасов склеивало
// чужие имена.

import "strings"

const (
	// defaultWindowChars — deepread.window_chars по умолчанию: длина окна в рунах.
	defaultWindowChars = 600
	// defaultWindowParagraphs — deepread.window_paragraphs по умолчанию.
	defaultWindowParagraphs = 2
	// minWindowWordRunes — слова имени короче трёх рун не ищутся: короткое
	// слово ловит служебную лексику и даёт ложные окна.
	minWindowWordRunes = 3
)

// windowText возвращает текст окна упоминания героя в чанке: не более
// window_paragraphs подряд идущих абзацев начиная с первого абзаца, где лемма
// или форма токена совпала со словом имени либо словоформы скана; текст
// обрезается по window_chars рунам на границе пробела. Пустая строка — абзаца с
// упоминанием нет, окно остаётся без собственного текста.
func windowText(chunk SalienceChunk, cand CharacterCandidate, cfg CharacterConfig) string {
	words := characterWords(cand)
	if len(words) == 0 {
		return ""
	}

	paragraphs := strings.Split(chunk.Text, "\n")
	mention := -1
	for _, lemma := range chunk.Lemmas {
		// Lemma.Line — номер абзаца в тексте чанка, нумерация с единицы.
		if lemma.Line <= 0 || lemma.Line > len(paragraphs) {
			continue
		}
		if !lemmaMentions(lemma, words) {
			continue
		}
		if mention < 0 || lemma.Line-1 < mention {
			mention = lemma.Line - 1
		}
	}
	if mention < 0 {
		return ""
	}

	chars, count := windowLimits(cfg)
	end := mention + count
	if end > len(paragraphs) {
		end = len(paragraphs)
	}
	parts := make([]string, 0, end-mention)
	for _, paragraph := range paragraphs[mention:end] {
		if text := strings.TrimSpace(paragraph); text != "" {
			parts = append(parts, text)
		}
	}
	return cutWindow(strings.Join(parts, "\n"), chars)
}

// characterWords — слова имени и словоформ скана героя в нижнем регистре; слова
// короче трёх рун пропускаются. Алиасы строки карты (результат слияния разбора)
// сюда не входят (T-14-19): прошлый прогон не расширяет окно героя.
func characterWords(cand CharacterCandidate) map[string]struct{} {
	out := make(map[string]struct{}, len(cand.Forms)+1)
	add := func(raw string) {
		for _, word := range strings.Fields(strings.ToLower(raw)) {
			if len([]rune(word)) < minWindowWordRunes {
				continue
			}
			out[word] = struct{}{}
		}
	}
	add(cand.Name)
	for _, form := range cand.Forms {
		add(form)
	}
	return out
}

// lemmaMentions сообщает, совпала ли лемма или форма токена со словом имени.
func lemmaMentions(lemma Lemma, words map[string]struct{}) bool {
	if _, ok := words[strings.ToLower(strings.TrimSpace(lemma.Lemma))]; ok {
		return true
	}
	_, ok := words[strings.ToLower(strings.TrimSpace(lemma.Form))]
	return ok
}

// windowLimits — пределы окна: неположительные поля конфига дают дефолты, чтобы
// CharacterConfig без окон вёл себя как раньше.
func windowLimits(cfg CharacterConfig) (chars, paragraphs int) {
	chars, paragraphs = cfg.WindowChars, cfg.WindowParagraphs
	if chars <= 0 {
		chars = defaultWindowChars
	}
	if paragraphs <= 0 {
		paragraphs = defaultWindowParagraphs
	}
	return chars, paragraphs
}

// cutWindow обрезает окно по chars рунам на границе пробела: слово не рвётся.
// Слова без пробела режутся по рунам — окно не пустеет.
func cutWindow(text string, chars int) string {
	runes := []rune(text)
	if len(runes) <= chars {
		return text
	}
	cut := string(runes[:chars])
	if chars < len(runes) && !isWindowSpace(runes[chars]) {
		if pos := strings.LastIndexAny(cut, " \n\t"); pos > 0 {
			cut = cut[:pos]
		}
	}
	return strings.TrimSpace(cut)
}

// isWindowSpace — пробельный разделитель, по которому можно резать окно.
func isWindowSpace(r rune) bool {
	return r == ' ' || r == '\n' || r == '\t' || r == '\r'
}
