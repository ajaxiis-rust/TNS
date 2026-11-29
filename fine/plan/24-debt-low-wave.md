# План волны P21 «Низкий долг» (T-24-01…T-24-10)

REG-T24, 29.11.2026. Источник — реестр долга `digest/90-DEBT.md` (ветка
`digest-spike`): записи серьёзности «низкая», независимые от «высоких»
кластеров. В волне 26 из 27 низких записей; D-046 (LoadBookMap) отложен —
его судьбу решает волна книжного контура (D-060/D-017). Контекст модулей —
страницы `digest/modules/`, детерминированные факты — `digest/facts/`.

Параллельное исполнение волны: каждая задача в своей ветке `debt/T-24-NN`
(git worktree). Кодер (DeepSeek) пишет код и тесты, ревьюер (MiMo) ревьюит
и делает код-коммит `T-24-NN …`; оркестратор сливает ветки, закрывает
ledger и реестр долга и гонит полный `gates.sh` один раз. Внутри задач —
пакетные тесты, `gofmt`/`go vet`/`go build`, при правке документов —
`docs-check.sh`. Правки минимальные, по эскизам решений реестра; формат
задач — по `fine/plan/_TEMPLATE.md`, атомы здесь — ID записей долга
(инфраструктура без спеки).

---

### T-24-01. Паганель: UNIQUE-индекс имён мест, журнал вне исходников, слот в конструкторе
- **Атомы:** D-005, D-006, D-007 (реестр долга `digest/90-DEBT.md`).
- **Выдержки атомов:**
  - D-005: свидетельство `internal/paganel/forge_ring.go:366` (nameDuplicate), индекса UNIQUE в схеме нет; мешает гонка между проверкой и вставкой (дубль имени); эскиз — миграция с UNIQUE-индексом на `places.name` и upsert.
  - D-006: свидетельство `internal/paganel/state/usage.jsonl` — 337 строк тестовых прогонов в git; мешает — тестовые данные живут в исходниках пакета; эскиз — журнал вне исходников, тестам временный путь `t.TempDir()`.
  - D-007: свидетельство `internal/paganel/forge_ring.go:72` (SetSlot/SetCensor — глобальные переменные под мьютексом), `internal/paganel/scout.go:64` (SetURL, SetClock); мешает — подмена зависимости через глобалы; эскиз — явное внедрение слота и цензора параметрами конструктора ForgeRing.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-24-internal-paganel.md`, `digest/facts/internal-paganel.json`.
- **Создаётся:** `engine/internal/db/schema/world/0015_places_name_unique.sql` — дедупликация существующих дублей имён, затем `CREATE UNIQUE INDEX`; конфликт уникальности обрабатывается кодом вставки.
- **Правится:** `engine/internal/paganel/forge_ring.go` (конструктор ForgeRing принимает слот и цензора; вставка места — обработка конфликта UNIQUE вместо гонки nameDuplicate; глобальные SetSlot/SetCensor удалить), `engine/internal/paganel/scout.go` (SetURL/SetClock → явные параметры/поля), тесты пакета `engine/internal/paganel/` (подмена зависимостей параметрами, журнал вызовов в `t.TempDir()`); снять с трекинга `engine/internal/paganel/state/usage.jsonl` (`git rm --cached` + удаление файла; `*.jsonl`/`state/` уже в gitignore — проверить, при нужде дополнить `engine/.gitignore`).
- **Писатель:** forge (`places`).
- **Шаги:**
  1. Миграция `0015`: дедупликация `places.name`, затем UNIQUE-индекс.
  2. `forge_ring.go`: вставка места обрабатывает конфликт UNIQUE; `nameDuplicate` упирается в индекс или удаляется.
  3. Конструктор `ForgeRing` принимает слот и цензора; глобалы `SetSlot`/`SetCensor` удалить, тесты перевести на параметры.
  4. `scout.go`: `SetURL`/`SetClock` → параметры; тесты пишут журнал в `t.TempDir()`.
  5. `usage.jsonl` снять с трекинга и удалить.
- **Проверка:** `cd engine && go test ./internal/paganel/ ./internal/db/ -count=1 && bash scripts/docs-check.sh` → exit 0.
- **Документы:** `engine/ARCHITECTURE.md` — строка `| 0015_places_name_unique | world | T-24-01 |` в реестр миграций (§4).
- **Исполнитель:** код.

> ✅ закрыт 2026-11-29 — коммит 1c4c935 (индекс имён мест, журнал вне пакета, DI конструктора; ревью 1/3).
---

### T-24-02. Рождение: общий geo, проверка потребителей анкеты, устойчивый список миров
- **Атомы:** D-014, D-015, D-016.
- **Выдержки атомов:**
  - D-014: `engine/internal/birth/geo_seed.go:175` — `haversineKm` повторяет `engine/internal/geo/distance.go:19`; мешает — две формулы длины пути могут разойтись; эскиз — звать `geo.Distance`.
  - D-015: `engine/internal/birth/consumers.go:54` — `CheckConsumers` вызывается лишь из тестов; мешает — перечень потребителей и поля переигровки не сверяются в рантайме; эскиз — звать `CheckConsumers(LoadConsumers(), Fields)` при старте ядра или в `Validate`.
  - D-016: `engine/internal/birth/worlds.go:64` — ошибка чтения заголовка обрывает весь `List`; мешает — повреждённая база одного мира даёт ошибку на весь атлас; эскиз — пропускать мир с ошибкой или отдавать пустой заголовок, как `countWorld`.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-07-internal-birth.md`, `digest/facts/internal-birth.json`.
