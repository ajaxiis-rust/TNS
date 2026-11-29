# План волны P23 «Тяжёлый долг» (T-26-01…T-26-09)

REG-T26, 29.11.2026. Источник — реестр долга `digest/90-DEBT.md` (ветка
`digest-spike`): все 14 открытых записей серьёзности «высокая» — D-001,
D-008, D-017, D-018, D-020, D-039, D-052, D-060, D-070, D-073, D-074,
D-075, D-076, D-081. Отложены ранее: D-022, D-061, D-065 (средние, волна
webapi-каркаса) и D-046 (низкая). Контекст модулей — `digest/modules/`,
факты — `digest/facts/`. Разведка — MiMo (якоря сверены с деревом
29.11.2026; строки реестра местами поплыли — в блоках актуальные).

Параллельное исполнение: каждая задача в своей ветке `debt/T-26-NN` (git
worktree `/home/ajaxii/PRJ/TNS65-wt/T-26-NN`). Кодер (DeepSeek) пишет код и
тесты, ревьюер (MiMo) ревьюит и делает код-коммит `T-26-NN …`; сливающий
агент cherry-pick'ает ветки в `digest-spike`, гонит полный `gates.sh` и
`build.sh` один раз, оркестратор закрывает ledger/реестр. Внутри задач —
пакетные тесты, `gofmt`/`go vet`; webapi-тесты требуют лемматизатор
(`CGO_ENABLED=0 go build -o packs/ru/lemmatizer/tns65-lemmaru
./cmd/tns65-lemmaru`).

**Горячая точка слива — `cmd/tns65/main.go:897-899` (openWorld, сборка
раннеров) и `internal/workshop/order_runner.go:14-22` (`RunnerDeps`).** Её
правят T-26-02, T-26-07 и T-26-08 по одной строке/полю. Итоговая форма после
слива всех трёх (сливающий агент собирает именно её, сохраняя строки всех
задач):

```go
runners := workshop.NewOrderRunners()
runners[workshop.KindWakeup] = book.RunWakeupOrder   // T-26-07
runners[workshop.KindEdit] = book.RunEditOrder       // T-26-08
sched.SetOrderRunners(runners, workshop.RunnerDeps{
    World: world, Literary: lit, Forge: forge, Slot: w.slot,
    Embedder: w.embedder,                  // T-26-08
    StoreAnalysis: birth.StoreAnalysis,    // T-26-02
})
```

Смежные регионы без конфликтов: `main.go:803-851` (тик воркера) — только
T-26-01; `main.go:587-590` — никем в этой волне; `webapi/handlers_chat.go`
— только T-26-07; `webapi/routes.go` — только T-26-09;
`turn/stages.go` — только T-26-01 (commitStage :1176-1197);
`book/chapter.go`/`edits.go`/`publish_gate.go` — только T-26-08.

---

