# Волна P37 «Живой ход» (T-37-01…T-37-19)

REG-T37, 14.12.2026. Источник — реестр долга `work/AUDIT-REGISTRY-20261214.md`, 22 открытые записи D-190…D-211 (2 высокая, 15 средняя, 5 низкая). Волна закрывает 17 атомарных задач в двух очередях workflow `tns65-debt-wave`:

- Этап A (P37, T-37-01…08): живой ход и его наблюдаемость — 8 задач.
- Этап B (P38, T-37-09…17): мастерская, книга и станция — 9 задач.

Исполнение как в P23–P28: кодеры DeepSeek в ворктрях `debt/T-37-NN`, ревьюеры MiMo, сливающий агент с полными `gates.sh`/`build.sh`; закрытие реестра и факты/INDEX/источники — оркестратор после каждой очереди.

Решения волны (для неоднозначных записей): подключаем живой контур (не удаляем функциональность); если запись предлагает «подключить ИЛИ удалить», подключается.

---

### T-37-01. Закрытие сцен по границе и главе, оседание живых сцен по живому пути (D-190, высокая)

- **Атомы:** D-190.
- **Выдержки атомов:** `engine/internal/turn/stopcrane.go:26` — константа `sceneStatusOpen`; вставки сцен всегда open (`stopcrane.go:137`, `digest.go:200`, `engine/internal/book/chapter.go:463`); UPDATE `scenes` SET status в прод-коде отсутствует; гейт конвейера `engine/internal/sediment/pipeline.go:84` требует closed → каждый живой заказ оседания закрывается failed (`engine/internal/workshop/scheduler.go:261`); e2e маскирует: тест сам ставит closed руками (`engine/e2e/int12_workshop_test.go:194`, комментарий о дефекте — :173).
- **Зависит от:** нет.
- **Читать:** `engine/internal/turn/stopcrane.go` (строки 26, 137); `engine/internal/sediment/pipeline.go:84`; `engine/internal/workshop/scheduler.go:261`; `engine/e2e/int12_workshop_test.go:194`.
- **Создаётся:** пишем код закрытия сцены при границе хода и при закрытии главы (аналог тестовых UPDATE в прод-коде), чтобы заказ оседания шел до done.
- **Правится:** `engine/internal/turn/stopcrane.go`; `engine/internal/sediment/pipeline.go:84`; `engine/internal/workshop/scheduler.go:261`.
- **Писатель:** `core` (живой ход и рождение таблиц хода).
- **Шаги:**
  1. Добавить `engine/internal/turn/stopcrane.go:137` — `UPDATE scenes SET status = 'closed' WHERE …` при коммите хода (где стоит граница сцены); закрытие последней сцены сессии — при закрытии главы.
  2. Проверить, что `engine/internal/sediment/pipeline.go:84` видит статус `closed` и меняет `failed → done`.
  3. Запустить `gates.sh` и `int12_workshop_test.go` по живому пути вместо ручного `UPDATE`.
- **Проверка:** `cd engine && go build ./... && go test ./internal/sediment/ -count=1 -timeout 10m` → `failed → done` без ручного `UPDATE`; `gates.sh` зелёный без поднятой станции.
- **Документы:** зеркало `DOCS/02-ARCHITECTURE.md:84` (инвариант конвейера pipeline.go:84 — `status='closed'`).
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-14 — коммит 745d8d3 (UPDATE scenes closed при границе хода и главе; осадание failed→done; ревью 1/3).

---

### T-37-02. Цензорная ступень на выдаче живого хода (D-209, высокая)

- **Атомы:** D-209.
- **Выдержки атомов:** реестр стадий хода (`engine/internal/turn/stages.go:158`) цензора не содержит; на тексте ответа игроку `Check` не зовётся — в `internal/turn` из censor только `IsRefusal` (`news_scene.go:132`); цензор стоит в варке (`engine/internal/workshop/horoscope.go:235`), осадении (`engine/internal/sediment/write.go:44`) и ковке колец — а заявлено «словарная цензура всего живого» (`DOCS/02-ARCHITECTURE.md:79`).
- **Зависит от:** нет.
- **Читать:** `engine/internal/turn/stages.go:158-191`; `engine/internal/workshop/horoscope.go:235`; `engine/internal/sediment/write.go:44`.
- **Создаём:** ступень цензуры после execute (до стрима/коммита): брак → fallback-путь; профиль по рейтингу мира.
- **Правится:** `engine/internal/turn/stages.go:158-191`; `engine/internal/workshop/horoscope.go:235`.
- **Писатель:** `core` (защита живого хода).
- **Шаги:**
  1. Добавить в `engine/internal/turn/stages.go` — after `execute` stage: `censor.Check(text)` → если брак → `fallback` путь (короткий промпт или деградация).
  2. Прочитать профиль по рейтингу мира из `config.yaml` в стадию хода.
  3. Запустить `gates.sh` и e2e-Verne с подменённым эмбеддером: проверка цензора на реплике игрока.
- **Проверка:** `cd engine && go build ./... && go test ./internal/turn/ ./internal/censor/ -count=1 -timeout 10m` → зелёный; e2e-Verne проходит с цензором на реплике.
- **Документы:** зеркало `DOCS/02-ARCHITECTURE.md:79` (цензор на живой ход).
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит 752027f (censorStage после execute: Check по профилю рейтинга, брак → fallback; ревью 1/3).

---

### T-37-03. Датчик границы сцены по канону п.22 TNS65-PARADIGM.md (D-191, D-192, D-193)

