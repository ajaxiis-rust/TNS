// Журнал станка мастерской (FIX-5): модельные шаги Редактора и отказы Цензора
// правок пишутся событиями журнала. Прод-сборка задаёт журнал один раз (как
// netgate.SetLogger); без журнала события не пишутся.
package workshop

import (
	"tns65/internal/journal"
)

// SetLogger задаёт журнал станка для событий мастерской; nil — без событий.
func SetLogger(l *journal.Logger) {
	updateDeps(func(d *Deps) { d.Logger = l })
}

// loggerOf возвращает журнал станка мастерской; nil — события не пишутся.
func loggerOf() *journal.Logger {
	return snapshotDeps().Logger
}