### T-26-01. Паганель: кольца подключены к ходу и мастерской
- **Атомы:** D-001.
- **Выдержки атомов:**
  - D-001: `internal/paganel/forge_ring.go:47` — слот генератора в производстве не подключён; wiring-факты: ForgeRing 0, PromoteDrafts 0 (символ переименован в `(*ForgeRing).Promote`, forge_ring.go:286), EnqueueRing 0, EnsureRingOnEdge 0, StartRing 0; очередь rings навсегда пуста. Эскиз: слот в cmd/tns65 по образцу LoadDeepScout; триггеры EnsureRingOnEdge/EnsureRingForPlace в контуре хода; StartRing/ForgeRing/Promote в мастерской между ходами.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-24-internal-paganel.md`, `digest/facts/internal-paganel.json`.
- **Создаётся:** нет (допускается `internal/turn/ring_trigger.go` и/или хелпер `NextQueuedRing` в `internal/paganel/rings.go`).
- **Правится:** `cmd/tns65/main.go` — слот ковки воркеру (в `workshopWorker` поле `forgeSlot` по образцу `w.slot`; типы `workshop.Slot` и `paganel.Slot` структурно совпадают — очередь `queue.go:137` против `forge_ring.go:43`), исполнение кольца в `tick` после `RunNightPythia` (:841, один ring-шаг на тик, чтобы модельный вызов не держал тик); `internal/turn/digest.go` или новый `internal/turn/ring_trigger.go` — вызов из `commitStage` (:1176-1197, рядом с `queueSedimentCandidates` :1195, образец деградации `logAfterCommit` :1203): `EnsureRingOnEdge(s.db, cfg)` + `EnsureRingForPlace(s.db, cfg, x, y)` (x,y — координаты места героя из `places` по `Prepath.Frame.HeroPlaceID`, prepath.go:674; образец чтения координат — `paganel/position.go:88`, при нужде экспортировать); `internal/paganel/threshold.go` (:47, :64) и/или `rings.go` — guard «не ставить, если уже есть queued/running» (`CurrentRing`, rings.go:142); `internal/paganel/rings.go` — хелпер «следующее queued-кольцо». Исполнение шага: `StartRing(w.world,id)` → `NewForgeRing(w.forge, slot, nil).Forge()` (бюджет `ReadBuildBudget`/`BuildRing` при желании) → `Promote()` → `UpdateRingCounters` → `FinishRing(w.world,id)`; сбои — в `w.event`, воркер жив. `ErrForgeDisabled` (rings.go:22) и ошибки триггеров — no-op, ход не валить. Писатели: `rings`/`events` — core (`w.world`), `places`/`paths` — forge (`w.forge`), см. `internal/db/writers.go:85-112`.
- **Писатель:** нет.
- **Шаги:** 1) слот ковки воркеру; 2) guard от повторной постановки; 3) триггеры в commitStage post-commit (глотать ошибки, глотать `ErrForgeDisabled`); 4) один ring-шаг в тике воркера; 5) тесты: кольцо ставится на краю и по месту, не дублируется, ковка в тике доводит до `finished` (фейк-слот), `Forge()` в e2e-сборке не валит воркер.
- **Проверка:** `cd engine && go build ./... && go test ./internal/paganel/ ./internal/turn/ -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `main.go:897-900` (RunnerDeps/раннеры — T-26-02/07/08), `main.go:739-757` (wireWorkshopSlot), `paganel/config_sections.go`/`settings.go` (P22), `internal/workshop/order_runner.go`, `webapi/handlers_chat.go`, `webapi/routes.go`, `internal/deepread`.

---

### T-26-02. Рождение: анализ доходит до профиля и банка
- **Атомы:** D-008.
- **Выдержки атомов:**
  - D-008: `internal/workshop/birth_orders.go:76` — заказ analysis кладёт сырой ответ модели в `world_meta`, `internal/birth/analysis.go:201` `StoreAnalysis` без прод-вызовов; профиль героя и банк заявок/крючков/обещаний не создаются. Эскиз: звать `StoreAnalysis` после исполнителя с хэндлами мира и forge.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-07-internal-birth.md`, `digest/facts/internal-birth.json`.
- **Создаётся:** нет.
- **Правится:** `internal/workshop/order_runner.go:14-22` — поле в `RunnerDeps`: `StoreAnalysis func(world, forge *db.Handle, raw string) error` (инъекция вместо импорта: `birth → workshop` уже существует, обратный — цикл); `internal/workshop/birth_orders.go:55-80` — после записи `world_meta` (:73-78) для `KindAnalysis` вызвать хук при наличии; политика ошибки — НЕ фатальна (лог, заказ остаётся done с чекпойнтом): контрактный отказ `ParseAnalysis` не должен валить заказ (фикстура `analysisAnswer` в `birth_orders_test.go:126` строгий контракт не проходит), и этим же хуком пройдут заказы time-jump (`turn/timejump.go:30` `jumpOrderKind = workshop.KindAnalysis`) — обновление профиля после скачка допустимо, банк дедуплицирован; `cmd/tns65/main.go` — в литерал `RunnerDeps` (:897-899) добавить `StoreAnalysis: birth.StoreAnalysis` (main.go импортирует birth, :20; адаптер возвращает ошибку, `Analysis` отбрасывается); тест `internal/workshop/birth_orders_test.go` — случай с валидным анализом: хук вызван, вызов дошёл до фейкового `StoreAnalysis`.
- **Писатель:** нет (StoreAnalysis пишет в character_layers/book_claim/world_meta имеющимися писателями).
- **Шаги:** 1) поле-хук в RunnerDeps; 2) вызов в ExecuteBirthOrders (нефатально, лог); 3) проводка в main.go; 4) тест хука; 5) проверить, что `scheduler_test.go` `TestOrderRunnerRegistry` (точные тексты ошибок при пустых deps) не меняет строк — хук опционален, не в списке обязательных deps.
- **Проверка:** `cd engine && go test ./internal/workshop/ ./internal/birth/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `order_runner.go` — только блок `RunnerDeps` (:14-22), НЕ тела раннеров (T-26-05) и НЕ реестр `NewOrderRunners` (:29-45); `main.go` — только строка в литерале RunnerDeps (см. целевую форму в шапке плана); `birth/analysis.go` не править.

