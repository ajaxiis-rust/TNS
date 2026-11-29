# План: единая линия main — перенос закладки дистилляции (T-22) и гигиена веток

Дата: 28.11.2026. Регистрация: REG-T22 (ledger). Источник-закладка: ветка
`dry/16-distillation-full` (верх `50235e7`), ответвление от `34929fb`.

## Контекст: почему «слить ветки» нельзя, а «перенести задачи» можно

- `main` и `dry/16-distillation-full` разошлись от `34929fb`: main +180 коммитов
  на 28.11 (T-17/T-19/T-20/T-21), закладка +116 (T-14/T-16, МК-1…6, Шаги 1–5).
- Полный `git merge` закладки в main даёт **62 конфликтных файла** (merge-tree):
  `main.go`, `config.yaml`, почти весь `internal/workshop`, `webapi`, `turn`
  и половина `DOCS/`. Cherry-pick подряд ломается на первом коммите `eb2df4c`
  (конфликт `engine/web/manifest.json`).
- `git cherry`: **115 из 116 коммитов закладки отсутствуют в main**
  (patch-id); совпал только `02755d9` (T-16-08, вытеснён эволюцией main).
  Короткая `dry/16-distillation` уже целиком в main по предку (merge-base =
  её верх `e0f5be1`) — прирост даёт только ветка `-full`.
- В main проверка №8 docs-check (линейность планов, T-16-08) уже живёт в
  эволюционировавшем виде (T-17-08: топологическая перенумерация, без изъятий) —
  переносить `02755d9` отдельно не нужно.
- Реально недостающее (diff main → закладка, `--diff-filter=A`): **37 новых
  файлов engine/ (+5 582 строк)** — пакеты `namepool`, `psychotype`,
  `birth/analysis.go`, `cast/build.go`, `deepread/window.go`,
  `workshop/{recorder,birth_orders,prompt_json}.go`, `turn/psychotype_drift.go`,
  `version.String()`, три миграции БД — плюс врезки-проводки в 106 общих
  файлах, изменённых обеими сторонами (engine 61); след закладки от точки
  ветвления — 232 файла, +19 921/−1 798 (двусторонний дифф main↔закладка —
  426 файлов; main — всегда база слияния).

## Архитектурное решение

1. **main — единственная линия интеграции.** Волны живут в коротких ветках
   `dry/N-<тема>`, вливаются fast-forward после зелёного `gates.sh`.
   Долгоживущие параллельные линии запрещены: расхождение >50 коммитов
   считается аварийным сигналом.
2. **Закладки — тегами, не ветками.** `dry/16-distillation-full` помечается
   тегом `backup/distillation-full-20261121` и остаётся до закрытия T-23 (фичи
   закладки); после — ветки удаляются, тег хранит историю. Перенос работы из
   закладки — только задачами плана с источником-коммитом (как T-15-01/6d45356).
3. **Перенос = задача, не мерж.** Каждая задача: взять `git show
   dry/16-distillation-full:<файл>` за основу, вписать в main-версии общих
   файлов (main всегда база), принести тесты закладки, прогнать свой гейт.
   Мерж-конфликты общих файлов решаются вручную по правилу «main-проводки
   T-20/T-21 неприкосновенны, добавляется переносимое».
4. **Миграции перенумеровываются.** Номера закладки заняты в main другими
   миграциями (см. D-22-1). Перенос без перенумерации невозможен.

## Решения владельца (D-22-2, D-22-4, D-22-6 закрыты 28.11; остальные — рекомендации до старта волны)

- **D-22-1 (миграции).** literary: `0007_pool_names` (закладка) → **0009**,
  `0008_character_forms` → **0010**; world: закладочная 0013 распадается —
  `player_profile` не создаётся (D-22-2), остаётся только
  `ALTER book_claim ADD kind` → **0014_book_claim_kind**. Рекомендация: да —
  номера 0007/0008/0013 в main заняты (`gefest_rename`, `bank_tags`,
  `player_atlas`).
- **D-22-2 (психопрофиль, решено и уточнено 28.11).** Две сущности, одна
  таблица. `player_atlas` (main, T-17-04) остаётся журналом наблюдений Пифии:
  строка на паттерн, `psychotype` — снимок первого вычисления (W-12.4),
  `habits` пополняются. Живой профиль — слой `profile` в существующей
  `character_layers` (рядом с `state`/`will`/`tools`): оси, 14 метрик, голос;
  код выводится из знаков осей детерминированно. Его пишет анализ рождения
  (T-22-13), метрики обновляет дрейф (T-22-15), матрица весов лежит в
  `world_meta.psychotype_matrix`. `characters.psychotype` остаётся архетипом
  героя для каста и слоёв NPC. Новой таблицы `player_profile` нет: четвёртая
  копия психотипа не появляется, миграция 0014 нужна только под
  `book_claim.kind`.
- **D-22-3 (анкета).** Поле `favorite_books` (T-19-06, рабочее в main)
  сохраняется; анализ двух текстов добавляет психотип и банк заявки, анкету
  не сужает. Рекомендация: сохранить оба источника.
