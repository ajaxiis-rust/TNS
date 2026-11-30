//go:build !e2e

package providerroute

import (
	"path/filepath"

	"tns65/internal/enginepath"
	"tns65/internal/journal"
	"tns65/internal/providercfg"
	"tns65/internal/turn"
)

// DefaultChatWeaver собирает слот Ткача по маршруту route_chat: маршруты,
// ключи и модели читаются один раз на старте ядра, изменения применяются
// после перезапуска. Пустой route_chat падает на slots.default. Ошибка чтения
// конфигурации — nil и событие slot.wiring_fail в журнал: чат деградирует до
// статической заготовки, но это видно в журнале.
func DefaultChatWeaver(logger *journal.Logger) turn.ProseSlot {
	// корень экземпляра: каталог с go.mod, а в развёрнутой папке без go.mod —
	// рабочий каталог, рядом с которым лежат config.yaml, settings.toml,
	// providers.toml (пути ниже становятся относительными)
	root, _ := enginepath.Root()
	return ChatWeaver(
		filepath.Join(root, "config.yaml"),
		filepath.Join(root, "settings.toml"),
		filepath.Join(root, "providers.toml"),
		logger,
	)
}

// ChatWeaver собирает слот задачи chat по путям конфигурации; пути вынесены
// отдельной функцией для тестов проводки.
func ChatWeaver(configPath, settingsPath, providersPath string, logger *journal.Logger) *RoutedProseSlot {
	cfg, err := LoadSettings(configPath, settingsPath)
	if err != nil {
		logSlotWiringFail(logger, err)
		return nil
	}
	return NewRouter(cfg, providercfg.Load(providersPath), logger).Slot(TaskChat)
}

// logSlotWiringFail пишет в журнал, что слот прозы не собрался из маршрута.
func logSlotWiringFail(logger *journal.Logger, err error) {
	if logger == nil {
		return
	}
	_ = logger.Event("webapi", journal.EventSlotWiring,
		journal.Field{Key: "role", Value: "weaver"},
		journal.Field{Key: "error", Value: err.Error()})
}