- **Создаётся:** нет.
- **Правится:** `engine/internal/birth/geo_seed.go` (зовёт `geo.Distance`, локальный `haversineKm` удалить), `engine/internal/birth/ancketa.go` (`Validate` вызывает `CheckConsumers(LoadConsumers(), Fields)`), `engine/internal/birth/worlds.go` (`List` не обрывается на битом мире), тесты пакета `engine/internal/birth/`.
- **Писатель:** нет записи.
- **Шаги:**
  1. `geo_seed.go` зовёт `geo.Distance`; локальная формула удалена.
  2. `Validate` сверяет таблицу потребителей с `Fields`.
  3. `worlds.List` пропускает мир с ошибкой чтения заголовка (пустая карточка/пометка, как `countWorld`).
  4. Тесты: совпадение расстояния с `geo`; битый мир не ломает `List`; анкета с полем вне перечня падает в `Validate`.
- **Проверка:** `cd engine && go test ./internal/birth/ ./internal/geo/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

> ✅ закрыт 2026-11-29 — коммит 6c046ff (общий geo, сверка анкеты, живой список миров; ревью 1/3).
---

### T-24-03. Книга: эпилог в конце содержания, неизменяемые намерения закрытия
- **Атомы:** D-029, D-030.
- **Выдержки атомов:**
  - D-029: `engine/internal/book/toc.go:29` — выборка published без фильтра вида, `ORDER BY day`, эпилог пишется с day 0 (`engine/internal/book/epilogue.go:59`); мешает — эпилог стоит в содержании перед первой главой; эскиз — исключить `kind='epilogue'` из List и отдавать эпилог отдельной строкой в конце.
  - D-030: `engine/internal/book/chapter.go:79` (`var CloseIntents`); мешает — любой пакет может переписать список намерений; эскиз — список неизменяем внутри пакета, наружу функция или копия.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-08-internal-book.md`, `digest/facts/internal-book.json`.
- **Создаётся:** нет.
- **Правится:** `engine/internal/book/toc.go`, `engine/internal/book/epilogue.go` (если нужен признак вида), `engine/internal/book/chapter.go`, тесты пакета `engine/internal/book/`.
- **Писатель:** нет записи.
- **Шаги:**
  1. `List` содержания исключает `kind='epilogue'`; эпилог — отдельной строкой в конце.
  2. `CloseIntents` — неизменяемый срез внутри пакета; наружу копия или функция-доступ.
  3. Тесты: порядок содержания (глава…эпилог); внешняя запись в намерения не меняет пакет.
