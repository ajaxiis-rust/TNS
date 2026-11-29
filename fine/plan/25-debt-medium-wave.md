# План волны P22 «Средний долг» (T-25-01…T-25-12)

REG-T25, 29.11.2026. Источник — реестр долга `digest/90-DEBT.md` (ветка
`digest-spike`): записи серьёзности «средняя», не зависящие от «высоких»
кластеров. В волне 45 из 49 средних записей кодом + D-087 закрывается
оркестратором без кода (гонка уже устранена перестройкой клиента в T-24-10).
Отложены: D-022 (правки игрока — ждёт роутов окна книги D-060, высокая),
D-061 (стриминг порций — требует экспорта потока из конвейера turn; с D-065
пойдёт волной webapi-каркаса), D-065 (глобусы webapi — волна webapi-каркаса
вместе с D-060/D-022). Контекст модулей — `digest/modules/`, факты —
`digest/facts/`.

Параллельное исполнение: каждая задача в своей ветке `debt/T-25-NN` (git
worktree `/home/ajaxii/PRJ/TNS65-wt/T-25-NN`). Кодер (DeepSeek) пишет код и
тесты, ревьюер (MiMo) ревьюит и делает код-коммит `T-25-NN …`; оркестратор
cherry-pick'ает ветки, закрывает ledger/реестр и гонит полный `gates.sh`
один раз. Внутри задач — пакетные тесты, `gofmt`/`go vet`/`go build`, при
правке документов — `docs-check.sh`. Формат — по `fine/plan/_TEMPLATE.md`.

Границы задач выбраны так, чтобы параллельные ветки не пересекались по
файлам; отмеченные ниже соседние участки одного файла (например, `stages.go`
или `main.go`) разнесены по строкам и cherry-pick'аются без правок.

---

### T-25-01. Паганель: один разбор секции, удалить заглушку Scout, тайм-аут ковки
- **Атомы:** D-002, D-003, D-004.
- **Выдержки атомов:**
  - D-002: `internal/paganel/settings.go:57` (parsePaganelSection) против `internal/paganel/corridor.go:283` (parseBuildBudget) — одна секция разобрана в двух файлах; эскиз — один разбор всех ключей, неизвестный ключ — предупреждение.
  - D-003: `internal/paganel/scout.go:27/58` — заглушка с несуществующим хостом; `NewScout` вне тестов не вызывается, прод идёт через `RoutedScout`/`DeepScout`; эскиз — удалить заглушку.
  - D-004: `internal/paganel/forge_ring.go:153` — `slot.Generate(context.Background(), …)`; эскиз — контекст с тайм-аутом из настроек запросов LLM.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-24-internal-paganel.md`, `digest/facts/internal-paganel.json`.
- **Создаётся:** `engine/internal/paganel/config_sections.go` — чтение секции `paganel` по образцу `engine/internal/turn/config_sections.go` (P21), ключи: enabled, scout_enabled, scout_budget, scout_timeout, key_ref, build_budget.
- **Правится:** `internal/paganel/settings.go` (разбор через config_sections), `internal/paganel/corridor.go` (`ReadBuildBudget` — обёртка над общим разбором), `internal/paganel/scout.go` (удалить `Scout`/`NewScout`/`SetBudget`/`defaultScoutURL`; живые проверки перенести на RoutedScout/DeepScout), `internal/paganel/forge_ring.go` (`context.WithTimeout` из `llmparams.Config.Timeout` вокруг `slot.Generate`), тесты пакета.
- **Писатель:** нет.
- **Шаги:** 1) один разбор секции с логом неизвестных ключей; 2) удалить мёртвую заглушку Scout; 3) тайм-аут на вызове ковки; 4) тесты.
- **Проверка:** `cd engine && go test ./internal/paganel/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

---