- **D-22-4 (МК-6 общая литбаза, решено 28.11).** Канон уже вынес
  литературную базу из мира: DEC-5 от 21.11, атом B-03.7 и DOCS/07 (T-17-07,
  `881609e`) говорят «в папке мира только мир», литературная база одна на
  инстанс, сид — из языкового пакета. Код main отстал от канона: рождение и
  webapi открывают `worlds/<slug>/literary.db` (`main.go:778,968`,
  `handlers_mcp.go:79`). Волна сначала приводит код к канону задачей T-22-00
  (перенос `5a8d620`: `world_db/literary.db`, идемпотентное создание, сид по
  языку, upsert книги по `shelf_id`, `birth/shared_literary_test.go`; два
  теста на `namepool` — в T-22-07), и только после этого namepool
  (T-22-05…07) пишет в общий `pool_names`. Прод-базу `kventin` переводим
  вручную по чеклисту `5a8d620`; удаление мира книги не стирает.
- **D-22-5 (ветки).** Слитые ветки (ahead=0) удалить после тегов-меток;
  `dry/full-fixes` и `dry/16-distillation-full` — под тегом закладки до
  закрытия T-23 (фичи закладки), затем удалить. Рекомендация: да (см. T-22-16).
- **D-22-6 (слияние алиасов, решено 28.11).** Принимается политика закладки:
  `alias_auto_merge: false` (пары решает слот), `alias_cosine: 0.92`
  (калибровка 17.11, книги 10 и 12), `alias_min_mentions: 2`, полоса
  `0.87…0.92` уходит в `BuildDisputes`; автослияние остаётся переключателем на
  мир. Основания: main сливает на 0.90 (0.85 + 0.05) без гарда, а порог 0.85
  пришёл из T-14-05 (салиентность), не из калибровки алиасов; совпавшие окна
  дают косинус 1.0; ложное слияние необратимо до повторной ковки, а МК-3 в
  main нет. Источники: `5f3ce64` (T-14-24), `d5c7b3a` (T-14-15), `ce352a4`
  (T-14-29).

## Подготовка. Канон DEC-5: общая литературная база (T-22-00)

### T-22-00. МК-6: код к канону — `world_db/literary.db`

- Суть: привести код к канону 21.11 (DEC-5, атом B-03.7, DOCS/07): литературная
  база одна на инстанс `world_db/literary.db`, папка мира держит только
  оперативную `<slug>.db`. Рождение создаёт и мигрирует общую базу
  идемпотентно; сид пакета — по языку (`forge_log kind='seed' AND log_path =
  <packDir>`), второй язык дополняет банк; книга-источник привязывается upsert
  по `shelf_id`; ковка, ход и удаление мира работают с общей базой, удаление
  мира книги не стирает. Задача идёт первой: T-22-05…07 и T-22-18 опираются на
  общий путь.
- Закладка: `5a8d620` (МК-6), регистрация `2bea5e2`.
- Файлы: `engine/internal/webapi/handlers_mcp.go` (`litDBPath` без слага),
  `handlers_atlas.go`, `engine/internal/birth/{birth,seed,isekai}.go`,
  `engine/cmd/tns65/main.go`, `engine/internal/turn/{pipeline,troupe}.go`,
  `engine/e2e/{int4_dimension,int5_routine}_test.go`,
  `engine/internal/birth/shared_literary_test.go`, тесты-подмены
  `handlers_{mcp,forge}_test.go`; доки `engine/ARCHITECTURE.md`,
  `DOCS/{00,01,02,04,05}`. Два теста, которым нужен пакет `namepool`
  (`cmd/tns65/shared_literary_test.go`, `webapi/shared_literary_test.go`),
  переносятся в T-22-07 вместе с проводкой пула.
- Проверка: `cd engine && go test ./internal/birth ./internal/webapi
  ./internal/turn ./internal/db -race -count=1` — PASS; два мира видят одну
  литературную базу (общая книга и пул имён); `bash scripts/gates.sh` —
  GATES_EXIT=0; живая база `kventin` переведена вручную, книги на месте.

> ✅ закрыт 2026-11-28 — коммит 7db00ee (общая literary.db инстанса, сид по языку, upsert shelf_id; ревью 2/3).

## Волна 1. Чистые переносы (новые файлы, общие файлы почти не трогаем)

### T-22-01. `version.String()`: строка сборки в бинарнике

- Суть: `tns65 --version` и журнал станции показывают «tns65 <версия> сборка
  <дата>»; значения прошиваются `-ldflags` через scripts/build.sh.
- Закладка: `3e66779` (T-14-31).
- Файлы: `engine/internal/version/version.go` (+~15 строк), `version_test.go`,
  `engine/cmd/tns65/main.go` (печать строки сборки), `engine/scripts/build.sh`.
- Проверка: `cd engine && go test ./internal/version -count=1` — PASS;
  `go run ./cmd/tns65 --version` печатает строку сборки.