- **Атомы:** D-191, D-192, D-193.
- **Выдержки атомов:** пункт 22 `TNS65-PARADIGM.md:222`: сцена — непрерывный отрезок главы; граница задаётся сменой места, времени или участников; глаголы движения («перешли в дом», «вышли на дорогу», «проплыл», «прошёл», «проехал»); смена участников — ближний круг NPC плюс названные в реплике; детектор ловит имя и глагол смены (покинул, ушёл, умер, вернулся); перемещение к известному месту — без скачка времени; арка сцены — драматическая дуга; **две кривые идут в параллель, Селектор видит оба сигнала**.
- **Зависит от:** нет.
- **Читать:** `TNS65-PARADIGM.md:222`; `engine/internal/turn/scene.go:79` (все ростер); `engine/internal/turn/troupe.go:288` (LoadRoster); `engine/internal/turn/timejump.go:261` (PositionShift).
- **Создаём:** 1) состав сцены — ближний круг плюс названные в реплике; 2) словарь глаголов движения — пополняем из канона; 3) перемещение к месту без скачка времени; 4) сигнал границы и арка сцены пишутся в факты Селектора (скоринг момента).
- **Правится:** `engine/internal/turn/scene.go:79`; `engine/internal/turn/troupe.go:288`; `engine/internal/turn/timejump.go:261`.
- **Писатель:** `selector` (приёмник сигнала).
- **Шаги:**
  1. Изменить `engine/internal/turn/scene.go:79` — составParticipants: ближний круг NPC + лица, названные в Input.PlayerText (детектим по лемматизатору).
  2. Пополнить лексикон движка глаголами движения из канона п.22: добавить «вышли», «прошли», «перешли», «проехали».
  3. В `engine/internal/turn/timejump.go:261` — снять требование скачка времени для перемещения к известному месту.
  4. В `engine/internal/selector/sceneboundary.go` — сделать читателем сигнала границы и значения арки (скор или флаг).
- **Проверка:** `cd engine && go build ./... && go test ./internal/selector/ -count=1 -timeout 10m` → состав сцены и глаголы движения покрыты; тесты селектора видят сигнал границы.
- **Документы:** зеркало `TNS65-PARADIGM.md:222` (пункт 22).
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-14 — коммит e882467 (состав сцены + глаголы движения + перемещение без timejump + сигнал границы в Селектор; ревью 1/3).

---

### T-37-04. Потребители тайн и инструментов героя (D-197, D-198)

- **Атомы:** D-197, D-198.
- **Выдержки атомов:**
  - *Тайны*: `DOCS/MECHANICS.md:305`, §24 — тайна назначается из «полотна тайн», флаги «намекать» и «раскрывать»; `GLOSSARY.md:54` — полотно тайн `character_layers`.
  - *Инструменты*: `DOCS/MECHANICS.md:677`, §55 — инструменты слоем `tools` в `character_layers`; события мира (`events`, вид `hero_tools`), сцена получает в факторах (`SceneFrame.HeroTools`).
- **Зависит от:** нет.
- **Читать:** `engine/internal/turn/secrets.go` (Assign/Assigned); `engine/internal/turn/tools.go` (HeroTools struct); `engine/internal/turn/prepath.go:681` (HeroTools в SceneFrame).
- **Создаём:**
  1. *Тайны*: подключить вывод намёков в промпт Ткача по флагу `hint` — генератор вплетает намеки на тайну.
  2. *Инструменты*: писать события изменения набора инструментов (находки, утраты) и передавать набор в запрос модели как фактор сцены.
- **Правится:** `engine/internal/turn/secrets.go`; `engine/internal/turn/tools.go`; `engine/internal/turn/prepath.go:681`.
- **Писатель:** `core` (тайны) + `selector` (инструменты).
- **Шаги:**
  1. В `engine/internal/turn/stages.go` — после вычисления `st.Secrets`: добавить блок с `hint` → формировать строку намёков для промпта генерации.
  2. В `engine/internal/turn/tools.go` — реализовать `applyHeroToolEvents`: события мира add/remove в набор инструментов героя.
  3. В `engine/internal/turn/prepath.go:681` — `HeroTools` читать из поля `Frame` и подставлять в промпт Ткача.
- **Проверка:** `cd engine && go build ./... && go test ./internal/turn/ -count=1 -timeout 10m` → намёки и инструменты попадают в запрос модели; проверка по e2e-Verne.
- **Документы:** зеркало `DOCS/MECHANICS.md:305`, §24 и `DOCS/MECHANICS.md:677`, §55.
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-14 — коммит d081a7e (намеки тайны в промпт Ткача; события hero_tools add/remove; HeroTools в SceneFrame и промпт; ревью 1/3).

---

### T-37-05. Потребители векторов слов, предвыбора и вердиктов сарказма/флирта (D-198, остаток)

- **Атомы:** ранние векторы слов (D-198), предвыбор (D-198), вердикты сарказма/флирта (D-198).
- **Выдержки атомов:**
  - *Векторы*: `DOCS/01-PARADIGM.md:125` — «промежуточные векторы кормят Пилу и релевантность варки».
  - *Предвыбор*: `GLOSSARY.md:78` — «Предвыбор — шаг алгоритма хода: выбор банки или преднабор промпта Ткача до подтверждения смысла».
  - *Сарказм/флирт*: словарные детекторы есть в коде (`stages.go:476`), но не запрашиваются стадиями; закрыт D-050 (25.11.2026, T-25-03).
- **Зависит от:** нет.
- **Читать:** `engine/internal/turn/stages.go:334` (Cut.Words); `engine/internal/turn/prepath.go:716` (preselect); `engine/internal/turn/sarcasm.go:136` (D-050).
- **Создаём:**
  1. *Векторы*: подключить ранние векторы слов в факты Селектора (скоринг момента).
  2. *Предвыбор*: сохранить выбор в памяти хода, читать как шаг предварительного пути.
  3. *Сарказм/флирт*: подключить verdics в состав предпути (SarcasmVerdict, FlirtVerdict).
- **Правится:** `engine/internal/turn/stages.go:334`; `engine/internal/turn/prepath.go:716`; `engine/internal/turn/sarcasm.go:136`.
- **Писатель:** `selector` (векторы и предвыбор) + `core` (сарказм/флирт).
- **Шаги:**
  1. В `engine/internal/turn/stages.go` — после `cut.Words`: добавить вектор в `st.EarlyVectors` → читать в селекторе.
  2. В `engine/internal/turn/prepath.go` — сохранить `preselect` в `Prepath`, читать в `selector.go`.
  3. В `engine/internal/turn/sarcasm.go` — вердикт `Sarcastic`/`Flirt` возвращать как verdict Verdict, читать в стадию хода.
