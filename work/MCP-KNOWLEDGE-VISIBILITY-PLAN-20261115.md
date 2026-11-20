# План: видимость обработки книг и карта героев

Статус: план, 2026-11-15. Владелец: «не видно, как обогащается база знаний,
герои не растут, нет сцен; непонятно, идёт разборка через внешнюю модель или
нет». Задачи кодеру ещё не поставлены: владелец меняет модель оркестратора.

## Что установлено по фактам (15.11)

- Ковка трёх книг «Верна» в `kventin`: 704 чанка, 138 сцен, 324 места, 8672
  тега, `bank_pool` 1265 строк. Разбор словарями работает.
- Героев нет ни у одной книги: `book_character` = 0 строк. Алгоритм ковки карты книги
  P11 (`cast.Scan` → `cast.Describe` → `cast.ChunkRoles` → `InsertCharacter`)
  реализован и покрыт тестами, но **не вызывается ни из одного продуктового
  пути**. `deepread` по контракту только дополняет существующие строки;
  единственный писатель строк — промоушен фанфика, которому нужны те же строки.
- Ни одна глава не прошла через модель: во всех `bank_pool` книги пусты
  `pattern_secondary`/`technique`/`moral_stance` (композиция family-only), в
  `forge_log` все compose-записи `fallback`. Журнал до 18:32: `provider.failover
  … netgate: denied host` (ребёнок роя не грузил белый список; исправлено и
  выложено в 18:52). После выкладки ковка не запускалась.
- Кнопки «Перековать»/«Начать обработку» в 18:55 и 19:01 ничего не сделали:
  все карточки `done`, а «Перековать» возвращает в очередь только `error`.
- Даже с героями карточка их бы не показала: `/api/library` связывает карту
  героев по `book.shelf_id`, у книг из MCP он пуст, а имя карточки — имя файла,
  тогда как в реестре разобранный заголовок.
- Ключ и модель Gemini проверены с машины напрямую: список моделей HTTP 200,
  `gemini-3.8-flash` в списке, streaming `generateContent` отвечает 200.

## МК-1. Карточка книги показывает обогащение и процесс

Статус: код готов в рабочем дереве, не закоммичен. Проверен в браузере на
фикстуре (geckodriver + headless Firefox): счётчики, лента этапов, нулевое
переполнение на 1400 и 420 px.

Файлы:
- `engine/internal/webapi/handlers_mcp.go` — поля манифеста `chunks`, `heroes`,
  `scenes`, `places`, `tags`, `via_model`, `no_model`, `llm_calls`;
  `ForgeState.LLMCalls`; `decorateSourceCounts` + `fillCounts` (один запрос
  подзапросами по `book_id`, связь через `book.shelf_id` = имя файла без
  расширения); `handleMcpSources` вызывает декоратор.
- `engine/internal/workshop/recorder.go` (+тест) — `SlotRecorder` считает вызовы
  и отказы, `Stats()` отдаёт `SlotStats{Calls, Failures, Role, Message, At}`.
- `engine/cmd/tns65/main.go` — счётчики в `SetForgeState`; `setForgeShelf` пишет
  `book.shelf_id` = имя файла сырья после ковки.
- `engine/web/static/app.js` — `mcpBookDb`, `mcpBookStages` (лента «чанки →
  разбор книги → словари и леммы → персонажи → сцены → стиль книги → словарные
  кандидаты → спорные места»), строка «через модель / словарями».
- `engine/web/static/app.css`, `engine/web/static/i18n.js` — стили и подписи.
- `DOCS/10-STATION-SETTINGS.md` — раздел про счётчики и ленту этапов.

Проверки: `cd engine && bash scripts/gates.sh`; `bash scripts/ui-check.sh
release`; сборка `bash scripts/build.sh --update-web-manifest`; выкладка в
TNS-GAME с бэкапом бинаря и `web/`.

Что осталось по МК-1: полный `gates.sh`, `ui-check`, сборка, выкладка, коммит.

### МК-2. Карта книги: герои, роли, сцены с участниками

> ✅ Выполнено 2026-11-15 (коммит fdc5100): сборка карты книги в cast, вызов после чанков, события журнала, идемпотентность по ключу.

Цель: при обработке книги из MCP заполнять карту P11, чтобы росли герои, у сцен
появлялись участники, а полка показывала карту без промоушена.

