# План волны P24 «webapi-каркас» (T-27-01…T-27-03)

REG-T27, 29.11.2026. Источник — реестр долга `digest/90-DEBT.md` (ветка
`digest-spike`): последние 4 записи webapi-кластера — D-022, D-046, D-061,
D-065 (зарегистрированные после P23 хвосты D-088…D-094 идут отдельной
уборочной волной). Контекст модулей — `digest/modules/`, факты —
`digest/facts/`. Разведка — MiMo (2 агента, якоря сверены с деревом
29.11.2026 после волны P23).

Два этапа: **этап 1** — T-27-01 и T-27-02 параллельно (файлы не
пересекаются: handlers_book/routes/app.js против turn/handlers_chat/chat.js);
**этап 2** — T-27-03 после слияния первого (реструктуризация глобусов
переписывает все хэндлеры webapi и конфликтует с любыми параллельными
правками пакета — запускается вторым прогоном workflow по тому же плану).
Исполнение как в P23: workflow `tns65-debt-wave` — параллельные кодеры
DeepSeek в ворктрях `debt/T-27-NN`, ревьюеры MiMo коммитят в ветки,
сливающий агент вливает в digest-spike и гонит полные `gates.sh`/`build.sh`;
ledger/реестр закрывает оркестратор. Внутри задач — пакетные тесты
(`gofmt`/`go vet`); webapi-тесты требуют лемматизатор
(`CGO_ENABLED=0 go build -o packs/ru/lemmatizer/tns65-lemmaru
./cmd/tns65-lemmaru`).

Поведенческие решения волны (из разведки): черновые чанки стрима ≠ финальный
реплай — клиент пересобирает лог из `/api/state` (rebuildLog уже есть);
правки игрока требуют `published=1`-версии до `ApplyPlayerEdits` — мост
`book.Publish` версии Редактора в обработчике; `LoadBookMap` удаляется
(читателя нет, формат строки карты уже читается в проде напрямую).

---

### T-27-01. Книга: маршрут правок игрока, форма, карта без мёртвого экспорта
- **Атомы:** D-022, D-046.
- **Выдержки атомов:**
  - D-022: `internal/book/edits.go:46` `ApplyPlayerEdits` — 0 прод-вызывателей; после P23 (T-26-08) сигнатура несёт эмбеддер, в конце зовёт Process; цензор правок уже внутри (`workshop.Validate`, edits.go:84). Эскиз: подключить к маршруту правок окна книги после проверки Цензора.
  - D-046: `internal/deepread/bookmap.go:393` `LoadBookMap` — вызовы только в тестах (bookmap_test.go:235, :283); «читатель» вкладки — сырой SELECT forge_log в handlers_mcp.go:1063 (очистка книг, не карта); потребителя BookMap в UI нет. Эскиз: отдавать через LoadBookMap или удалить метод.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-08-internal-book.md`, `digest/modules/M-40-internal-webapi.md`, `digest/modules/M-13-internal-deepread.md`.
- **Создаётся:** нет.
- **Правится:** `internal/webapi/handlers_book.go` — константа `bookEditsPath = "/api/book/edits"` (рядом с :19-24) и `handleBookEdits`: открыть мир ПИСАТЕЛЕМ (WriterCore по образцу `openChatWriter`, handlers_chat.go:494 — только образец, файл не править; таблицы book_text/book_cuts/world_lexicon/book_chapters — WriterCore, writers.go:105-117); разбор тела `{"world","chapter_id":N,"edits":[{"before","after"}]}`; потолок текстов `textlimit.Check` (textlimit.go:73); **мост публикации**: `book.Publish(h, chapterID, <версия Редактора>)` до правок — `editSource` требует версию published=1 (edits.go:138-155), P23-гейт `CanPublish` ждёт уже существующую версию игрока, круг разрывается Publish'ем версии Редактора (образец publish_gate_test.go:356-362, edits_test.go:73); затем `book.ApplyPlayerEdits(h, chapterID, edits, chatEmbedder)` (edits.go:46; эмбеддер — глобус handlers_chat.go:98, читается); ответ `{"applied":[…],"rejected":[{"before","after","reason"}]}` — проекция `book.EditResult`; после — фронт перечитывает окно. `internal/webapi/routes.go:69-138` — строка `POST /api/book/edits` в routeSpecs; `internal/webapi/ROUTES.md` — строка таблицы (тесты `TestRouteTablePaths`/`TestAppJSRoutes` сверяют дословно, handlers_routes_test.go:154-236). `web/history.html` + `web/static/app.js` — форма правок во вкладке censor окна книги: пары before/after для выбранной главы (chapter_id из данных окна), отправка POST, показ applied/rejected (причины цензора), перезагрузка окна; вызываемый из app.js путь обязан быть в таблице маршрутов. `internal/deepread/bookmap.go:391-425` — удалить `LoadBookMap` (+ 2 вызова в bookmap_test.go; формат строки карты остаётся write-only архивом, `BuildBookMap` живой — main.go:1345, не трогать). Тесты: `internal/webapi/handlers_book_test.go` — применённая правка; отклонённая цензором с причиной; мост Publish (глава с версией редактора публикуется до правок без ErrNoPublished); `internal/deepread/bookmap_test.go` — без LoadBookMap.
- **Писатель:** нет.
- **Шаги:** 1) маршрут + хэндлер + DTO; 2) Publish-мост перед ApplyPlayerEdits; 3) форма фронта (вкладка censor окна книги); 4) ROUTES.md + routeSpecs; 5) удалить LoadBookMap; 6) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/webapi/ ./internal/book/ ./internal/deepread/ -count=1 -timeout 10m` (лемматизатор построить) → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `internal/webapi/handlers_chat.go` (читается как образец openChatWriter/chatEmbedder; правит T-27-02), `internal/turn/*`, `web/static/chat.js`, глобусы webapi/routes/server (T-27-03 вторым этапом — новых глобусов не заводить).