- **Проверка:** `cd engine && go build ./... && go test ./internal/turn/ -count=1 -timeout 10m` → векторы и предвыбор в фактах; вердикты сарказма/флирта в стадию.
- **Документы:** зеркало `DOCS/01-PARADIGM.md:125` и `GLOSSARY.md:78`.
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит 2a7e102 (ранние векторы и предвыбор в факты Селектора; вердикты сарказма/флирта в стадиях; ревью 1/3).

---

### T-37-06. Пила: сбой фазы событиями и подготовка к пику (D-199)

- **Атомы:** D-199.
- **Выдержки атомов:** `DOCS/MECHANICS.md:155`, §12 — «события мира иногда сбивают фазу извне — иначе Пила читается как насос». `PhaseBreak` (`engine/internal/selector/saw.go:224`) уменьшает все нити вдвое и пишет событие `saw.phase_break` в журнале; вызывается только из тестов. `DOCS/MECHANICS.md:157`, §12 — «Пила же — план варки: к назревающему пику сцена готовится заранее, фоном»; priority 2 очереди — «сцены к ближайшим пикам Пилы».
- **Зависит от:** нет.
- **Читать:** `engine/internal/selector/saw.go:224` (PhaseBreak); `engine/internal/selector/selector.go` (Select — рекомендация Пилы); `engine/internal/workshop/queue.go:30` (KindPythia); `engine/cmd/tns65/main.go:1077` (ringStep).
- **Создаём:**
  1. *Сбой фазы*: вызвать `PhaseBreak()` из обработки событий мира — смерть персонажа, разрыв связи, неожиданная весть.
  2. *Пик варки*: в payload заказа гороскопа передать текущее состояние Пилы (`saw_state`), мастерская готовит заготовку к назревающему пику.
- **Правится:** `engine/internal/selector/saw.go:224`; `engine/internal/workshop/queue.go:30`; `engine/cmd/tns65/main.go:1077`.
- **Писатель:** `selector` (PhaseBreak) + `workshop` (horoscope payload).
- **Шаги:**
  1. В `engine/internal/selector/tools.go` — добавить вызов `saw.PhaseBreak()` при детекции событий: смерть/разрыв/весть.
  2. В `engine/internal/workshop/generate.go` — в `chatHoroscopeForecast` payload передать `saw_state`; мастерская готовит гороскоп к пику.
  3. Запустить e2e-Verne: фаза меняется событиями, гороскоп подстраивается под пик.
- **Проверка:** `cd engine && go build ./... && go test ./internal/selector/ ./internal/workshop/ -count=1 -timeout 10m` → `PhaseBreak` срабатывает от событий; payload гороска содержит `saw_state`.
- **Документы:** зеркало `DOCS/MECHANICS.md:155`, §12 и `DOCS/MECHANICS.md:157`, §12.
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит d7cef39 (PhaseBreak от событий, saw_state в payload гороскопа; ревью 1/3; пин манифеста 3f38473).

---

### T-37-07. Параметры Ткача в живом ходе (D-206)

- **Атомы:** D-206.
- **Выдержки атомов:** `DOCS/10-STATION-SETTINGS.md:99` — настройки генерации (температура, лимит токенов, таймаут) применяются к запросам моделей. `work/GEN-PARAMS-PROMPTS-PLAN-20261125.md` — параметры в каждом запросе, внешний файл промптов, таймаут клиента. Живой путь: вызов `slot.Stream` (`turn/weaver_path.go:86`) — обёртка, которая вызывает `StreamParams` с пустыми параметрами (`providerroute/slot.go:31`).
- **Зависит от:** нет.
- **Читать:** `engine/internal/turn/weaver_path.go:86`; `engine/internal/providerroute/slot.go:31`; `engine/internal/workshop/generate.go:127`.
- **Создаём:** в `weaver_path` вызвать `StreamParams` с параметрами, разрешёнными по роли `weaver` из `llmparams.Resolve` (образец — мастерская), плюс тест доставки параметров.
- **Правится:** `engine/internal/turn/weaver_path.go:86`; `engine/internal/providerroute/slot.go:31`.
- **Писатель:** `core` (живой ход).
- **Шаги:**
  1. В `engine/internal/turn/weaver_path.go:86` — заменить `slot.Stream(...)` на `slot.StreamParams(..., paramsForWeaver)` где `paramsForWeaver = llmparams.Resolve(roleWeaver)`.
  2. Запустить `gates.sh` и e2e-Verne: температура и лимит токенов применяются к прозе.
- **Проверка:** `cd engine && go build ./... && go test ./internal/turn/ ./internal/providerroute/ -count=1 -timeout 10m` → параметры текущие в запросе; `gates.sh` зелёный.
- **Документы:** зеркало `DOCS/10-STATION-SETTINGS.md:99` и `work/GEN-PARAMS-PROMPTS-PLAN-20261125.md`.
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-14 — коммит e3ca691 (weaver_path.StreamParams с llmparams.Resolve(roleWeaver); температура, лимит токенов, таймаут к прозе; ревью 1/3).

---

### T-37-08. Страж планировщика для живого хода (D-208)

- **Атомы:** D-208.
- **Выдержки атомов:** `digest/modules/M-00-small-packages.md:19` — «ход впереди»; заявка в коде `engine/internal/core/sched.go:33-35` — «Пока идёт ход, слоты не выдаются (семафор сжат до нуля)»; `grep -rn --include='*.go' 'BeginTurn' engine/` — только определение (sched.go:57-59) и тесты (core/sched_test.go:31, 135-142).
- **Зависит от:** нет.
- **Читать:** `engine/internal/core/sched.go:57-66` (BeginTurn); `engine/internal/core/sched.go:74-83` (TurnGuard.End).
- **Создаём:** `BeginTurn` вокруг `Pipeline.Run` в `handlers_chat` (старт хода), `End` — в конце хода. Тест по живому пути: `BeginTurn` захватывает семафор, ковка не конкурирует с ходом за слоты/ЦП.
- **Правится:** `engine/internal/core/sched.go:57-83`.
- **Писатель:** `core` (защита живого хода).
- **Шаги:**
  1. В `engine/cmd/tns65/main.go:299` — обернуть вызов `workshopWorker.run` в `BeginTurn`/`End` guard.
  2. В `engine/internal/core/sched.go` — проверить, что `BeginTurn` не падеж в проде (тесты already green, проверить семантику).
  3. Запустить `gates.sh` и e2e-Verne: ковка конкурирует с ходом — zgradnor (guard prevents).
