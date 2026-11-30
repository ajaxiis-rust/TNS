# План волны P29 «Закрытие оставшихся 65 долгов» (T-31-01…T-31-13)

REG-T31, 30.11.2026. Источник — реестр долга `digest/90-DEBT.md`, открытые
записи после P28: 65 записей (5 высокая, 30 средняя, 30 низкая). Волна
закрывает их в две очереди workflow `tns65-debt-wave`:

- Этап A (P29, T-31-01…06): модули с высокой серьёзностью и их соседи —
  35 записей: langpack, portgate, providerroute (+типизация ошибок провайдера),
  sediment, selector, models (уборка).
- Этап B (P30, T-31-07…13): оставшиеся 30 записей: cmd/tns65, bank, db,
  senses, structural, supervisor, censor+workshop.

Исполнение как в P23–P28: кодеры DeepSeek в ворктрях `debt/T-31-NN`,
ревьюеры MiMo, сливающий агент с полными `gates.sh`/`build.sh`; закрытие
реестра и факты/INDEX/источники — оркестратор после каждой очереди.

Решения волны (для неоднозначных записей): мёртвые ветки, которые держат
контракт без потребителя, удаляются с их тестами, если запись прямо говорит
«удалить»; если запись предлагает «подключить ИЛИ удалить», подключается
живой контур (не удаляем функциональность). Полные свидетельства каждой
записи — в `digest/90-DEBT.md`: `grep -n '^### D-XXX ' digest/90-DEBT.md` и
блок до следующей строки `^### `.

---

### T-31-01. Языковой пакет: build/rollback, поля манифеста, батчинг, pin, cwd, тест-сторож (D-120, D-121, D-123, D-124, D-125, D-126)
- **Атомы:** D-120, D-121, D-123, D-124, D-125, D-126.
- **Выдержки атомов:** читать в `digest/90-DEBT.md` (записи D-120, D-121, D-123, D-124, D-125, D-126). Кратко: `Build`/`Open`/`Rollback` без продакшн-вызовов (`internal/langpack/build.go:94`, `versions.go:113`); `Build` теряет `Lemmatizer.Binary/Dict` манифеста (`build.go:135`, `manifest.go:14`); перевод строк идёт по одной без срока (`build.go:48`); суммы манифеста считает bash-скрипт по тексту JSON (`packs/ru/update-manifest.sh:47`); `langpack.List("packs")` зависит от cwd (`cmd/tns65/main.go:418`); тест-сторож обходит всё дерево (`langpack_test.go:203`).
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-17-internal-langpack.md`, `internal/langpack/build.go`, `internal/langpack/manifest.go`, `internal/langpack/versions.go`, `internal/enginepath/enginepath.go` (Root), секцию команд `lang` в `cmd/tns65/main.go`.
- **Создаётся:** подкоманды `tns65 lang build`, `tns65 lang rollback`, `tns65 lang pin` (регистрация рядом с `lang list` в `cmd/tns65/main.go`); тесты на них в `internal/langpack` или `cmd/tns65`.
- **Правится:** `internal/langpack/build.go` (батчинг строк + дедлайн сборки, сохранение `Binary/Dict` манифеста), `internal/langpack/manifest.go` (поля `Lemmatizer.Binary/Dict`), `internal/langpack/versions.go` (Rollback/Open если требует доделки), `cmd/tns65/main.go` (`lang list` — путь `filepath.Join(enginepath.Root(), "packs")`; регистрация трёх подкоманд), `packs/ru/update-manifest.sh` удалить, `internal/langpack/langpack_test.go` (сторож — только пакет сборки/явный инвариант в Build).
- **Писатель:** `Build` пишет каталог версий пакета и файл `current` (это уже частично есть — проверь и дополни), `pin` пересчитывает суммы в `manifest.json` через `Manifest` (JSON-библиотекой, не sed).
- **Шаги:** 1) `lang build` поверх `Build` (+батчинг/дедлайн, +поля манифеста); 2) `lang rollback` поверх `Rollback`/`Open`; 3) `lang pin` взамен bash-скрипта, скрипт удалить; 4) `lang list` через `enginepath.Root`; 5) тест-сторож сузить; 6) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/langpack/ ./cmd/tns65/ -count=1 -timeout 10m` → exit 0.
- **Документы:** нет (оркестратор после слива).
- **Исполнитель:** код.
- **Не пересекайся:** в `cmd/tns65/main.go` только блок команд `lang` (список/новая регистрация) — стартовую проводку ядра (`:222`, `:983`) правят T-31-02 и T-31-04; в `internal/langpack` не трогай `LoadManifest` как потребитель (это закрытое D-122).