---

### T-27-02. Ход: порции ответа уходят по ходу генерации
- **Атомы:** D-061.
- **Выдержки атомов:**
  - D-061: `internal/webapi/handlers_chat.go:261` — рассылка кусков после возврата конвейера; комментарий обещает доставку по мере готовности. Эскиз: колбэк конвейера, пишущий куски в chatHub по ходу генерации.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-38-internal-turn.md`, `digest/modules/M-40-internal-webapi.md`.
- **Создаётся:** нет.
- **Правится:** `internal/turn/pipeline.go` — поле `OnChunk func(text string)` (nil — поведение как сейчас); `internal/turn/stages.go` — прокинуть поле в `executeStage` (рядом с `weaver`, :755-758) → `weaverReply`; `internal/turn/stream.go:66-84` и `internal/turn/weaver_path.go:58-108` — вызывать `OnChunk` на каждом чанке канала слота ДО накопления (`streamWeaver` сейчас собирает всё в одну строку :89-108; `streamScene` отдаёт порцию в конце :78-80); `internal/webapi/handlers_chat.go:257-284` — передать замыкание в конвейер: `broadcastTurnChunk` с черновым идентификатором (строки `turns` ещё нет — она пишется в commitStage; слать `stream_id`), пост-рассылка :281-284 удаляется — доставка теперь по ходу, авторитетный лог — ответ хода и rebuildLog из `/api/state`; `web/static/chat.js:327-370` — `onChunk`: живой пузырь по `stream_id`, после хода `rebuildLog` (уже есть) пересобирает лист; `internal/webapi/ROUTES.md:199-200` — сноска формата топика turn.stream (черновые чанки: `stream_id` вместо `turn_id`); тесты: `internal/webapi/handlers_chat_test.go` TestTurnStream (:630-690) под новую семантику — чанки приходят ДО завершения хода, склеенный поток = генерация weaver; финальный текст — из ответа/state; `TestTurnEndpoint` не сломать; `internal/turn/pipeline_test.go`/`stream_test.go` — колбэк получает все чанки, nil-колбэк ничего не меняет. Черновые чанки ≠ финальный реплай (после execute применяются speechWithoutTaboo/safetyStage/fallback, stages.go:894, :146-151) — пузыри черновые, rebuildLog авторитетен.
- **Писатель:** нет.
- **Шаги:** 1) `OnChunk` в Pipeline + прокидка в executeStage/weaverReply; 2) вызовы в streamWeaver/streamScene до накопления; 3) webapi-замыкание + снятие пост-рассылки; 4) chat.js живой пузырь по stream_id; 5) ROUTES.md; 6) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/turn/ ./internal/webapi/ -count=1 -timeout 10m` (лемматизатор построить) → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `internal/webapi/routes.go` (строку POST /api/book/edits добавляет T-27-01), `internal/webapi/handlers_book.go`, `web/history.html`/`web/static/app.js` (T-27-01), `internal/turn/stages.go:812+` (finale/death не трогать), глобусы webapi (T-27-03 вторым этапом).

---

### T-27-03. WebAPI: сервис с явными зависимостями вместо глобусов
- **Атомы:** D-065.
- **Выдержки атомов:**
  - D-065: `internal/webapi/routes.go:66` (mcpHub = hub при сборке маршрутов), `routes.go:160` (restoreActiveWorld) — сборка маршрутов мутирует глобусы и диск; второй сервер в процессе перетирает состояние первого, тесты держатся на глобальных подменах. Разведка: ~45 мутабельных глобусов; хабы mcpHub/monitorHub/chatHub — один и тот же экземпляр `*Hub` (routes.go:66-68); при сборке пишутся хабы, активный мир (+ диск + llmparams.roles через restoreActiveWorld), 4 логгера, inputLimits, currentStatic (server.go:75-82, :99-106).