- **Проверка:** `cd engine && go build ./... && go test ./internal/core/ -count=1 -timeout 10m` → `BeginTurn` сжимает семафор; ковка на время хода блокируется.
- **Документы:** зеркало `digest/modules/M-00-small-packages.md:19` (ход впереди).
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит a516144 (BeginTurn/TurnGuard.End вокруг Pipeline.Run; ревью 1/3).

---

### T-37-09. Очередь: Пифия и кольца заказами, приоритеты, чекпойнт (D-195, D-201)

- **Атомы:** D-195, D-201.
- **Выдержки атомов:**
  - *D-195*: `engine/internal/workshop/queue.go:41` — оба вида в CHECK-реестре; постановщиков нет; pythia — ночной прогон напрямую; кольца — `ringStep` вне очереди (`cmd/tns65/main.go:1077`).
  - *D-201*: колонки `priority` и `step` удалены миграцией `0017`; `resumable=0` на каждой постановке; `checkpoint_json` только пишется, никто не читат; `RequeueAllowed` без вызовов; порядок выбора — FIFO по `not_before` (`scheduler.go:138`); заявленное «пробуждение первым, продолжение с места остановки» не работает.
- **Зависит от:** нет.
- **Читать:** `engine/internal/workshop/queue.go:30` (Kinds); `engine/internal/workshop/order_runner.go:44` (KindPythia); `engine/internal/workshop/scheduler.go:138` (FIFO); `engine/internal/workshop/queue.go:208` (resumable).
- **Создаём:**
  1. *D-195*: ночной цикл ставит заказ `KindPythia`; `ringStep` переводим на заказ `KindRing` с обработчиком.
  2. *D-201*: при постановке пробуждение получает преимущество в `not_before`; чекпойнт читается в исполнителях `wakeup`, `forge_plan`; продолжение с места остановки работает.
- **Правится:** `engine/internal/workshop/queue.go:30`; `engine/internal/workshop/scheduler.go:138`; `engine/internal/workshop/queue.go:208`.
- **Писатель:** `forge` (очередь) + `core` (приоритеты).
- **Шаги:**
  1. В `engine/internal/workshop/order_runner.go:44` — добавить `KindPythia: RunPythiaOrder` (ночной цикл ставит заказ).
  2. В `engine/internal/workshop/queue.go:30` — оставить `KindRing` в реестре, написать обработчик `runRingOrder` (ringStep переносим на заказ).
  3. В `engine/internal/workshop/scheduler.go:138` — добавить shift `not_before` для пробуждения (приоритет 1 очереди).
  4. В `engine/internal/workshop/queue.go:208` — `resumable=1` при постановке пробуждения; читатель чекпоинта в `wakeup.go` и `forge_plan.go`.
- **Проверка:** `cd engine && go build ./... && go test ./internal/workshop/ -count=1 -timeout 10m` → pythia и ring ставятся в очередь; приоритеты и чекпойнт работают.
- **Документы:** зеркало `DOCS/MECHANICS.md:223`, §17 (приоритеты очереди).
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит 2e97294 (KindPythia/KindRing заказами, приоритет пробуждения, чекпойнт wakeup/forge_plan; ревью 1/3).

---

### T-37-10. План варки в постановку заказов, epoch/style в выбор банка (D-202)

- **Атомы:** D-202.
- **Выдержки атомов:**
  - *Forge plan*: `DOCS/MECHANICS.md:521` — «Мастерская обращается к внешним моделям на первичный анализ и план варки всей книги»; `MECHANICS.md:215` — «кузня успевает собрать план варки… и кладёт в очередь».
  - *Epoch*: `DOCS/MECHANICS.md:703`, §57 — «под каждую эпоху мастерская может сварить справочник реалий и географии»; записи с тегом `epoch` в `bank_pool` выбором не покрываются (`bank.go:83`).
  - *Style*: `DOCS/MECHANICS.md:495` — «средний слой стилизаций на ровных участках»; тег `style` выбором не покрывается.
- **Зависит от:** нет.
- **Читать:** `engine/internal/workshop/birth_orders.go:18` (MetaKeyForgePlan); `engine/internal/workshop/epoch.go:249` (ReadEpochReference); `engine/internal/bank/bank.go:83` (Tags selection).
- **Создаём:**
  1. *Forge plan*: подключить план варки к постановке заказов: варит план → приоритет в очереди.
  2. *Epoch/style*: теги `epoch` и `style` входят в выбор банка: справочник эпохи доступен варке, стилизации — на ровных участках Пилы.
- **Правится:** `engine/internal/workshop/birth_orders.go:18`; `engine/internal/bank/bank.go:83`; `engine/internal/workshop/epoch.go:249`.
- **Писатель:** `forge` (plan) + `bake` (epoch/style tags).
- **Шаги:**
  1. В `engine/internal/workshop/birth_orders.go` — сделать `forge_plan` приоритетным при постановке заказа (смещение `not_before`).
  2. В `engine/internal/bank/bank.go:83` — добавить `epoch` и `style` в теги сцены для выбора заготовки.
  3. Запустить `gates.sh`: план варки варит заказы, epoch/style видны в bank_pool.
- **Проверка:** `cd engine && go build ./... && go test ./internal/workshop/ ./internal/bank/ -count=1 -timeout 10m` → ForgePlan, epoch, style visible in bank; gates.sh зелёный.
- **Документы:** зеркало `DOCS/MECHANICS.md:521`, `DOCS/MECHANICS.md:703`, `DOCS/MECHANICS.md:495`.
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит 498222a (forge_plan приоритетен, теги epoch/style в выборе банка; ревью 1/3).