**Файлы:**
- новый `engine/internal/cast/build.go` (+тест) — оркестратор алгоритма ковки §5.9:
  чанки книги (`book_chunk` + текст из входа ковки) → `Scan` (лемматизатор
  `lemmarpc`, профиль `cast.Profile("ru")`, стоп-листы) → `Describe`
  (`packs/ru/descriptions.json`) → `ChunkRoles` (`cast.DefaultRoleDict`,
  слот не нужен) → запись `book_character`, `book_character_mention`,
  `book_character_role`. Повторный прогон по тем же `text_hash` и версии
  словаря не пересчитывает (строка `forge_log kind='cast'`).
- `engine/internal/workshop/forge_book.go` — после цикла чанков и **до**
  `deepread.RunPipeline` вызвать сборку карты; фаза отчёта «карта книги».
- `engine/cmd/tns65/main.go` — в задаче роя `forge-book` выставить
  `workshop.SetLogger(forgeLogger)`, чтобы события каста шли в engine.log ребёнка.
- Лемматизатор в ребёнке роя: `deepread.OpenRun(packDir)` уже поднимает
  резидент; переиспользовать его клиент вместо второго процесса.
- `engine/internal/deepread/run.go` — без изменений: слой «персонажи» получает
  готовые строки и считает центроиды.
- `engine/internal/webapi/handlers_library.go` — проверить, что герои/роли
  показываются по `shelf_id` (`castByShelf` уже читает `book_character*`; МК-1
  ставит `shelf_id`); править только если полка их не показывает.
- `engine/internal/journal/events.go` — константы событий каста (контракт
  T-01-03: имена событий — константы).

**Логирование:** сборка карты пишет в `state/journal/engine.log` (источник
`workshop`) события: начало каста (`book_id`, чанков N), итог Scan (кандидатов
N), итог Describe/ChunkRoles (описано N, ролей M), запись (героев N,
упоминаний M, ролей R), пропуск повторного прогона (причина), ошибки
лемматизатора/слота (поле `error`). Плюс `forge_log kind='cast'` для
идемпотентности.

**Проверка:** `cd engine && bash scripts/gates.sh` зелёный; `go test
./internal/cast ./internal/workshop ./internal/deepread -race -count=1` зелёный.
- Синтетическая книга: 3 главы, 4 заведомых имени, роли на отрезках — строки
  появляются, повторный прогон дублей не даёт.
- Прогон на копии мира в `/tmp` (рецепт probe из памяти): на «Плавании в
  Византий» (fb2 из прод-библиотеки, ~284 КБ) число героев > 0; участников сцен
  проверяем на МК-4 живой перековкой.

### МК-3. Повторная обработка готовой книги

> ✅ Выполнено 2026-11-15 (коммит a696de9): «Обработать заново» чистит выкованное со снимком и перековывает книгу с нуля.

Проблема: `ForgeComposition` идемпотентен по `origin` (`forge-book:<id>:<n>`),
поэтому повторная ковка готовой книги не зовёт модель и не перезаписывает
`bank_pool` — даже с рабочими ключами шаблоны не появятся. Решение владельца
(15.11): «Обработать заново» **очищает выкованное и перековывает с нуля** —
старые строки заменяются, история не плодится.

**Файлы:**
- `engine/internal/webapi/handlers_mcp.go` — для карточки `done` «Обработать
  заново»: очистить данные книги в обеих базах (литературная: `bank_pool` по
  `book_id`, `book_chunk*`, `book_scene`, `book_place`, `book_style`,
  `book_character*` и записи `forge_log` книги; мир: `vectors` по `owner_id`
  выкованных записей `bank_pool` книги) **с бэкапом** (timestamped-снимок
  затронутых строк до удаления), затем карточку в `queued` и запуск ковки.
- `engine/web/static/app.js`, `engine/web/static/i18n.js` — кнопка «Обработать
  заново» для `done` и подтверждение.

**Проверка:** `cd engine && bash scripts/gates.sh` зелёный; `go test
./internal/webapi ./internal/workshop -race -count=1` зелёный. Тест: ковка →
строки книги есть → «Обработать заново» удаляет их (счётчики в нуле) и ставит
карточку в `queued` → повторная ковка пересоздаёт строки без дублей; при
рабочем маршруте `via_model` растёт.

### МК-3.1. Всплывающие подсказки на кнопках интерфейса

> ✅ Выполнено 2026-11-15 (коммит 4ae818d): нативные подсказки title+aria-label на всех кнопках интерфейса.