### T-25-02. Рождение: отчёт разведки, метка состояния, arcs.json, пути, лемматизатор веба
- **Атомы:** D-009, D-010, D-011, D-012, D-013.
- **Выдержки атомов:**
  - D-009: `internal/birth/deep_scout.go:90` пишет ключ `scout_report` без читателя; эскиз — отдать в стартовую географию/промпты либо выключить Scout по умолчанию.
  - D-010: `internal/birth/birth.go:144` удаляет каталог с существующим слагом без метки ready; эскиз — считать готовым при `<slug>.db`, удалять только `creating`.
  - D-011: `internal/workshop/complement.go:18` читает `internal/birth/data/arcs.json` по пути исходников; эскиз — перенести к владельцу/`go:embed`.
  - D-012: `internal/birth/birth.go:96` газетир `seed/gazetteer.jsonl` и `:451` findEngineRoot от cwd; эскиз — пути от каталога поставки.
  - D-013: `internal/webapi/handlers_atlas.go:260` строит `birth.Config` без `Lemmatizer`, CLI ставит (`cmd/tns65/main.go:593`); эскиз — общий конструктор.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-07-internal-birth.md`, `digest/facts/internal-birth.json`.
- **Создаётся:** `engine/internal/workshop/data/arcs.json` (перенос из `internal/birth/data/`, `go:embed` в workshop).
- **Правится:** `internal/birth/deep_scout.go`/`birth.go` (отчёт — живому потребителю географии/промпта, иначе Scout по умолчанию выключить флагом; метка состояния каталога; пути от каталога поставки/Config), `internal/workshop/complement.go` (`LoadArcs` через `go:embed`, удалить `DefaultArcsPath`), `cmd/tns65/main.go` (вызов LoadArcs), `internal/workshop/order_runner.go:140` (путь к arcs), `internal/webapi/handlers_atlas.go` (общий конструктор `birth.Config` с `Lemmatizer` по умолчанию), тесты.
- **Писатель:** нет.
- **Шаги:** 1) arcs.json в workshop + embed; 2) отчёт разведки — потребитель или выключить Scout; 3) метка `creating`/готовый мир по `<slug>.db`; 4) пути от каталога поставки; 5) общий birth.Config с лемматизатором; 6) тесты.
- **Проверка:** `cd engine && go test ./internal/birth/ ./internal/workshop/ -count=1 && go build ./...` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

---

### T-25-03. Turn: закрытие главы сном, DeepRead первой реплики, вердикты, тайны
- **Атомы:** D-019, D-023, D-050, D-054.
- **Выдержки атомов:**
  - D-019: `internal/book/chapter.go:198` (`Chapter.Close`, `DetectClose`, `IsSleep` — 0 прод-вызовов); эскиз — звать в конвейере хода на реплике игрока.
  - D-023: `internal/book/deepread.go:144` (`DeepRead`, 0 вызовов); эскиз — один раз на главу в начале хода.
  - D-050: `internal/turn/sarcasm.go:136`, `internal/turn/prepath.go:560` — детекторы только в тестах; эскиз — вердикт в предпуть или убрать словари.
  - D-054: `internal/turn/secrets.go:63` (`Assign` без прод-вызовов); эскиз — назначать распоряжением Селектора.
- **Зависит от:** нет (turn уже импортирует book; цикла нет).
- **Читать:** `digest/modules/M-38-internal-turn.md`, `digest/modules/M-08-internal-book.md`, факты `internal-turn.json`/`internal-book.json`.
- **Создаётся:** нет.
- **Правится:** `internal/turn/stages.go` — в начало `prepathStage.Run` (:356) закрытие главы (DetectClose → Close, короткая реплика о сне, пропуск execute), вердикт сарказма/флирта после `detectMood` (:372); `returnStage.Run` (:184) — однократный `DeepRead` на главу; `selectStage.Run` (:522) — `Secrets.Assign` после `selector.Select`; `internal/turn/secrets.go`, `sarcasm.go`, `prepath.go` — по необходимости. Новые стадии в реестр НЕ добавлять (только существующие функции), чтобы не пересечься с T-25-07.
- **Писатель:** нет (Assign пишет в character_layers имеющимся писателем).
- **Шаги:** 1) закрытие главы сном на реплике; 2) DeepRead однократно; 3) вердикты в предпуть; 4) тайна из распоряжения Селектора; 5) тесты.
- **Проверка:** `cd engine && go test ./internal/turn/ ./internal/book/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

---

