# План волны P26 «Уборочная: хвосты хода и мастерской» (T-29-01…T-29-04)

REG-T29, 29.11.2026. Источник — реестр долга `digest/90-DEBT.md` (ветка
`digest-spike`): шесть записей, оставшихся после P24 — D-092, D-093, D-094,
D-098, D-100, D-101. Записи D-095…D-097 и D-099 закрываются волной миграции
очереди T-28 (P25), которая идёт ПЕРЕД этой волной; поэтому якоря ниже даны по
именам функций и по grep-строкам, а номера строк — по дереву ДО T-28. Кодер
обязан пере-локализовать якоря `grep -n` в своём ворктрее от слитого digest-spike.

Исполнение как в P23/P24: workflow `tns65-debt-wave` — параллельные кодеры
DeepSeek в ворктрях `debt/T-29-NN`, ревьюеры MiMo коммитят в ветки, сливающий
агент вливает в digest-spike и гонит полные `gates.sh`/`build.sh`; ledger/реестр
закрывает оркестратор. Внутри задач — пакетные тесты (`gofmt`/`go vet`).

Поведенческие решения волны (из разведки): день событий хода берётся из
`book.DayOfWorld(st.WorldMin)` (как absence/stopcrane); показанное ружьё
«выстреливает» в момент планирования элемента (NextElement ставит Fired=true и
пишет UPDATE строки events); лексикон и детектор времени читаются из
`st.PackDir` (уже содержит фолбэк `root/packs/ru`); незарегистрированный вид
заказа без тестовой шины — ошибка заказа, слот не зовётся.

---

### T-29-01. Ход: день мира в событиях и ружья труппы отмечаются выстрелившими
- **Атомы:** D-092, D-101.
- **Выдержки атомов:**
  - D-092: `internal/turn/digest.go:83,94` и `internal/turn/troupe.go:456` — `INSERT INTO events (day, …) VALUES (0, …)`; другие точки хода (absence.go:142, stopcrane.go:149, fate.go:117) пишут день из часов мира. WorldClock живёт в `st.WorldMin` (stages.go:31, pipeline.go:132).
  - D-101: `internal/turn/troupe.go:226` (поле `Fired`), `troupe.go:478` (проверка `!g.Fired` при переиспользовании); продакшн нигде не ставит `Fired=true`.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-38-internal-turn.md`, `internal/turn/absence.go` (образец `book.DayOfWorld`), `internal/book/chapter.go:63` (DayOfWorld).
- **Создаётся:** нет.
- **Правится:** `internal/turn/digest.go` — `writeDigestEvents(h, d)` получает параметр `day int64`; оба INSERT пишут `day` вместо литерала 0; вызывающий в `digestStage.Run` (digest.go:126) передаёт `book.DayOfWorld(st.WorldMin)`. `internal/turn/troupe.go` — `RegisterGun(g gun, day int64) error` пишет `day` вместо 0; `FirstUnfiredGun()` дополнительно возвращает `id int64` строки events (`SELECT id, payload_json …`); `NextElement(label string, day int64) (gun, error)` при найденном незаряженном ружье помечает его выстрелившим: `g.Fired = true`, UPDATE строки events (`UPDATE events SET payload_json = ? WHERE id = ?`), возвращает g; иначе регистрирует новое ружьё `RegisterGun(g, day)`. Вызов в `internal/turn/stages.go` (якорь `st.Troupe.NextElement("")`, функция `executeStage`/`weaverReply`) → `st.Troupe.NextElement("", book.DayOfWorld(st.WorldMin))`. Тесты: `internal/turn/troupe_test.go` (вызовы RegisterGun/NextElement обновить на новые сигнатуры; добавить проверку: день события RegisterGun равен переданному; после переиспользования ружья `FirstUnfiredGun` больше его не возвращает или payload содержит `fired:true`), `internal/turn/digest_test.go` (если сверяет day событий — под новые дни из часов теста). `internal/turn/tools_test.go:64` — тестовый литерал day=0 не трогать, если это собственная вставка теста.
- **Писатель:** нет.
- **Шаги:** 1) `writeDigestEvents` + day; 2) `RegisterGun`/`FirstUnfiredGun`/`NextElement` + день и отметка Fired; 3) вызов в stages.go; 4) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/turn/ -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `internal/turn/stages.go` правит и T-29-02 (лексикон) — не трогать участок `loadDefaultLexicon`/`prepathStage`; в stages.go править только строку вызова `NextElement`. Остальные файлы T-29-02/03/04 не трогать.

---

### T-29-02. Ход: языковой пакет из конфигурации вместо литерала packs/ru
- **Атомы:** D-093.
- **Выдержки атомов:**
  - D-093: `internal/turn/stages.go:577` (`LoadLexicon("packs/ru")` в `loadDefaultLexicon`), `internal/turn/timejump.go:378` (`LoadTimeDetector("packs/ru")` в `loadDefaultTimeDetector`); `st.PackDir` уже считается `Pipeline.packDir()` (scenetags.go:24) с фолбэком `root/packs/ru`.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-38-internal-turn.md`, `internal/turn/scenetags.go` (packDir), `internal/turn/prepath.go:186` (LoadLexicon), `internal/turn/timejump.go:79` (LoadTimeDetector).