- **Проверка:** `cd engine && go test ./internal/book/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

> ✅ закрыт 2026-11-29 — коммит 519a082 (эпилог в конце содержания, намерения закрытия неизменяемы; ревью 1/3).
---

### T-24-04. Каст: узкий запрос справки, словоформы в промоушене, общий разбор тегов имени
- **Атомы:** D-034, D-035, D-038.
- **Выдержки атомов:**
  - D-034: `engine/internal/cast/promote.go:65` — `SELECT … FROM book_character ORDER BY id` без фильтра, сверка регистра в Go; мешает — O(N) чтение всех книг на каждый запрос карточки NPC, ошибка чтения гасится в «не найдено»; эскиз — сначала узкий `WHERE book_id = ?`, при необходимости нормализованная колонка.
  - D-035: `engine/internal/cast/promote.go:36` — SELECT без колонки `forms`, Scan без `Forms`, хотя `BookCharacter.Forms` объявлено; мешает — герой приходит с пустыми `Forms`; эскиз — добавить `forms` в колонки и Scan.
  - D-038: `engine/internal/cast/scan.go:867` (`hasNameTag`: Name, Surn, Patr, Geox, Orgn, Init); копия в `engine/internal/workshop/editcensor.go:210`; мешает — списки тегов OpenCorpora разойдутся; эскиз — вынести разбор тегов в общий пакет и звать из обоих мест.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-09-internal-cast.md`, `digest/facts/internal-cast.json`.
- **Создаётся:** `engine/internal/censor/name_tags.go` — общий разбор тегов имени OpenCorpora (проверить импорты на циклы: `censor` не импортирует `cast`/`workshop`).
- **Правится:** `engine/internal/cast/promote.go` (узкий `WHERE book_id = ?` + `forms` в выборке и Scan), `engine/internal/cast/scan.go` (`hasNameTag` звёт общий пакет), `engine/internal/workshop/editcensor.go` (копию удалить, звать общий пакет), тесты `engine/internal/cast/`, `engine/internal/workshop/`, `engine/internal/censor/`.
- **Писатель:** нет записи.
- **Шаги:**
  1. `censor/name_tags.go`: общий набор тегов и разбор.
  2. `promote.go`: запрос по `book_id`, колонка `forms` в SELECT и Scan.
  3. `scan.go` и `editcensor.go` звят общий разбор, локальные копии удалены.
  4. Тесты: справка не читает чужие книги; `Forms` приходят из базы; разбор тегов один на оба места.
- **Проверка:** `cd engine && go test ./internal/cast/ ./internal/workshop/ ./internal/censor/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

> ✅ закрыт 2026-11-29 — коммит a9d08d9 (узкий запрос, словоформы, общий разбор тегов; ревью 2/3).
---

### T-24-05. Deepread: таблица промптов без переписывания глобальной
- **Атомы:** D-047.
- **Выдержки атомов:**
  - D-047: `engine/internal/deepread/run.go:214` — `prompts.Load` переписывает общую таблицу (`engine/internal/prompts/prompts.go:25`); мешает — прогон книги меняет шаблоны промптов для параллельных ходов другого пака; эскиз — передавать таблицу промптов в прогон и слот, не трогая глобальную.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-13-internal-deepread.md`, `digest/facts/internal-deepread.json`.
- **Создаётся:** нет.
- **Правится:** `engine/internal/deepread/run.go`, `engine/internal/prompts/prompts.go` (неизменяющее чтение/копия при необходимости), тесты `engine/internal/deepread/`, `engine/internal/prompts/`.
- **Писатель:** нет записи.
- **Шаги:**
  1. Прогон получает таблицу промптов параметром/копией.
  2. `prompts.Load` больше не переписывает глобальную таблицу на прогон.
  3. Тест: параллельный прогон не видит чужих шаблонов.