### T-25-04. Книга: заявка и дрейф, проверка дайджеста, один разбор секций, окно, тайм-ауты
- **Атомы:** D-021, D-025, D-026, D-027, D-028.
- **Выдержки атомов:**
  - D-021: `internal/book/claim.go:156` (ProposeClaim — 0 прод-вызовов), `ClaimDrift` :252; эскиз — предложение заявки после третьей сессии, дрейф в полосе дайджеста.
  - D-025: `internal/workshop/editor.go:134` пишет digest мимо проверки `book.ValidateDigest`; эскиз — валидировать текст Редактора.
  - D-026: `internal/book/wake.go:93` и `deepread.go:102` — два самописных разбора секций, загрузчики 0 вызовов; эскиз — один разбор + подключить в cmd.
  - D-027: `internal/book/window.go:171/192` — выборка всех turns/scenes мира; эскиз — session_id/LIMIT.
  - D-028: `internal/book/wake.go:350`, `deepread.go:175`, `chapter.go:391` — `context.Background()`; эскиз — ctx с дедлайном.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-08-internal-book.md`, `digest/facts/internal-book.json`.
- **Создаётся:** `engine/internal/book/config_sections.go` (разбор секций wake/deepread по образцу P21), `engine/internal/workshop/digest_validate.go` (проверка 5–6 предложений; book уже импортирует workshop — цикла нет).
- **Правится:** `internal/book/claim.go` (идемпотентность ProposeClaim через `CurrentClaim`), `internal/book/window.go` (rawLog по session_id + LIMIT; читать `ClaimDrift` в полосу дайджеста), `internal/book/wake.go`/`deepread.go` (разбор через config_sections; ctx с тайм-аутом), `internal/book/chapter.go:391` (ctx), `internal/book/digest.go` (валидация через workshop), `internal/workshop/editor.go` (валидировать summary перед UPDATE), `internal/webapi/handlers_book.go` (дрейф в дайджесте), `cmd/tns65/main.go` (постановка ProposeClaim в tick воркера сразу после `sched.Run` ~:821; подключить загрузчики секций).
- **Писатель:** нет.
- **Шаги:** 1) idempotent ProposeClaim + ClaimDrift в дайджест; 2) валидация digest редактора; 3) единый разбор wake/deepread + загрузчики; 4) окно по session_id; 5) тайм-ауты слотов; 6) тесты.
- **Проверка:** `cd engine && go test ./internal/book/ ./internal/workshop/ -count=1 && go build ./...` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

---

### T-25-05. Каст: резолвер ролей, API карты книги, один проход лемматизации, идемпотентный промоушен, список имён
- **Атомы:** D-031, D-032, D-033, D-036, D-037.
- **Выдержки атомов:**
  - D-031: `internal/cast/build.go:260` (ChunkRoles без Resolver), `roles.go:110` (RoleResolver); эскиз — резолвер через BuildOptions.
  - D-032: `internal/webapi/handlers_library.go:169` — второй SQL по карте; эскиз — `cast.BookCast`.
  - D-033: `roles.go:192`, `scan.go:211`, `describe.go:133` — лемматизация заново на каждом герое; эскиз — один проход.
  - D-036: `handlers_atlas.go:412` — INSERT без проверки; эскиз — удаление прежних именных перед вставкой.
  - D-037: `scan.go:618` (LoadNames не зовётся), `build.go:160` не передаёт Names; эскиз — Names в BuildOptions + файл списка.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-09-internal-cast.md`, `digest/facts/internal-cast.json`.
- **Создаётся:** `engine/internal/cast/bookcast.go` (`BookCast(lit, bookID) []CastEntry`), `engine/packs/ru/names_list.txt` (плоский список имён).
- **Правится:** `internal/cast/build.go` (Resolver/Names в BuildOptions), `roles.go` (ничья → резолвер, без него лог ничьих; `chunkRole` принимает готовые предложения), `describe.go` (готовые предложения), `scan.go` (LoadNames в Build), `internal/webapi/handlers_library.go` (зовёт `cast.BookCast`), `internal/webapi/handlers_atlas.go` (промоушен в `Tx`: DELETE по именам перед INSERT), `internal/workshop/forge_book.go` (передать Names), тесты.
- **Писатель:** core (characters, world) — промоушен.
- **Шаги:** 1) Resolver в BuildOptions + лог ничьих; 2) BookCast API и webapi на него; 3) один проход токенизации предложений; 4) идемпотентный промоушен в Tx; 5) Names в Build; 6) тесты.
- **Проверка:** `cd engine && go test ./internal/cast/ ./internal/webapi/ -count=1 && go build ./...` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