- **Зависит от:** T-27-01, T-27-02 — второй этап волны: запуск после их слияния, ворктрю берётся от слитого digest-spike.
- **Читать:** `digest/modules/M-40-internal-webapi.md`, `digest/facts/internal-webapi.json`.
- **Создаётся:** `engine/internal/webapi/service.go` — `Service` с полями: Hub, Log (один журнал вместо пяти алиасов), Clock, Weaver, Lemmatizer, Embedder, AtlasEmbed, DriftDraw, Sched (+ lastActive), пути (WorldsRoot/BookRoot/LibraryRoot/MCPRoot/AtlasRoot, worldDB/litDB, настройки, models, active-state), Limits, Static, хуки рантайма (Supervisor, ChildSwitch, ChildStop, Telegram{Restart,Stop,NewBot,BaseURL}, Bot-состояние, Forge-состояние, ModelJobs, Llama), активный мир (activeMu+slug+statePath); `NewService(Deps)` с дефолтами = нынешние значения глобусов.
- **Правится:** миграция по шагам (каждый компилируется): 0) `Service` из текущих глобусов, `New`/`NewHandler` создают и хранят его в `Server` (0 поведенческих изменений); 1) хабы — `routeSpecs(hub)` → `routeSpecs(s)`, удалить `mcpHub/monitorHub/chatHub` (routes.go:66-68, handlers_mcp.go:59, handlers_monitor.go:38, handlers_chat.go:68); 2) активный мир — `activeSlug`/`activeStatePath` (handlers_atlas.go:65-73) → поле `s.active`, `restoreActiveWorld` (:131-163) → метод, вызываемый из NewService, а не из newRouter (сборка маршрутов перестаёт трогать диск; llmparams.roles — явный вызов); 3) зависимости конвейера и Set*-хуки → поля: chatClock/chatWeaver/chatLemmatizer/chatEmbedder/chatDriftDraw/chatLastActive/workshopSched/atlasEmbed (handlers_chat.go:68-111, chatclock.go:14, chat_lemmatizer.go:16) + SupervisorStatus/modelChildSwitch/modelChildStop/TelegramRestart/StopTelegram/newTelegramBot/telegramBaseURL/botRunning/botGeneration (handlers_settings.go:374-1529, tunnel.go:254-340) — удалить прод-вызовы Set*-шин (SetChatWeaver/SetChatEmbedder/SetAtlasEmbed/SetWorkshopScheduler/SetModelChildSwitch/SetModelChildStop/SetChatLemmatizer/SetModelLogger), main.go собирает Deps (точки: :245-271, :972-1004); 4) пути и фабрики-подмены → поля (settings/models/llama/forge/provider-models, тестовые подмены — присваиванием поля); 5) остатки: modelJobs, llamaInstallNow, activeForge (handlers_mcp.go:86), channelRestartWarning, currentStatic, inputLimits. Хэндлеры — методы `(s *Service)` с точечной заменой обращений (chatHub.Broadcast → s.Hub.Broadcast и т.д.); чистые пакетные функции остаются. **Межпроцессное файловое API остаётся пакетными функциями** (SetForgeProgress/ChatLastActive/ModelChildren/SetForgeStage/SlotStats — manifest, handlers_mcp.go:208, зовётся из main/swarm). e2e-сборка: хуки e2e_clock/e2e_slot/e2e_telegram пишут не глобусы, а Deps до `webapi.New` (cmd/tns65/hooks_e2e.go:101-113); `e2eRoutes()` — метод. Тесты: хелпер `newTestService(t)` с полями-подменами вместо присваиваний глобусов (handlers_atlas_test.go:33,55,298 и др.), TestRouteTable/TestRouteTablePaths/TestAppJSRoutes остаются зелёными.
- **Писатель:** нет.
- **Шаги:** 0) Service-каркас; 1) хабы; 2) активный мир без диска в роутере; 3) конвейерные зависимости и хуки; 4) пути и фабрики; 5) остатки + e2e + тесты; финальный `go vet`, `-race` по webapi.
- **Проверка:** `cd engine && go build ./... && go build -tags e2e ./... && go test ./internal/webapi/ -count=1 -race -timeout 12m` (лемматизатор построить) → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** идёт вторым этапом — до его запуска T-27-01/T-27-02 слиты; turn/book/deepread не трогать; межпроцессное файловое API (manifest-функции) не переводить на сервис.

---