---

### T-37-11. Удача: три точки входа (D-194)

- **Атомы:** D-194.
- **Выдержки атомов:** `DOCS/MECHANICS.md:177` — `luck.go` (`Weight(p, luck) = clamp(p·(0.5+L), 0, 1)`, L — `globalLuck` в `world_meta`, ГСЧ засеян от слага мира). `DOCS/MECHANICS.md:746` — броски удачи от одного семени, пишутся в журнал событием `luck_roll`, реплей от снапшота воспроизводит последовательность (`ReplayRolls`). Три точки: назначение тайны при повторном обращении игрока к персонажу, встречи/появления новых лиц из событий мира, дожитие NPC при прогоне отсутствия.
- **Зависит от:** нет.
- **Читать:** `engine/internal/workshop/luck.go` (NewLuck, Get, Set, Roll, ReplayRolls); `engine/internal/journal/journal.go:127-176` (Event).
- **Создаём:** `NewLuck` и `Roll` вызываем из трёх вероятностных точек: 1) повторное обращение игрока к персонажу, 2) встречи/появления новых лиц, 3) дожитие NPC при прогоне отсутствия. Каждый бросок — событием `luck_roll` в журнал.
- **Правится:** `engine/internal/workshop/luck.go`; `engine/internal/journal/journal.go:127-176`.
- **Писатель:** `core` (живой ход) + `workshop` (ночной прогон).
- **Шаги:**
  1. В `engine/internal/turn/stages.go` — после детекции повторного упоминания персонажа: вызов `luck.Roll()` → событие `luck_roll`.
  2. В `engine/internal/turn/tools.go` — после детекции новых лиц из событий мира: `luck.Roll()` → событие.
  3. В `engine/internal/workshop/absence.go` — при прогоне absence: `luck.Roll()` → событие.
  4. Запустить e2e-Verne: три точки срабатывают, журнал пополняется `luck_roll`.
- **Проверка:** `cd engine && go build ./... && go test ./internal/workshop/ ./internal/journal/ -count=1 -timeout 10m` → три точки Roll; журнал пополнен.
- **Документы:** зеркало `DOCS/MECHANICS.md:177` и `DOCS/MECHANICS.md:746`.
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит e2f9997 (luck.Roll в трёх точках, событие luck_roll в журнал; ревью 1/3).

---

### T-37-12. Паганель: коридоры, разведка пути, карта игрока (D-204, D-205)

- **Атомы:** D-204, D-205.
- **Выдержки атомов:**
  - *D-204*: `engine/internal/paganel/corridor.go:85` — `RecordCorridor` не зовёт прод-код; `engine/internal/paganel/scout_route.go:54` — `RoutedScout.Fetch` вызовут только тесты; прод-контур разведки — только при рождении (`engine/internal/webapi/scout_wiring.go:15`).
  - *D-205*: `engine/internal/paganel/player_map.go:28` — `MarkPlaceKnown/MarkHeroPlaceKnown` прод-вызовов нет (grep пуст); все места всегда «неизвестные» (контуром); заливки известных мест игрок не видит.
- **Зависит от:** нет.
- **Читать:** `engine/internal/paganel/corridor.go:85` (RecordCorridor); `engine/internal/paganel/scout_route.go:54` (RoutedScout.Fetch); `engine/internal/paganel/player_map.go:28` (MarkPlaceKnown).
- **Создаём:**
  1. *D-204*: вызвать `RecordCorridor` из скачка/перемещения; `Fetch` — из timejump при движении к краю известного.
  2. *D-205*: вызвать `MarkHeroPlaceKnown/MarkPlaceKnown` из коммита хода (место героя и места сцены становятся известными).
- **Правится:** `engine/internal/paganel/corridor.go:85`; `engine/internal/paganel/scout_route.go:54`; `engine/internal/paganel/player_map.go:28`.
- **Писатель:** `paganel` (кордоры и карта).
- **Шаги:**
  1. В `engine/internal/turn/stages.go` — после `timejump` или перемещения: вызов `RecordCorridor(placeID)`.
  2. В `engine/internal/paganel/scout_route.go:54` — добавить вызов `Fetch` из timejump-контура.
  3. В `engine/internal/turn/prepath.go` — после заполнения `Frame.HeroPlaceID`: вызов `MarkPlaceKnown(core, hero.PlaceID, day, drawn)`.
  4. Запустить e2e-Verne: карта наполняется bekannte флагами; коридоры появляются в базе.
- **Проверка:** `cd engine && go build ./... && go test ./internal/paganel/ -count=1 -timeout 10m` → RecordCorridor и Fetch работают; карта игрок видит известные места.
- **Документы:** зеркало `DOCS/MECHANICS.md:241`, §14 (кэширование); `DOCS/MECHANICS.md:264`, §17 (корудор пути-обещания).
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит 605636a (RecordCorridor/Fetch из перемещений, MarkPlaceKnown из коммита хода; ревью 1/3).

---

### T-37-13. Заявка книги: маршрут и UI, зазор в дайджесте (D-203)

- **Атомы:** D-203.
- **Выдержки атомов:** `DOCS/MECHANICS.md:527`, §42 — «короткий замысел игрока в 1–3 предложения; после нескольких сессий движок сам предлагает заявку по накопленным паттернам, игрок утверждает или правит». `GLOSSARY.md:73` — то же. Зазор «заявка ↔ книга» не вычисляется, полоса дайджеста окна книги не показывает дрейф.
- **Зависит от:** нет.
- **Читать:** `engine/internal/book/claim.go:209` (ApproveClaim); `engine/internal/webapi/routes.go` (маршруты); `engine/internal/book/debt_test.go:41` (ApproveClaim test).
- **Создаём:**
  1. Добавляем маршруты webapi и окно UI книги: просмотр предложения, правка текста, утверждение.
  2. Утверждённая заявка вычисляет зазор «заявка ↔ книга» вектором смысла, полоса дрейфа — в дайджесте окна книги.