> ✅ закрыт 2026-11-29 — коммит 8220ebc (version.String() в бинарнике, ldflags-прошивка версии и даты; ревью 1/3).

### T-22-02. Пакет `internal/psychotype`: весовая матрица хода

- Суть: детерминированный пересчёт профиля психотипа (метрики ∈ [−1,1]) в веса
  хода ∈ [0,1]; хранение в `world_meta.psychotype_matrix`. Ноль LLM (механика
  №15). Потребители подключаются в волне 5.
- Закладка: `ada986e` (Шаг 4).
- Файлы: `engine/internal/psychotype/psychotype.go` (61), `psychotype_test.go` (115).
- Проверка: `cd engine && go test ./internal/psychotype -count=1` — PASS
  (детерминизм, дефолт 0.5, чтение из world_meta, битый JSON).

> ✅ закрыт 2026-11-29 — коммит 978957c (весовая матрица хода психотипа из профиля в world_meta; ревью 1/3).

### T-22-03. `workshop/prompt_json`: строгий JSON-контракт промптов

- Суть: `JSONContract(fields)` строит контракт в промпте, `ParseJSONOutput`
  устойчиво разбирает ответ (markdown-ограждения, проза по краям). Переиспользуется
  `compose`/`complement` (промпт-контракт compose уже частично в main, 93bc2c0 —
  свести разбор на общий помощник).
- Закладка: `4d1a6bf` (МК-4.1).
- Файлы: `engine/internal/workshop/prompt_json.go` (96); правки вызовов в
  `compose.go`, `complement.go`, `epoch.go`, `horoscope.go`, `pythia.go`
  (контракт `JSONContract` в промпте, разбор ответа через `ParseJSONOutput`)
  и `generate.go` (флаг `JSONOutput` в `GenerateOptions`: JSON-роли не
  получают художественную рамку `ladderPrompt`). Ревизия 28.11 (вечер): МК-4.1
  в закладке перевёл все пять слотов; без этих врезок остаются голые
  `json.Unmarshal`, как в main сейчас.
- Проверка: `cd engine && go test ./internal/workshop -run 'TestCompose|TestComplement|TestPythia|TestEpoch|TestHoroscope' -count=1`
  — PASS; новые юниты контракта — PASS.

> ✅ закрыт 2026-11-29 — коммит cd264e5 (JSONContract/ParseJSONOutput в промптах пяти слотов, JSONOutput без рамки; ревью 1/3).

### T-22-04. `workshop/recorder`: счётчик вызовов/отказов слота + карточка MCP

- Суть: обёртка `SlotRecorder` вокруг слота мастерской считает вызовы и отказы
  (роль, сообщение, время); карточка книги в MCP показывает «ключ сохранён,
  а ковка стоит» (`slotErrorStats`). Проводка: `wireWorkshopSlot` возвращает
  рекордер; каскад на воркер и swarm-задачи — по типу возвращаемого значения.
- Закладка: `afdd922`, `7df7f67` (МК-1).
- Файлы: `engine/internal/workshop/recorder.go` (74), `recorder_test.go` (85),
  `engine/cmd/tns65/main.go` (`wireWorkshopSlot`), `engine/internal/webapi/handlers_mcp.go`.
- Проверка: `cd engine && go test ./internal/workshop -run TestSlotRecorder -count=1`
  — PASS; `go vet ./...` чисто; e2e Verne не упал.

> ✅ закрыт 2026-11-29 — коммит 34e8102 (счётчик вызовов/отказов слота и карточка MCP; ревью 1/3).

## Волна 2. Пул имён героев книг (namepool, общая литбаза)

### T-22-05. Миграция literary 0009: `pool_names` + писатель

- Суть: таблица `pool_names` (UNIQUE character_id, FK `book_character` ON DELETE
  CASCADE, индексы culture/desc_rating), перенумерована из закладочной 0007
  (D-22-1). Регистрация в реестре миграций `engine/ARCHITECTURE.md` (гейт №4).
- Закладка: `d597188` (МК-5).
- Файлы: `engine/internal/db/schema/literary/0009_pool_names.sql`,
  `literary/tables.txt`, `engine/internal/db/writers.go`
  (`{DBLiterary, "pool_names"}: WriterForge`), `engine/ARCHITECTURE.md`.
- Проверка: `cd engine && go test ./internal/db -count=1` — PASS;
  `bash scripts/docs-check.sh` — без DRIFT (реестр миграций).

> ✅ закрыт 2026-11-29 — коммит fd41a64 (таблица pool_names: UNIQUE, каскад, индексы, писатель Forge; ревью 1/3).

### T-22-06. Пакет `internal/namepool`: сбор и выбор имён

- Суть: `Fill(lit)` — героев книг общей литбазы (`world_db/literary.db`,
  T-22-00) в `pool_names` (идемпотентный upsert);
  `Pick(lit, culture, taken)` — имя по культуре мира с приоритетом полного
  описания; `DescRating`, `NameCulture`, `WorldCulture`.