Цель: у каждой кнопки интерфейса понятная нативная подсказка (`title` +
`aria-label`), чтобы было ясно, что делает кнопка. В коде конвенция уже есть —
ключи словаря `<раздел>.<действие>.hint` и `title="..."` (маршруты
app.js:3125–3131, модель `data-tip`/`title` app.js:3742); задача — покрыть ею
все кнопки, не меняя вёрстку.

**Файлы:**
- `engine/web/static/app.js` — всем кнопкам добавить `title` + `aria-label`,
  текст из словаря: жанры/книги фанфика, атлас (создать/новая жизнь/
  переключить/удалить/играть), карточки MCP (перековать/обработать заново/
  удалить сырьё), провайдеры, маршруты, роли (подключить/забыть), модели
  (принять/копировать/удалить), выбор локальной модели, ковка книги.
- `engine/web/static/chat.js`, `engine/web/static/wizard.js` — кнопки из
  `createElement("button")` получают `title`.
- `engine/web/static/i18n.js` — новые ключи `<раздел>.<действие>.hint` с
  русскими текстами по схеме, что уже есть (ASCII-ключ, русское значение).

**Проверка:** `bash scripts/ui-check.sh release` зелёный; полнота — `grep -n
'<button\|createElement("button")' engine/web/static/app.js
engine/web/static/chat.js engine/web/static/wizard.js` показывает у каждой
кнопки `title=` или `aria-label=`; браузер — наведение на кнопки в настройках/
MCP/атласе даёт подсказку, без регрессий вёрстки.

### МК-4. Проверка на живой модели

После МК-2/МК-3 и выкладки: перековать одну книгу, убедиться, что `via_model`
больше нуля (композиция пришла от модели), `heroes` больше нуля, у сцен есть
участники, в карточке видны фазы и вызовы модели.

### МК-4.1. Строгий JSON-контракт промптов мастерской

> ✅ Выполнено 2026-11-15 (коммит 4d1a6bf): строгий JSON-контракт в промптах JSON-ролей и разбор через ParseJSONOutput.

Найдено на живой проверке МК-4 (2026-11-15): композиция зовёт внешнюю модель,
но промпты JSON-ролей — голый `{"task":…}` без требования вывода JSON.
Локальный слот обслуживал их системным промптом роли; внешний провайдер
(`route_sources=gemini-flash`) отвечает прозой, строгий `json.Unmarshal`
падает, роль уходит в fallback. Живая ковка: 20/165 чанков, на каждый
`forge_log compose fallback`, все строки `bank_pool` family-only (`via_model=0`).

Цель: JSON-роли мастерской получают самодостаточный контракт вывода и
устойчивый разбор — промпт требует строгий JSON со схемой, парсер снимает
markdown-ограждение и берёт первый объект.

**Файлы:**
- `engine/internal/workshop/prompt_json.go` (новый) — помощники:
  `JSONContract(fields []FieldSpec) string` (блок «ответь только JSON, без
  пояснений и без markdown» + схема полей и закрытые списки) и
  `ParseJSONOutput(out string, dst any) error` (снять ```json … ```, вырезать
  первый `{…}`, разобрать; пусто/мусор — ошибка).
- `engine/internal/workshop/compose.go` — `composePrompt` добавляет контракт
  со схемой `ComposeOutput`; `Compose` разбирает через `ParseJSONOutput`.
- `engine/internal/workshop/pythia.go`, `horoscope.go` — то же для
  `pythiaPrompt`/`HoroscopePrompt` и парсинга `PythiaOutput`/`HoroscopeOutput`.
- `engine/internal/workshop/epoch.go`, `complement.go` — JSON-роли (epoch,
  complement): голые промпты получают контракт, парсинг через `ParseJSONOutput`.
- `engine/internal/workshop/generate.go` — ступень 1 `ladderPrompt` для
  JSON-ролей не добавляет фрейм «художественная проза» (либо контракт JSON
  перекрывает фрейм), чтобы модель не уходила в прозу.
- Тесты: `compose_test.go` и тесты pythia/horoscope/epoch/complement —
  fake-слот возвращает фенced/прозовый JSON, разбор проходит; промпт содержит
  инструкцию JSON.

**Проверка:** `cd engine && bash scripts/gates.sh` зелёный; `go test
./internal/workshop -race -count=1` зелёный; ручная проверка промпта через
gemini: compose-промпт возвращает строгий JSON без фенсов.

### МК-4.2. Парсинг потока Gemini в провайдерном клиенте

> ✅ Выполнено 2026-11-15 (коммит 6c5ae67): поток Gemini декодируется json.Decoder, все parts[].text; живая проверка gemini — после выкладки.

