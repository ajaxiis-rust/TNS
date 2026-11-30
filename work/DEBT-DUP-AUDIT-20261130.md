# Аудит повторов долга P27 — дубликаты, круги, повторы решений

Запуск: субагент MiMo-2.6-pro по заданию владельца, 30.11.2026, после волны P27.
Объект и метод — в тексте ниже. Результат применён: F1/F2 слиты в D-128/D-118,
9 дубликатов закрыты, D-180…D-184 зарегистрированы (коммит следует за отчётом).

# Аудит реестра технического долга TNS65 — дубликаты, круги, повторы решений

Объект: `digest/90-DEBT.md`, открытая секция D-102…D-179 (78 записей, волна P27)
и закрытая секция D-001…D-101 (волны P21–P26). Метод: сопоставление записей
реестра с кодом через grep/sed; каждое утверждение о коде привязано к
проверенной строке. Репозиторий не изменялся.

## 1. Семейства дублей в D-102…D-179

### F1. «Свой разбор секции config.yaml вместо internal/configyaml» — копипаст одного сканера
- **ID:** D-128 (models, секция `slots`), D-136 (portgate, `ports.whitelist`),
  D-146 (providerroute, `routes`), D-151 (sediment, `sediment`), D-159 (selector, `saw`),
  D-170 (structural, `composition`), D-177 (supervisor, `children`).
  Пограничные (тот же штамп, но не YAML): D-145 (providerroute, `settings.toml`),
  D-122 (censor, `manifest.json` — JSON-разбор анонимной структурой).
- **Общая суть:** секцию config.yaml читает собственный построчный сканер:
  `bufio.NewScanner` → пропуск пустых/`#` → `indent == 0` → `inX = trimmed == "x:"` →
  `strings.Cut(trimmed, ":")` → `strings.SplitN(value, "#", 2)[0]` — вместо
  готового `engine/internal/configyaml/configyaml.go`.
- **Отличия записей:** только имя топ-ключа, набор полей и тип значения
  (float у sediment/saw/composition, string у slots/routes, список у portgate,
  структура-список у supervisor). Переменные переименованы: `inSlots` / `inSaw` /
  `inSediment` / `inComposition` / `inRoutes` / `inPorts`+`inWhitelist` / `inChildren`.
- **Вердикт: СЛИТЬ в одну зонтичную запись** (семь записей → одна с
  чек-листом пакетов; D-122 и D-145 оставить раздельными со ссылкой — другие
  форматы). Это буквально один код с переименованными переменными: общий фикс
  `configyaml.Load(path, "slots"|"saw"|…)` идентичен для всех семи, а семь
  записей дают семь одинаковых эскизов решения. Подробности схемы и
  расхождения правил скаляров — в D-128/D-146 формулировках, они верны для
  всего семейства.
- **Код-свидетельства (проверены sed):**
  - `engine/internal/models/provider.go:115` — `func parseSlotsSection`; тело
    :119–150 — сканер, `inSlots := false`, `Cut`, `SplitN(value, "#", 2)[0]`.
  - `engine/internal/sediment/dedup.go:31` — `func parseSedimentSection`; тело
    :34–66 — тот же сканер, `inSediment := false`, та же обрезка `#`.
  - `engine/internal/selector/saw.go:63` — `func parseSawSection` и
    `engine/internal/structural/score.go:81` — `func parseCompositionSection`:
    побайтно тот же каркас (различаются только switch полей).
  - `engine/internal/providerroute/route.go:146` — `func parseRoutesSection`;
    `engine/internal/portgate/portgate.go:120` — `func readWhitelist`;
    `engine/internal/supervisor/supervisor.go:192` — `func parseChildren`
    (тот же сканер + разметка списка; значения сырые — `setField` на :258 не
    пропускает их через `configyaml.Scalar`, чему и посвящена D-177).

### F2. «Канон/конфигурация — изменяемая глобальная переменная пакета»
- **ID:** D-118 (db: `WorldsRoot`/`BaseRoot`), D-129 (models: `CallJournalPath`,
  `fallbackChat`), D-166 (senses: `var Categories`), D-173 (structural:
  `var Techniques`, `MoralStances`, `AdjacentPairs`).
  Связано: D-115 (bank: `defaultPatternCache` — глобален, но суть записи —
  кэш без вытеснения, не сливать).
