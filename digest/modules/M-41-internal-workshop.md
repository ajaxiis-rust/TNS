# M-41 · internal/workshop — фоновая мастерская

Мастерская — фоновая обработка, пока игрок молчит: очередь заказов, ступени
паузы по длительности молчания, ночное окно и ковка (пошаговая генерация
моделью со строгим JSON и проверками кодом). Мастерская работает между ходами и
в паузах; результат ложится в базы мира и литературную базу.

## Ответственность

- Очередь заказов (`workshop_queue`): постановка только в статусе queued,
  приоритеты видов, привязка вида к слоту модели (`model_bindings`).
- Ступени паузы: нет работы, лёгкая, средняя, тяжёлая, ночь; допустимость
  заказа решают вес (light/heavy) и признак прозы.
- Воркер: раз в минуту берёт один допустимый заказ, исполняет исполнителем
  вида или слотом, закрывает исходом.
- Ковка книги-источника: разбор txt/fb2, чанки, композиция, запись в банк и
  векторы, карта книги, глубокий разбор.
- Литературная обработка главы: пакетная правка «было → стало» с Цензором
  правок, краткое содержание, постановка в очередь.
- Гороскоп: заказ веток ответа на сцену и мгновенная сверка на сцене.
- Ночная карта игрока (Пифия), детект манипуляции, доукомплектация пачки
  карточками персонажей, оседание сцен, переплавка осевшего в банк.
- Рейтинг цензуры мира выбирает словарь и запирает внешние модели при 18+.

## Подсистемы

| Файл | Назначение |
|---|---|
| `internal/workshop/queue.go` | реестр видов, постановка, слот пресета, приоритеты |
| `internal/workshop/scheduler.go` | выбор заказа, исполнители, running → done/failed |
| `internal/workshop/pause.go` | ступени паузы и гейт запуска `CanRun` |
| `internal/workshop/order_runner.go` | исполнители по видам заказов |
| `internal/workshop/birth_orders.go` | analysis и forge_plan рождения, запись в `world_meta` |
| `internal/workshop/forge_book.go` | ковка книги целиком |
| `internal/workshop/forge_input.go` | разбор txt/fb2, чанкер, перекодировка входа |
| `internal/workshop/forge_pipeline.go` | делексификация, факты, запись банка, переплавка |
| `internal/workshop/forge_plan.go` | суточный план ковки и снятие лишних заготовок |
| `internal/workshop/compose.go`, `internal/workshop/bank_tags.go` | композиция чанка и теги записей банка |
| `internal/workshop/editor.go`, `internal/workshop/editcensor.go`, `internal/workshop/editor_queue.go` | правка главы, цензор правок, очередь |
| `internal/workshop/horoscope.go`, `internal/workshop/horoscope_match.go` | варка гороскопа и сверка на сцене |
| `internal/workshop/pythia.go` | ночная карта игрока, детект манипуляции |
| `internal/workshop/complement.go`, `internal/workshop/epoch.go`, `internal/workshop/style.go` | доковка карточки, эпоха, стиль |
| `internal/workshop/sediment_run.go` | исполнение оседания из очереди |
| `internal/workshop/generate.go`, `internal/workshop/prompt_json.go` | лестница повторов и JSON-контракт |
| `internal/workshop/routed_slot.go`, `internal/workshop/recorder.go`, `internal/workshop/censor_profile.go` | слот поверх маршрутов, счётчики, цензура |
| `internal/workshop/book.go`, `internal/workshop/luck.go`, `internal/workshop/logger.go` | реестр книг, удача, журнал |

## Инварианты

1. Снаружи заказ создаётся только queued; running и закрытие пишет воркер.
2. Тяжёлые заказы, и особенно оседание, идут только на тяжёлой ступени или
   в ночном окне; ночь открывается лишь при закрытой главе.
3. Модель зовётся только через слот (`Slot`); отказ stair-лестницы пишется в
   `forge_log` и не валит ход или ковку.
4. JSON-роли получают контракт в промпте; разбор терпит markdown и прозу по
   краям, но требует JSON-объект.
5. Одна ковка — одна запись: идемпотентность по origin или по дню прогона.
6. Психотип героя (`characters` id 0) модель не пересчитывает.
7. Рейтинг 18+ разрешает только локальный слот.
8. Факты сверяет код: имена по `characters`, места по `places`; расхождение
   не останавливает ковку.

## Подключение к живому контуру

Из 104 экспортированных функций продакшн вызывает 35 (wiring считает только
`pkg.Func`, методы не считает). Живые подсистемы: очередь, планировщик, пауза,
ковка книги (`RunForgeBook`), правка (`Validate`, `EnqueueEditorTask`), гороскоп
(`EnsureHoroscopeOrder`, `HasHoroscope`, `MatchHoroscope`), Пифия
(`RunNightPythia`), доукомплектация (`EnsureComplementDemand`), оседание
(`NewSedimentRunner`), рождение (`EnqueueBirthOrders`, `NewOrderRunners`).

Тёмные подсистемы:

- Удача (`internal/workshop/luck.go`): `NewLuck`, `Weight`, `RecordRoll`, `ReplayRolls` — 0
  прод-вызовов.
- Стиль и справочник эпохи: исполнители зарегистрированы
  (`internal/workshop/order_runner.go`), но заказы `KindStyle` и `KindEpoch` никто не ставит.
- Таймер отложенных событий: `NewDeferredTimer` считается wired только из
  e2e-сборки (`internal/webapi/e2e_clock.go`, `//go:build e2e`), в проде
  `FireDue`/`CorridorStop` не зовутся.
- `WriteComplementCard` и `EnsurePlayerBook` — карточка доковки в `characters`
  не пишется, книга игрока создаётся через `InsertBook`.
- `LoadHoroscopeMatchConfig`, `LoadStyleConfig` — читаются только тестами.

## Данные

Таблицы: `workshop_queue`, `model_bindings`, `forge_log`, `artifact`,
`bank_pool`, `horoscope_issue`, `player_atlas`, `book`, `book_text`,
`book_chapters`, `vectors`, `sediment_scene`, `characters`, `places`,
`world_meta`, `deferred_events`, `events`, `scenes`, `turns`, `book_chunk`,
`book_chunk_tag`, `book_scene`. Файлы: реестр арок
`internal/workshop/data/arcs.json` (`go:embed`), словари и лемматизатор пака
`packs/ru`, вход книги txt/fb2 (перекодируется на месте).

## Зависимости и потребители

Импорты: `cast`, `censor`, `core`, `db`, `deepread`, `journal`, `lemmarpc`,
`llmparams`, `models`, `namepool`, `prompts`, `sediment`, `structural`, `swarm`,
`version`. Потребители: `cmd/tns65`, `internal/webapi`, `internal/birth`,
`internal/book`, `internal/turn`, `internal/paganel` (тип пресета). Тестовые:
`e2e`, `internal/core`, `internal/deepread`, `internal/cast`.

## Долг модуля

Отложенные события — единый боевой путь fireDeferred из файла
internal/turn/absence.go (P23, D-070: файл deferred.go пакета удалён).
Записи D-070…D-080 в реестре
`digest/90-DEBT.md` закрыты волнами P22–P23. Факты:
`digest/facts/internal-workshop.json` — 7773 строки
кода, 7647 строк тестов, 67 коммитов (последние волны T-21…T-23).