- **Проверка:** `cd engine && go test ./internal/deepread/ ./internal/prompts/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

> ✅ закрыт 2026-11-29 — коммит 14fea36 (снимок таблицы промптов на прогон; ревью 1/3).
---

### T-24-06. Ход: удалить nearEdge, писать матрицу психотипа, записи в транзакции
- **Атомы:** D-049, D-056, D-059.
- **Выдержки атомов:**
  - D-049: `engine/internal/turn/position.go:124`; дубль — `engine/internal/paganel/position.go:155`; мешает — две реализации края карты расходятся, функция в turn не вызывается; эскиз — удалить край из turn, расчёт живёт в Паганеле.
  - D-056: `engine/internal/turn/stages.go:166`; в `engine/internal/webapi/handlers_chat.go:238` поле `ForgeDB` не задано; мешает — профиль героя меняется, весовая матрица в `world_meta` остаётся прежней; эскиз — передавать forge-хэндл в конвейер webapi.
  - D-059: `engine/internal/turn/stages.go:938`; мешает — сбой счётчиков/очереди после коммита даёт ошибку хода при уже записанных данных; эскиз — перенести записи в транзакцию хода или логировать без отказа.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-38-internal-turn.md`, `digest/facts/internal-turn.json`.
- **Создаётся:** нет.
- **Правится:** `engine/internal/turn/position.go` (удалить `nearEdge`), `engine/internal/turn/stages.go` (матрица пишется при живом ForgeDB; записи после коммита — в транзакцию хода или лог без отказа), `engine/internal/webapi/handlers_chat.go` (поле `ForgeDB` задаётся при сборке конвейера), тесты `engine/internal/turn/`, `engine/internal/webapi/`.
- **Писатель:** forge (`world_meta.psychotype_matrix`), core (счётчики хода).
- **Шаги:**
  1. `nearEdge` из turn удалить (grep по вызывающим перед удалением).
  2. `webapi` передаёт forge-хэндл; матрица психотипа пишется в живом ходе.
  3. Записи после коммита перенесены в транзакцию либо логируются без отказа хода.
  4. Тесты: матрица обновляется; сбой после коммита не валит ход; `go build ./...` без nearEdge.
- **Проверка:** `cd engine && go test ./internal/turn/ ./internal/webapi/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

> ✅ закрыт 2026-11-29 — коммит 77c3b57 (nearEdge удалён, матрица пишется, сбой не валит ход; ревью 1/3).
---

### T-24-07. Ход: один разбор секций конфигурации
- **Атомы:** D-058.
- **Выдержки атомов:**
  - D-058: `engine/internal/turn/confirm.go:48`, `engine/internal/turn/timejump.go:327`; мешает — два ручных сканера YAML, правила формата расходятся; эскиз — один общий разбор секций конфигурации.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-38-internal-turn.md`, `digest/facts/internal-turn.json`.
- **Создаётся:** `engine/internal/turn/config_sections.go` — общий разбор секций `config.yaml` для confirm/timejump (внутри пакета; общерепозиторный разбор — отдельная волна среднего долга D-002/026/042/064/085).
- **Правится:** `engine/internal/turn/confirm.go`, `engine/internal/turn/timejump.go`, тесты `engine/internal/turn/`.
- **Писатель:** нет записи.
- **Шаги:**
  1. Общий разбор секций в `config_sections.go`.
  2. `confirm.go` и `timejump.go` звят его, локальные сканеры удалить.
  3. Тест: одинаковый формат секций разбирается одинаково в обоих местах.