- **Правится:** `engine/internal/book/claim.go:209`; `engine/internal/webapi/routes.go`; `engine/internal/book/debt_test.go:41`.
- **Писатель:** `core` (маршруты) + `bake` (UI).
- **Шаги:**
  1. В `engine/internal/webapi/routes.go` — добавить `POST /api/book/claim/approve` и `GET /api/book/claim` (просмотр).
  2. В окне UI книги — поле предложения, кнопка утверждения, полоса дрейфа заявки.
  3. Запустить e2e-Verne: заявку можно утвердить и править; дайджест показывает зазор.
- **Проверка:** `cd engine && go build ./... && go test ./internal/book/ -count=1 -timeout 10m` → маршруты работают; UI-Claim обновлён; дайджест показывает зазор.
- **Документы:** зеркало `DOCS/MECHANICS.md:527`, §42 и `GLOSSARY.md:73`.
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит c5126fe (GET/POST /api/book/claim, UI окна книги, зазор вектором в дайджесте; ревью 1/3).

---

### T-37-14. Сохранение главы через Цензор правок (D-210)

- **Атомы:** D-210.
- **Выдержки атомов:** `edits.go:46` — `ApplyPlayerEdits`: игрок подаёт правки списком «было → стало», Цензор правок сверяет их 1:1. `edits.go:260` — `SaveChapterText`: пишет полный текст главы версией игрока без проверки и без Цензора. `publish_gate.go:68` — условие «правки прогоняли через Цензор» проверяет существование строки `edited_by='player'` — неважно, каким путём.
- **Зависит от:** нет.
- **Читать:** `engine/internal/book/edits.go:46,260`; `engine/internal/book/publish_gate.go:68`.
- **Создаём:** `SaveChapterText` прогоняет диф полного текста через тот же Цензор правок: допустимы только замены орфографии/пунктуации, переписывание прозы — брак с подсказкой. Эпилог (kind='epilogue') — исключение: чистое авторство заявлено каноном. Гейт не трогаем.
- **Правится:** `engine/internal/book/edits.go:46,260`; `engine/internal/book/publish_gate.go:68`.
- **Писатель:** `core` (эдиты и гейт).
- **Шаги:**
  1. В `engine/internal/book/edits.go:260` — обернуть сохранение полного текста вызовом `censor.Check(text)`; при браке — возвращать ошибку с подсказкой «только правки орфографии/пунктуации».
  2. Добавить в `engine/internal/book/publish_gate.go:68` — проверку `edited_by='player'` только если запись прошла контур правок (добавить поле `censor_passed` в `book_text`).
  3. Запустить e2e-Verne: через `POST /api/book/save` текст проходит Цензор; эпилог — без Цензора (kind='epilogue').
- **Проверка:** `cd engine && go build ./... && go test ./internal/book/ -count=1 -timeout 10m` → save chapter через Цензор; publish gate честен; эпилог проходит без правок.
- **Документы:** зеркало `DOCS/02-ARCHITECTURE.md:86` (Цензор правок 1:1).
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит 9d8090e (SaveChapterText через Цензор правок, censor_passed, эпилог — исключение; ревью 1/3).

---

### T-37-15. Вести станка в Telegram (D-207)

- **Атомы:** D-207.
- **Выдержки атомов:** `engine/internal/webapi/tunnel.go:55-57` — топик `station.news` — «топик WS, по которому бот забирает вести станка»; `tunnel.go:89` — `chat_id, куда бот пересылает чат и вести станка`. Подписка на канал есть, Broadcast в этот топик — никто. `GLOSSARY.md:96` — «Вести» — иная механика (события мира игроку в ходе).
- **Зависит от:** нет.
- **Читать:** `engine/internal/webapi/tunnel.go:55-89`; `engine/internal/webapi/handlers_monitor.go:46-51` (наблюдатель журнала → monitor WS).
- **Создаём:** наблюдатель журнала станка публикует в `station.news` события жизненного цикла: подъём/откат/падение дочерних моделей, подключение туннеля и Telegram, деградации хода. Бот пересылает их в Telegram-чат. Владелец получает уведомления о жизни станции на телефоне.
- **Правится:** `engine/internal/webapi/tunnel.go:55-89`; `engine/internal/webapi/handlers_monitor.go:46-51`.
- **Писатель:** `core` (журнал) + `webapi` (пересылка).
- **Шаги:**
  1. В `engine/internal/webapi/handlers_monitor.go:46-51` — добавить публикацию события в `station.news` вместо/помимо monitor WS.
  2. В `engine/internal/webapi/tunnel.go` — бот уже подписан, пересылать события из `station.news` в Telegram-чат.
  3. Запустить e2e-Verne: bot получает вести станции в Telegram.
- **Проверка:** `cd engine && go build ./... && go test ./internal/webapi/ -count=1 -timeout 10m` → station.news публикуется; bot пересылает в Telegram.
- **Документы:** зеркало `GLOSSARY.md:96` (вести — другая механика) и `tunnel.go:55-57` (комментарии).
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит bf59bf0 (события станка в station.news, пересылка ботом в Telegram; ревью 1/3).

---

### T-37-16. Портовый гейт: чужие слушатели (D-211)

