package webapi

import (
	"tns65/internal/birth"
	"tns65/internal/db"
	"tns65/internal/paganel"
	"tns65/internal/turn"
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

// liveScout собирает живую разведку пути для конвейера хода (D-204): маршрут
// режима походов, бюджет и тайм-аут из настроек экземпляра. nil — разведка
// выключена, ключа нет или конфиг не прочитан: ход от неё не зависит (W-10.4).
func (sv *Service) liveScout() turn.RouteScout {
	scout := paganel.LoadRoutedScout(sv.SettingsConfigPath, sv.ProvidersTOMLPath, sv.SettingsTOMLPath,
		sv.ProviderUsagePath, sv.Log)
	if scout == nil {
		return nil
	}
	return scout
}

// recordCorridor записывает коридор фактического перемещения героя (D-204)
// через Паганеля хэндлом мира core.
func (sv *Service) recordCorridor(h *db.Handle, move turn.CorridorMove) error {
	_, err := paganel.RecordMoveCorridor(h, paganel.MoveCorridor{
		FromPlaceID:  move.FromPlaceID,
		ToPlaceID:    move.ToPlaceID,
		Days:         move.Days,
		PromisedDays: move.PromisedDays,
		StartMin:     move.StartMin,
	})
	return err
}

// markTurnPlacesKnown помечает места подтверждённого хода известными игроку
// (D-205): место героя и места сцены днём мира хода.
func (sv *Service) markTurnPlacesKnown(h *db.Handle, heroPlaceID int64, scenePlaceIDs []int64, day int) error {
	return paganel.MarkTurnPlacesKnown(h, heroPlaceID, scenePlaceIDs, day, false)
}