- **Создаётся:** нет.
- **Правится:** `internal/turn/stages.go` — `loadDefaultLexicon()` заменяется на `loadLexicon(packDir string) *Lexicon`: `packDir == ""` → nil; иначе `LoadLexicon(packDir)`, ошибка → nil (поведение как сейчас). Вызов в `prepathStage.Run` (stages.go:440, якорь `loadDefaultLexicon()`) → `loadLexicon(st.PackDir)`. `internal/turn/timejump.go` — `loadDefaultTimeDetector()` заменяется на `loadTimeDetector(packDir string) *TimeDetector` (пусто → nil, ошибка → nil); вызов в `timejumpStage.Run` (timejump.go:238) → `loadTimeDetector(st.PackDir)`. Комментарии к функциям переписать под «пакет из st.PackDir». Тесты: существующих прямых вызовов этих хелперов нет; добавить/проверить через конвейер с `PackDir`, указывающим на пакет с лексиконом, и с пустым `PackDir` (деградация без ошибки).
- **Писатель:** нет.
- **Шаги:** 1) `loadLexicon(st.PackDir)`; 2) `loadTimeDetector(st.PackDir)`; 3) тест деградации при пустом пакете и загрузки из непустого.
- **Проверка:** `cd engine && go build ./... && go test ./internal/turn/ -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `internal/turn/stages.go` правит и T-29-01 (только строка `NextElement`) — не трогать вызов NextElement и участки digest; `internal/turn/timejump.go` — только `loadDefaultTimeDetector` и его вызов, остальное (INSERT events в :357 и orderRecompute) не трогать.

---

### T-29-03. Мастерская: незарегистрированный вид — ошибка, фолбэк только тестовой шиной
- **Атомы:** D-098.
- **Выдержки атомов:**
  - D-098: `internal/workshop/scheduler.go:250` (`executor` запасной путь: вид без раннера — `slot.Generate(ctx, string(o.Kind), o.Payload)`); D-074 закрыл сырой вызов при постановке, фолбэк воркера остался. В проде все виды с раннером (`NewOrderRunners` + wakeup/edit в main.go), поэтому сырой фолбэк нужен только тестам.
- **Зависит от:** нет; после T-28 (миграция очереди) функция `executor` и поле `s.slot` сохраняются — якорь по имени `executor` и строке `slot.Generate` в scheduler.go.
- **Читать:** `digest/modules/M-41-internal-workshop.md`, `internal/workshop/scheduler.go` (executor/runOne), `internal/workshop/order_runner.go` (NewOrderRunners).
- **Создаётся:** нет.
- **Правится:** `internal/workshop/scheduler.go` — в `executor()` после блоков sediment и реестра runners убрать путь `slot := s.slot; if slot == nil { return nil }; return slot.Generate(…)`. Ввести пакетную тестовую шину по образцу `SetSlot`/`snapshotDeps` (в queue.go или scheduler.go): переменная `fallbackSlot Slot` под мьютексом + `SetFallbackSlot(s Slot)` (nil — шины нет). В `executor()`: если runner вида нет — при `fallbackSlot != nil` вернуть `func(ctx) { return fallbackSlot.Generate(ctx, string(o.Kind), o.Payload) }`; иначе вернуть `func(ctx) (string, error) { return "", fmt.Errorf("workshop: вид %s без исполнителя", o.Kind) }` (заказ закроется failed, слот не зовётся). `s.slot` остаётся только как `deps.Slot` для runner'ов. Тесты `internal/workshop/scheduler_test.go`: `TestSchedulerKindDispatch` — перед `Run` вызвать `workshop.SetFallbackSlot(slot)` и `t.Cleanup(func(){ workshop.SetFallbackSlot(nil) })` (виды analysis/forge_plan идут через тестовую шину, ожидание `slot.Calls() == 2` сохраняется); `TestSchedulerOrderLifecycle` и `TestSchedulerOrderFailure` — так же `SetFallbackSlot(slot)` для forge_plan; добавить `TestSchedulerUnregisteredKindFails` — вид вне реестра без тестовой шины закрывается failed, слот не вызывается.
- **Писатель:** нет.
- **Шаги:** 1) `SetFallbackSlot` + переработка `executor`; 2) обновить три теста; 3) новый тест на отказ без шины.
- **Проверка:** `cd engine && go build ./... && go test ./internal/workshop/ -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `internal/workshop/scheduler.go` после T-28 — не трогать логику not_before/min_idle выборки (`next`) и уборку done/failed; править только `executor` и тестовую шину. Прочие файлы волны не трогать.