- **Атомы:** D-211.
- **Выдержки атомов:** `DOCS/10-STATION-SETTINGS.md:84` — «чужой сокет — отказ старта, код 3 (T-01-12)». Код: портовый гейт собирает только сокеты ядра и его потомков (`portgate_linux.go:25`). Слушатель чужого процесса на порту 8720 в проверку не попадает: отказа с кодом 3 и событием `portgate.deny` нет — старт падает позже на `Listen` с кодом 1 («address already in use»). Ограничение уже честно зафиксировано в модульной доке `digest/modules/M-25:44-45`: «в проверку попадают только сокеты ядра и его потомков».
- **Зависит от:** нет.
- **Читать:** `engine/internal/portgate/portgate.go:15` (ExitDeny); `engine/internal/portgate/portgate_linux.go:25` (collectLinux); `engine/internal/portgate/portgate_linux.go:173-203` (ourInodes).
- **Создаём:** расширяем сборщик на /proc/net/tcp: чужой слушатель определяется при старте, отказ — код 3 с событием `portgate.deny`. Канал `config.yaml:5-35` (29 записей `netgate.allowed_hosts`) валидируется при старте, а слушатели чужых процессов на белых портах — код 3.
- **Правится:** `engine/internal/portgate/portgate_linux.go:25`; `engine/internal/portgate/portgate.go:15`.
- **Писатель:** `portgate` (сборщик).
- **Шаги:**
  1. В `engine/internal/portgate/portgate_linux.go:25` — расширить сборщик `collectLinux`: добавить перебор записей /proc/net/tcp по портам белого списка; при находке чужого inode — возвращать `ExitDeny` с событием `portgate.deny`.
  2. Запустить e2e-Verne: чужой слушатель на белом порте → отказ кодом 3.
- **Проверка:** `cd engine && go build ./... && go test ./internal/portgate/ -count=1 -timeout 10m` → чужой входящий → код 3; gates.sh зелёный.
- **Документы:** зеркало `digest/modules/M-25-internal-portgate.md:44-45` (ограничение собра).
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит d13f6ee (сборщик /proc/net/tcp: чужой слушатель → код 3, portgate.deny; ревью 1/3).

---

### T-37-17. Документация: девять правок по реестру (D-196)

- **Атомы:** D-196 (все 9 текстов).
- **Выдержки атомов:** реестр аудита `work/AUDIT-REGISTRY-20261214.md`, секция 0 — 9 расхождений документации с кодом:
  1. `DOCS/00-START-HERE.md:17` — «движок создаёт три базы» против двух (`birth.go:345`).
  2. `DOCS/00-START-HERE.md:69` — «GLOSSARY.md — единственный словарь» против 4 файлов.
  3. `DOCS/00-START-HERE.md:75` — «живой ход пишет только в world.db» против `literary.db` (`bank.go:610`).
  4. `DOCS/00-START-HERE.md:17` — «анкета из четырёх полей» против 16 (`birth/ancketa.go:44`).
  5. `internal/webapi/ROUTES.md:176` — «ровно 15 ключей» против 16.
  6. 5.6 ток/с — «канон» (`00-START-HERE.md:9`, `01-PARADIGM.md:79`) против «рабочего» (`03-LIVE-TURN.md:315`, `09-QUICK-REFERENCE.md:109`) — замера нет.
  7. `DOCS/MECHANICS.md` (481+ строк) вне карты `DOCS/00-START-HERE.md`.
  8. `DOCS/00-START-HERE.md:17` — «урок закрытия главы» (в заявленных 7 точках).
  9. `DOCS/00-START-HERE.md` — карта разделов не включает `DOCS/MECHANICS.md`.
- **Зависит от:** нет.
- **Читать:** `work/AUDIT-REGISTRY-20261214.md` секция 0; `DOCS/00-START-HERE.md`; `DOCS/MECHANICS.md`; `DOCS/01-PARADIGM.md:79`; `DOCS/03-LIVE-TURN.md:315`; `DOCS/09-QUICK-REFERENCE.md:109`; `internal/webapi/ROUTES.md:176`; `engine/internal/birth/ancketa.go:44`.
- **Создаём:** один документационный коммит: во всех семи местах документацию приводим к фактическому поведению кода, `DOCS/MECHANICS.md` вносим в карту `DOCS/00`, 5.6 ток/с помечаем «рабочим значением» (замера нет).
- **Правится:** `work/AUDIT-REGISTRY-20261214.md` секция 0; `DOCS/00-START-HERE.md`; `DOCS/MECHANICS.md`.
- **Писатель:** `docs` (одномоментный коммит).
- **Шаги:**
  1. Править `DOCS/00-START-HERE.md`: семь текстов под код.
  2. Править `DOCS/MECHANICS.md`: добавить в карту разделов `DOCS/00-START-HERE.md`.
  3. Пометить 5.6 ток/с: «рабочее значение (замера в репозитории нет)».
  4. Сделать коммит и запустить `gates.sh` и `docs-check.sh`.
- **Проверка:** `cd engine && go build ./... && engine/scripts/docs-check.sh` → exit 0.
- **Документы:** `work/AUDIT-REGISTRY-20261214.md` секция 0.
- **Исполнитель:** `docs`.
> ✅ закрыт 2026-12-15 — коммит 18863d5 (девять текстов DOCS к коду, MECHANICS.md в карту, 5.6 т/с — рабочее; ревью 1/3).

---

### T-37-18. Словарь выбытия сцены в языковой пакет (хвост T-37-03, D-193)