---

### T-26-03. Deepread: готовность слоёв привязана к ключу пересчёта
- **Атомы:** D-039.
- **Выдержки атомов:**
  - D-039: `internal/deepread/run.go:520` `chunkRowID` ищет строку по `book_id`/`ord` и не обновляет `text_hash` (хеш пишется только при INSERT :531-532); `run.go:594` `chunkTagsComplete`, `:606` `characterCentroidsComplete`, `:627` `characterProfilesComplete`, `:649` `scenesComplete`, `:658` `styleComplete` считают строки, а не ключ. После правки текста или смены модели эмбеддинга новый ключ запускает прогон, но теги/сцены/стиль/векторы остаются прежними.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-13-internal-deepread.md`, `digest/facts/internal-deepread.json`.
- **Создаётся:** нет.
- **Правится:** `internal/deepread/run.go` — 1) `chunkRowID` (:520-542): при существующей строке сверять `TextHash(text)` с `book_chunk.text_hash`, при расхождении `UPDATE book_chunk SET text_hash=?, chapter=?` и сигнал «текст менялся»; 2) режим пересчёта слоёв: на входе в `runLayers` (:242) сравнить ключ последнего записанного прогона (`FindRun`, key.go:160; `RunRecord.Key` в `forge_log.task`) с текущим `Key` — не равен (или записи нет) → «переписывание»: игнорировать `chunkTagsComplete`/`characterCentroidsComplete`/`characterProfilesComplete`/`scenesComplete`/`styleComplete` и пересчитать слои (Write-функции идемпотентны: `store.go:29` DELETE per-chunk, `scenes.go:675` DELETE all, `style.go:372` upsert); равен и прогон не завершён → «докрутка» как сейчас (комментарий run.go:239-241 сохранить — дешёвое возобновление). Контракт `RunOnce`/`ReasonUnchangedKey` (key.go:226) не менять. При желании маркер — в `internal/deepread/key.go` (запись running-строки `forge_log` с текущим `Key`).
- **Писатель:** нет.
- **Шаги:** 1) `chunkRowID` обновляет text_hash; 2) режим «переписывание/докрутка» по ключу; 3) тесты: правка куска → новый прогон переписывает теги (старые строки не считаются готовыми); смена `EmbedModel` → векторы/центроиды пересчитываются; тот же ключ после обрыва → докрутка (слои не сбрасываются); `internal/db/literary_deepread_test.go:224-228` (миграция не трогает text_hash старых чанков) остаётся зелёным.
- **Проверка:** `cd engine && go test ./internal/deepread/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `internal/db`-миграции, `internal/workshop`, `cmd/tns65/main.go`, публичный контракт `RunOnce`/`FindRun`/`RunChunk`.