- **Общая суть:** состояние/канон лежит в пакетном `var`, подменяется тестами,
  виден всем импортёрам без блокировки.
- **Отличия:** тип объекта (путь, фабрика клиента, список-канон) — фикс один и
  тот же: убрать глобал за конструктор/зависимости, наружу отдавать копию.
- **Вердикт: СЛИТЬ в одну запись** (4 → 1, с перечнем четырёх мест): эскиз
  решения буквально совпадает у всех четырёх; D-115 — перекрёстная ссылка,
  отдельно.
- **Код-свидетельства (проверены sed):**
  - `engine/internal/db/worldroot.go:9` — `var WorldsRoot = "world_db"`;
    `engine/internal/db/baseroot.go:7` — `var BaseRoot = "base"`.
  - `engine/internal/models/provider.go:516` — `var fallbackChat = func() …`;
    `:522` — `var CallJournalPath = filepath.Join("state", "usage.jsonl")`
    (комментарий «подменяется в тестах»).
  - `engine/internal/senses/senses.go:39` — `var Categories = []string{…}`;
    `engine/internal/structural/composition.go:21` — `var Techniques = []string{…}`.

### F3. «Вызов/запрос без контекста и тайм-аута»
- **ID:** D-109 (swarm: `context.Background()`), D-117 (db: `Exec`/`Begin`/`Query`
  без контекста), D-123 (langpack: `Translate` без срока), D-134 (models:
  `ListModels` без тайм-аута), D-139 (portgate: `netstat` без CommandContext),
  D-174 (supervisor: ожидание SIGTERM без потолка), D-175 (supervisor: health
  через `netgate.Local` с нулевым тайм-аутом).
- **Общая суть:** внешний вызов без срока — зависание держит ход/старт.
- **Отличия:** разные API (SQLite, HTTP, exec, сигналы) и разные фиксы
  (`ExecContext`, `ClientTimeout`, `CommandContext`, `Kill`-эскалация).
- **Вердикт: ОСТАВИТЬ РАЗДЕЛЬНЫМИ** — это не копипаст одного решения, а один
  анти-паттерн в разных протоколах; слить нельзя, фиксы не взаимозаменяемы.
  Оформить как класс с общей отсылкой (D-004/D-028/D-041/D-075/D-083 закрывали
  тот же класс точечно).
- **Код-свидетельства (проверены sed):**
  - `engine/internal/db/writers.go:135` — `h.db.Exec(query, args...)` без ctx;
    `:163` — `h.db.Begin()` без tx-опций.
  - `engine/internal/models/openai.go:252` — `client := netgate.Client(u.Host)`
    (в слоте тот же пакет передаёт `gen_timeout`).
  - `engine/internal/supervisor/health.go:23` — `netgate.Local(...)`;
    контраст — `engine/internal/netgate/gate.go:129` `LocalTimeout`.
  - `engine/cmd/tns65/main.go:1218` — `workshop.RunForgeBook(context.Background(), …)`;
    `engine/internal/langpack/build.go:48` — `opts.Translate(ctx, s)` в цикле;
    `engine/internal/portgate/portgate_windows.go:24` — `exec.Command("netstat", …)`.

### F4. «Построено, но не подключено / мёртвый код» (wiring = 0)
- **ID (18):** D-107, D-110, D-111, D-116, D-120, D-127, D-131, D-141, D-142,
  D-148, D-149, D-150, D-155, D-156, D-157, D-163, D-165, D-168.
- **Общая суть:** функция/механизм реализован, продакшн не зовёт или не читает.
- **Вердикт: ОСТАВИТЬ РАЗДЕЛЬНЫМИ** — каждая запись про свою подсистему,
  решения («подключить X» или «удалить X») не переносятся друг на друга. Но это
  18 из 78 записей одного системного класса — их можно брать одной
  рефактор-волной «подключить или удалить», не сливая ID.
- **Код-свидетельства (примеры, проверены sed/факты):** `engine/internal/bank/bank.go:251`
  (`PickScene` — 0 внешних вызовов по фактам), `engine/internal/turn/stages.go:157`
  (оба продакшн-вызова `bank.New` передают nil-`Binder`), факты
  `digest/facts/internal-models.json` (CompleteChat = 0).

