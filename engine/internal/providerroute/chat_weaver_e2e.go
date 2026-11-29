//go:build e2e

package providerroute

import (
	"tns65/internal/journal"
	"tns65/internal/turn"
)

// DefaultChatWeaver в e2e-сборке слот не подключает: подставной слот ставит
// хук --fake-slot заполняет Deps.Weaver до старта ядра, а релизная проводка его не перезаписывает
// уже подключённый слот.
func DefaultChatWeaver(_ *journal.Logger) turn.ProseSlot {
	return nil
}
