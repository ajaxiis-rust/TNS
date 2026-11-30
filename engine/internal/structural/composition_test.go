package structural

import "testing"

// TestCanonCopies — возвращённые копии закрытых списков не меняют канон пакета
// (D-118): правка среза вызывающим видна только ему.
func TestCanonCopies(t *testing.T) {
	for _, tc := range []struct {
		name string
		get  func() []string
	}{
		{"Techniques", Techniques},
		{"MoralStances", MoralStances},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.get()
			if len(got) == 0 {
				t.Fatal("список пуст")
			}
			got[0] = "changed"
			if again := tc.get(); again[0] == "changed" {
				t.Fatal("вернулся общий срез: канон изменился через копию")
			}
		})
	}

	t.Run("AdjacentPairs", func(t *testing.T) {
		got := AdjacentPairs()
		if len(got) == 0 {
			t.Fatal("список пуст")
		}
		got[0] = [2]string{"changed", "changed"}
		if again := AdjacentPairs(); again[0] == [2]string{"changed", "changed"} {
			t.Fatal("вернулся общий срез: канон изменился через копию")
		}
	})
}