---

### T-26-04. Журнал: строки не теряются после сбоя ротации
- **Атомы:** D-081.
- **Выдержки атомов:**
  - D-081: `internal/journal/journal.go` — при ошибке `rotateLocked` (:183-211; `l.f = nil` на :185-188, отказ Rename :204 / OpenFile :209) файл остаётся nil, `Event` (:127-133) и `Write` (`child.go:103-117`) возвращают ErrClosed, вызывающие игнорируют — строки теряются. Эскиз: переоткрывать файл в `Event` и `Write`, когда `l.f == nil`.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-00-small-packages.md`, `digest/facts/internal-journal.json`.
- **Создаётся:** нет.
- **Правится:** `internal/journal/journal.go` — хелпер `ensureFileLocked()`: при `l.f == nil && !l.closed` — `os.OpenFile(l.path, O_APPEND|O_CREATE|O_WRONLY, 0o644)`; в `Event` и `Write` (child.go) при `l.f == nil` звать его; `ErrClosed` — только при `l.closed` (закрытый журнал не воскресает, `journal_test.go:229-233`); `rotateLocked` — при отказе Rename/OpenFile не оставлять логгер мёртвым (переоткрыть исходный путь); тест — сымитировать сбой ротации и проверить, что последующие `Event`/`Write` попадают в файл.
- **Писатель:** нет.
- **Шаги:** 1) ensureFileLocked; 2) вызовы в Event/Write; 3) ротация без убийства логгера; 4) тест сбоя.
- **Проверка:** `cd engine && go test ./internal/journal/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** реестр логгеров/refcount `New`/`Close` (P22), `events.go`, потребители журнала.

---

### T-26-05. Мастерская: карточка доковки, чистая постановка, дедлайны слота
- **Атомы:** D-073, D-074, D-075.
- **Выдержки атомов:**
  - D-073: `internal/workshop/complement.go:313` `WriteComplementCard` — 0 прод-вызовов; `RunComplementOrder` (order_runner.go:152-173) возвращает карточку только чекпойнтом. Эскиз: писать карточку в `characters` из `RunComplementOrder`.
  - D-074: `internal/workshop/queue.go:249-251` — `attempt` (:268-286) зовёт слот с сырым JSON payload при постановке (`Enqueue` → `attemptNow=true`); лишний модельный вызов в живом ходу. Эскиз: убрать attempt из постановки — заказ исполняет только воркер.
  - D-075: `internal/workshop/horoscope.go:213` `context.Background()` (также :252 `emb.Embed`, `pythia.go:87`, `complement.go:273`). Эскиз: дедлайн на каждый вызов слота из настроек LLM.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-41-internal-workshop.md`, `digest/facts/internal-workshop.json`.
- **Создаётся:** нет.
- **Правится:** `internal/workshop/order_runner.go` — тело `RunComplementOrder` (:152-173): после `RunForgeCard` (:161-163) и ДО `ReconcileComplement` (:168) — `WriteComplementCard(deps.World, card)` (порядок важен: `hasCardForArc`, complement.go:201-229, читает `characters` — без записи свежая карточка не закроет спрос); идемпотентность: повторная попытка не должна плодить дубли (guard на существующую карточку той же арки/психотипа); ошибка записи — ошибка заказа; чекпойнт `card` сохранить; также передать ctx в `RunHoroscopeForge`/`RunPythia`/`RunForgeCard` (раннеры :92/:108/:152 сейчас отбрасывают ctx); `internal/workshop/queue.go` — `Enqueue` → `enqueue(..., false)`, удалить параметр `attemptNow`, блок :249-251 и функцию `attempt` (:268-286); сигнатуру `Enqueue` не менять (вызывающие turn/book/webapi не трогаются); `internal/workshop/pythia.go:87`, `internal/workshop/complement.go:273`, `internal/workshop/horoscope.go:213` и `:252` — обернуть контекстом с дедлайном: workshop-локальный хелпер `slotContext(parent)` по образцу `book/config_sections.go:93-105` (`llmparams.Timeout()` + фолбэк 30 с; копия, НЕ импорт book — цикл; llmparams уже импортируется); тест `internal/core/sched_test.go` `TestTurnPriority` — построен на side-effect attempt, переписать на прямой прогон через воркер (`AcquireWorkshop` остаётся в scheduler.runOne, scheduler.go:202) без изменения проверяемой семантики (приоритет хода, потолок 3); `internal/workshop/complement_test.go` — прогон через `RunComplementOrder` с проверкой `characters`.
- **Писатель:** нет.
- **Шаги:** 1) карточка в `characters` до reconcile + идемпотентность; 2) удалить attempt из постановки; 3) `slotContext` + обёртки трёх вызовов; 4) ctx сквозь раннеры; 5) переписать TestTurnPriority; 6) тест карточки на уровне раннера.
- **Проверка:** `cd engine && go test ./internal/workshop/ ./internal/core/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `order_runner.go` — только тела раннеров (:92, :108, :152-173), НЕ `RunnerDeps` (:14-22, T-26-02/08) и НЕ реестр (:29-45); `turn/stream.go`/`timejump.go`/`book/wake.go` (вызывающие Enqueue) не править; слот-фолбэк воркера (scheduler.go:249-251) не трогать (его закрывают раннеры T-26-07); `webapi/handlers_chat.go` не править (тест `handlers_chat_test.go:737` смотрит только строки `workshop_queue`).

