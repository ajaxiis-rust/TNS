package webapi

import (
	"tns65/internal/birth"
	"tns65/internal/paganel"
)

// atlasDeepScout собирает живую глубокую разведку при создании мира (DEC-4,
// B-14.4) из конфигурации экземпляра: config.yaml (секция paganel),
// providers.toml и settings.toml. Маршрут берётся по режиму походов анкеты
// (D-141): ротация, откат и карантин работают как у остальных слотов. nil —
// разведка выключена, режим не подключён или провайдер/ключ не заданы: рождение
// от этого не зависит (B-14.3).
func (sv *Service) atlasDeepScout(travelMode string) birth.DeepScout {
	scout := paganel.LoadRoutedScout(sv.SettingsConfigPath, sv.ProvidersTOMLPath, sv.SettingsTOMLPath,
		sv.ProviderUsagePath, sv.Log)
	if scout == nil {
		return nil
	}
	return scout.BirthScout(paganel.TravelMode(travelMode))
}