- Закладка: `d597188` (МК-5).
- Файлы: `engine/internal/namepool/{pool,pick,culture}.go` (308) + тесты (280).
- Проверка: `cd engine && go test ./internal/namepool -count=1` — PASS
  (Fill идемпотентность, культура, занятые, исчерпание, nil-хэндл).

> ✅ закрыт 2026-11-29 — коммит 53944f1 (пул имён: Fill-апсерт в pool_names, Pick по культуре с приоритетом описания; ревью 1/3).

### T-22-07. Проводка пула: ковка заполняет, труппа выбирает

- Суть: `RunForgeBook` вызывает `namepool.Fill` после ковки книги; в
  `turn/troupe.go` `assignPoolName` для мира без книги-источника берёт
  `namepool.Pick` (fallback-цепочка «пул книг → base.<lang>.db», культура мира
  из `worldNaming()` по title/description/synopsis). Общая литературная база
  инстанса (D-22-4, T-22-00).
- Закладка: `d597188` (МК-5), проводка `5a8d620` (МК-6, T-22-00).
- Файлы: `engine/internal/workshop/forge_book.go`, `engine/internal/turn/troupe.go`,
  `engine/internal/turn/pipeline.go` (`troupeFor`), `engine/cmd/tns65/main.go`
  (`runNamePoolFill`), `engine/internal/turn/troupe_pool_test.go`,
  `engine/cmd/tns65/shared_literary_test.go`,
  `engine/internal/webapi/shared_literary_test.go`.
- Проверка: `cd engine && go test ./internal/turn ./internal/workshop ./cmd/tns65
  ./internal/webapi -race -count=1` — PASS; новый юнит fallback-цепочки имён —
  PASS; два мира видят общий пул.

> ✅ закрыт 2026-11-29 — коммит 200e9a7 (проводка пула: Fill после ковки, выбор труппой с fallback; ревью 1/3).

## Волна 3. Окна упоминаний deepread (окнные векторы)

### T-22-08. `deepread/window` + `configkeys` + поле Forms

- Суть: окно упоминания персонажа = 1–2 абзаца чанка (≤600 рун), а не весь
  чанк — чинит одинаковые векторы героев одного чанка (косинус 1.0 → ложное
  слияние алиасов, W-25.1). `configkeys.go` — строгий реестр ключей секции
  `deepread` с fail-fast на опечатки (5 парсеров). Поле `Candidate.Forms`
  (словоформы скана) + `CharacterConfig.WindowChars/WindowParagraphs` +
  миграция literary **0010** `character_forms` (ALTER `book_character` ADD
  `forms`, из закладочной 0008; D-22-1).
- Политика алиасов (D-22-6): `AliasMergeMode` (`alias_auto_merge`, по
  умолчанию false — пары решает слот), `alias_cosine: 0.92`,
  `alias_min_mentions: 2`; слияние при `cosine >= AliasCosine` работает только
  в режиме by-cosine, полоса `>= AliasCosine − 0.05` уходит в `BuildDisputes`.
  Действующие в main 0.85 (фактически 0.90) и отсутствие гарда заменяются.
- Закладка: `0c8da91` (T-14-14), `d5c7b3a` (T-14-15), `c209ace` (T-14-19),
  `13bdbde` (T-14-32), `5f3ce64` (T-14-24), `ce352a4` (T-14-29).
- Файлы: `engine/internal/deepread/{window,configkeys}.go` (216) + тесты (474),
  правки `characters.go` (Forms, Window*, `AliasMerge`, гард упоминаний),
  `engine/config.yaml` (`alias_auto_merge`, `alias_cosine`,
  `alias_min_mentions`, `slot_min_confidence`, `window_*`), `engine/internal/workshop/forge_book.go`
  (передача окон), `engine/internal/db/schema/literary/0010_character_forms.sql`,
  `literary/tables.txt`, `engine/ARCHITECTURE.md`.
- Проверка: `cd engine && go test ./internal/deepread -count=1` — PASS
  (окно по абзацам, гард упоминаний, fallback-вектор чанка, сплитSameChunk,
  режимы слияния и полоса спорных); docs-check — без DRIFT.

> ✅ закрыт 2026-11-29 — коммит dcb9c51 (окно абзацами, configkeys fail-fast, Forms, политика D-22-6; ревью 1/3).

### T-22-09. Врезка окон в `RunPipeline` с сохранением смыслового слоя

- Суть: вектор персонажа строится по тексту окна через эмбеддер; main-овый
  смысловой слой (`senses.go`, `senses_dispute.go`, T-15-02/T-20-03) и поле
  `RunInput.Embedder` (векторный счёт смыслов) сохраняются — семантику поля не
  подменять, окно векторизуется тем же эмбеддером отдельным вызовом. Фазы
  `Stage` в `forge_log` для карточки MCP. Спорные пары алиасов main уже
  передаёт в `BuildDisputes` (`run.go:432`); врезка сохраняет этот путь и
  дополняет его политикой D-22-6.