### F5. «Ошибки глотаются без события журнала»
- **ID:** D-105 (`ringStep` молча nil), D-137, D-138 (portgate), D-145
  (`readSettingsKeys` без ошибки), D-151 (парсер глотает), D-160 (`_ = s.persist(id)`),
  D-172 (`fams, _ := structural.LoadFamilies`), D-176 (ошибка `journal.New` глотается).
- **Общая суть:** сбой молча пропускается; частично пересекается с F1 (D-145, D-151).
- **Вердикт: ОСТАВИТЬ РАЗДЕЛЬНЫМИ** (разные точки отказа, разные решения:
  вернуть ошибку / писать событие), но указать семейство — штамп поведения
  один. D-145 и D-151 при слиянии F1 включить в зонтичную запись.
- **Код-свидетельства (проверены sed):** `engine/internal/selector/saw.go:213` —
  `_ = s.persist(id)`; `engine/internal/webapi/service.go:378` —
  `fams, _ := structural.LoadFamilies(...)`; то же
  `engine/cmd/tns65/main.go:1192`.

### F6. «Одна логика скопирована в два файла» (дублирование правил/констант/SQL)
- **ID:** D-144 (`knownScoutRoute` ≈ `knownRoute`), D-152 (имена событий дважды),
  D-158 (saw-настройки продублированы в webapi), D-169 (апсерт SQL дважды).
- **Вердикт: ОСТАВИТЬ РАЗДЕЛЬНЫМИ** — разные объекты и разные фиксы
  (экспортировать общий источник). Похожи только формой «скопировано в 2 места».
- **Код-свидетельства (проверены sed):** `engine/internal/sediment/autocritic.go:38` —
  `eventAutocriticVerdict = "sediment.autocritic.verdict"` дублирует
  `engine/internal/sediment/journal.go:12` `EventAutocriticVerdict` (та же строка);
  `engine/internal/structural/drift.go:36` vs `engine/internal/turn/composition.go:496`.

### F7. «Совпадение по подстроке без границ» (слабое семейство)
- **ID:** D-132 (проверка токена по наличию `[`/`]`), D-153 (`strings.ReplaceAll`
  по подстроке).
- **Вердикт: ОСТАВИТЬ РАЗДЕЛЬНЫМИ** — общая только идея «не проверяются границы».
- **Код-свидетельство:** `engine/internal/sediment/clean.go:86` — `strings.ReplaceAll`
  (свидетельство D-153, проверено чтением записи).

## 2. Круги с закрытыми D-001…D-101