---

### T-29-04. Мастерская: комментарий эпохи и ошибки world_meta не глотаются
- **Атомы:** D-094, D-100.
- **Выдержки атомов:**
  - D-094: `internal/workshop/epoch.go:50` — комментарий ссылается на удалённую заглушку `paganel.Scout`.
  - D-100: `internal/workshop/order_runner.go:79` и `:91` — в `EnsureEpochDemand`/`EnsureStyleDemand` `if err != nil || пусто … { return false, nil }` молча глотает ошибку чтения `world_meta`.
- **Зависит от:** нет; после T-28 сигнатура `ensureOrderOnce` может измениться (step → min_idle) — кодер берёт актуальную сигнатуру из слитого дерева.
- **Читать:** `digest/modules/M-41-internal-workshop.md`, `internal/workshop/epoch.go:270` (readWorldMetaString), `internal/workshop/logger.go` (loggerOf).
- **Создаётся:** нет.
- **Правится:** `internal/workshop/epoch.go` — комментарий у `ResearchSourceFunc` (строки ~47-51) переписать без `paganel.Scout`: внешний источник подключается вызывающим через `ResearchSourceFunc`, сетевой гейт и переключатель «походы наружу» — ответственность вызывающего, а не ковки справочника. `internal/workshop/order_runner.go` — в `EnsureEpochDemand`: `desc, err := readWorldMetaString(...)`; при `err != nil` — событие журнала через `loggerOf()` (новый хелпер, например `logWorldMetaReadError(kind string, err error)`: событие `workshop.world_meta_read`, поля kind/error, nil-журнал — пропуск) и `return false, nil`; пустое описание — `return false, nil` без события; далее `ensureOrderOnce` по актуальной сигнатуре. То же в `EnsureStyleDemand` для обоих чтений (prologue, затем description). Тесты `internal/workshop/order_runner_test.go` (или queue_test.go): добавить случай повреждённого значения `world_meta` (не JSON-строка) — `EnsureEpochDemand`/`EnsureStyleDemand` возвращают `(false, nil)`, заказ не ставится; существующие тесты queue_test.go:51-78 (пусто/повтор) остаются зелёными.
- **Писатель:** нет.
- **Шаги:** 1) комментарий эпохи; 2) различение «пусто/ошибка» с журналом; 3) тесты на отказ чтения.
- **Проверка:** `cd engine && go build ./... && go test ./internal/workshop/ -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `internal/workshop/order_runner.go` после T-28 — не менять сам механизм постановки, только обработку ошибок чтения в двух функциях; `epoch.go` — только комментарий. `scheduler.go`/`queue.go`/`pause.go` не трогать.

---