- **Проверка:** `cd engine && go test ./internal/turn/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

> ✅ закрыт 2026-11-29 — коммит f3083ce (один разбор секций внутри turn; ревью 1/3).
---

### T-24-08. WebAPI: общий слой кадров WS, один resolve мира, честные заглушки
- **Атомы:** D-066, D-067, D-068, D-069.
- **Выдержки атомов:**
  - D-066: `engine/internal/webapi/ws.go:126`, `engine/internal/webapi/tunnel.go:755`; мешает — два набора кадров, масок и рукопожатия в одном пакете; эскиз — общий пакет кадров RFC 6455 для сервера и клиента.
  - D-067: `engine/internal/webapi/handlers_chat.go:507`, `handlers_mcp.go:1330`, `handlers_atlas.go:472`; мешает — файл базы, каталог мира и список миров дают три критерия; эскиз — одна функция resolve мира по слагу для всех хэндлеров.
  - D-068: `engine/internal/webapi/handlers_providers.go:28` (`providerLimitSource` всегда ложь), `handlers_monitor.go:239` (`Queue: 0`); мешает — квота всегда «недоступно», очередь всегда 0; эскиз — подключить источник лимита и счётчик очереди либо помечать «нет данных».
  - D-069: `engine/internal/webapi/auth_none.go:17` — `routeRequiresAuth` без вызовов; мешает — правило живёт только комментарием; эскиз — удалить файл либо вызывать проверку из роутера явно.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-40-internal-webapi.md`, `digest/facts/internal-webapi.json`.
- **Создаётся:** `engine/internal/webapi/wsframe.go` (общие кадры/маски/рукопожатие RFC 6455), `engine/internal/webapi/resolve.go` (одна функция resolve мира по слагу).
- **Правится:** `engine/internal/webapi/ws.go`, `engine/internal/webapi/tunnel.go` (звят `wsframe`), `engine/internal/webapi/handlers_chat.go`, `engine/internal/webapi/handlers_mcp.go`, `engine/internal/webapi/handlers_atlas.go` (звят `resolve`), `engine/internal/webapi/handlers_providers.go` (источник лимита, если читается из настроек без новой механики; иначе явное «нет данных»), `engine/internal/webapi/handlers_monitor.go` (очередь — явное «нет данных»: счётчик живой очереди не подключать, его судьбу решает D-074), `engine/internal/webapi/auth_none.go` (удалить; правило отсутствия аутентификации остаётся в роутере явно или уходит вместе с файлом), тесты `engine/internal/webapi/`.
- **Писатель:** нет записи.
- **Шаги:**
  1. `wsframe.go`: общие кадры; `ws.go` и `tunnel.go` используют их.
  2. `resolve.go`: один критерий мира для трёх хэндлеров.
  3. Провайдеры/монитор: честные «нет данных» или дешёвый реальный источник; очередь не подключать (D-074).
  4. `auth_none.go` удалить; роутер без скрытых правил.
  5. Тесты: кадры сквозь сервер и клиента; resolve даёт один ответ на один слаг.
- **Проверка:** `cd engine && go test ./internal/webapi/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

> ✅ закрыт 2026-11-29 — коммит 7a3e650 (общие кадры WS, один resolve, честные заглушки; ревью 1/3).
---

### T-24-09. Мастерская: один разбор конфигурации, теги переплавки
- **Атомы:** D-078, D-080.
- **Выдержки атомов:**
  - D-078: `engine/internal/workshop/style.go:58` и `engine/internal/workshop/horoscope_match.go:41`; мешает — одинаковый построчный разбор секций продублирован, неизвестные ключи молча игнорируются; эскиз — один общий разбор секций конфигурации.
  - D-080: `engine/internal/workshop/sediment_run.go:138` (`RemeltScene` без tags; `engine/internal/workshop/forge_pipeline.go:131` ждёт их от вызывающего); мешает — запись банка без тегов не выбирается Челноком при ходе; эскиз — передавать теги сцены из разбора в `RemeltScene`.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-41-internal-workshop.md`, `digest/facts/internal-workshop.json`.