| Пара (открыта ↔ закрыта) | Вердикт | Проверка по коду |
|---|---|---|
| D-128, D-136, D-145, D-146, D-151, D-159, D-170, D-177 ↔ D-002, D-026, D-042, D-058, D-064, D-078, D-085 (самописный разбор конфигурации) | **хвост класса** (закрытия — в paganel/book/deepread/turn/webapi/workshop/netgate+llmparams+textlimit; открытые — другие пакеты) | Закрытие реально: `engine/internal/netgate/gate.go:216` `configyaml.Load(path, "netgate")`, `engine/internal/llmparams/llmparams.go:110` `configyaml.Parse(data, "llm")`, `engine/internal/textlimit/textlimit.go:99` `configyaml.Load(path, "limits")`. В открытых пакетах самописные парсеры живы (см. §1 F1). НО: сами фиксы D-058/D-026/D-078/D-064/D-002 сделаны копипастом одного `parseConfigSection` в 5 пакетов — см. §3.А — класс не искоренён, а размножен (рецидив решения, не круг). |
| D-102 ↔ D-093 (захардкоженный `packs/ru`) | **хвост класса**, но «почти круг» по времени: D-093 закрыта 2026-11-30 (T-29-02), D-102 зарегистрирована тем же днём | Закрытие реально: `engine/internal/turn/stages.go:573` `loadLexicon(packDir)` берёт каталог параметром. Открытое тоже реально: `engine/cmd/tns65/main.go:1085` (и :1129) `prompts.Load(filepath.Join("packs", "ru"))`, `worldLang` дефолтит «ru» (main.go:1050). Хвост недоучтён: литерал `packs/ru` ещё в `engine/internal/deepread/run.go:626`, `engine/internal/workshop/editcensor.go:97`, `engine/internal/webapi/service.go:304`, `engine/cmd/tns65-lemmaru/main.go:140` — там ни одной записи (см. §3.E). |
| D-118, D-129, D-166, D-173 ↔ D-007, D-030, D-047, D-065, D-079 (глобальное мутабельное состояние) | **хвост класса** | Закрытия — paganel/book/deepread/webapi/workshop; открытые — db/models/senses/structural. Глобалы живы: `engine/internal/db/worldroot.go:9`, `engine/internal/models/provider.go:522`, `engine/internal/senses/senses.go:39`, `engine/internal/structural/composition.go:21` (все проверены sed). |
| D-109, D-117, D-123, D-134, D-139, D-174, D-175 ↔ D-004, D-028, D-041, D-075, D-083 (вызовы без тайм-аута) | **хвост класса** | D-083 («netgate.Local с нулевым Timeout») закрыта удалением пакета bake (T-24-10); тот же приём остался в `engine/internal/supervisor/health.go:23` (D-175) и вне реестра в `engine/internal/webapi/tunnel.go:279,282`. Закрытия в слотах/ковке/deepread/workshop реальны (там везде gen_timeout/ctx). |
| D-104 ↔ D-082 (писатели журнала на один путь) | **хвост класса** (межпроцессный случай) | Закрытие реально для процесса: `engine/internal/journal/journal.go:19` — реестр «один путь — один писатель» в памяти процесса. Ребёнок роя открывает тот же файл своим процессом: `engine/cmd/tns65/main.go:1195` `journal.New(filepath.Join("state", "journal", "engine.log"))` — реестр это не покрывает. Запись честно называет механизм — не круг. |
| D-176 ↔ D-082 (журнал: Close/ротация) | **хвост класса** | D-082 чинил писателей внутри процесса; «файл ребёнка не закрывается» (`engine/internal/supervisor/child.go:58`) — другой случай того же класса. |
| D-172 ↔ D-100 (ошибки чтения данных глотаются) | **хвост класса** | D-100 — world_meta (закрыта T-29-04); D-172 — `archetypes.json`: `engine/internal/webapi/service.go:378` и `engine/cmd/tns65/main.go:1192` `fams, _ := structural.LoadFamilies(...)` (проверены sed). |
| D-106, D-125 ↔ D-011, D-012, D-057 (пути от рабочего каталога) | **хвост класса** | D-057 закрыта через PackDir/EngineRoot (T-25-08); `langpack.List("packs")` (`engine/cmd/tns65/main.go:418`, свидетельство D-125) и ручной `filepath.Join(db.WorldsRoot, "worlds", slug, …)` (D-106) — другие точки. Внимание: эскиз D-125 «искать корень по go.mod» добавил бы девятый клон `findEngineRoot` (§3.C) — править по образцу единой функции, не копипастом. |
| D-144, D-152, D-158, D-169 ↔ D-014, D-032, D-038, D-049, D-066 (дублирование логики) | **хвост класса** | Каждая пара — свои объекты; закрытия не перекрывают открытые места (проверено по свидетельствам §1 F6). |
| D-107, D-110, D-111, D-116, D-120, D-127, D-131, D-141, D-142, D-148, D-149, D-150, D-155, D-156, D-157, D-163, D-165, D-168 ↔ D-003, D-009, D-015, D-031, D-037, D-046, D-048, D-052, D-060, D-063, D-068, D-069, D-070, D-071, D-072, D-084 (мёртвый/неподключённый код) | **хвост класса** (18 открытых ↔ 16 закрытых) | Закрытия чинили свои подсистемы; открытые — другие механики (см. §1 F4). Это главный источник «хождения по кругам по форме»: класс «не подключено» не искореняем точечными волнами. |

**Ложных записей (код уже исправлен) не найдено.** Контрольные сверки
открытых утверждений: D-152 (`engine/internal/sediment/autocritic.go:38` —
дубль константы подтверждён), D-171 (`engine/internal/structural/drift.go:85` —
`ResetScope(h, scope, now string)`, `now` в теле не используется — подтверждено),
D-133 (`engine/internal/models/embed.go:130` — `out[0] = 1` при нулевой норме —
подтверждено), D-128/D-136/D-102 — подтверждены sed-ом (§1, §2).