- Закладка: `0c8da91`, `afdd922` (фазы `Stage` и карточка MCP).
- Файлы: `engine/internal/deepread/run.go` (врезка, main за базу),
  `characters.go` (`AttachWindowVectors`), `dispute.go` (врезки закладки
  T-14-22: порог уверенности слияния `gateMergeConfidence` по
  `deepread.slot_min_confidence`, событие журнала `deepread.dispute`,
  состояние `low_confidence`, ранжирование `disputeKindRank`; main-овые
  `ResolveDisputes`/`ApplyDecision` — база, не замена). Ревизия 28.11 (вечер):
  без врезок dispute.go политика D-22-6 декларативна — решения ниже порога
  применяются и не журналируются.
- Проверка: `cd engine && go test ./internal/deepread ./internal/db -count=1`
  — PASS; смысловые юниты (`TestSenseDispute` и др.) не упали.

> ✅ закрыт 2026-11-29 — коммит 0af9160 (окна персонажей в RunPipeline эмбеддером, Stage-фазы, гард D-22-6 и журнал споров; ревью 1/3).

## Волна 4. Карта книги (cast): наполнитель, которого в main нет

### T-22-10. Волна `cast/scan`: словоформы, семьи имён, полные имена

- Суть: скан карты: склейка словоформ (`FoldNameForms`), словарь семей имён
  `packs/ru/names.txt` (T-14-28), полные имена «Имя Фамилия» — одна карточка,
  отчество не отдельный герой, нарицательные/топонимы не герои, стем 3 руны,
  census. `aliases` = только алиасы слияния, словоформы скана — в `forms`.
- Закладка: `62b6525`, `822bf4c`, `42f006f`, `3c0f562`, `e7a6995`, `57e2a04`,
  `c209ace` (T-14-16…19, 23, 25–28).
- Файлы: `engine/internal/cast/{scan,lang,store}.go` (+632/+101 строк),
  `engine/packs/ru/names.txt` (123), `packs/ru/manifest.json` (sha256),
  тесты `cast/*_test.go`.
- Проверка: `cd engine && go test ./internal/cast -count=1` — PASS; фикстура
  приёмки алиасов `testdata/alias-acceptance.json` — PASS.

> ✅ закрыт 2026-11-29 — коммит 26dfe1b (склейка словоформ, семьи имён, полные имена, отчество, ценз нарицательных; ревью 1/3).

### T-22-11. `cast/build`: оркестратор карты книги

- Суть: `Build(lit, opts)`: куски → Scan → Describe → ChunkRoles → строки
  литбазы с журналом (`EventCast*` — новые константы журнала) и ключом
  пересчёта `text_hash+dict_version` в `forge_log kind='cast'`; подтверждение
  героев по порогу упоминаний ≥3 (МК-5.1); версия словаря в forge_log.
- Закладка: `fdc5100` (МК-2), `afdcf04` (МК-5.1).
- Файлы: `engine/internal/cast/build.go` (549) + `build_test.go` (380),
  `engine/internal/journal/events.go` (+6 констант), `store.go` (Forms).
- Проверка: `cd engine && go test ./internal/cast -count=1` — PASS
  (карта синтетической книги, подтверждение, forms≠aliases).

> ✅ закрыт 2026-11-29 — коммит 6c29adf (оркестратор Build: карта книги, журнал cast.*, ключ пересчёта, порог упоминаний; ревью 1/3).

### T-22-12. Проводка карты в `RunForgeBook` + фазы прогресса

- Суть: `buildBookCast` вызывается между циклом чанков и deepread; лемматизатор
  — через адаптер `castLemmatizer`; `Stage`-фазы прогресса ковки в карточке MCP.
  main-овые `forge_plan`/`order_runner`/`bank_tags`/`ParamsSlot` не трогать.
- Закладка: `fdc5100`, `afdd922`.
- Файлы: `engine/internal/workshop/forge_book.go` (main за базой),
  `engine/internal/webapi/handlers_mcp.go`.
- Проверка: `cd engine && go test ./internal/workshop ./e2e -count=1` — PASS;
  живая ковка малой книги пишет строки `book_character`/`forge_log kind='cast'`.

> ✅ закрыт 2026-11-29 — коммит edb1011 (карта книги в RunForgeBook между чанками и разбором, фазы Stage в карточке MCP; ревью 1/3).

## Волна 5. Психотип: анализ рождения и дрейф хода

### T-22-13. `birth/analysis` + миграция world 0014_book_claim_kind

- Суть: строгий разбор JSON-ответа внешней LLM (психотип: 4 оси + 14 метрик из
  `data/metrics.json`, код из 16, голос мира; банк заявки/крючка/обещания) и
  запись: профиль → слой `profile` в `character_layers`, банк →
  `book_claim.kind`, матрица → `world_meta`. По D-22-2 живой профиль хранится
  слоем `profile` (оси, метрики, голос; код выводится из знаков осей),
  `player_atlas` и `characters.psychotype` задача не меняет. Миграция world
  **0014_book_claim_kind** — только `ALTER book_claim ADD kind` (D-22-1/-2/-3:
  favorite_books остаётся, таблица `player_profile` не создаётся).
