# M-40 · internal/webapi — пульт и окно игры

Модуль — единственный вход в движок снаружи: веб-сервер на loopback отдаёт
браузеру экраны и данные, прогоняет реплику через конвейер хода и обслуживает
станковые экраны (настройки, MCP, мониторинг). Обычными словами: пульт
управления станцией и окно игры на порту 8720.

## Ответственность

- HTTP только на loopback: таблица хостов, единый контракт ошибок, строка
  доступа в журнал.
- Фронт: страницы с диска, если каталог фронта полон, иначе встроенная копия.
- Чат: реплика уходит в конвейер хода, ответ идёт по топикам WebSocket,
  панель мир/герой/система, лайк/дизлайк, Челнок по тишине.
- Атлас: список миров, рождение и переигровка через birth, выбор и удаление
  мира; карта и граф — только чтение.
- Станок: слоты, файлы моделей и дети-процессы, llama-server, провайдеры,
  коэффициенты, мастер запуска.
- Ковка книг: импорт сырья, очередь, запуск и стоп роя, очистка книги с
  повторной обработкой, журнал колец.
- Каналы наружу: Telegram-бот (long poll) и исходящий туннель; полка книг и
  окно «Моя книга».

## Подсистемы

| Файл | Назначение |
|---|---|
| `internal/webapi/routes.go` | таблица маршрутов, коды ошибок, 404/405 |
| `internal/webapi/server.go` | сборка сервера, loopback-слушатель, журнал доступа, разбор секции web |
| `internal/webapi/static.go`, `internal/webapi/ws.go` | фронт с диска или встроенный; самописный WebSocket-хаб |
| `internal/webapi/handlers_chat.go` | ход, состояние, сигналы сцены, Челнок, активность |
| `internal/webapi/handlers_atlas.go` | миры: список, рождение, выбор, удаление |
| `internal/webapi/handlers_map.go` | вьюпорт карты и граф отношений |
| `internal/webapi/handlers_mcp.go` | сырьё, импорт, очередь ковки, повторная обработка, кольца |
| `internal/webapi/handlers_forge.go` | ковка книги-источника после рождения фанфика |
| `internal/webapi/handlers_settings.go` | настройки, привязки слотов, станция, дети моделей, мастер |
| `internal/webapi/model_files.go`, `internal/webapi/handlers_llama_install.go` | модели: скачивание, манифест, откат, удаление; установка llama-server |
| `internal/webapi/handlers_provider_models.go`, `internal/webapi/providers_catalog.go` | провайдеры: реестр, модели, квоты и цены |
| `internal/webapi/handlers_coeffs.go` | коэффициенты и переключатель лемматизатора |
| `internal/webapi/handlers_book.go`, `internal/webapi/book.go` | окно «Моя книга» и выгрузка MD |
| `internal/webapi/handlers_library.go`, `internal/webapi/world_readonly.go` | полка книг; мировые поля и параметры |
| `internal/webapi/handlers_monitor.go` | мониторинг из журнала |
| `internal/webapi/tunnel.go`, `internal/webapi/telegram_commands.go` | туннель, Telegram-бот и команды |

Точки подмены и проводка: `internal/webapi/chatclock.go`,
`internal/webapi/scout_wiring.go`, `internal/webapi/chat_lemmatizer.go`,
`internal/webapi/auth_none.go`, файлы `e2e_*.go`.

## Инварианты (что проверяет ревью)

1. Слушатель только loopback: host из фиксированной таблицы, иначе ошибка
   старта; дефолт 127.0.0.1:8720.
2. Любая ошибка — тело с кодом и сообщением; неизвестный путь 404, неверный
   метод 405.
3. Маршрут существует только через таблицу маршрутов; ROUTES.md и тест
   сверяют её дословно.
4. Статика с диска — только при полном составе фронта, иначе встроенная;
   расхождение хэшей пишется событием.
5. Активный мир один на процесс: файл выбора пишется атомарно и
   восстанавливается при сборке обработчика; мёртвый слаг вычищается.
6. Базу хода коммитит конвейер; модуль пишет только сессию, сигналы сцены,
   привязки слотов и настраиваемые параметры мира.
7. Файл модели не переименовывается: версия меняется указателем манифеста;
   установка сверяет sha256; на роль — одна загрузка.
8. Ковка книг одна на процесс; стоп отменяет контекст и возвращает карточку
   в очередь.
9. Наружу только исходящие соединения: внешний bind и не-loopback адрес
   проброса запрещены.

## Подключение к живому контуру

Из 28 экспортированных функций продакшн вне пакета зовёт 19
(`digest/facts/internal-webapi.json`): `New`, `LoadConfig` — сборка сервера;
`StartTelegram`, `LoadBotConfig`, `LogTelegramConnect`, `LogTunnelConnect` —
канал; `DefaultPackLemmatizer`, `SetChatLemmatizer`, `SetChatWeaver`,
`SetChatEmbedder` — конвейер хода; `SetAtlasEmbed`, `ChatLastActive`,
`SetWorkshopScheduler` — рождение и мастерская; `ModelChildren`,
`SetModelChildSwitch`, `SetModelChildStop`, `SetModelLogger` — станок;
`SetForgeProgress`, `SetForgeSlotStats` — карточка ковки.

Семь нулей wiring живут внутри пакета: `DefaultTunnelConfig`,
`LoadTunnelConfig`, `Listen`, `NewHub`, `NewTelegramBot`, `ModelChildName`,
`NewHandler` (только тесты). Тёмные: `SetForgeStage` — фаза карточки нигде не
пишется; `LoadBookWindow`; маршруты `/api/book/*` не внесены в таблицу
маршрутов, хотя фронт их зовёт (`web/static/app.js`), — окно книги в живом
контуре отдаёт 404.

## Данные

Таблицы мира: пишет scene_signals, model_bindings, world_meta, сессию создаёт
через book; читает characters, places, paths, social_graph, rings, turns,
scenes, events, а в литературной базе — book, bank_pool, forge_log и векторы
(удаление при повторной ковке).

Файлы: `engine/config.yaml` (чтение и построчная правка),
`engine/providers.toml` (чтение), settings.toml (ключи и токен), файл выбора
мира state/active_world, `state/journal/engine.log` и state/usage.jsonl
(чтение), манифесты полки и сырья, метка language_ready, манифест версий
моделей, снимки строк перед повторной ковкой.

## Зависимости и потребители

Импорты: bank, birth, book, cast, db, deepread, embedserver, geo, journal, lemmarpc,
library, llmparams, models, netgate, paganel, providercfg, providerroute,
sediment, structural, supervisor, swarm, textlimit, turn, version, workshop,
web. Потребители: `cmd/tns65/main.go`, `cmd/tns65/hooks_e2e.go`; фронт
`web/static/app.js` — через HTTP. История: 98 коммитов, волны T-08, T-13,
T-20…T-23.

## Долг модуля

Записи, найденные при чтении: D-060…D-069; общий реестр —
`digest/90-DEBT.md`. Факты — `digest/facts/internal-webapi.json`.
