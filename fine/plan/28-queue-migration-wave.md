# План волны T28 «Миграция очереди мастерской» (T-28-01…T-28-04)

REG-T28, 29.11.2026. Источник — реестр долга `digest/90-DEBT.md` (ветка
`digest-spike`, дерево чистое): записи D-095, D-096, D-097, D-099. D-099
закрывается как подмножество миграции (priority удаляется, отдельный код
приоритета не нужен). Контекст модуля — `digest/modules/M-41-internal-workshop.md`.

Три этапа. **Этап 1** — T-28-01 одна (схема получает новые колонки, старые
колонки ещё живы). **Этап 2** — T-28-02 и T-28-03 параллельно (файлы не
пересекаются: queue/order_runner против scheduler/pause/forge_plan/pythia/
complement/sediment_run/main и их тестов). **Этап 3** — T-28-04 после слияния
этапа 2: удаление старых колонок и всей priority/step-проводки, финальные тесты.

Поведенческие решения волны (из разведки):

- `not_before` — срок готовности строки, `TEXT NOT NULL` в RFC3339 UTC.
  Считается как `created_at + kindDelay(kind)`. Текущая политика — `kindDelay`
  равен 0 для всех видов, поэтому порядок по `not_before ASC` совпадает с FIFO
  по `created_at`; колонка остаётся каноническим «готов не раньше», будущие
  виды могут задать ненулевую задержку.
- `min_idle` — порог простоя мира для вида. Хранится **картой в Go**
  (`kindMinIdle`), а не колонкой строки: порог — политика вида, одинаковая для
  всех строк, а `Kinds` — закрытый реестр, сверяемый с CHECK миграции. Хранение
  в каждой строке дублировало бы политику и требовало бы миграции/backfill при
  тюнинге. Минимальное изменение кода — одна карта в `scheduler.go`.
- Таблица порогов (минуты, сравнение `idle >= minIdle`):
  - `forge_plan`: 10 — лёгкая подготовка без прозы, как сейчас `PauseLight`.
  - `style`: 60 — лёгкая проза, как сейчас `PauseMedium`.
  - все прочие (анализ, edit, wakeup, complement, horoscope, epoch, sediment):
    180 — тяжёлые работы, как сейчас `PauseHeavy`/`PauseNight`.
  Границы 60/180/480 становятся включительными; старая логика на ровно
  1 ч/3 ч/8 ч отличалась на секунду (PauseStepFor), эта разница принимается.
- Ночное окно остаётся булевым расчётом, а не пятым состоянием паузы:
  `NightWindow(idle, chapterClosed) = idle >= 8h && chapterClosed`. Для плана
  ковки (`ApplyForgePlan`) и Пифии (`RunNightPythia`) этого достаточно.
  `HeavyWindow(idle, chapterClosed) = idle >= 3h && !NightWindow(...)`
  сохраняет текущее поведение доковки: complement ставится на тяжёлой ступени,
  но не в ночном окне.
- Уборка (D-096): в конце тика воркер вызывает `Scheduler.Prune` и удаляет
  `status IN ('done','failed') AND finished_at IS NOT NULL AND finished_at <
  cutoff`, `cutoff = now - 7 суток`. Живые `queued/running` и `cancelled` не
  трогаются; журнал и недавние `done/failed` (их читают `LiveHoroscopeTopic`,
  `planTargetsFromOrder`, `turnSceneTags`, `/api/state`-снимок) сохраняются.
- Ключ уникальности (D-097): колонка `key TEXT` (NULL для не-дедуп заказов),
  частичный уникальный индекс только по живым строкам:
  `CREATE UNIQUE INDEX ... ON workshop_queue(key) WHERE status IN
  ('queued','running')`. `ensureOrderOnce` переводится на
  `INSERT ... ON CONFLICT(key) WHERE status IN ('queued','running') DO NOTHING`
  и проверку `RowsAffected`. Ключи: `birth:analysis`, `birth:forge_plan`,
  `epoch`, `style`. Дедуп horoscope/complement остаётся прежним
  COUNT-by-payload (вне этой волны).