---

### T-31-02. Порт-гейт: повторная проверка, причины отказа, белый список, Windows, UDP (D-135, D-137, D-138, D-139, D-140)
- **Атомы:** D-135, D-137, D-138, D-139, D-140.
- **Выдержки атомов:** читать в `digest/90-DEBT.md` (D-135, D-137, D-138, D-139, D-140). Кратко: `portgate.Run` раньше `webSrv.Listen`/`sup.Run` (`cmd/tns65/main.go:222,235,278`); отказ без причины (`portgate.go:98`); записи белого списка молча выпадают (`portgate.go:37`); Windows netstat без тайм-аута и по строке `LISTENING` (`portgate_windows.go:24,33`); UDP вне проверки (`portgate_linux.go:26`).
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-25-internal-portgate.md`, `internal/portgate/portgate.go`, `internal/portgate/portgate_linux.go`, `internal/portgate/portgate_windows.go`, старт ядра в `cmd/tns65/main.go` (`:215-290`).
- **Создаётся:** нет (тесты в `internal/portgate` при необходимости).
- **Правится:** `internal/portgate/portgate.go` (ошибка сборщика → событие журнала до `ExitDeny`; `LoadWhitelist` возвращает ошибку на неразбираемую/не-loopback запись), `internal/portgate/portgate_linux.go` (+/proc/net/udp, udp6 с тем же отбором inode), `internal/portgate/portgate_windows.go` (`exec.CommandContext` с тайм-аутом; сбор сокетов не по локализованной строке — по inode/PID из `netstat -ano` либо `GetExtendedTcpTable`), `cmd/tns65/main.go` (повторить `portgate.Run` после старта веб-сервера и детей — хук после `webSrv.Listen`/`sup.Run`, чтобы гейт видел реальных слушателей).
- **Писатель:** нет записи.
- **Шаги:** 1) ошибки гейта в журнал; 2) строгий LoadWhitelist; 3) Windows timeout + нелокализованный разбор; 4) UDP; 5) повторная проверка после старта; 6) тесты пакета + сборка.
- **Проверка:** `cd engine && go build ./... && go test ./internal/portgate/ ./cmd/tns65/ -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** в `cmd/tns65/main.go` только порядок старта вокруг порт-гейта (`:215-290`) — блок команд `lang` (T-31-01) и сборку мира `:983` (T-31-04) не трогай.

---