Найдено на живой проверке МК-4.1 (2026-11-15): промпт теперь требует JSON,
модель его возвращает, но строки `bank_pool` всё равно пустые, `via_model=0`.
Причина в клиенте: `streamGenerateContent` отдаёт поток JSON-массивов
`[{...}]` (один ответ на массив, с переносами строк), а `ProviderClient.Stream`
читает тело `bufio.Scanner` построчно и разбирает каждую строку как ОБЪЕКТ
`geminiGenerateResponse`; на массиве `json.Unmarshal` падает, и строка уходит в
ответ как есть. Слот собирает сырые фрагменты JSON, `ParseJSONOutput` берёт
первый `{` — обёртку `{"candidates":...}` — и `ComposeOutput` остаётся пустым:
строки пишутся family-only, fallback-лога нет, `llm_calls`=1 на чанк.

**Файлы:**
- `engine/internal/models/provider.go` — `ProviderClient.Stream`: заменить
  построчный `bufio.Scanner` + `geminiChunkText` на `json.Decoder` по телу:
  каждый верхнеуровневый JSON-массив/объект декодируется целиком (декодер сам
  съедает переносы строк), из него берутся ВСЕ
  `candidates[].content.parts[].text` и пишутся в канал по порядку;
  `data:`-префикс и pretty-print переживаются; отмена по ctx остаётся.
- `engine/internal/models/provider.go` — `geminiGenerateResponse`/`geminiChunkText`
  привести к формату потока (верхнеуровневый массив) или убрать за
  ненадобностью; тесты.
- `engine/internal/models/provider_test.go` (если нет — создать) — фикстура
  потока: несколько строк-массивов, один ответ разбит на несколько строк,
  `data:`-префикс; проверка: собранный текст = полям `text` модели, без
  JSON-обёрток.

**Проверка:** `cd engine && bash scripts/gates.sh` зелёный; `go test
./internal/models ./internal/workshop -race -count=1` зелёный; живой
compose-промпт через gemini, `via_model` > 0 в карточке после перековки.

### МК-4.3. Закрытый список pattern_secondary и непадающая валидация

> ✅ Выполнено 2026-11-15 (коммит 2b746d4): закрытый список pattern_secondary без codeFamily, валидация уходит в fallback.

Найдено на живой ковке МК-4.2 (2026-11-15): поток и JSON разобрались, модель
вернула `pattern_secondary: "the_quest"`, но это не слага из реестра 14 семей —
`validateComposition` вернул ошибку, и ковка упала целиком на чанке 0
(`forge.launch_failed`, `exit status 1`). Промпт compose не даёт модели закрытого
списка `pattern_secondary`, модель выдумывает значения.

**Файлы:**
- `engine/internal/workshop/compose.go` — `composePrompt(text, fams)` передаёт в
  `composeFields(fams)` список слагов семей как `Values` для `pattern_secondary`
  (без `codeFamily`, чтобы secondary не совпадал с primary); `Compose` передаёт
  `fams` в колбэк промпта.
- `engine/internal/workshop/compose.go` — `Compose`: провал `validateComposition`
  теперь `continue` (ещё попытка), после исчерпания повторов —
  `writeComposeLog("fallback")` и `base` (family-only), а не жёсткая ошибка.
  Один плохой чанк не роняет ковку 165 глав.
- `compose_test.go` — кейс: промпт содержит слаги семей; валидация вне реестра
  уходит в повтор и затем в fallback, не в ошибку.

**Проверка:** `cd engine && bash scripts/gates.sh` зелёный; `go test
./internal/workshop -race -count=1` зелёный; живая ковка: `via_model` > 0 без
`forge.launch_failed`.

### МК-5. Общий пул имён героев книг с культурой и рейтингом описания

> ✅ Выполнено 2026-11-16 (коммит d597188): таблица pool_names, пакет namepool (Fill/культура/рейтинг/Pick), имена NPC из пула книг, CLI backfill.

Герои всех книг лежат в `book_character` (имя, описание, упоминания), но при
встрече NPC имя берётся из карточки `characters` или пула языка `base.ru.db`,
а не из книг. Решение владельца (16.11): собрать все имена всех книг в общий
пул `pool_names` — по строке на персонажа (одинаковые имена из разных книг —
разные строки). Для мира без книги-источника (не фанфик) имена NPC брать из
этого пула; при выборе предпочитать героев с полным описанием (рейтинг
описания) и культурой, соответствующей стране мира из его описания.