---

### T-26-06. Один путь отложенных событий
- **Атомы:** D-070.
- **Выдержки атомов:**
  - D-070: `internal/workshop/deferred.go:75` `FireDue`; `NewDeferredTimer` подключён только в e2e-сборке (`webapi/e2e_clock.go:70`); боевой разбор — `turn/absence.go:102` `fireDeferred` (правильные мировые минуты через `WorldMinute`, `day=DayOfWorld`, `source=fateSource`, кормит digest). `CorridorStop` не зовётся никем в проде (коридорные остановки пишет `paganel/corridor.go:133-138` своим INSERT). Эскиз: оставить один таймер — удалить `internal/workshop/deferred.go` и `CorridorStop`.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-41-internal-workshop.md`, `digest/modules/M-38-internal-turn.md`.
- **Создаётся:** нет.
- **Правится:** удалить `internal/workshop/deferred.go` и `internal/workshop/deferred_test.go`; `internal/turn/absence.go` — экспорт `FireDeferred(h *db.Handle, worldMin int) error` (обёртка над `fireDeferred`, тело не менять); `internal/webapi/e2e_clock.go:55-76` — `fireDueWorlds` перевести на `turn.FireDeferred`, мировую минуту собирать через `turn.WorldMinute`/`WorldClock` из `world_meta.world_started_at` (e2e-часы testkit стоят на Unix-эпохе — сверить шкалу с контрактом `due_day`, сценарий INT-2 должен остаться зелёным); `internal/paganel/corridor.go:36-37` — комментарий больше не ссылается на `workshop.DeferredKindCorridorStop` (константа исчезает). Проверить `go build -tags e2e ./...` и зелёность `e2e/int2_pause_test.go` (запуск e2e — по возможности: `go test -tags e2e ./internal/webapi/ -run TestInt2 -count=1 -timeout 10m`, нужен лемматизатор).
- **Писатель:** нет.
- **Шаги:** 1) удалить deferred.go/тест; 2) экспорт FireDeferred; 3) e2e_clock на turn-путь; 4) комментарий в paganel; 5) e2e-сборка и INT-2 зелёные.
- **Проверка:** `cd engine && go build ./... && go build -tags e2e ./... && go test ./internal/workshop/ ./internal/turn/ -count=1` → exit 0 (плюс INT-2 при возможности).
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `turn/absence.go` — только экспорт-обёртка; `webapi/handlers_chat.go` (T-26-07), `webapi/routes.go` (T-26-09), `workshop/order_runner.go`/`queue.go` (T-26-05), `cmd/tns65/main.go`.

---

### T-26-07. Пробуждение: глава открывается репликой, ковка — воркером
- **Атомы:** D-018, D-020, D-076.
- **Выдержки атомов:**
  - D-018: `internal/webapi/handlers_chat.go:341` — `OpenChapter` зовётся лишь из `chelnokWakeup`; реплика игрока идёт через `EnsureSession` (:226-231) без главы, книга не растёт. Эскиз: открывать главу в обработчике реплики сразу после `EnsureSession`.
  - D-020: `internal/book/wake.go:243` `EnqueueWakeForge` без вызовов; `handlers_chat.go:345` (`DeliverWakeup` с пустым слотом, фактически :360); у `KindWakeup` нет исполнителя в мастерской. Эскиз: ставить `EnqueueWakeForge` при открытии главы + обработчик `KindWakeup`.
  - D-076: `internal/workshop/order_runner.go:32` — реестр без `KindWakeup`; запасной путь `scheduler.go:245` отдаёт payload слоту как промпт. Эскиз: исполнитель `KindWakeup` с узкой функцией записи пробуждения.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-08-internal-book.md`, `digest/modules/M-40-internal-webapi.md`.