---

### T-25-06. Deepread: профиль эмоций, дедлайны, единый разбор, векторы по карте, кэш провалов, готовность профилей
- **Атомы:** D-040, D-041, D-042, D-043, D-044, D-045.
- **Выдержки атомов:**
  - D-040: `deepread/characters.go:1095` — JSON эмоций в `appearance`; эскиз — отдельная колонка.
  - D-041: `dispute.go:497/508`, `senses_dispute.go:406/408`, `characters.go:810` — `context.Background()`; эскиз — дедлайн через RunInput.
  - D-042: пять парсеров секции, реестр зовётся только в characters.go:100; эскиз — один типизированный разбор с реестром.
  - D-043: `characters.go:1033` пишет `vectors` сырым Query мимо карты писателей; эскиз — внести в карту.
  - D-044: `senses_dispute.go:313/321` — провал кэшируется навсегда; эскиз — кэшировать answered/low_confidence.
  - D-045: `run.go:373/381` — готовность только по центроидам; эскиз — отдельная проверка профилей, запись в одной Tx.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-13-internal-deepread.md`, `digest/facts/internal-deepread.json`.
- **Создаётся:** `engine/internal/db/schema/literary/0011_character_emotion.sql` (`ALTER TABLE book_character ADD COLUMN emotion_profile TEXT NOT NULL DEFAULT ''`), `engine/internal/deepread/config.go` (типизированная DeepreadConfig + ParseDeepread по реестру).
- **Правится:** `deepread/characters.go` (эмоции в emotion_profile; embedder с ctx; execLiteraryVectors через `lit.Exec`), `deepread/run.go` (готовность профилей отдельно, запись в Tx; ctx в RunInput), `deepread/dispute.go`, `deepread/senses_dispute.go` (ctx; кэш только answered/low_confidence), `deepread/salience.go`/`staging.go` (обёртки общего разбора), `internal/db/writers.go` (`{DBLiterary,"vectors"}: WriterForge`), `internal/db/schema/literary/tables.txt` (+ base/world, если сверка требует), `internal/db/literary_deepread_test.go` (user_version 10→11), `engine/ARCHITECTURE.md` (строка реестра миграций).
- **Писатель:** forge (literary).
- **Шаги:** 1) миграция 0011 + запись профиля в колонку; 2) RunInput.Context + WithTimeout; 3) единый разбор конфигурации; 4) vectors в карту писателей + tables.txt; 5) кэш провалов переспрашивается; 6) готовность профилей независимо от центроидов; 7) тесты.
- **Проверка:** `cd engine && go test ./internal/deepread/ ./internal/db/ -count=1 && bash scripts/docs-check.sh` → exit 0.
- **Документы:** `engine/ARCHITECTURE.md` — `| 0011_character_emotion | literary | T-25-06 |`.
- **Исполнитель:** код.

---

### T-25-07. Turn: сдвиг позиции, появление и ружья труппы, гейт промпта гео
- **Атомы:** D-048, D-051, D-084.
- **Выдержки атомов:**
  - D-048: `turn/stages.go:96-98` (PositionShift не заполняется); эскиз — заполнять стадией события.
  - D-051: `turn/troupe.go:313/423` (Spawn/NextElement без прод-вызовов); эскиз — подключить в стадию труппы.
  - D-084: `internal/geo/days.go:115` (CheckPrompt только из тестов); эскиз — звать там, где собирается промпт.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-38-internal-turn.md`, `digest/modules/M-00-small-packages.md` (geo), факты.
- **Создаётся:** нет.
- **Правится:** `internal/turn/timejump.go` (заполнять `PositionShift` в `timejumpStage.Run`), `internal/turn/digest.go` (Spawn в digestStage), `internal/turn/troupe.go` (NextElement), `internal/turn/stages.go` (в `weaverReply` ~:664 — `geo.CheckPrompt` на итоговый промпт перед слотом; вызов NextElement при генерации). Новые стадии в реестр НЕ добавлять.
- **Писатель:** нет.
- **Шаги:** 1) PositionShift в timejump; 2) Spawn в digest, NextElement в генерации; 3) CheckPrompt на входе слота; 4) тесты.
- **Проверка:** `cd engine && go test ./internal/turn/ ./internal/geo/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

---

### T-25-08. Turn: одни мировые часы, день мира, пути пакета от конфигурации
- **Атомы:** D-053, D-055, D-057.
- **Выдержки атомов:**
  - D-053: `turn/clock.go:34` (NewWorldClock не создаётся), `absence.go:51` (Unix-минуты); эскиз — одна функция мировых минут.
  - D-055: `turn/stopcrane.go:130` пишет day=0 против `book/chapter.go:367`; эскиз — день из часов мира.
  - D-057: `turn/scenetags.go:19` (`packs/ru`), `composition.go:102` (go.mod от cwd); эскиз — путь пакета из конфигурации.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-38-internal-turn.md`, факты.