**Файлы:**
- `engine/internal/db/schema/literary/0007_pool_names.sql` (новая миграция) +
  строка `pool_names` в `tables.txt` — таблица: `id` INTEGER PK, `name` TEXT
  NOT NULL, `character_id` INTEGER NOT NULL REFERENCES book_character(id),
  `book_id` INTEGER NOT NULL, `culture` TEXT NOT NULL DEFAULT '', `desc_rating`
  INTEGER NOT NULL DEFAULT 0, `created_at` TEXT NOT NULL; индексы по `culture`
  и по `desc_rating DESC`. Одна строка на персонажа — дедупликации по имени
  нет.
- Новый пакет `engine/internal/namepool` (`pool.go`, `culture.go`, `pick.go` +
  тесты):
  - `Fill(lit)` — идемпотентный сбор всех строк `book_character` в
    `pool_names` (upsert по `character_id`): `desc_rating` = длина
    `description` + `appearance` (описание главнее внешности), `culture` —
    классификация имени.
  - `culture.go` — `NameCulture(name) string` эвристикой по форме имени +
    словарь частых имён (русские/английские/французские/восточные); пусто,
    если не распознано. `WorldCulture(title, description, synopsis) string` —
    ключевые слова страны (Русь/Россия/Москва → `ru`; Франция/Париж → `fr`;
    Шотландия/Англия/Лондон/Британия → `en`; Америка/США → `us`; Китай →
    `zh`; Япония → `jp`; …); пусто, если страна не указана.
  - `pick.go` — `Pick(lit, worldCulture string, taken map[string]bool) (name
    string, characterID int64, ok bool)`: имена с `culture` = worldCulture
    (если culture пустая — все), сортировка `desc_rating` DESC, пустые
    описания — в конец или исключаются, занятые (`taken`) пропускаются; пул
    исчерпан — `ok=false` без ошибки.
- `engine/internal/turn/troupe.go` — `assignPoolName`/`Spawn`: если
  литературная база подключена и у мира нет книги-источника (не фанфик), имя
  берётся из `namepool.Pick`; fallback — пул языка `base.<lang>.db`, как
  сейчас. В труппу прокинуть культуру мира (новый метод или поле).
- `engine/internal/turn/pipeline.go` (или `stages.go`) — определить культуру
  мира из `world_meta` (`title`/`description`/`synopsis`) и передать в труппу;
  признак «не фанфик» — отсутствие `source_book_id`/книги-источника.
- `engine/internal/workshop/forge_book.go` — в конце обработки каждой книги
  (после `cast.Build`) автоматически вызывать `namepool.Fill`, чтобы герои
  каждой новой книги попадали в пул без ручного запуска; разовый CLI
  `tns65 namepool fill` — только backfill для уже обработанных книг.

**Проверка:** `cd engine && bash scripts/gates.sh` зелёный; `go test
./internal/namepool ./internal/turn ./internal/db -race -count=1` зелёный; на
копии мира без книги: имя NPC назначается из пула книг (сначала с полным
описанием), пустые описания не берутся; мир с описанием «Русь» получает
русские имена, не американские; занятые имена не повторяются.

### МК-5.1. Подтверждение героев по порогу упоминаний

> ✅ Выполнено 2026-11-16 (коммит afdcf04): порог три упоминания подтверждает героя, промоушен берёт только подтверждённых.

Промоушен фанфика `cast.PromoteTopConfirmed` переносит в `characters` мира
только героев со статусом `confirmed`, но ковка пишет всех как `candidate` —
топ-16 героев книги в каст мира не попадает.

**Файлы:**
- `engine/internal/cast/build.go` — в `writeCastRow` (или в `Build` после
  `Scan`) помечать `Status = cast.StatusConfirmed` героям с `Mentions >= 3`
  (порог — константа в `cast`, взять значение как у `castMinMentions` в
  `deepread/scenes.go`); остальные — `candidate`.
- `engine/internal/cast/build_test.go` — кейс: герой с 3+ упоминаниями →
  `confirmed`, с меньшим числом → `candidate`; `PromoteTopConfirmed`
  возвращает только подтверждённых.

**Проверка:** `cd engine && bash scripts/gates.sh` зелёный; `go test
./internal/cast -race -count=1` зелёный; на копии мира-фанфика с
книгой-источником: в `characters` появляются до 16 именных героев книги.

### МК-6. Общая литературная база инстанса

> ✅ Выполнено 2026-11-16 (коммит 5a8d620): общая world_db/literary.db, сид по языкам, upsert по shelf_id; миграция prod — вручную.