- **Создаётся:** нет.
- **Правится:** `internal/webapi/handlers_chat.go` — после ответа `EnsureSession` (:228-231) открыть главу существующим хелпером `chatOpenChapter(h)` (:369-374); в `chelnokWakeup` `DeliverWakeup(..., nil, "")` (:360) — слот `workshop.GenerationSlot()` (паттерн turn/stages.go:231); блокирующий `DeliverWakeup` в `handleChatTurn` НЕ звать (пассивное ожидание 30 с, wake.go:316-319; у Челнока свои мгновенные часы); `internal/book/wake.go` — в INSERT-ветке `OpenChapter` (:194-205, после `LastInsertId`) вызов `EnqueueWakeForge(h, newID)` — только для новой главы (не идемпотентен по очереди: каждый вызов — новая строка `workshop_queue`, :239-246); при пустом singleton `workshop.Deps` (тесты book) — тихий no-op/лог, существующие тесты `wake_test`/`chapter_test`/`toc_test`/`publish_gate_test` должны остаться зелёными; новый `RunWakeupOrder(ctx, deps workshop.RunnerDeps, o *workshop.Order) (string, error)` — разбор `WakeForgePayload` (:125-127), `deps.Slot.Generate(ctx, "wakeup", wakePrompt(ch))` (образец — запасной путь `serveWakeup` :325-357), гейт `HasHooks` (:263), `ForgeWakeup`, `delivered_at`; `cmd/tns65/main.go` — регистрация `runners[workshop.KindWakeup] = book.RunWakeupOrder` (целевая форма в шапке плана; book уже импортируется main.go). Слот-фолбэк scheduler.go:249-251 не трогать — e2e `int12_workshop_test.go:221-273` гоняет wakeup через него и ассертит роль "wakeup" (свои раннеры там не ставятся); `webapi`-тест `TestChelnokWakeup` (handlers_chat_test.go:1149-1168) остаётся зелёным, пока singleton `workshop.Deps` в webapi-тестах пуст.
- **Писатель:** нет (писатели существующие: wakeups — forge, workshop_queue — core).
- **Шаги:** 1) глава открывается репликой (после EnsureSession); 2) `EnqueueWakeForge` из INSERT-ветки OpenChapter + тихий no-op без Deps; 3) слот в DeliverWakeup; 4) `book.RunWakeupOrder` + регистрация в main.go; 5) тесты: реплика без Челнока открывает главу; новая глава ставит заказ wakeup (при вломщённом singleton); раннер пишет пробуждение и `delivered_at`; старые тесты зелёные.
- **Проверка:** `cd engine && go build ./... && go test ./internal/book/ ./internal/webapi/ -count=1 -timeout 10m` (лемматизатор построить) → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `book/chapter.go`/`edits.go`/`publish_gate.go` (T-26-08); `workshop/order_runner.go` (RunnerDeps/реестр — см. шапку; раннер wakeup живёт в book, workshop не импортирует book); `webapi/routes.go` (T-26-09); `workshop/queue.go`/`scheduler.go` (T-26-05/06); `turn/stages.go`.

