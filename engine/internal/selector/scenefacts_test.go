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

// TestSceneFactsEarlyVectors — T-37-05 (D-198): ранние векторы слов входят в
// факты Селектора и в скор момента: каждый непустой вектор слова добавляет
// 0.01, вклад ограничен 0.1; пустые векторы не считаются.
func TestSceneFactsEarlyVectors(t *testing.T) {
	base := selector.SceneFactsOf(selector.Boundary{}, 0.72)
	if base.Peak() {
		t.Fatalf("Peak() = true при арке %v без векторов", base.Score())
	}

	vectors := make([][]float32, 10)
	for i := range vectors {
		vectors[i] = []float32{1}
	}
	with := base.WithEarlyVectors(vectors)
	if !near(with.Score(), 0.82, 1e-9) {
		t.Fatalf("Score() с векторами = %v, want 0.82", with.Score())
	}
	if !with.Peak() {
		t.Fatal("Peak() = false: векторы слов не подняли скор момента")
	}

	many := make([][]float32, 100)
	for i := range many {
		many[i] = []float32{1}
	}
	if capped := base.WithEarlyVectors(many); !near(capped.Score(), 0.82, 1e-9) {
		t.Fatalf("Score() с избытком векторов = %v, want потолок 0.82", capped.Score())
	}

	if empty := base.WithEarlyVectors([][]float32{{}}); !near(empty.Score(), 0.72, 1e-9) {
		t.Fatalf("Score() с пустым вектором = %v, want 0.72", empty.Score())
	}
}

// TestSelectorPreselect — T-37-05 (D-198): предвыбор Ткача уводит
// неопределённость на Ткача, предвыбор банки — прежний путь.
func TestSelectorPreselect(t *testing.T) {
	cases := []struct {
		name string
		in   selector.Input
		want selector.Path
		rule selector.Rule
	}{
		{"предвыбор Ткача в неопределённости",
			selector.Input{Preselect: selector.PathWeaver},
			selector.PathWeaver, selector.RuleUncertain},
		{"предвыбор Ткача при пустом банке",
			selector.Input{Preselect: selector.PathWeaver, BankEmpty: true},
			selector.PathWeaver, selector.RuleUncertain},
		{"предвыбор банки в неопределённости",
			selector.Input{Preselect: selector.PathBank},
			selector.PathBank, selector.RuleUncertain},
		{"предвыбор банки при пустом банке",
			selector.Input{Preselect: selector.PathBank, BankEmpty: true},
			selector.PathFallback, selector.RuleUncertain},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := selector.Select(c.in)
			if got.Path != c.want || got.Rule != c.rule {
				t.Fatalf("Select() = %q/%v, want %q/%v", got.Path, got.Rule, c.want, c.rule)
			}
		})
	}
}
