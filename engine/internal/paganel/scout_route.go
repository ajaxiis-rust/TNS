package paganel

import (
	"context"
	"errors"
	"fmt"

	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/providercfg"
	"tns65/internal/providerroute"
)

// ScoutTask — задача маршрута по режиму походов (Э5, §6.4, §13.3): реальный мир
// — scout_real (Летописец), вымышленный — scout_fiction (Картограф вымысла),
// смешанный — scout_mixed (Смешанный/Штурман).
func ScoutTask(mode TravelMode) (providerroute.Task, error) {
	switch mode {
	case TravelReal:
		return providerroute.TaskScoutReal, nil
	case TravelFiction:
		return providerroute.TaskScoutFiction, nil
	case TravelMixed:
		return providerroute.TaskScoutMixed, nil
	}
	return "", fmt.Errorf("paganel: режим походов %q вне списка реальная|вымышленная|смешанная", string(mode))
}

// ErrScoutNotRouted — маршрут разведки режима не подключён: список пуст или в
// нём нет провайдера с ключом. Вызов пропускается, ход не блокируется
// (W-10.3, W-10.4).
var ErrScoutNotRouted = errors.New("paganel: маршрут разведки режима не подключён")

// RoutedScout — разведка пути в игре по маршруту режима походов (Э5, §6.4):
// режим выбирает задачу маршрута, внутри задачи работает обычный роутер
// провайдеров — ротация, откат до первого чанка, карантин 429. Каждый режим
// получает свой DeepScout: бюджет и тайм-аут общие из config.yaml, журналы
// вызовов и станка — как в DEC-4 (B-14.4).
type RoutedScout struct {
	scouts map[TravelMode]*DeepScout
}

// Routed — режим подключён: маршрут задачи собран и есть провайдер с ключом.
func (r *RoutedScout) Routed(mode TravelMode) bool {
	if r == nil {
		return false
	}
	return r.scouts[mode] != nil
}

// Run выполняет разведку по темам в рамках режима походов: бюджет и тайм-аут
// берутся из настроек разведки, отказ одного вызова темы не прерывает.
// Режим не подключён — ErrScoutNotRouted: пропуск, ход не блокируется.
func (r *RoutedScout) Run(ctx context.Context, mode TravelMode, topics []string) (string, error) {
	if r == nil || r.scouts[mode] == nil {
		return "", ErrScoutNotRouted
	}
	return r.scouts[mode].Run(ctx, topics)
}

// Fetch — прицельный вызов разведки в игре по режиму походов мира h (§6.4):
// режим читается из world_meta, маршрут выбирается по нему. Отказ чтения режима
// или пропуск маршрута возвращается вызывающему, ход от него не зависит (W-10.3).
func (r *RoutedScout) Fetch(ctx context.Context, h *db.Handle, topic string) (string, error) {
	mode, err := ReadTravelMode(h)
	if err != nil {
		return "", err
	}
	return r.Run(ctx, mode, []string{topic})
}

// FetchTowardEdge — прицельный вызов разведки при движении героя (D-204):
// дешёвая механическая проверка края известной земли (HeroNearEdge) без LLM;
// у края — один вызов Fetch темой пути между местами, не у края — пропуск.
// Неподключённый маршрут — ErrScoutNotRouted от Fetch: ход от него не зависит.
func (r *RoutedScout) FetchTowardEdge(ctx context.Context, h *db.Handle, fromPlaceID, toPlaceID int64) (string, error) {
	if r == nil || h == nil {
		return "", nil
	}
	near, err := HeroNearEdge(h, RingThresholdDays)
	if err != nil {
		return "", err
	}
	if !near {
		return "", nil
	}
	topic := "путь"
	var fromName, toName string
	if fromPlaceID != 0 {
		if name, err := placeNameByID(h, fromPlaceID); err == nil {
			fromName = name
		}
	}
	if toPlaceID != 0 {
		if name, err := placeNameByID(h, toPlaceID); err == nil {
			toName = name
		}
	}
	switch {
	case fromName != "" && toName != "":
		topic = "путь от места «" + fromName + "» до места «" + toName + "»"
	case toName != "":
		topic = "путь до места «" + toName + "»"
	}
	return r.Fetch(ctx, h, topic)
}