---

### T-26-08. Публикация глав: сборка при закрытии, гейт после редактора и правок
- **Атомы:** D-017.
- **Выдержки атомов:**
  - D-017: `internal/book/publish_gate.go:91` (`Process`), `AssembleChapter` (publish.go:32-65), `CanPublish` (:44-81), `Publish` — 0 прод-вызовов; закрытая глава навсегда остаётся closed, в содержании и окне книги только эпилоги. Эскиз: звать `AssembleChapter` при автозакрытии, `Process` — после задачи Редактора и правок, в мастерской или в ходе.
- **Зависит от:** нет (workshop → book запрещён — цикл; обёртки живут в book, регистрация в main.go).
- **Читать:** `digest/modules/M-08-internal-book.md`, `digest/facts/internal-book.json`.
- **Создаётся:** нет (допускается `internal/book/editor_runner.go`).
- **Правится:** `internal/book/chapter.go` — `AssembleChapter` в `AutoClose` (после заметки-сцены и `markAutoClose` :398-401, до `EnqueueEditorTask` :402) и в `Chapter.Close` (до `EnqueueEditorTask` :290; иначе задача edit падает в `readEditorSource` «нет собранной версии», workshop/editor.go:113-115); `internal/workshop/order_runner.go:14-22` — поле `Embedder models.Embedder` в `RunnerDeps` (для Process из раннера); новый `book.RunEditOrder(ctx, deps workshop.RunnerDeps, o *workshop.Order) (string, error)` — вызов `workshop.RunEditorTask` (editor_queue.go:89-103) как сейчас делает `RunEditorOrder`, затем `book.Process(ctx, h, deps.Embedder, chapterID)` (publish_gate.go:92-201: эмбеддер обязателен; неопубликовуемость — НЕ ошибка заказа: лог и done; публикация случится, когда гейт `CanPublish` удовлетворён — обе версии: редактора и игрока); `internal/book/edits.go` — в конце `ApplyPlayerEdits` (:117-121) вызов `Process` (сигнатуре добавить `embedder models.Embedder`; прод-вызывателей нет, правки тестов/e2e `book/edits_test.go`, `e2e/int6_cut_test.go` допустимы; `embedder == nil` → пропуск); `cmd/tns65/main.go` — `runners[workshop.KindEdit] = book.RunEditOrder` + `Embedder: w.embedder` в литерале RunnerDeps (целевая форма в шапке; воркер уже держит эмбеддер). `CanPublish` не ослаблять (гейт «версии редактора и игрока + непустой digest» — умысел, правки игрока подключаются волной webapi-каркаса D-022).
- **Писатель:** нет (Publish/Process пишут существующими писателями).
- **Шаги:** 1) AssembleChapter при автозакрытии и явном закрытии; 2) Embedder в RunnerDeps; 3) `book.RunEditOrder` + регистрация; 4) Process в конце ApplyPlayerEdits; 5) тесты: автозакрытие собирает v1 (edited_by=NULL, published=0); после раннера редактора с последующими правками игрока глава публикуется (published=1, в `List` видна); без правок игрока — гейт держит и не валит заказ.
- **Проверка:** `cd engine && go build ./... && go test ./internal/book/ ./internal/workshop/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `webapi/handlers_chat.go` (T-26-07); `book/wake.go` (T-26-07) — обёртка живёт в новом файле/chapter.go/publish_gate.go; `order_runner.go` — только `RunnerDeps` (:14-22) и НЕТ правок тел раннеров T-26-05 (KindEdit-раннер заменяется регистрацией из main.go, сам `RunEditorOrder` в реестре остаётся как был); `main.go` — строки по целевой форме в шапке; `turn/stages.go` не трогать (закрытие уже проводит T-25-03).

---

### T-26-09. Маршруты: окно книги и выбор финала
- **Атомы:** D-060, D-052.
- **Выдержки атомов:**
  - D-060: `internal/webapi/handlers_book.go:19-22` — константы путей окна (`/api/book/window`, `/digest`, `/censor-cuts`, `/export`); `routes.go:65` routeSpecs без `/api/book/*`; фронт зовёт окно (`web/static/app.js:1798`) и выгрузку (:1874-1877). Хэндлеры и тесты есть. Эскиз: внести пути в routeSpecs и ROUTES.md; тест «каждый путь из app.js есть в таблице маршрутов».
  - D-052: `internal/turn/stages.go:1053` `ChooseFinale` (пути `accept|replay|new_world` :1000-1006; слой finale; «не ждёт выбора» :1059) — 0 прод-потребителей; меню финала показывается игроку текстом. Эскиз: добавить обработчик webapi, зовущий `ChooseFinale`.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-40-internal-webapi.md`, `digest/modules/M-38-internal-turn.md`.
- **Создаётся:** `engine/internal/webapi/handlers_finale.go` — POST `{"world","path","epilogue"?,"peak"?}` → `resolveWorld` → `openChatWriter` (образец `handleChatTurn`, handlers_chat.go:182-215, сам файл не правя) → `turn.ChooseFinale(h, turn.FinalePath(path), epilogue, peak, "")`; «открытый финал не ждёт выбора» → 409; остальные ошибки → 400/500 по образцам пакета.
- **Правится:** `internal/webapi/routes.go` — в `routeSpecs` (:65-133) добавить `GET /api/book/window`, `GET /api/book/digest`, `GET /api/book/censor-cuts`, `GET /api/book/export` и `POST /api/turn/finale` (константы handlers_book.go:19-22; порядок строк = порядок в блоке ```routes); `internal/webapi/ROUTES.md` — 5 строк в таблицу и 5 в fenced-блок (тест `TestRouteTable` — строгое DeepEqual по порядку, `TestRouteTablePaths` ловит лишние строки; правки атомарны); новый тест в `handlers_routes_test.go` или `server_test.go`: прочитать `web/static/app.js` через `web.FS`, извлечь литералы `/api/...`, нормализовать (срезать `?query`, конкатенации вида `"/api/mcp/source/"+id` и префиксы `/api/scene/`, `/api/book/export?...`) и сверить: каждый статический путь из app.js есть в `routeLines`, динамические — матчятся префиксом известного маршрута/белого списка. `turn/stages.go` не менять (`ChooseFinale` готов).
- **Писатель:** нет.
- **Шаги:** 1) 5 маршрутов в routeSpecs; 2) ROUTES.md (обе таблицы, порядок); 3) обработчик финала в новом файле; 4) тест app.js↔routeSpecs; 5) тест обработчика: выбор применяется (`book.SaveEpilogue`/`MarkPeak` для accept, слой finale меняется), 409 когда меню не открыто.
- **Проверка:** `cd engine && go test ./internal/webapi/ -count=1 -timeout 10m` (лемматизатор построить) → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `webapi/handlers_chat.go` (T-26-07 — хелперы пакета только читаются); глобусы `mcpHub`/`chatHub`/`restoreActiveWorld` (routes.go:66-68, :160 — D-065); `webapi/e2e_clock.go` (T-26-06); `book/wake.go`, `workshop`, `turn/stages.go`.

---
