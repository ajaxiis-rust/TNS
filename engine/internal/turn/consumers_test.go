package turn

import (
	"context"
	"testing"

	"tns65/internal/bank"
	"tns65/internal/selector"
	"tns65/internal/testkit"
)

// TestCutEarlyVectors — T-37-05 (D-198): ранние векторы слов из резки живут в
// памяти хода (TurnState.EarlyVectors) и совпадают с Cut.Words.
func TestCutEarlyVectors(t *testing.T) {
	p, _ := newTestPipeline(t)
	st := &TurnState{
		Input:    TurnInput{SessionID: 1, PlayerText: "Я иду домой."},
		Embedder: testkit.NewFakeEmbed(),
	}
	if err := (&cutStage{logger: p.Logger}).Run(context.Background(), st); err != nil {
		t.Fatalf("cut: %v", err)
	}
	if len(st.Cut.Words) == 0 {
		t.Fatal("Cut.Words пуст")
	}
	if len(st.EarlyVectors) != len(st.Cut.Words) {
		t.Fatalf("EarlyVectors = %d, Cut.Words = %d", len(st.EarlyVectors), len(st.Cut.Words))
	}
	for i := range st.Cut.Words {
		if st.EarlyVectors[i].Word != st.Cut.Words[i].Word ||
			len(st.EarlyVectors[i].Vector) != len(st.Cut.Words[i].Vector) {
			t.Fatalf("EarlyVectors[%d] = %+v, want %+v", i, st.EarlyVectors[i], st.Cut.Words[i])
		}
	}
}

// TestSelectReadsFacts — T-37-05 (D-198): стадия выбора пути читает предвыбор,
// ранние векторы слов и вердикты издёвки/флирта; факты доходят до решения.
func TestSelectReadsFacts(t *testing.T) {
	newStage := func() *selectStage {
		return &selectStage{bank: &bank.Bank{}, weaver: &fakeProseSlot{}}
	}
	run := func(t *testing.T, st *TurnState) {
		t.Helper()
		if err := newStage().Run(context.Background(), st); err != nil {
			t.Fatalf("select: %v", err)
		}
	}

	t.Run("предвыбор Ткача в фактах", func(t *testing.T) {
		st := &TurnState{Prepath: Prepath{Preselect: PreselectWeaver}}
		run(t, st)
		if st.Path != pathWeaver || st.SelectorDecision != "7 uncertain" {
			t.Fatalf("путь = %q (%q), want weaver (7 uncertain)", st.Path, st.SelectorDecision)
		}
	})

	t.Run("ранние векторы поднимают момент до пика", func(t *testing.T) {
		vectors := make([]WordVector, 10)
		for i := range vectors {
			vectors[i] = WordVector{Word: "слово", Vector: []float32{1}}
		}
		st := &TurnState{SceneArc: 0.75}
		run(t, st)
		if st.Path != string(selector.PathBank) {
			t.Fatalf("без векторов путь = %q, want bank", st.Path)
		}
		st = &TurnState{SceneArc: 0.75, EarlyVectors: vectors}
		run(t, st)
		if st.Path != pathWeaver || st.SelectorDecision != "6 saw_recommendation" {
			t.Fatalf("с векторами путь = %q (%q), want weaver (6 saw_recommendation)",
				st.Path, st.SelectorDecision)
		}
	})

	t.Run("вердикт издёвки уводит на Ткача", func(t *testing.T) {
		st := &TurnState{Prepath: Prepath{Sarcasm: SarcasmVerdict{Sarcastic: true}}}
		run(t, st)
		if st.Path != pathWeaver || st.SelectorDecision != "5 emotion" {
			t.Fatalf("путь = %q (%q), want weaver (5 emotion)", st.Path, st.SelectorDecision)
		}
	})

	t.Run("вердикт флирта уводит на Ткача", func(t *testing.T) {
		st := &TurnState{Prepath: Prepath{Flirt: FlirtVerdict{Flirt: true}}}
		run(t, st)
		if st.Path != pathWeaver || st.SelectorDecision != "5 emotion" {
			t.Fatalf("путь = %q (%q), want weaver (5 emotion)", st.Path, st.SelectorDecision)
		}
	})
}