### T-31-03. Роутер провайдеров + типизированные ошибки провайдера (D-141, D-142, D-143, D-144, D-145, D-147, D-130)
- **Атомы:** D-141, D-142, D-143, D-144, D-145, D-147, D-130.
- **Выдержки атомов:** читать в `digest/90-DEBT.md` (D-141, D-142, D-143, D-144, D-145, D-147, D-130). Кратко: `LoadRoutedScout` без продакшн-вызовов, живой контур зовёт `LoadDeepScout` (`paganel/scout_route.go:80`, `cmd/tns65/main.go:604`, `webapi/scout_wiring.go:14`); `retryAfterError` реализован только заглушкой (`router.go:250`); статус достаётся регуляркой из текста (`router.go:234`); `knownScoutRoute` дублирует `knownRoute` (`scout_route.go:140`); `readSettingsKeys` глотает ошибки (`route.go:197`); endpoint от первого провайдера (`scout_route.go:116`, `deep_scout.go:194`); Gemini 401/403 уходит в общий `ErrProviderRefused` (`models/provider.go:351`, образец `openai.go:167`).
- **Зависит от:** нет (типизированная ошибка создаётся в этой же задаче).
- **Читать:** `digest/modules/M-28-internal-providerroute.md`, `internal/providerroute/router.go` (`knownRoute`, `aliveLocked`, `retryAfter`, `httpStatus`), `internal/paganel/scout_route.go`, `internal/models/provider.go:330-420` (`StreamParams`), `internal/models/openai.go:150-180` (образец `ErrProviderKeyRejected`).
- **Создаётся:** типизированная ошибка клиента с полями статус/Retry-After в `internal/models` (например `ProviderStatusError`/расширение `ErrProviderKeyRejected`), тесты роутера и клиентов.
- **Правится:** `internal/models/provider.go` и `internal/models/openai.go` — ТОЛЬКО типизация ошибок в `StreamParams`: статус и `Retry-After` в поле ошибки, Gemini 401/403 → `ErrProviderKeyRejected` (D-130); `internal/providerroute/router.go` (`retryAfter` читает поле ошибки; `httpStatus` читает поле статуса; экспорт сборки маршрута с проверкой доступности), `internal/providerroute/route.go` (`readSettingsKeys` возвращает ошибку + событие `slot.wiring_fail`), `internal/paganel/scout_route.go` (убрать `knownScoutRoute`/`routeHasKey`, звать экспортированную сборку маршрута; endpoint фактического клиента), `internal/paganel/deep_scout.go` (endpoint из слота), `cmd/tns65/main.go:604` и `internal/webapi/scout_wiring.go:14` (`LoadRoutedScout` вместо `LoadDeepScout`).
- **Писатель:** нет записи (события журнала `slot.wiring_fail`).
- **Шаги:** 1) типизированная ошибка в models (статус + Retry-After; 401/403 Gemini); 2) роутер читает поля вместо regex; 3) экспорт маршрута из providerroute и перевод paganel; 4) `readSettingsKeys` строгий; 5) endpoint фактического клиента; 6) подключение `LoadRoutedScout` в двух точках; 7) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/providerroute/ ./internal/paganel/ ./internal/models/ -count=1 -timeout 15m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** в `internal/models` только `StreamParams` и типы ошибок (`provider.go` ~330-420, `openai.go` ~150-180) — остальную уборку models (`:52-57`, `:601+`, `weaver.go`, `embed.go`, список моделей) делает T-31-06; в `cmd/tns65/main.go` только `:604`.

---