- Закладка: `ada986e` (Шаг 4).
- Файлы: `engine/internal/birth/analysis.go` (292) + `analysis_test.go` (253),
  `engine/internal/db/schema/world/0014_book_claim_kind.sql`,
  `engine/ARCHITECTURE.md`; запись профиля — через `character_layers`
  (писатель core уже зарегистрирован).
- Проверка: `cd engine && go test ./internal/birth ./internal/db -count=1` —
  PASS (слой `profile` записан и читается, `book_claim.kind` работает на живой
  базе); docs-check — без DRIFT.

> ✅ закрыт 2026-11-29 — коммит 91edaa3 (разбор JSON: слой profile, банк book_claim.kind, матрица world_meta, миграция 0014; ревью 1/3).

### T-22-14. `workshop/birth_orders`: исполнение заказов рождения по модели T-21

- Суть: `ExecuteBirthOrders` — исполнитель заказов `analysis`/`forge_plan`.
  Встраивается в main-модель: статусы ведёт воркер (T-21-03 running→done/failed),
  исполнитель регистрируется по Kind в реестре T-21-04, а не немедленное
  исполнение при рождении. Промпт из пролога/описания/синопсиса, ответ — в
  checkpoint заказа и `world_meta`.
- Закладка: `ada986e` (Шаг 4), сплит `enqueue(..., attemptNow)` из `ada986e`.
- Файлы: `engine/internal/workshop/birth_orders.go` (200) + тесты (227),
  `queue.go`, `order_runner.go:29` (`NewOrderRunners()` — реестр исполнителей),
  `birth.go` (постановка).
- Проверка: `cd engine && go test ./internal/workshop ./internal/birth -count=1`
  — PASS (заказ queued→running→done, отказ растит attempts, без слота — queued).

> ✅ закрыт 2026-11-29 — коммит d0de2fa (исполнитель заказов рождения в реестре T-21-04, ответ в world_meta; ревью 1/3).

### T-22-15. `turn/psychotype_drift`: пассивная подстройка психотипа

- Суть: механика №39: после commit-стадии реплика игрока с шансом 0.15 двигает
  1–2 метрики на 0.05 (таблица 7 признаков: вопрос/приказ/план/…) и пересчитывает
  матрицу. Пишет метрики в слой `profile` таблицы `character_layers`
  (`DELETE`+`INSERT`, как `will`/`tools`), матрица — upsert в
  `world_meta.psychotype_matrix`. Оси и голос остаются снимком рождения, код
  выводится из знаков осей (D-22-2); `player_atlas` и `characters.psychotype`
  не трогаются. Стадия вставляется в main-реестр 18+ стадий одной строкой
  (после commit, перед audit); сбой записи ход не валит.
- Закладка: `e0d873e` (Шаг 5), `ada986e`.
- Файлы: `engine/internal/turn/psychotype_drift.go` (228) + тесты (547),
  `engine/internal/turn/psychotype_matrix_test.go` (матрица и чтение
  `world_meta`), `stages.go` (строка реестра + `TurnState.Psychotype`),
  `pipeline.go` (`ForgeDB`, `Draw`).
- Проверка: `cd engine && go test ./internal/turn -count=1` — PASS
  (движение метрик, аккумуляция, шанс, не блокирует ход).

> ✅ закрыт 2026-11-29 — коммит 7b7c8de (подстройка психотипа после коммита: метрики profile и матрица; ревью 1/3).

## Волна 6. Гигиена веток и закрепление

### T-22-16. Теги закладок и чистка слитых веток

- Суть: теги `backup/distillation-full-20261121` и
  `backup/full-fixes-20261121` созданы и опубликованы 28.11 (Q-22-1 закрыт,
  ветка `dry/16-distillation-full` запушена с upstream). Задача проверяет
  теги и удаляет слитые ветки (ahead=0:
  `dry/16-distillation`, `dry/17-hole-curing`, `dry/anchor-threshold`,
  `dry/fine-spec-v1`, `fix/live-test-2`, `fix/live-test-20261124`,
  `fix/live-test-3`, `golden/edit`, `dry/20-llama-dicts`, `dry/21-gen-params`)
  локально и на origin (по подтверждению владельца, D-22-5). Ветки закладок
  остаются до закрытия T-23.
- Файлы: только git-операции; запись в ledger.
- Проверка: `git branch -vv` — только `main` и активные волны;
  `git ls-remote --tags origin 'backup/*'` — два тега;
  `git log backup/distillation-full-20261121 -1` — `50235e7`.