- **Создаётся:** `engine/internal/workshop/config_sections.go` (общий построчный разбор секций; неизвестные ключи — предупреждение в журнал пакета).
- **Правится:** `engine/internal/workshop/style.go`, `engine/internal/workshop/horoscope_match.go` (звят общий разбор), `engine/internal/workshop/sediment_run.go` (теги сцены доходят до `RemeltScene`), тесты `engine/internal/workshop/`.
- **Писатель:** sediment (банк).
- **Шаги:**
  1. Общий разбор секций в `config_sections.go`.
  2. `style.go` и `horoscope_match.go` звят его; неизвестный ключ виден в журнале.
  3. `RemeltScene` получает теги сцены из разбора.
  4. Тесты: запись банка содержит теги; разбор один на оба места.
- **Проверка:** `cd engine && go test ./internal/workshop/ -count=1` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.

> ✅ закрыт 2026-11-29 — коммит fbdac71 (общий разбор конфигурации, теги оседания в банк; ревью 2/3).
---

### T-24-10. Малые пакеты: запись лемматизатора без мьютекса, кэш отказов, GOMAXPROCS, удалить легаси-пекаря
- **Атомы:** D-088, D-089, D-090, D-091.
- **Выдержки атомов:**
  - D-088: `engine/internal/lemmarpc/client.go:83`; мешает — `WriteRequest` выполняется при удерживаемом `c.mu`; резидент, переставший читать stdin, блокирует всех; эскиз — писать в отдельной горутине или с дедлайном записи, не держа мьютекс на блокирующем вводе-выводе.
  - D-089: `engine/cmd/tns65-bake/main.go:22`; мешает — базы поставляются готовыми, команда тянет `internal/bake` и путь эмбеддера в поставку; эскиз — удалить команду вместе с пакетом или спрятать за build-тег.
  - D-090: `engine/internal/censor/refusal.go:95`; мешает — `IsRefusal` заново читает `packs/ru/refusals.txt` на каждый ответ модели; эскиз — кэшировать маркеры отказов рядом с `checkers` по ключу языка.
  - D-091: `engine/internal/core/sched.go:25`; мешает — `NewScheduler` вызывает `runtime.GOMAXPROCS(4)`; эскиз — вынести решение о `GOMAXPROCS` в запуск программы, конструктору оставить состояние.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-00-small-packages.md`, `digest/facts/cmd-tns65-bake.json`, `digest/facts/internal-bake.json`.
- **Создаётся:** нет.
- **Правится:** `engine/internal/lemmarpc/client.go`, `engine/internal/censor/refusal.go`, `engine/internal/core/sched.go`, `engine/scripts/build.sh` (цель `tns65-bake`), `engine/ARCHITECTURE.md` (упоминание легаси-пекаря), тесты `engine/internal/lemmarpc/`, `engine/internal/censor/`, `engine/internal/core/`.
- **Удаляется:** `engine/cmd/tns65-bake/`, `engine/internal/bake/` (grep по импортёрам `internal/bake` перед удалением).
- **Писатель:** нет записи.
- **Шаги:**
  1. `lemmarpc`: запись без удержания `c.mu` на блокирующем вводе-выводе.
  2. `censor`: кэш маркеров отказов по языку.
  3. `core/sched.go`: `GOMAXPROCS` вне конструктора (grep `GOMAXPROCS` по репо; решение о ядрах — в запуске программы, если нужно).
  4. Удалить `cmd/tns65-bake` и `internal/bake`; вычистить `build.sh` и упоминание в `ARCHITECTURE.md`.
  5. Тесты пакетов зелёные; `docs-check` без DRIFT.
- **Проверка:** `cd engine && go test ./internal/lemmarpc/ ./internal/censor/ ./internal/core/ -count=1 && bash scripts/build.sh && bash scripts/docs-check.sh` → exit 0.
- **Документы:** `engine/ARCHITECTURE.md` (строка про легаси-пекаря `cmd/tns65-bake`), `engine/scripts/build.sh` (цель сборки).
- **Исполнитель:** код.

> ✅ закрыт 2026-11-29 — коммит c48e034 (запись без мьютекса, кэш, GOMAXPROCS, пекарь удалён; ревью 1/3).