### T-31-04. Осаждение: вектор дедупа, префильтр, порог, имена событий, границы слов, slots (D-148, D-149, D-150, D-152, D-153, D-154)
- **Атомы:** D-148, D-149, D-150, D-152, D-153, D-154.
- **Выдержки атомов:** читать в `digest/90-DEBT.md` (D-148, D-149, D-150, D-152, D-153, D-154). Кратко: вектор считается, но `Write` получает `vectorID=0`, в `vectors` никто не пишет (`sediment/pipeline.go:95,110`); `paganel.NewPrefilter` без продакшн-вызова, `NewPipeline` без префильтра (`cmd/tns65/main.go:983`); `LoadDedupConfig` зовут только тесты (`pipeline.go:45`); имена событий заданы дважды (`autocritic.go:38`, `journal.go:12`); `strings.ReplaceAll` без границ слов (`clean.go:86`); `Slots` не пишется (`write.go:57`).
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-30-internal-sediment.md`, `internal/sediment/pipeline.go`, `internal/sediment/clean.go`, `internal/sediment/write.go`, `internal/sediment/journal.go`, `internal/sediment/autocritic.go`, `internal/paganel/prefilter.go`, сборка мира в `cmd/tns65/main.go` (~950-1000) и образец `wireBookSettings`.
- **Создаётся:** миграция литературной базы — колонка `slots` в таблице записей оседания (если её нет), тесты.
- **Правится:** `internal/sediment/pipeline.go` (писать BLOB в `vectors` с `owner_table='sediment_scene'`, передавать `vectorID` в `Write`; `Pipeline.Dedup` из `LoadDedupConfig`; приём префильтра в `NewPipeline`), `internal/sediment/clean.go` (замена по границам слова, приём как `matchNoncut`), `internal/sediment/write.go` (писать `slots`), `internal/sediment/autocritic.go` (константы из `journal.go`, дубль удалить), `cmd/tns65/main.go` (строить `paganel.NewPrefilter(world)` и читать `sediment`-секцию как `wireBookSettings`, передавать в `NewPipeline`).
- **Писатель:** `vectors` (BLOB) и `slots` в литературной базе.
- **Шаги:** 1) вектор дедупа пишется и передаётся; 2) префильтр строится и передаётся; 3) порог читается из конфигурации; 4) имена событий едины; 5) замена по границам слов; 6) slots в схеме и записи; 7) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/sediment/ ./internal/paganel/ ./cmd/tns65/ -count=1 -timeout 15m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** в `cmd/tns65/main.go` только сборка мира вокруг `NewPipeline` (~950-1000) — старт порт-гейта (T-31-02) и `lang` (T-31-01) не трогай; `internal/db/schema/literary` трогай только для колонки `slots` (мир-схему не трогай — T-31-09).

---

### T-31-05. Пила: подключение, граница сцены, нити, webapi-настройки, ошибки, пустой профиль (D-155, D-156, D-157, D-158, D-160, D-161)
- **Атомы:** D-155, D-156, D-157, D-158, D-160, D-161.
- **Выдержки атомов:** читать в `digest/90-DEBT.md` (D-155, D-156, D-157, D-158, D-160, D-161). Кратко: `selectStage` без поля `saw` (`turn/stages.go:169,626`); датчик границы/арка без вызовов (`selector/sceneboundary.go:44,88`); `saw_state`/`scene_arc` никем не читаются (`saw.go:239,165`); webapi повторяет умолчания Пилы (`webapi/handlers_coeffs.go:386`, `saw.go:49`); ошибка `persist` глотается (`saw.go:213`); пустой профиль даёт 0.5 (`saw.go:31`).
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-31-internal-selector.md`, `internal/selector/saw.go`, `internal/selector/sceneboundary.go`, `internal/turn/stages.go` (~150-180, ~600-640), `internal/webapi/handlers_coeffs.go:360-410`.
- **Создаётся:** стадия границы сцены в `internal/turn` (или вызов датчика в существующей точке хода), тесты.
- **Правится:** `internal/selector/saw.go` (загрузка нитей из `saw_state` в `NewSaw`, арка на старте сцены; `PhaseBreak` возвращает ошибку/событие; пустой профиль — среднее по двум ключам без раннего выхода), `internal/selector/sceneboundary.go` (подключить), `internal/turn/stages.go` (сборка Пилы из психотипа героя + `LoadSawConfig`, проброс в `selectStage` с нитью и связью настроения; стадия границы сцены), `internal/webapi/handlers_coeffs.go` (значения из `selector.DefaultSawConfig`, загрузка через `LoadSawConfig`).
- **Писатель:** `saw_state`/`scene_arc` (теперь читаются на старте).
- **Шаги:** 1) Пила собирается и передаётся в `selectStage`; 2) нити/арка загружаются; 3) стадия границы сцены; 4) webapi через `DefaultSawConfig`/`LoadSawConfig`; 5) ошибка persist видна; 6) пустой профиль; 7) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/selector/ ./internal/turn/ ./internal/webapi/ -count=1 -timeout 15m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `turn/stages.go` здесь только сборка Пилы/границы (~150-180, ~600-640) — строку `:869` (фолбэк weaver) правит T-31-06; в `webapi` только `handlers_coeffs.go` (scout_wiring — T-31-03, service.go — T-31-11).

---