**Строгих кругов 0** (нет пары «закрыто → та же суть открыта заново в том же
месте»). Два «почти круга»: (1) D-102 повторяет суть D-093, закрытой в день
регистрации, — но D-102 указывает на другой пакет и верно описывает
незакрытый хвост; (2) класс самописного разбора закрывался фиксами-копипастом
того же самописного парсера (§3.А).

## 3. Повторы решений в коде/комментариях вне реестра

**А. Сам фикс закрытых «самописных разборов» размножен: 5 клонов `parseConfigSection`.**
`engine/internal/turn/config_sections.go:13`, `engine/internal/book/config_sections.go:20`,
`engine/internal/workshop/config_sections.go:20`, `engine/internal/webapi/config_sections.go:13`,
`engine/internal/paganel/config_sections.go:41` — один и тот же сканер
(`bufio.NewScanner`, `indent == 0`, `strings.Cut(trimmed, ":")`,
`SplitN(value, "#", 2)[0]`), различия — только в `known`-фильтре и событии
предупреждения. Это решения D-058, D-026, D-078, D-064, D-002: закрытые
записи чинили дублирование… созданием пятой копии вместо перехода на
`internal/configyaml`. Не зарегистрировано как долг.

**Б. Ещё неучтённые клонированные разборщики секций.**
`engine/internal/webapi/handlers_settings.go:985` `parseLLMSection` — дублирует
`engine/internal/llmparams/llmparams.go:107` `ParseSettings` (одна и та же
секция `llm:` читается двумя пакетами; llmparams идёт через `configyaml.Parse`,
webapi — через свой клон). Также свои обёртки того же штампа:
`engine/internal/webapi/tunnel.go:187` (`parseTunnel`), `engine/internal/webapi/server.go:220`
(`parseWeb`), `engine/internal/turn/timejump.go:407`, `engine/internal/turn/confirm.go:45`,
`engine/internal/book/wake.go:97`, `engine/internal/book/deepread.go:105`,
`engine/internal/workshop/style.go:55`, `engine/internal/workshop/horoscope_match.go:38`.
Штамп-комментарий «разбирает топ-ключ `X:`» — 22 вхождения по engine
(grep подтверждён).

**В. «Подъём до каталога с go.mod» скопирован 8 раз (ни одна копия не в реестре).**
`engine/internal/censor/censor.go:237` `findEngineRoot` (+ `instanceRoot` :257),
`engine/internal/deepread/run.go:640` `engineRoot`,
`engine/internal/providerroute/chat_weaver.go:43` `instanceRoot`,
`engine/internal/turn/composition.go:156` `findEngineRoot`,
`engine/internal/workshop/editcensor.go:69` `editEngineRoot`,
`engine/internal/webapi/chat_lemmatizer.go:11` `instanceRoot`,
`engine/cmd/tns65-lemmaru/main.go:153` `findEngineRoot`. Один и тот же цикл
`filepath.Dir` + `os.Stat(filepath.Join(dir, "go.mod"))`.

**Г. Разбор `manifest.json` пакета скопирован один в один.**
`engine/internal/censor/censor.go:215` `packLemmatizerBinary` (зарегистрировано
как D-122) и `engine/internal/workshop/editcensor.go:94` `editPackBinary` —
одинаковая анонимная структура `struct{ Lemmatizer struct{ Binary string } }`,
одинаковая обработка абсолютного/относительного пути. Вторая копия вне реестра.

**Д. Литерал `packs/ru` живёт в 6 местах; в реестре — только одно (D-102).**
`engine/cmd/tns65/main.go:1085` и `:1129` (D-102), `engine/internal/deepread/run.go:626`,
`engine/internal/workshop/editcensor.go:97`, `engine/internal/webapi/service.go:304`,
`engine/cmd/tns65-lemmaru/main.go:140` — хвосты D-093/D-102 не зарегистрированы.