- **Создаётся:** нет.
- **Правится:** `internal/turn/clock.go` (создание часов + мировые минуты), `internal/turn/absence.go` (использовать часы), `internal/turn/stopcrane.go` (день из часов), `internal/turn/scenetags.go`/`composition.go` (путь пакета из конфигурации), `internal/webapi/chatclock.go`/`handlers_chat.go` (создать NewWorldClock при сборке конвейера), `internal/book/chapter.go:367` (день согласован с часами), `internal/birth/` (штамп `world_start_min` при рождении, если требуется).
- **Писатель:** нет.
- **Шаги:** 1) NewWorldClock в продакшне; 2) день мира в записях хода; 3) пути от конфигурации; 4) тесты.
- **Проверка:** `cd engine && go test ./internal/turn/ ./internal/webapi/ ./internal/book/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

---

### T-25-09. Мастерская: приоритет оседания от пиков, спрос эпохи/стиля, удача, исход заказа, DI глобалов
- **Атомы:** D-024, D-071, D-072, D-077, D-079.
- **Выдержки атомов:**
  - D-024: `book/epilogue.go:169` (SedimentPriority), `sediment/signal.go:27/111` (базовый 50); эскиз — спрашивать SedimentPriority.
  - D-071: `workshop/order_runner.go:38` (KindEpoch/KindStyle зарегистрированы, никто не ставит); эскиз — постановщик в воркере.
  - D-072: `workshop/luck.go:52` (NewLuck — 0 прод-вызовов); эскиз — в селектор/оседание.
  - D-077: `scheduler.go:220` (исход отбрасывается); эскиз — чекпойнтом, статус пишет только ядро.
  - D-079: `queue.go:153`, `censor_profile.go:83`, `horoscope.go:76`, `logger.go:14` — глобалы; эскиз — конструкторы, Set* тестам.
- **Зависит от:** нет (book.SedimentPriority уже существует; sediment не импортирует book — провайдер внедряется из cmd).
- **Читать:** `digest/modules/M-41-internal-workshop.md`, факты; `digest/modules/M-19-internal-sediment.md` (если есть).
- **Создаётся:** нет.
- **Правится:** `internal/sediment/pipeline.go` (принимает провайдер приоритета), `internal/sediment/signal.go` (провайдер вместо константы 50), `cmd/tns65/main.go:882` (передать `book.SedimentPriority`) и `:832` (спрос Epoch/Style после RunNightPythia, идемпотентно), `internal/workshop/order_runner.go`/`scheduler.go` (постановщики), `internal/workshop/luck.go`/`sediment_run.go` (Luck в оседание), `internal/workshop/scheduler.go:218-221` (исход чекпойнтом, dup_skip → nil, убрать дублирующие статусы в sediment_run), `internal/workshop/queue.go`/`censor_profile.go`/`horoscope.go`/`logger.go` (Deps-структура + геттеры с пакетным дефолтом, Set* оставить тестовыми шимами).
- **Писатель:** forge/core (через имеющиеся писатели).
- **Шаги:** 1) провайдер приоритета оседания; 2) идемпотентный спрос эпохи/стиля; 3) Luck в оседание; 4) исход заказа чекпойнтом; 5) DI глобалов инкрементально; 6) тесты.
- **Проверка:** `cd engine && go test ./internal/workshop/ ./internal/sediment/ -count=1 && go build ./...` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

---

### T-25-10. WebAPI: тайм-ауты сервера, фаза ковки, один разбор секций конфигурации
- **Атомы:** D-062, D-063, D-064.
- **Выдержки атомов:**
  - D-062: `webapi/server.go:86` (http.Server без тайм-аутов), `handlers_chat.go:264/281` (Run с ctx запроса); эскиз — ReadHeaderTimeout/IdleTimeout, ctx хода не от запроса.
  - D-063: `handlers_mcp.go:592` (SetForgeStage — 0 вызовов); эскиз — из колбэка Stage задачи forge-book.
  - D-064: `server.go:219`, `tunnel.go:194`, `handlers_settings.go:1018/2379` — четыре самописных пути; эскиз — один разбор секций.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-40-internal-webapi.md`, `digest/facts/internal-webapi.json`.