Сейчас `literary.db` своя на каждый мир: `world_db/worlds/<slug>/literary.db`,
создаётся при рождении, туда сеется сид языка и куются книги (реестр `book`,
`book_character`, `bank_pool`, `pool_names`). Переключение мира = другая папка
= другая база: книги, герои, банк и пул имён не видны другим мирам. Владелец:
база должна быть одна на инстанс (`world_db/literary.db`), папка мира держит
только оперативную `<slug>.db`.

**Файлы:**
- `engine/internal/webapi/handlers_mcp.go` — `litDBPath(slug)` → единый
  `filepath.Join(db.WorldsRoot, "literary.db")` (слаг игнорируется);
  `worldDBPath` остаётся per-world. Тесты-подмены обновить.
- `engine/internal/birth/birth.go` — шаг `createLiteraryDB` больше не создаёт
  `worlds/<slug>/literary.db`; вместо него `ensureSharedLiteraryDB`: создать и
  мигрировать `world_db/literary.db` один раз (идемпотентно, безопасно при
  повторном рождении). `builder.literaryDB` → общая база.
- `engine/internal/birth/seed.go` — сид пакета идемпотентен **по языку**:
  гвардия не «есть любая запись seed», а `forge_log kind='seed' AND log_path =
  <packDir>` (в `log_path` уже лежит `packs/<lang>`); второй язык дополняет
  общий банк, а не пропускается.
- `engine/internal/birth/birth.go` `writeSourceBookBinding` — книга-источник
  вставляется в общий реестр по `shelf_id` без дублей (upsert); ссылки
  `source_book_id`/`source_book_name` остаются в `world_meta` мира.
- `engine/cmd/tns65/main.go` — задачи ковки (`forge-book`) и все обращения к
  `worlds/<slug>/literary.db` → общая база.
- `engine/internal/turn/pipeline.go` + `troupe.go` — открывать общую
  литературную базу; логика `namepool` не меняется, но пул теперь общий.
- `engine/internal/webapi/handlers_atlas.go` `handleAtlasDelete` — удаление
  мира не трогает общую литературную базу (тест: книги/герои переживают
  удаление мира).

**Документация (владелец просил):**
- `engine/ARCHITECTURE.md` — раскладка каталогов: литературная база инстанса
  `world_db/literary.db` рядом с `worlds/`, в папке мира только `<slug>.db`.
- `DOCS/02-ARCHITECTURE.md` — п.2 «literary.db переезжает из папки движка в
  папку мира» переписать на «литературная база общая на инстанс»; сводка
  потоков данных (рождение/ковка/оседание → общая literary.db).
- `DOCS/00-START-HERE.md`, `DOCS/01-PARADIGM.md`, `DOCS/04-WORKSHOP.md`,
  `DOCS/05-DATABASES.md` — «literary.db своего мира» → «общая literary.db
  инстанса».

**Миграция (при выкладке):** на проде мир один (kventin) — перенести
`world_db/worlds/kventin/literary.db` → `world_db/literary.db` (id внутри
сохраняются, `source_book_id` не ломается). Если баз несколько — мерж по
`shelf_id`.

**Проверка:** `cd engine && bash scripts/gates.sh` зелёный; `go test
./internal/birth ./internal/webapi ./internal/turn ./internal/db -race
-count=1` зелёный; рождение двух миров с разными языками → обе открывают одну
`world_db/literary.db`, банки обоих языков на месте; удаление мира не стирает
книги/героев/пул; `tns65 namepool fill` и `forge-book` пишут в общую базу.

## Порядок

1. МК-1: gates, ui-check, сборка, выкладка, коммит (код уже готов).
2. МК-2: карта книги (главная работа, кодер).
3. МК-3: повторная ковка (решение владельца по семантике очистки).
4. МК-3.1: подсказки на кнопках интерфейса (фронт, кодер).
5. МК-4: живая проверка на одной книге.
6. МК-4.1: строгий JSON-контракт промптов мастерской (найден на живой проверке МК-4).
7. МК-4.2: парсинг потока Gemini в провайдерном клиенте (найден на живой проверке МК-4.1).
8. МК-4.3: закрытый список pattern_secondary и непадающая валидация (найден на живой ковке МК-4.2).
9. МК-5: общий пул имён героев книг (культура + рейтинг описания).
10. МК-5.1: подтверждение героев по порогу упоминаний.
11. МК-6: общая литературная база инстанса (`world_db/literary.db`).