**Е. Приём «кэш на процесс (sync.Once / map+mutex)» скопирован в 4 пакетах.**
`engine/internal/bank/bank.go:118` (`defaultPatternCache`, зарегистрирован
D-115), `engine/internal/censor/censor.go:93-102` (`checkers`, `engineRootOnce`),
`engine/internal/workshop/censor_profile.go:104-108` (`rating16Once`/`rating21Once`),
`engine/internal/workshop/editcensor.go:50` (`defaultEditLemOnce`). Три
последних — вне реестра.

**Ж. `netgate.Local` без тайм-аута вне реестра.**
`engine/internal/webapi/tunnel.go:279` и `:282` — тот же приём, что в D-175
(`engine/internal/supervisor/health.go:23`), но webapi-туннель не зарегистрирован.

**З. Нормализация скаляра в двух реализациях.**
`engine/internal/configyaml/configyaml.go:33` `Scalar` (кавычки → комментарий)
и `engine/internal/webapi/tunnel.go:178` `unquoteScalar` (свои правила съёма
кавычек) — одна задача, два кода.

**И. Комментарии-штампы одного анти-паттерна.**
«Ноль — без тайм-аута»: `engine/internal/models/provider.go:202`,
`engine/internal/models/weaver.go:43`, `engine/internal/models/openai.go:45`,
`engine/internal/turn/slots.go:220` — одинаковая формулировка приёма
«нулевой тайм-аут» в четырёх местах; «разбирает топ-ключ `X:`» — 22 места
(см. Б). В `digest/sources/*.md` те же штампы дословно:
`digest/sources/internal-models.md:174,335,478` («Ноль — без тайм-аута»),
`digest/sources/internal-db.md:67,72` (`busy_timeout=5000` в обоих конструкторах),
`digest/sources/internal-structural.md:138`, `digest/sources/internal-providerroute.md:91`,
`digest/sources/internal-sediment.md:143` — дословные копии комментариев
клонированных парсеров.

## 4. Итог

Числа. Всего открытых записей: 78 (D-102…D-179). В семейства дублей попадает
**49 записей**: F1 — 8 (+2 пограничных: D-122, D-145), F2 — 4 (+1 связанная:
D-115), F3 — 7, F4 — 18, F5 — 8 (2 пересекаются с F1), F6 — 4, F7 — 2.
**К слиянию предлагается 11 записей → 2** (F1: 7 записей → одна зонтичная
с чек-листом пакетов; F2: 4 → одна зонтичная), экономия 9 ID;
D-122 и D-145 (другие форматы) и D-115 (суть — кэш) оставить со ссылками. **Кругов 0, ложных записей 0**; «почти
кругов» 2 (D-102↔D-093 по сути и по дню регистрации; рецидив самописного
парсера в фиксах закрытых D-058/D-026/D-078/D-064). Вне реестра — 9 групп
повторов решений (§3), крупнейшие: 8 копий `findEngineRoot`, 5 копий
`parseConfigSection` среди самих фиксов, 6 литералов `packs/ru`, 2 копии
разбора `manifest.json`, дубль разбора секции `llm:` (webapi ↔ llmparams).

Ответ владельцу. Кругами мы не ходим: ни одна закрытая запись не открыта
заново по своей сути, ложных (уже исправленных) записей нет — открытые записи
D-102…D-179 в основном честные «хвосты класса»: закрытые волны P21–P26 чинили
свой пакет, а однотипные болячки в соседних пакетах регистрируются заново, и
это законно. Но есть два предупреждения. Первое: семь открытых записей
(D-128/D-136/D-146/D-151/D-159/D-170/D-177) — это один и тот же самописный
разборщик YAML с переименованными переменными (`inSlots`/`inSaw`/`inSediment`…,
код совпадает до имен), их стоит слить в одну запись; и хуже, что сами фиксы
закрытых записей по разбору конфигурации сделаны копипастом того же парсера в
5 пакетов — класс «свой разбор» не искореняется, а размножается каждым
закрытием. Второе: одни и те же решения копируются между пакетами и вне
реестра — восемь реализаций «подняться до go.mod», шесть литералов `packs/ru`,
два одинаковых чтения manifest.json и два чтения секции `llm:`. Пока фикс
«перевести на общий модуль (configyaml, общий findEngineRoot)» не станет
правилом закрытия, волны будут продолжать рождать клоны, и владелец будет
прав: по форме это всё больше напоминает хождение по одним и тем же граблям.
