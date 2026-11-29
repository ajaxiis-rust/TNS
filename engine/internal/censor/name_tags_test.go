package censor

import "testing"

// TestHasNameTag — общий разбор тегов имени (D-038): все шесть граммем
// OpenCorpora признаются именем собственным, прочие теги — нет.
func TestHasNameTag(t *testing.T) {
	for _, tag := range []string{"Name", "Surn", "Patr", "Geox", "Orgn", "Init"} {
		if !HasNameTag([]string{"masc", tag}) {
			t.Errorf("HasNameTag(%q) = false, want true", tag)
		}
	}
	for _, tags := range [][]string{nil, {}, {"NOUN"}, {"masc", "femn"}, {"name"}} {
		if HasNameTag(tags) {
			t.Errorf("HasNameTag(%v) = true, want false", tags)
		}
	}
}
