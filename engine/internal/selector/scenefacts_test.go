package selector_test

import (
	"testing"

	"tns65/internal/selector"
)

// TestSceneFactsSignal — факты сцены для Селектора (D-192): граница сцены и
// значение арки читаются Селектором; граница обнуляет повторяемость, пик арки
// входит в скоринг момента.
func TestSceneFactsSignal(t *testing.T) {
	h := openWorldCore(t, t.TempDir())
	arc := selector.NewSceneArc(5, h)
	if err := arc.Grow(0.9); err != nil {
		t.Fatalf("Grow: %v", err)
	}

	b := selector.Boundary{Changed: true, Reason: selector.ReasonParticipants}
	facts := selector.NewSceneFacts(b, arc)
	if !facts.Changed() {
		t.Fatal("Changed() = false, want границу сцены")
	}
	if !near(facts.Score(), 0.9, 1e-9) {
		t.Fatalf("Score() = %v, want 0.9", facts.Score())
	}
	if !facts.Peak() {
		t.Fatalf("Peak() = false при арке %v", facts.Score())
	}

	// Граница сцены обнуляет повторяемость: новая сцена не уходит в Челнок
	// по правилу 4, а следует рекомендации Пилы.
	if got := selector.Select(selector.Input{
		Repeatable: true,
		Saw:        selector.RecommendWeaver,
		Scene:      facts,
	}); got.Path != selector.PathWeaver || got.Rule != selector.RuleSawRecommendation {
		t.Fatalf("Select с границей сцены = %q/%v, want weaver/saw_recommendation", got.Path, got.Rule)
	}

	// Пик арки — второй сигнал скоринга момента: Пила советует банк, но дуга на
	// пике, и Селектор видит оба сигнала.
	if got := selector.Select(selector.Input{
		Saw:   selector.RecommendBank,
		Scene: selector.SceneFacts{Arc: 0.9},
	}); got.Path != selector.PathWeaver || got.Rule != selector.RuleSawRecommendation {
		t.Fatalf("Select с пиком арки = %q/%v, want weaver/saw_recommendation", got.Path, got.Rule)
	}

	// Без сигнала сцены таблица решений прежняя.
	if got := selector.Select(selector.Input{
		Repeatable: true,
		Saw:        selector.RecommendWeaver,
	}); got.Path != selector.PathBank || got.Rule != selector.RuleRepeatable {
		t.Fatalf("Select без фактов сцены = %q/%v, want bank/repeatable", got.Path, got.Rule)
	}
}