- **Создаётся:** `engine/internal/webapi/config_sections.go` (чтение секций web/tunnel/llm по образцу P21; `updateConfigScalars` — писатель — остаётся отдельно).
- **Правится:** `internal/webapi/server.go` (тайм-ауты в литерале :86; parseWeb через config_sections), `internal/webapi/handlers_chat.go` (контекст хода `context.WithoutCancel(r.Context())`), `internal/webapi/tunnel.go` (parseTunnel через config_sections), `internal/webapi/handlers_settings.go` (parseLLMSection через config_sections), `cmd/tns65/main.go:1105-1118` (`ForgeBookOptions.Stage` → `webapi.SetForgeStage(slug, name, phase)`), тесты.
- **Писатель:** нет.
- **Шаги:** 1) тайм-ауты сервера + отвязка ctx хода; 2) Stage → SetForgeStage; 3) единый разбор секций; 4) тесты.
- **Проверка:** `cd engine && go test ./internal/webapi/ -count=1 && go build ./...` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

---

### T-25-11. Малые: общий загрузчик YAML-скаляров
- **Атомы:** D-085.
- **Выдержки атомов:** `netgate/gate.go:216`, `llmparams/llmparams.go:108`, `textlimit/textlimit.go:108` — три самописных разбора YAML-скаляров с разной трактовкой кавычек/комментариев; TOML `providercfg` остаётся отдельно. Эскиз — один загрузчик скаляров.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-00-small-packages.md`, факты.
- **Создаётся:** `engine/internal/configyaml/` (общий загрузчик «indent/ключ: значение/комментарий»).
- **Правится:** `internal/netgate/gate.go`, `internal/llmparams/llmparams.go`, `internal/textlimit/textlimit.go` (перейти на configyaml), тесты пакетов.
- **Писатель:** нет.
- **Шаги:** 1) пакет configyaml; 2) три читателя на него; 3) тесты на кавычки/комментарии.
- **Проверка:** `cd engine && go test ./internal/configyaml/ ./internal/netgate/ ./internal/llmparams/ ./internal/textlimit/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

---

### T-25-12. Малые: закрытие и реестр журнала, блокировка импорта полки
- **Атомы:** D-082, D-086.
- **Выдержки атомов:**
  - D-082: `journal/journal.go:38` — файл без метода закрытия, несколько писателей на путь; эскиз — реестр открытых журналов + закрытие.
  - D-086: `library/library.go:110` — Import Load→правка→Save без блокировки; эскиз — мьютекс на процесс.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-00-small-packages.md`, факты.
- **Создаётся:** нет.
- **Правится:** `internal/journal/journal.go` (реестр `map[absPath]*Logger` + Close с refcount; мульти-наблюдатель для `bindMonitorJournal`), `internal/webapi/handlers_monitor.go` (если требуется мульти-наблюдатель), `internal/library/library.go` (`sync.Mutex` вокруг Load→правка→Save или helper `library.Update(root, fn)`), тесты.
- **Писатель:** нет.
- **Шаги:** 1) реестр журнала + Close; 2) блокировка Import; 3) тесты.
- **Проверка:** `cd engine && go test ./internal/journal/ ./internal/library/ ./internal/webapi/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

---

## Закрытие оркестратором

- **D-087** (гонка `warm` в `internal/lemmarpc/client.go:93`): гонка уже устранена
  перестройкой клиента в T-24-10 (коммит c48e034) — чтение `s.warm` и выбор
  тайм-аута находятся внутри одной критической секции `c.mu`. Оркестратор
  переносит запись в «Закрытые записи» без кода; проверка — `go test -race
  ./internal/lemmarpc/` в полном прогоне.
