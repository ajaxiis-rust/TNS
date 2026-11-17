package version

import (
	"strings"
	"testing"
)

// TestVersionStamp: --version печатает прошитые ldflags значения в
// задокументированном формате "tns65 <версия> сборка <дата>".
func TestVersionStamp(t *testing.T) {
	oldVersion, oldDate := Version, BuildDate
	t.Cleanup(func() { Version, BuildDate = oldVersion, oldDate })

	cases := []struct {
		name    string
		version string
		date    string
		want    string
	}{
		{
			name:    "прошитая сборка",
			version: "v1.2.3-14-gabc1234",
			date:    "2026-11-17T08:15:00Z",
			want:    "tns65 v1.2.3-14-gabc1234 сборка 2026-11-17T08:15:00Z",
		},
		{
			name:    "без прошивки",
			version: "dev",
			date:    "unknown",
			want:    "tns65 dev сборка unknown",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			Version, BuildDate = c.version, c.date
			got := String()
			if got != c.want {
				t.Fatalf("String() = %q, ждали %q", got, c.want)
			}
			if !strings.Contains(got, c.version) || !strings.Contains(got, c.date) {
				t.Fatalf("в выводе нет версии или даты: %q", got)
			}
		})
	}
}