- D-099: `priority` и `ORDER BY priority DESC` удаляются. Выборка:
  `status='queued' AND not_before <= now ORDER BY not_before ASC, created_at ASC,
  id ASC`, затем в цикле `idle >= minIdle(kind)`. `RunSedimentOrder` больше не
  пишет priority; `applySedimentLuck` и priority-проводка (`PriorityFunc`,
  `Pipeline.Priority`, `NewPipeline`-аргумент priority, `book.SedimentPriority`)
  удаляются; `like` перестаёт влиять на порядок, `dislike` по-прежнему
  отклоняет сцену через `sediment.SignalGate`.

---

### T-28-01. Схема: key, not_before и частичная уникальность живых строк
- **Атомы:** D-095, D-097 (подготовка схемы).
- **Выдержки атомов:**
  - `engine/internal/db/schema/world/0003_workshop_queue.sql:1-14` — таблица
    `workshop_queue` без `key`/`not_before`.
  - `engine/internal/db/migrate.go:30-97` — миграции применяются по ведущему
    номеру файла; править 0003 нельзя (уже применён), нужен новый файл 0016.
  - `engine/internal/db/world_test.go:101` — `wantMigs` перечисляет 15 мировых
    миграций; новую нужно внести в список.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-41-internal-workshop.md`,
  `engine/internal/db/migrate.go`, `engine/internal/db/world_test.go`.
- **Создаётся:** `engine/internal/db/schema/world/0016_workshop_queue_fields.sql`:
  ```sql
  ALTER TABLE workshop_queue ADD COLUMN key TEXT;
  ALTER TABLE workshop_queue ADD COLUMN not_before TEXT NOT NULL DEFAULT '';
  UPDATE workshop_queue SET not_before = created_at WHERE not_before = '';
  CREATE UNIQUE INDEX workshop_queue_live_key_idx
      ON workshop_queue(key) WHERE status IN ('queued','running');
  ```
- **Правится:** `engine/internal/db/world_test.go:101` — добавить
  `{16, "0016_workshop_queue_fields"}`; рядом с тестом миграций добавить
  `TestWorldWorkshopQueueFieldsMigration`: после `Migrate(world, shared)`
  проверить колонки `key`/`not_before`, а на индексе — две живые строки с
  одинаковым `key` отвергаются, одинаковый `key` в `done` не конфликтует.
- **Писатель:** нет.
- **Шаги:** 1) файл 0016; 2) `wantMigs` + тест миграции; 3) прогнать пакетные
  тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/db/... ./internal/workshop/... -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** код `internal/workshop/*` не менять (только прогон тестов);
  T-28-02/T-28-03 ждут этой схемы; старые колонки `priority`/`step` не трогать —
  их удалит T-28-04.

---

### T-28-02. Очередь: дедуп через key, строки получают not_before
- **Атомы:** D-097; подготовка D-095 (not_before).
- **Выдержки атомов:**
  - `engine/internal/workshop/queue.go:228-239` — `enqueue` пишет
    `priority/status/step/resumable/attempts/created_at`, новых колонок нет.
  - `engine/internal/workshop/queue.go:315-330` — `ensureOrderOnce` делает
    `COUNT(*)` по виду, проверка и вставка не атомарны.
  - `engine/internal/workshop/queue.go:259-283` — `EnqueueBirthOrders` ставит
    analysis/forge_plan через `enqueueOnce` без ключа.
  - `engine/internal/workshop/order_runner.go:77-96` — `EnsureEpochDemand`/
    `EnsureStyleDemand` зовут `ensureOrderOnce` со `StepHeavy`/`StepLight`.
- **Зависит от:** T-28-01 (колонки `key`/`not_before` и индекс уже есть).
- **Читать:** `digest/modules/M-41-internal-workshop.md`,
  `engine/internal/workshop/queue.go`, `engine/internal/workshop/order_runner.go`.
- **Создаётся:** нет.
- **Правится:** `engine/internal/workshop/queue.go` — приватный
  `enqueueKeyed(h, kind, step, provider, key, payload)` и публичный `Enqueue`
  (key пустой); INSERT добавляет `key` и `not_before` (пока сохраняет
  `priority`/`step`, их уберёт T-28-04). `not_before = nowUTC()` (RFC3339 UTC),
  `kindDelay` — карта с нулями для всех видов (место для будущих задержек).
  `ensureOrderOnce`/`enqueueOnce` принимают `key` и выполняют
  `INSERT ... ON CONFLICT(key) WHERE status IN ('queued','running') DO NOTHING`
  с проверкой `RowsAffected`; ключи `birth:analysis`, `birth:forge_plan`,
  `epoch`, `style`. `order_runner.go` — обновить вызовы
  `ensureOrderOnce(..., key, payload)`. Тест `queue_test.go` — переписать
  `TestQueueKinds`/`TestEnsureEpochStyleDemand` под новые INSERT-колонки и
  добавить: повтор живой постановки с тем же key не создаёт строку, после
  `done` тот же key можно поставить снова.
- **Писатель:** нет.
- **Шаги:** 1) `enqueueKeyed` + `not_before`; 2) `ensureOrderOnce` на конфликте;
  3) ключи в `EnqueueBirthOrders` и спросе epoch/style; 4) тесты дедупа.
- **Проверка:** `cd engine && go build ./... && go test ./internal/workshop/... -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `scheduler.go`/`pause.go`/`forge_plan.go`/`pythia.go`/
  `complement.go`/`sediment_run.go` и `cmd/tns65/main.go` — их правит T-28-03;
  `queue.go`/`order_runner.go` T-28-03 не трогает. Старые колонки не удалять.

---

### T-28-03. Планировщик: min_idle/not_before вместо ступеней и priority
- **Атомы:** D-095, D-099, D-096 (уборка).
- **Выдержки атомов:**
  - `engine/internal/workshop/scheduler.go:90-95` `SetChapterClosed`,
    `scheduler.go:98-116` `Step()`, `scheduler.go:124-160` выборка
    `ORDER BY priority DESC` и `CanRun`, `scheduler.go:172-184` `Run`.
  - `engine/internal/workshop/pause.go:11-18,34-49,124-150` — пятиступенчатая
    пауза, `StepAllowed`, `KindHasProse`, `CanRun`.
  - `engine/internal/workshop/forge_plan.go:69-83,137-169` — `PlanForge`/
    `ApplyForgePlan` принимают `PauseStep`.
  - `engine/internal/workshop/pythia.go:123-133` — `RunNightPythia(pause)`.
  - `engine/internal/workshop/complement.go:50-78,86-108` — доковка по
    `PauseStep`.
  - `engine/internal/workshop/sediment_run.go:103-110` — `UPDATE priority`;
    `sediment_run.go:145-169` — `applySedimentLuck`.
  - `engine/cmd/tns65/main.go:824-878` — тик воркера читает `sched.Step()` и
    зовёт `SetChapterClosed`; `main.go:956-979` — сборка планировщика.
- **Зависит от:** T-28-01, T-28-02 — второй этап волны, после их слияния.
- **Читать:** `digest/modules/M-41-internal-workshop.md`,
  `engine/internal/workshop/scheduler.go`, `pause.go`, `forge_plan.go`,
  `pythia.go`, `complement.go`, `sediment_run.go`, `engine/cmd/tns65/main.go`.
- **Создаётся:** нет.
- **Правится:**
  `engine/internal/workshop/pause.go` — удалить `PauseStep`, `PauseStepFor`,
  `StepAllowed`, `KindHasProse`, `CanRun` и `PauseTimer.Step`; оставить
  `PauseTimer`/`SetLastActive`/`MarkActive`/`Silence`, добавить `Now`.
  `scheduler.go` — убрать `chapterClosed`/`lastStep`/`SetChapterClosed`/`Step`;
  ввести `Idle()`, `Now()`, `Run(ctx, chapterClosed)`, `Next(chapterClosed)`;
  `kindMinIdle` (forge_plan 10m, style 1h, default 3h); выборка
  `WHERE status='queued' AND not_before <= ? ORDER BY not_before ASC,
  created_at ASC, id ASC` с фильтром `idle >= minIdle(kind)` в цикле; убрать
  особый случай sediment; `Order` без `Step`/`Priority`, с `NotBefore`.
  `scheduler.go` — метод `Prune` (D-096): `DELETE ... WHERE status IN
  ('done','failed') AND finished_at IS NOT NULL AND finished_at < cutoff`,
  cutoff = `Now()-7 суток`; вызывается воркером после `Run`.
  `forge_plan.go` — `PlanForge(night bool, made, queued)`,
  `ApplyForgePlan(h, night bool, now)`.
  `pythia.go` — `RunNightPythia(world, lit, night bool)`.
  `complement.go` — `EnsureComplementOrder(..., heavy bool)`,
  `EnsureComplementDemand(..., heavy bool)`.
  `sediment_run.go` — удалить `UPDATE priority` и блок
  `applySedimentLuck`/`sedimentLuck*`/`sceneDay`/`logLuckFailure`/
  `worldForgeHandle`; сигналы по-прежнему читать и отклонять dislike
  (`sediment.SignalGate` пока остаётся, полное удаление priority-API — T-28-04).
  `cmd/tns65/main.go:824-878` — в тике считать
  `idle := w.sched.Idle()`, `closed := chapterClosed(w.world)`,
  `night := workshop.NightWindow(idle, closed)`,
  `heavy := workshop.HeavyWindow(idle, closed)`; вызывать
  `w.sched.Run(ctx, closed)`, `ApplyForgePlan(w.world, night, now)`,
  `ensureComplementDemand(w.world, heavy)`, `RunNightPythia(w.world, w.lit,
  night)`, после — `w.sched.Prune(ctx)`; убрать `SetChapterClosed`.
  Тесты под новую модель (перечислить, не ослаблять):
  `engine/internal/workshop/pause_test.go` — `TestPauseBoundaries`,
  `TestPauseSteps`, `TestPauseFromLastActive`, `TestSchedulerOrder`;
  `scheduler_test.go` — `TestSchedulerWorker`, `TestSchedulerSedimentOutcome`,
  `TestSchedulerWorkerNoWorld`, `TestSchedulerOrderLifecycle`,
  `TestSchedulerOrderFailure`, `TestSchedulerKindDispatch`,
  `TestSchedulerNightPythia`; `forge_plan_test.go` — `TestForgePlanDayNight`,
  `TestApplyForgePlan`, `TestApplyForgePlanOrder`;
  `complement_test.go` — `TestComplement`, `TestComplementHeavyDemand`;
  `sediment_run_test.go` — `TestSedimentRun`, `TestSedimentRemelt` (и удалить
  `TestSedimentPriorityFromPeaksAndLuck` — priority больше нет);
  `engine/internal/book/chapter_test.go:429-434` — ночное окно через
  `NightWindow`/`Idle`, не `Step`; `engine/e2e/int12_workshop_test.go:235-262` —
  то же под `-tags e2e`.
- **Писатель:** нет.
- **Шаги:** 1) `pause.go`/`scheduler.go` гейт и выборка; 2) `Prune`; 3)
  forge/pythia/complement/main на булевы окна; 4) sediment_run без priority;
  5) переписать перечисленные тесты.
- **Проверка:** `cd engine && go build ./... && go build -tags e2e ./... && go test ./internal/workshop/... ./internal/book/... -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `queue.go`/`order_runner.go` (T-28-02); старые колонки
  `priority`/`step` в схеме и INSERT-вызовах не удалять — это T-28-04;
  `internal/sediment/*` и `internal/book/epilogue.go` не трогать (полное
  удаление priority-API — T-28-04).

---

### T-28-04. Финал: удаление priority/step, единая постановка и чистка тестов
- **Атомы:** D-095, D-096, D-097, D-099 (закрытие).
- **Выдержки атомов:**
  - `engine/internal/workshop/queue.go:56-80` — `Step`/`KindPriority`
    подлежат удалению; `Enqueue` всё ещё принимает `step`.
  - `engine/internal/workshop/editor_queue.go:42-45,61-66` — прямой INSERT с
    `priority`/`step` и `ORDER BY priority`.
  - `engine/internal/workshop/sediment_run.go` — priority-UPDATE уже снят в
    T-28-03; остаётся priority-API в `sediment`/`book`.
  - Прямые вызовы `Enqueue(..., step, ...)`:
    `engine/internal/book/wake.go:253`, `engine/internal/turn/stream.go:164`,
    `engine/internal/turn/timejump.go:368`, `engine/internal/workshop/
    complement.go:75`, `engine/internal/workshop/horoscope.go:116`.
  - `engine/internal/sediment/pipeline.go:19-41` — `PriorityFunc` и аргумент
    priority; `engine/internal/sediment/signal.go:97-140` — priority-расчёт;
    `engine/internal/book/epilogue.go:167-183` — `SedimentPriority`.
- **Зависит от:** T-28-02 и T-28-03 — третий этап волны: запуск после их
  слияния, ворктрю берётся от слитого digest-spike.
- **Читать:** `digest/modules/M-41-internal-workshop.md`, все правимые файлы
  ниже.
- **Создаётся:** `engine/internal/db/schema/world/0017_workshop_queue_drop.sql`:
  ```sql
  ALTER TABLE workshop_queue DROP COLUMN priority;
  ALTER TABLE workshop_queue DROP COLUMN step;
  ```
- **Правится:**
  `engine/internal/db/world_test.go` — `wantMigs` дополнить
  `{17, "0017_workshop_queue_drop"}`; обновить контракт колонок.
  `engine/internal/workshop/queue.go` — удалить `Step`, `StepLight`,
  `StepHeavy`, `KindPriority`, `defaultPriority`; `Enqueue(h, kind, provider,
  payload)` и `enqueueKeyed` без `step`/`priority`; обновить `EnqueueBirthOrders`
  и комментарий о CHECK.
  `engine/internal/workshop/order_runner.go` — вызовы `ensureOrderOnce` без
  step.
  `engine/internal/workshop/complement.go`, `horoscope.go`,
  `engine/internal/book/wake.go`, `engine/internal/turn/stream.go`,
  `engine/internal/turn/timejump.go` — убрать аргумент step у `Enqueue`.
  `engine/internal/workshop/editor_queue.go` — INSERT без `priority`/`step`,
  с `key` (NULL) и `not_before`; `DequeueEditorTask` сортировать по
  `not_before ASC, created_at ASC, id ASC`.
  `engine/internal/sediment/pipeline.go` — убрать `PriorityFunc`, поле
  `Priority` и priority-аргумент `NewPipeline`; `signal.go` — `SignalGate`
  возвращает только `error` (dislike-гейт), удалить
  `sedimentBasePriority`/`likePriorityBoost` и провайдер.
  `engine/internal/book/epilogue.go` — удалить `SedimentPriority` и
  peak-priority-константы.
  `engine/cmd/tns65/main.go:975` — `sediment.NewPipeline(...)` без
  `book.SedimentPriority`.
  Тесты (финал, не ослаблять): все SQL-INSERT в
  `queue_test.go`, `scheduler_test.go`, `forge_plan_test.go`,
  `complement_test.go`, `sediment_run_test.go`, `editor_queue_test.go`,
  `e2e/int12_workshop_test.go` переписать на колонки
  `key/not_before` (без `priority/step`); `turn/stream_test.go:169-174`
  (`TestStream/невошедшая ветка...`) проверять `kind/payload_json`, а не
  priority; `TestSedimentCandidateTagsReachBank` — `NewPipeline` без priority;
  `sediment/signal_test.go`, `pipeline_test.go`, `prefilter_test.go`,
  `write_test.go`, `paganel/prefilter_test.go` — под новый `NewPipeline` и
  `SignalGate`; `book/epilogue_test.go` — удалить проверки `SedimentPriority`;
  `workshop/sediment_run_test.go` — тест dislike-отказа вместо удалённого
  priority-теста.
- **Писатель:** нет.
- **Шаги:** 1) миграция 0017 + db-тесты; 2) queue.go/order_runner/editor_queue
  и все `Enqueue`-вызовы без step; 3) удаление priority-API в sediment/book и
  main; 4) финальные тесты всех затронутых пакетов.
- **Проверка:** `cd engine && go build ./... && go build -tags e2e ./... && go test ./internal/db/... ./internal/workshop/... ./internal/sediment/... ./internal/turn/... ./internal/book/... ./internal/paganel/... -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** идёт третьим этапом — до запуска T-28-02/T-28-03 слиты;
  D-098, D-100, D-101 не трогать; `internal/webapi/*` не менять (интерфейс
  `WorkshopScheduler.MarkActive` остаётся).