// BirthScout — разведка при рождении мира по режиму походов анкеты (D-141):
// темы рождения идут маршрутом режима scout_real|scout_fiction|scout_mixed с
// ротацией, откатом и карантином. nil — режим не подключён: разведка
// выключена, рождение от неё не зависит (B-14.3).
func (r *RoutedScout) BirthScout(mode TravelMode) *RoutedBirthScout {
	if r == nil || r.scouts[mode] == nil {
		return nil
	}
	return &RoutedBirthScout{scout: r, mode: mode}
}

// RoutedBirthScout — адаптер RoutedScout к интерфейсу фоновой разведки
// рождения (birth.DeepScout): режим фиксирован анкетой мира.
type RoutedBirthScout struct {
	scout *RoutedScout
	mode  TravelMode
}

// Run выполняет разведку по темам в режиме анкеты; отказ режима — ошибка
// вызова, рождение её только журналирует (B-14.3).
func (s *RoutedBirthScout) Run(ctx context.Context, topics []string) (string, error) {
	if s == nil || s.scout == nil {
		return "", ErrScoutNotRouted
	}
	return s.scout.Run(ctx, s.mode, topics)
}

// LoadRoutedScout собирает разведку в игре по маршрутам scout_real /
// scout_fiction / scout_mixed (Э5, §6.4). Маршруты, ключи и модели читаются
// здесь один раз, на старте процесса; пустой маршрут режима заменяется
// ссылкой key_ref (ключ по умолчанию из config.yaml). Выключенный переключатель
// «походы наружу», нечитаемый конфиг или отсутствие ключей во всех режимах —
// nil: пропуск разведки не блокирует ход (W-10.4).
func LoadRoutedScout(configPath, providersPath, settingsPath, usagePath string, logger *journal.Logger) *RoutedScout {
	cfg, err := LoadPaganelConfig(configPath)
	if err != nil || !cfg.Scout.Enabled {
		return nil
	}
	settings, err := providerroute.LoadSettings(configPath, settingsPath)
	if err != nil {
		logScoutWiringFail(logger, err)
		return nil
	}
	cat := providercfg.Load(providersPath)

	routes := make(map[TravelMode]providerroute.Route, 3)
	for _, mode := range []TravelMode{TravelReal, TravelFiction, TravelMixed} {
		task, err := ScoutTask(mode)
		if err != nil {
			continue
		}
		// Маршрут собирает providerroute (D-144): имена вне providers.toml
		// отбрасываются, пустой маршрут заменяется key_ref, доступность (ключ
		// или local) проверяется там же.
		route, ok := providerroute.BuildRoute(settings, task, cfg.Scout.KeyRef, cat)
		if !ok {
			continue
		}
		// Запасной путь key_ref идёт через тот же роутер: маршрут задачи
		// остаётся единственным источником провайдеров.
		settings.Routes[task] = route
		routes[mode] = route
	}
	if len(routes) == 0 {
		return nil
	}

	router := providerroute.NewRouter(settings, cat, logger)
	out := &RoutedScout{scouts: make(map[TravelMode]*DeepScout, len(routes))}
	for mode, route := range routes {
		task, _ := ScoutTask(mode)
		out.scouts[mode] = NewDeepScout(DeepScoutConfig{
			Provider:  route[0],
			Budget:    cfg.Scout.Budget,
			Timeout:   cfg.Scout.Timeout,
			UsagePath: usagePath,
			Logger:    logger,
		}, router.Slot(task))
	}
	return out
}

// logScoutWiringFail пишет, что разведка не собралась из настроек: без
// события битый settings.toml молча оставлял бы все маршруты без ключей (D-145).
func logScoutWiringFail(logger *journal.Logger, err error) {
	if logger == nil {
		return
	}
	_ = logger.Event("paganel", journal.EventSlotWiring,
		journal.Field{Key: "role", Value: "scout"},
		journal.Field{Key: "error", Value: err.Error()})
}