### T-31-06. Модели: мёртвая деградация, пресеты, проверка токенов, нулевой вектор, тайм-аут списка (D-127, D-131, D-132, D-133, D-134)
- **Атомы:** D-127, D-131, D-132, D-133, D-134.
- **Выдержки атомов:** читать в `digest/90-DEBT.md` (D-127, D-131, D-132, D-133, D-134). Кратко: `CompleteChat`/`degradeChat` без продакшн-вызовов (`provider.go:601,644`); `ProviderPresets`/`ResetProvider` только из тестов (`provider.go:52,57`); проверка токенов ловит любые `[` `]` (`weaver.go:66`); нулевой вектор → ось x (`embed.go:130`); список моделей без тайм-аута (`openai.go:252`).
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-21-internal-models.md`, `internal/models/provider.go` (~40-70, ~590-660), `internal/models/weaver.go`, `internal/models/embed.go`, `internal/models/openai.go:240-270`, `internal/netgate/gate.go` (`ClientTimeout`/`LocalTimeout`).
- **Создаётся:** нет.
- **Правится:** `internal/models/provider.go` — удалить `CompleteChat`, `degradeChat`, `collectStream`, `fallbackChat`, `PathFallback` и счётчики `Usage` с их тестами (откат остаётся в `internal/turn`); удалить неиспользуемые `ProviderPresets`/`ResetProvider` (имена провайдеров — из внешнего реестра); `internal/models/weaver.go` — проверка шаблона токена регуляркой «скобки с именем внутри»; `internal/models/embed.go` — ошибка «нулевой вектор» + событие `embed.fail`; `internal/models/openai.go` — список моделей через `netgate.ClientTimeout` с тайм-аутом из настроек слота (`gen_timeout`).
- **Писатель:** нет записи.
- **Шаги:** 1) удалить мёртвую деградацию; 2) удалить пресеты; 3) проверка токена по шаблону; 4) нулевой вектор — ошибка; 5) тайм-аут списка моделей; 6) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/models/ -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** в `provider.go`/`openai.go` НЕ трогай `StreamParams` и типы ошибок (~330-420 и ~150-180) — это T-31-03; `turn/stages.go:869` — только вызов `weaver`-проверки при необходимости (сборку Пилы там не трогай — T-31-05).

---

### T-31-07. Запуск ядра: ошибки сервера, журнал ребёнка, ковка, пути, задачи, гонка, бюджеты (D-103, D-104, D-105, D-106, D-107, D-108, D-109)
- **Атомы:** D-103, D-104, D-105, D-106, D-107, D-108, D-109.
- **Выдержки атомов:** читать в `digest/90-DEBT.md` (D-103…D-109). Кратко: ошибка `webSrv.Serve` только в stderr (`main.go:240`); ребёнок снова открывает журнал ядра (`main.go:1196,1302`); очередь колец растёт без ковки (`main.go:894,201`); путь базы мира в шести местах (`main.go:942,955,1091,1166,1263,557`); `runForgeCardTask`/`runDeepreadTask` только из CLI (`main.go:706,1128,1248`); гонка второго надзирателя (`main.go:334,337`); задачи роя без бюджета (`main.go:1218,1142,1360`).
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-01-cmd-tns65.md`, `cmd/tns65/main.go` (весь контур запуска/роя), `internal/db` (писатель/корень), `internal/journal`.
- **Создаётся:** функция пути базы мира в `internal/db` (`WorldDBPath(root, slug string) string`), тесты.
- **Правится:** `cmd/tns65/main.go` — `webSrv.Serve` неожиданная ошибка гасит контекст ядра и даёт ненулевой код; журнал ребёнка — свой файл (swarm.log) или файловая блокировка на общий путь (одно решение, обосновать); при несобранной ковке писать событие и не ставить кольца; шесть путей базы мира — на `db.WorldDBPath`; swarm forge-card/deepread — оставить как операторский инструмент и покрыть тестом (либо удалить ветки, если после проверки вызовов они реально мертвы — решение зафиксировать в коммит-сообщении); проверка надзирателя и создание — под одной блокировкой; контекст с дедлайном из настроек задачи в `RunForgeBook`/разбор.
- **Писатель:** журнал ребёнка (отдельный файл), база мира через общий путь.
- **Шаги:** 1) ошибка сервера → отмена ядра; 2) журнал ребёнка; 3) ковка и очередь колец; 4) единый путь базы мира; 5) swarm-задачи (тест или удаление); 6) гонка надзирателя; 7) дедлайн задач; 8) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./cmd/tns65/ ./internal/db/ -count=1 -timeout 15m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** в `internal/db` только новая функция пути (`WorldDBPath`) — писателей/миграции (D-117/D-119) делает T-31-09; блок `lang` (T-31-01), старт порт-гейта (T-31-02), сборку мира (T-31-04) не трогай.