> ✅ закрыт 2026-11-29 — коммит d22b681 (теги backup/* проверены, 10 слитых веток удалены, закладки сохранены до T-23; ревью 1/3).

### T-22-17. Правило ветвления в канон разработки

- Суть: канон приводится к фактической линии main: одна линия интеграции
  (`main`), волны `dry/N-<тема>` короткоживущие, fast-forward после зелёного
  `gates.sh`; `fine/**`, `DOCS/**` и `work/**` живут на main, `RAW/` и `.grok/`
  не публикуются; закладки — теги `backup/*`, перенос из закладки — задачами
  плана с источником-коммитом; GitHub PR `dry→main` не открывается (интеграция
  — локальный fast-forward); расхождение >50 коммитов — тревога. Регистрация в
  `fine/plan/00-INDEX.md` (нормы) и `DOCS/08-DEVELOPMENT-PLAN.md`; локальный
  `AGENT-MECHANICS.md` (вне git) синхронизирует владелец.
- Файлы: `fine/plan/00-INDEX.md`, `DOCS/08-DEVELOPMENT-PLAN.md`.
- Проверка: `cd engine && bash scripts/docs-check.sh` — без DRIFT.

> ✅ закрыт 2026-11-29 — коммит 92baf2f (нормы BR-1…BR-6 в 00-INDEX и DOCS/08: одна линия main, закладки — теги backup/*; ревью 1/3).

### T-22-18. Финал волны: доки, гейт, переиндексация

- Суть: DOCS/02-ARCHITECTURE (новые пакеты namepool/psychotype/recorder),
  DOCS/05-DATABASES (общая `world_db/literary.db`, таблицы pool_names,
  character_forms, book_claim.kind; слой `profile` в `character_layers`),
  реестр миграций `engine/ARCHITECTURE.md`; инструмент сверки SQL со схемой
  (`scripts/sqlcheck.sh` + `.awk`); полный `gates.sh`; переиндексация
  codebase-memory (`index_repository`) и gograph; проверка, что T-23
  зарегистрирована до удаления закладки; закрытие задач в ledger, чеки
  реализации в плане.
- Файлы: `DOCS/02-ARCHITECTURE.md`, `DOCS/05-DATABASES.md`,
  `engine/ARCHITECTURE.md`, `engine/scripts/sqlcheck.sh`,
  `engine/scripts/sqlcheck.awk`, `fine/plan/99-LEDGER.md`, этот план (чеки).
- Проверка: `cd engine && bash scripts/gates.sh` — GATES_EXIT=0; docs-check —
  без DRIFT; MCP-индекс перестроен (список проектов подтверждает свежую дату).

> ✅ закрыт 2026-11-29 — коммит 6270cd9 (доки DOCS/02/05, sqlcheck.sh/.awk, гейт зелёный, индексы перестроены; ревью 1/3).

## DoD волны

- Все задачи T-22-00…T-22-18 закрыты, чеки реализации стоят, ledger обновлён.
- `cd engine && bash scripts/gates.sh` зелёный; e2e Verne и воркшоп-тесты
  зелёные.
- Литературная база одна на инстанс (`world_db/literary.db`), два мира видят
  общие книги и пул имён; удаление мира книги не стирает.
- Живая ковка малой книги наполняет `book_character` (карта), окна дают
  разные векторы героев одного чанка, пул имён работает на мире без книги.
- T-23 зарегистрирована; в репозитории одна линия интеграции; закладки — теги;
  правило ветвления в каноне разработки.

## Порядок и зависимости

Подготовка T-22-00 → волны 1→6. Внутри волн: 01–04 независимы (можно
параллельно); 05→06→07; 08→09; 10→11→12; 13→14→15; 16–17 после всех, 18
финал. Миграции: 0009 (T-22-05) → 0010 (T-22-08) → 0014 (T-22-13).

## Выполнение

Волна исполняется воркфлоу `tns65-task` (кодер+ревью), ветка
`dry/22-distill-port`, fast-forward в `main` после зелёного `gates.sh`.
Источник кода — `git show dry/16-distillation-full:<путь>` (или тег закладки);
правки общих файлов — от main-версии, проводки T-20/T-21 сохраняются.

### Не переносится

- `engine/scripts/atlas.sh` и `engine/.go-arch-lint.yml`: `atlas.sh` требует
  `.atlas/atlas.py`, который в git не хранится («личный инструмент, не часть
  поставки»); `go-arch-lint` в main ни к чему не подключён.
- `engine/scripts/wave-metrics.sh`: метрики волны T-14, привязаны к
  `alias-acceptance.json`; исторический инструмент.

## Ревизия 28.11.2026: что main уже реализовал (старые сессии)

Источник: сессии 21–26.11 (P15, T-17-04, T-19-06, T-21, «волна эмбеддера T-20»).
Владелец в сессии 25.11 указал: «это уже было решено… это писалось в прошлых
чатах», «твои “отсутствуют” уже в коде». Проверка кодом `main` подтверждает
часть: идеи закладки в main реализованы своим кодом. Но соседняя реализация
закрывает не всё — ниже разграничение «уже есть» и «реально отсутствует».

| Задача | Что уже есть в `main` | Ревизия |
|---|---|---|
| T-22-00 | канон DEC-5 уже вынес литбазу из мира (T-17-07, `881609e`); код отстал: `litDBPath` и рождение открывают `worlds/<slug>/literary.db` | оставить: перенос `5a8d620` — общая `world_db/literary.db`, сид по языку, upsert книги |
| T-22-01 | `version.Version/BuildDate`, печать `Version:/BuildDate:` в `cmd/tns65/main.go:83`; `String()` нет | оставить: только `String()` и строка «tns65 … сборка …» |
| T-22-02 | `birth/psychotype.go`: 4 оси, 16 кодов, 14 метрик, `ProfileFromCode`; `player_atlas.psychotype` пишет Пифия | сузить: переносить только матрицу весов хода (`world_meta.psychotype_matrix`), профиль рождения не дублировать |
| T-22-03 | контракт промпта `compose` (93bc2c0); общего разбора JSON нет | оставить: `JSONContract`/`ParseJSONOutput` |
| T-22-04 | телеметрии слотов нет | оставить |
| T-22-05/06/07 | `turn/namepool.go`: `PickPoolName`, `Troupe.WithNamePool`, проводка `pipeline.go:88`, тесты TUN-5 — пул базы языка | переделать в расширение: пул книги (`pool_names`) поверх пула базы; пишет в общую `world_db/literary.db` (D-22-4, T-22-00) |
| T-22-08/09 | `deepread.CharacterWindow` (чанк), `AttachWindowVectors` (characters.go:636, вызов 820); окна уже учтены в центроидах и спорах; спорные пары идут в `BuildDisputes` | сузить: под-чанковые окна (`WindowChars/Paragraphs`), `Candidate.Forms`, миграция `character_forms`, `Stage`-телеметрия; слияние — политика D-22-6 (auto off, 0.92, гард 2) |
| T-22-10 | `cast.Scan/Describe/ChunkRoles/Promote`, `LoadNames`, атрибуция речи; хранилище `book_character`/`book_character_mention` | добавить fold/families/census/полные имена в `cast.Scan`; `cast` сейчас не в production-пути ковки |
| T-22-11/12 | чтение карты, слияние алиасов и запись ролей есть; `InsertCharacter` вызывается только тестами, `forge_book.go:123` идёт в `deepread.RunPipeline` без `cast.Build` | оставить: `Build` — недостающий производитель строк `book_character`; врезать до deepread, не заменять его |
| T-22-13 | `EnqueueBirthOrders` ставит analysis/forge_plan (queue.go:265); слот кладёт ответ в `checkpoint_json`; разбора анализа, профиля, `book_claim.kind` нет | оставить разбор и запись; профиль — слой `profile` в `character_layers` (D-22-2: две сущности, одна таблица) |
| T-22-14 | постановка заказов есть; `ExecuteBirthOrders` и запись `world_meta.analysis/forge_plan` отсутствуют (`order_runner` их не регистрирует) | оставить исполнитель; пара к T-22-13 |
| T-22-15 | дрейфа психотипа нет, психотип статичен (birth + `player_atlas`) | оставить как новую механику, зависит от T-22-02 |
| T-22-16…18 | гигиена, канон, доки | оставить |

### Что это меняет

- T-22-14 не снимается: main ставит заказы, но не исполняет их в `world_meta`.
  Пара T-22-13/14 остаётся, с зависимостью от T-22-03 (`ParseJSONOutput`).
- T-22-05/06/07, 08/09, 10 и 11/12 — расширения main, а не перенос «с нуля».
  Главная недостающая связка: `cast.Build` → строки `book_character` →
  `deepread.RunPipeline`; сейчас её в main нет.
- D-22-2 закрыт и уточнён 28.11 после сверки с логами и кодом: две сущности,
  одна таблица. `player_atlas` остаётся журналом наблюдений Пифии со снимком
  первого кода и привычек; живой профиль — слой `profile` в существующей
  `character_layers` (рядом с `state`/`will`/`tools`), а не новая таблица;
  матрица в `world_meta.psychotype_matrix`. `characters.psychotype` — архетип
  героя. Миграция 0014 нужна только под `book_claim.kind`
  (`0014_book_claim_kind`); main-0013 не переименовывается.
- D-22-4 закрыт 28.11: канон DEC-5 (T-17-07, `881609e`) уже вынес
  литературную базу из мира; код main отстал от канона. Волна приводит код к
  канону задачей T-22-00 (`5a8d620`), пул имён пишет в общий
  `world_db/literary.db`.
- D-22-6 закрыт 28.11: слияние алиасов идёт по политике закладки
  (`alias_auto_merge: false`, 0.92, гард 2, полоса 0.87–0.92 слоту), а не по
  действующим в main 0.85/0.90 без гарда.
- Приказ владельца 21.11 «коммить и пуш всё… потом смержим» закрыт 28.11:
  `dry/16-distillation-full` запушена с upstream, теги
  `backup/distillation-full-20261121` и `backup/full-fixes-20261121`
  опубликованы; 116 коммитов закладки больше не существуют в одном экземпляре.