- **Атомы:** D-193 (хвост ревью T-37-03 + решение владельца 15.12 «это должен быть отдельный файл, у нас же не будет работать русский код в других языках»).
- **Выдержки атомов:** словари выбытия живут картами Go в коде — `engine/internal/turn/scene.go`: `departureVerbs` (леммы и формы глаголов выбытия, включая расширение 9df4a5d: отъехать/отбыть/убежать/выйти/выскользнуть/отправиться/удалиться/отключиться/заснуть), `stateExitVerbs` (потерять/лишиться/впасть), `stateExitNouns` (сознание/беспамятство/чувства), `stateExitPhrase`. Русский язык захардкожен в коде — для другого языка словарь не заменяется; аналогия — D-093 (захардкоженный packs/ru, закрыт T-29-02: `loadLexicon(st.PackDir)`). Глаголы движения уже в пакете: `packs/ru/lexicon_intents.jsonl` (намерение «перемещение»), манифест `packs/ru/manifest.json` пинит sha256 каждого файла (пересчёт — `tns65 lang pin`, D-124).
- **Зависит от:** нет (T-37-03 закрыт, словарь расширен 9df4a5d — содержимое переносится как есть).
- **Читать:** `engine/internal/turn/scene.go` (departureVerbs, stateExitVerbs, stateExitNouns, stateExitPhrase, sceneParticipants); `engine/internal/turn/prepath.go:187` (loadIntentEntries — образец загрузки из пакета); `engine/internal/turn/stages.go:595` (loadLexicon — деградация при пустом PackDir); `engine/packs/ru/manifest.json`; `engine/internal/langpack/pin.go`.
- **Создаём:** файл словаря в языковом пакете `engine/packs/ru/lexicon_scene.json` — один JSON-объект с тремя списками: `depart_verbs` (леммы и формы глаголов выбытия), `state_verbs` (глаголы состояния, работают только фразой), `state_nouns` (существительные выбытия). Код `turn/scene.go` читает словарь из `st.PackDir` (загрузчик `loadSceneDict` по образцу `loadLexicon`: пустой каталог или ошибка — словарь nil, детекция выбытия не срабатывает, ход не прерывается). Go-карты русских слов из кода удаляются.
- **Правится:** `engine/internal/turn/scene.go`; `engine/packs/ru/lexicon_scene.json` (новый); `engine/packs/ru/manifest.json` (пин); `engine/internal/turn/scene_canon_test.go` (тесты пишут словарь во временный PackDir или читают реальный `packs/ru/lexicon_scene.json` — по образцу `loadRealLexicon`, prepath_test.go:312).
- **Писатель:** `core` (живой ход) + `langpack` (манифест).
- **Шаги:**
  1. Создать `engine/packs/ru/lexicon_scene.json` с тремя списками; содержимое — точный перенос карт из `scene.go` (коммит 9df4a5d — источник истины).
  2. В `engine/internal/turn/scene.go` — тип `sceneDict` с загрузчиком из `st.PackDir`; `sceneParticipants` и `stateExitPhrase` работают по загруженному словарю; карты Go удалить. Тесты `scene_canon_test.go` (TestSceneCastCanon, TestSceneExitVerbsCanon) — подавать словарь через временный PackDir или реальный пакет.
  3. Пересчитать пин манифеста: `cd engine && go run ./cmd/tns65 lang pin` (или собрать бинарь); проверить `tns65 lang pin --check`.
  4. Запустить `gates.sh` (включая langpack-гейт и проверку пакета build.sh) — зелёный.
- **Проверка:** `cd engine && go build ./... && go test ./internal/turn/ -count=1 -timeout 10m` → TestSceneExitVerbsCanon зелёный со словарём из пакета; `grep -n "покинуть\|отключиться\|сознание" engine/internal/turn/scene.go` → пусто (русских слов в коде нет); `go run ./cmd/tns65 lang pin --check` → ok.
- **Документы:** зеркало `DOCS/10-STATION-SETTINGS.md` не требуется; отметить в `digest/modules/M-38-internal-turn.md` при закрытии (оркестратор).
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит 0bf415d (lexicon_scene.json в packs/ru, загрузка из PackDir, Go-карты удалены; ревью 1/3).

---


### T-37-19. BodyState в рамку сцены и меню финала в UI (D-200)

- **Атомы:** D-200.
- **Выдержки атомов:** `engine/internal/turn/body_stats_move.go:124` — строка телесного состояния заполняется, рамка сцены её не несёт (`engine/internal/turn/prepath.go:673`); меню финала — текст в reply (`engine/internal/turn/stages.go:1088`), структурированного выбора в UI нет: `engine/web` упоминаний finale не содержит, маршрут POST /api/turn/finale (`engine/internal/webapi/routes.go:74`) фронт не вызывает.
- **Зависит от:** нет.
- **Читать:** `engine/internal/turn/body_stats_move.go` (bodyStateLine); `engine/internal/turn/prepath.go` (SceneFrame, HeroTools по образцу T-37-04); `engine/internal/turn/stages.go:1088` (reply финала); `engine/internal/webapi/routes.go:74` (POST /api/turn/finale); `engine/web/static/chat.js`.
- **Создаём:** 1) BodyState — в рамку сцены (SceneFrame) и промпт Ткача, как HeroTools в T-37-04; 2) меню финала в UI — обработчик в chat.js с тремя кнопками на POST /api/turn/finale.
- **Правится:** `engine/internal/turn/prepath.go`; `engine/internal/turn/weaver_path.go` (промпт); `engine/web/static/chat.js`; `engine/web/manifest.json` (пин, если chat.js менялся — build.sh пересчитает).
- **Писатель:** `core` (рамка и промпт) + `web` (меню).
- **Шаги:**
  1. В `engine/internal/turn/prepath.go` — добавить `BodyState` в SceneFrame из `st.BodyState`; в промпт Ткача — строку телесного состояния по образцу HeroTools.
  2. В `engine/web/static/chat.js` — при reply финала рендерить три кнопки выбора, клик — POST /api/turn/finale с выбранным вариантом.
  3. Проверить: `cd engine && go test ./internal/turn/ ./internal/webapi/ -count=1` и ui-гейт build.sh.
- **Проверка:** `cd engine && go build ./... && go test ./internal/turn/ ./internal/webapi/ -count=1 -timeout 10m` → BodyState в промпте; UI-меню финала вызывает маршрут; gates.sh зелёный.
- **Документы:** зеркало `DOCS/MECHANICS.md` §55 (тело героя).
- **Исполнитель:** `code`.
> ✅ закрыт 2026-12-15 — коммит 5b0576a (BodyState в SceneFrame и промпте; меню финала в chat.js; ревью 1/3).

---

### Зависимости между задачами P37

- T-37-01 закрывает сцены → зависимость для T-37-02 (цензор на живом ходе работает, когда сцены закрыты).
- T-37-03 (датчик границы) → зависимость для T-37-06 (пила считывает границу) и T-37-08 (странж планировщика).
- T-37-04 (тайны/инструменты) → независимые, параллельно.
- T-37-05 (параметры Ткача) → зависимость для e2e-Verne проверки всехwave.
- T-37-09–T-37-17: параллельные группы внутри этапа B, зависимости внутри указаны в каждом атоме.
- T-37-18: трогает только scene.go, scene_canon_test.go, packs/ru/{lexicon_scene.json,manifest.json} — параллелен всем задачам этапа Б.

---