---

### T-31-08. Банк: кэш узоров, биндер фактов, выборка, счётчик, окно, вытеснение (D-110, D-111, D-112, D-113, D-114, D-115)
- **Атомы:** D-110, D-111, D-112, D-113, D-114, D-115.
- **Выдержки атомов:** читать в `digest/90-DEBT.md` (D-110…D-115). Кратко: `PickScene`/кэш узоров без внешних вызовов (`bank.go:251`); `Binder` получает nil в обеих продакшн-точках (`bank.go:32`, `turn/stages.go:157`, `webapi/handlers_chat.go:293`); полный скан пула (`bank.go:307,215`); `usage_count` не растёт (`bank.go:347`, `workshop/style.go:273`, `workshop/forge_pipeline.go:193`); окно повторяемости в пределах банка (`bank.go:386`); кэш без вытеснения (`bank.go:118,136`).
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-06-internal-bank.md`, `internal/bank/bank.go`, `internal/turn/slots.go` (`SlotBinder`), `internal/turn/stages.go:150-165`.
- **Создаётся:** адаптер `Binder` над `SlotBinder` (в `internal/bank` или `internal/turn`), общий на процесс кэш узоров с пределом записей и вытеснением по попаданиям, тесты.
- **Правится:** `internal/bank/bank.go` — выборщик спрашивает `PatternKnown` и зовёт `PickScene` из стадии исполнения; кэш узоров в зависимостях сервиса (не глобал), с лимитом; выборка по тегам в SQL с индексом либо кэш тегов, бюджет через контекст; `usage_count` увеличивать при выдаче (или таблица выдач); окно повторяемости — общая структура с мьютексом (рядом с кэшем); `internal/turn/stages.go:157` и `internal/webapi/handlers_chat.go:293` — передавать биндер-адаптер вместо nil.
- **Писатель:** счётчик `usage_count` при выдаче.
- **Шаги:** 1) биндер фактов подключён; 2) кэш узоров в deps + лимит; 3) выборка по тегам/кэш тегов; 4) usage_count растёт; 5) окно повторяемости общее; 6) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/bank/ ./internal/turn/ ./internal/webapi/ -count=1 -timeout 15m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** в `turn/stages.go` только `:157` (передача биндера) — сборку Пилы (T-31-05) не трогай; в `workshop/style.go`/`forge_pipeline.go` только строки записи `usage_count` (остальное — T-31-13/T-31-xx не трогай).

---

### T-31-09. Базы: контекст запросов и имя файла миграции (D-117, D-119)
- **Атомы:** D-117, D-119.
- **Выдержки атомов:** читать в `digest/90-DEBT.md` (D-117, D-119). Кратко: `Exec`/`Begin`/`Query` без контекста (`db/writers.go:136,163`, `db/open.go:77`); ошибка миграции без имени файла (`db/migrate.go:95,34`).
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-12-internal-db.md`, `internal/db/writers.go`, `internal/db/open.go`, `internal/db/migrate.go`.
- **Создаётся:** нет.
- **Правится:** `internal/db` — `ExecContext`/`BeginTx`/`QueryContext` с контекстом в `Handle`/`Tx`, передавать контекст хода от вызывающих (точки вызова в `internal/turn`, `internal/workshop`, `internal/webapi` — где есть ctx); `migration` хранит каталог, ошибка оборачивается `db: migration <каталог>/<файл>: %w`.
- **Писатель:** нет (только способ вызовов).
- **Шаги:** 1) контекст во все запросы db; 2) имя файла в ошибке миграции; 3) тесты db и потребителей.
- **Проверка:** `cd engine && go build ./... && go test ./internal/db/ ./internal/turn/ ./internal/workshop/ ./internal/webapi/ -count=1 -timeout 15m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** в `internal/db` не трогай `WorldDBPath` (T-31-07) и схему мира; `slots` литературной базы — T-31-04.

---

### T-31-10. Чувства: окно омонима, WindowText, кэш векторов, теги хода, имена собственные (D-162, D-163, D-164, D-165, D-167)
- **Атомы:** D-162, D-163, D-164, D-165, D-167.
- **Выдержки атомов:** читать в `digest/90-DEBT.md` (D-162, D-163, D-164, D-165, D-167). Кратко: `Index` слова считается в двух системах координат (`senses/vectors.go:342`, `cmd/tns65-lemmaru/main.go:76`, `deepread/lemmas.go:135`); `WindowText` экспортирован без внешних вызовов (`vectors.go:332`); вектор окна не кэшируется (`vectors.go:209,256`); векторный счёт не подключён к тегам хода (`turn/scenetags.go:124`, `deepread/run.go:277`); имена собственные — эвристика по заглавной букве (`vectors.go:143`).
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-32-internal-senses.md`, `internal/senses/vectors.go`, `internal/turn/scenetags.go:100-140`, `internal/deepread/run.go:270-290`.
- **Создаётся:** нет (тесты при необходимости).
- **Правится:** `internal/senses/vectors.go` — окно брать из среза токенов `window`, не искать по `Index` в исходной строке; `WindowText` сделать неэкспортируемой (или покрыть тестом и объявить контрактом — решение зафиксировать); кэш «текст окна → вектор» в `VectorLayer` на прогон; началом предложения считать также `:`, `—`, открывающую кавычку; `internal/turn/scenetags.go` — передавать загрузчик векторов в `LoadSenseLayer` с ограничением по задержке (источник — настройки хода).
- **Писатель:** нет записи.
- **Шаги:** 1) единая система координат окна; 2) WindowText не экспортируется/покрыта; 3) кэш вектора окна; 4) векторный счёт в тегах хода; 5) эвристика имён расширена; 6) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/senses/ ./internal/turn/ -count=1 -timeout 15m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `turn/scenetags.go` только проводка загрузчика (стадии Пилы/границы — T-31-05, `stages.go:157` биндер — T-31-08).

