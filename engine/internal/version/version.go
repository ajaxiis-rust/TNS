package version

import "fmt"

// Version и BuildDate прошиваются -ldflags при сборке (scripts/build.sh):
//
//	-ldflags "-X tns65/internal/version.Version=<хеш> -X tns65/internal/version.BuildDate=<дата>"
//
// Сборка мимо build.sh остаётся dev/unknown — по этим значениям видно, что
// бинарник собран не скриптом поставки.
var (
	Version   string = "dev"
	BuildDate string = "unknown"
)

// String — строка сводки сборки для `tns65 --version` и журнала станции.
// Формат: "tns65 <версия> сборка <дата>".
func String() string {
	return fmt.Sprintf("tns65 %s сборка %s", Version, BuildDate)
}