---

### T-31-11. Структура: веса композиции, BumpUsage, ResetScope, загрузка реестра (D-168, D-169, D-171, D-172)
- **Атомы:** D-168, D-169, D-171, D-172.
- **Выдержки атомов:** читать в `digest/90-DEBT.md` (D-168, D-169, D-171, D-172). Кратко: `compositionStage` без `cfg` (`turn/stages.go:167`, `structural/score.go:71`); `BumpUsage` мёртв при дубле SQL (`structural/drift.go:36`, `turn/composition.go:496`); `ResetScope` не использует `now` (`drift.go:85`, `book/wake.go:181`); ошибки `LoadFamilies` глотаются (`webapi/service.go:378`, `cmd/tns65/main.go:1192`).
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-33-internal-structural.md`, `internal/structural/score.go`, `internal/structural/drift.go`, `internal/turn/stages.go:160-170`, `internal/turn/composition.go:490-500`, `internal/book/wake.go:175-185`.
- **Создаётся:** нет.
- **Правится:** `internal/structural/score.go`/`drift.go` — `LoadCompositionConfig` зовётся при сборке конвейера, `Config` в стадию; `commitCompositionUsage` зовёт `BumpUsage` в `db.Tx` (или `BumpUsage` принимает `*db.Tx`); `ResetScope` — убрать неиспользуемый `now` (и из вызова `book/wake.go:181`); `internal/turn/stages.go:167` — проброс `Config`; `internal/webapi/service.go:378` и `cmd/tns65/main.go:1192` — логировать ошибку `LoadFamilies` и отказывать в запуске ковки явным сообщением.
- **Писатель:** нет записи.
- **Шаги:** 1) веса композиции из конфигурации в стадию; 2) BumpUsage единственным писателем; 3) ResetScope без `now`; 4) ошибки реестра не глотаются; 5) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/structural/ ./internal/turn/ ./internal/book/ ./internal/webapi/ ./cmd/tns65/ -count=1 -timeout 15m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** в `turn/stages.go` только `:167` (Config) — сборка Пилы (T-31-05), `:157` (T-31-08), `:869` (T-31-06) — не трогай; в `cmd/tns65/main.go` только `:1192`.

---

### T-31-12. Надзиратель: потолок остановки, health-тайм-аут, журнал ребёнка, счётчик, замок (D-174, D-175, D-176, D-178, D-179)
- **Атомы:** D-174, D-175, D-176, D-178, D-179.
- **Выдержки атомов:** читать в `digest/90-DEBT.md` (D-174, D-175, D-176, D-178, D-179). Кратко: `<-c.done` без тайм-аута, `signalProcess` только SIGTERM (`child.go:231,338`); health без тайм-аута (`health.go:23`, `netgate/gate.go:129`); журнал ребёнка не закрывается (`child.go:58`, `status.go:63`); счётчик деградаций не сбрасывается (`child.go:254,175`); любая ошибка замка → `ErrAlreadyRunning` (`lock.go:34`).
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-34-internal-supervisor.md`, `internal/supervisor/child.go`, `internal/supervisor/health.go`, `internal/supervisor/status.go`, `internal/supervisor/lock.go`, `internal/netgate/gate.go`.
- **Создаётся:** нет.
- **Правится:** `internal/supervisor/child.go` — тайм-аут ожидания в `terminate` с эскалацией до `Kill` (поле в `Config`); хранить `*journal.Logger` и закрывать в `terminate`; сбрасывать счётчик деградаций при готовности, историю падений — отдельным полем; `internal/supervisor/health.go` — `netgate.LocalTimeout` с тайм-аутом из `PollInterval`/`ReadyTimeout`; `internal/supervisor/lock.go` — `ErrAlreadyRunning` только для «занято» (EWOULDBLOCK), остальное — обёрнутой ошибкой.
- **Писатель:** нет записи.
- **Шаги:** 1) потолок остановки + Kill; 2) health-тайм-аут; 3) закрытие журнала ребёнка; 4) сброс счётчика; 5) замок строгий; 6) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/supervisor/ -count=1 -timeout 15m` → exit 0 (известный флэйк `TestNoShortReadyBudget` — зелёный перезапуск считается зелёным).
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `internal/supervisor/supervisor.go` `parseChildren` уже на configyaml (закрыто P28) — не трогай; только перечисленные файлы.

---

### T-31-13. Синглтон-кэши на процесс в трёх пакетах (D-184)
- **Атомы:** D-184.
- **Выдержки атомов:** читать в `digest/90-DEBT.md` (D-184). Кратко: `censor/censor.go:93` (`checkers`, `engineRootOnce`), `workshop/censor_profile.go:104` (`rating16Once`/`rating21Once`), `workshop/editcensor.go:50` (`defaultEditLemOnce`) — глобальные синглтон-кэши.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-10-internal-censor.md`, `internal/censor/censor.go`, `internal/workshop/censor_profile.go`, `internal/workshop/editcensor.go`, образец решения D-115 (`internal/bank`).
- **Создаётся:** нет.
- **Правится:** `internal/censor/censor.go`, `internal/workshop/censor_profile.go`, `internal/workshop/editcensor.go` — кэши в зависимости сервиса (конструктор/параметр), а не пакетные глобалы; подмена в тестах — через внедрение; вызывающих перевести.
- **Писатель:** нет записи.
- **Шаги:** 1) censor-кэши в deps; 2) workshop-кэши в deps; 3) вызывающие; 4) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/censor/ ./internal/workshop/ -count=1 -timeout 15m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** в `workshop` только `censor_profile.go` и `editcensor.go` (строки кэшей) — `usage_count` записи (T-31-08) и остальное не трогай; в `censor` только кэши (`engineRootOnce` при этом остаётся однократным вычислением — это не долг, долг — мутабельные синглтоны).
