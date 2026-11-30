# План волны P28 «Один модуль вместо копипаста» (T-30-01…T-30-07)

REG-T30, 30.11.2026. Источник — реестр долга `digest/90-DEBT.md` после аудита
повторов (`work/DEBT-DUP-AUDIT-20261130.md`): зонтичные D-128/D-118,
расширенные D-102/D-122 и новые D-180…D-184. Волна не чинит единичные записи,
а искореняет класс «одно решение — N копий»: семь самописных разборов
config.yaml, пять клонов parseConfigSection, восемь подъёмов к go.mod, два
чтения manifest.json, дубль секции `llm:`, туннель без тайм-аута.

Исполнение как в P23–P26: workflow `tns65-debt-wave` — кодеры DeepSeek в
ворктрях `debt/T-30-NN`, ревьюеры MiMo, сливающий агент с полными
`gates.sh`/`build.sh`; закрытие реестра и факты/INDEX — оркестратор.
Этап 1 — шесть независимых задач параллельно; этап 2 — языковой пакет
(T-30-05), зависит от T-30-04 и начинается после этапа 1 с разведкой MiMo.

Поведенческие решения волны: `internal/configyaml` — единственный читатель
секций `config.yaml` (кроме форматов settings.toml/manifest.json — у них свои
владельцы); корень движка — единственная функция `internal/enginepath.Root`
(новый малый пакет M-44); каталог языкового пакета — `filepath.Join(root,
"packs", lang)`, язык — `worldLang` (world_meta.lang, дефолт «ru»).

---

### T-30-01. Семь секций config.yaml — на configyaml (D-128)
- **Атомы:** D-128.
- **Выдержки атомов:**
  - D-128: `models/provider.go:115` (`parseSlotsSection`), `portgate/portgate.go:120` (`readWhitelist`), `providerroute/route.go:146` (`parseRoutesSection`), `sediment/dedup.go:31` (`parseSedimentSection`), `selector/saw.go:63` (`parseSawSection`), `structural/score.go:81` (`parseCompositionSection`), `supervisor/supervisor.go:192` (`parseChildren`) — копипаст одного построчного сканера с переименованными переменными; готовый читатель — `internal/configyaml`.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-21-internal-models.md`, `internal/configyaml/configyaml.go` (API: `Parse`, `Load`, `Section.Field/List`, `Scalar`), `internal/models/provider.go:110-160` (образец текущего сканера).
- **Создаётся:** нет.
- **Правится:** `internal/models/provider.go` (`parseSlotsSection` → `configyaml.Parse`/`Load` + `Fields`, float-приведение у вызывающего); `internal/portgate/portgate.go` (`readWhitelist` → `configyaml`-список `ports`); `internal/providerroute/route.go` (`parseRoutesSection`); `internal/sediment/dedup.go` (`parseSedimentSection`); `internal/selector/saw.go` (`parseSawSection`); `internal/structural/score.go` (`parseCompositionSection`); `internal/supervisor/supervisor.go` (`parseChildren`: списки через `configyaml.List`, скаляры через `configyaml.Scalar` — снимает и сырые значения из D-177). Локальные сканеры удалить.
- **Писатель:** нет записи.
- **Шаги:** 1) каждая из семи секций — на `configyaml`; 2) вызывающие приводят типы как раньше (float/int/duration); 3) пакетные тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/models/ ./internal/portgate/ ./internal/providerroute/ ./internal/sediment/ ./internal/selector/ ./internal/structural/ ./internal/supervisor/ -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `supervisor.go` не трогать кроме `parseChildren` и её вызовов.

---

### T-30-02. Пять клонов parseConfigSection и шесть обёрток — на configyaml (D-180)
- **Атомы:** D-180.
- **Выдержки атомов:**
  - D-180: `turn/config_sections.go:13`, `book/config_sections.go:20`, `workshop/config_sections.go:20`, `webapi/config_sections.go:13`, `paganel/config_sections.go:41` — тот же сканер; обёртки — `turn/timejump.go:407`, `turn/confirm.go:45`, `book/wake.go:97`, `book/deepread.go:105`, `workshop/style.go:55`, `workshop/horoscope_match.go:38`.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-38-internal-turn.md`, `internal/configyaml/configyaml.go`, `internal/turn/config_sections.go` (текущий клон возвращает `map[string]string`; у configyaml это `Section.Fields`).
- **Создаётся:** нет.
- **Правится:** пять `config_sections.go` — тело заменить на `configyaml.Parse` + `.Fields`, сигнатуру обёртки сохранить (или перевести вызовы, если обёртка больше не нужна); шесть обёрток из «Выдержки» — через `configyaml.Parse`/`Scalar`; локальные сканеры удалить.
- **Писатель:** нет записи.
- **Шаги:** 1) пять клонов → configyaml; 2) шесть обёрток; 3) тесты пакетов.
- **Проверка:** `cd engine && go build ./... && go test ./internal/turn/ ./internal/book/ ./internal/workshop/ ./internal/webapi/ ./internal/paganel/ -count=1 -timeout 15m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `webapi/handlers_settings.go:985` (`parseLLMSection`) — T-30-07; `webapi` здесь только `config_sections.go`.

---

### T-30-03. Глобальные переменные четырёх пакетов — в зависимости (D-118)
- **Атомы:** D-118.
- **Выдержки атомов:**
  - D-118: `db/worldroot.go:9` (`var WorldsRoot`), `db/baseroot.go:7` (`var BaseRoot`), `models/provider.go:516` (`fallbackChat`), `models/provider.go:522` (`CallJournalPath`), `senses/senses.go:39` (`var Categories`), `structural/composition.go:21` (`var Techniques` и списки рядом).
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-12-internal-db.md`, `internal/db/worldroot.go`, `internal/senses/senses.go:39`, продакшн-потребители — `internal/webapi/service.go:325`, `internal/birth/worlds.go:29`.
- **Создаётся:** нет.
- **Правится:** `internal/db` — корни в зависимостях сервиса и параметрах рождения, глобалы остаются дефолтом на старте; `internal/models` — `CallJournalPath`/`fallbackChat` в конфигурационный объект провайдеров; `internal/senses` — `Categories()` возвращает копию; `internal/structural` — функции-копии `Techniques()` и т.п.; вызывающих перевести.
- **Писатель:** нет записи (пути и каноны, не база).
- **Шаги:** 1) корни db — в deps; 2) пути models — в конфиг; 3) senses/structural — копии; 4) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/db/ ./internal/models/ ./internal/senses/ ./internal/structural/ -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `webapi/service.go:325` правят и T-30-03, и T-30-05 (строка 304) — только свои строки; `turn/composition.go` — T-30-04 (строка 156).

---

### T-30-04. Один подъём к корню go.mod (D-181)
- **Атомы:** D-181.
- **Выдержки атомов:**
  - D-181: восемь копий цикла `filepath.Dir` + `os.Stat(go.mod)` — `censor/censor.go:237`, `deepread/run.go:640`, `providerroute/chat_weaver.go:43`, `turn/composition.go:156`, `workshop/editcensor.go:69`, `webapi/chat_lemmatizer.go:11`, `cmd/tns65-lemmaru/main.go:153`.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-00-small-packages.md` (M-43 configyaml — образец малого пакета), `internal/censor/censor.go:230-260`.
- **Создаётся:** `internal/enginepath/enginepath.go` — `package enginepath`, `func Root() (string, error)` (цикл `filepath.Dir` до `go.mod`, `sync.Once`-кэш) и `enginepath_test.go`.
- **Правится:** семь копий заменить вызовом `enginepath.Root()` (censor, deepread, providerroute, turn, workshop, webapi, cmd/tns65-lemmaru); локальные `findEngineRoot`/`engineRoot`/`instanceRoot`/`editEngineRoot` удалить.
- **Писатель:** нет записи.
- **Шаги:** 1) пакет enginepath + тест; 2) семь замен; 3) build + тесты пакетов-потребителей.
- **Проверка:** `cd engine && go build ./... && go test ./internal/enginepath/ ./internal/censor/ ./internal/deepread/ ./internal/providerroute/ ./internal/turn/ ./internal/workshop/ ./internal/webapi/ ./cmd/tns65-lemmaru/ -count=1 -timeout 10m` → exit 0.
- **Документы:** `digest/modules/INDEX.md` (regen), `digest/modules/M-00-small-packages.md` (строка M-44 `internal/enginepath`), `digest/facts/` (regen), `digest/sources/internal-enginepath.md` — оркестратор после слияния.
- **Исполнитель:** код.
- **Не пересекайся:** `workshop/editcensor.go:69` правят и T-30-06 (строка 94), и T-30-05 (строка 97) — только свои строки; `turn/composition.go:156` и T-30-03 (строка 21).

---

### T-30-05. Языковой пакет из конфигурации во всех шести местах (D-102) — этап 2, разведка MiMo
- **Атомы:** D-102.
- **Выдержки атомов:**
  - D-102: `cmd/tns65/main.go:1085` (и `:1129`) — `prompts.Load(filepath.Join("packs", "ru"))`; `worldLang` отдаёт «ru» по умолчанию (`:1050`); хвосты — `deepread/run.go:626`, `workshop/editcensor.go:97`, `webapi/service.go:304`, `cmd/tns65-lemmaru/main.go:140`.
- **Зависит от:** T-30-04.
- **Читать:** `digest/modules/M-01-cmd-tns65.md`, `internal/turn/scenetags.go:24` (образец резолвера пакета), `cmd/tns65/main.go:1046` (`worldLang`). Разведка MiMo перед кодом: найти вызывающих `deepread.resolveRunPaths`, `workshop.editPackBinary`/`editEngineRoot`, владельца `webapi.Service.LemmatizerPackDir` и фолбэк словаря `cmd/tns65-lemmaru` — и зафиксировать, кто передаёт язык.
- **Создаётся:** нет.
- **Правится:** шесть мест — литерал `packs/ru` заменяется каталогом `filepath.Join(root, "packs", lang)`, язык берётся из мира/конфигурации по образцу `worldLang` (дефолт «ru»); `webapi/service.go:304` — `LemmatizerPackDir` из той же резолв-функции; `cmd/tns65-lemmaru/main.go:140` — фолбэк через `enginepath.Root`.
- **Писатель:** нет записи.
- **Шаги:** 1) разведка и фиксация источника языка по месту; 2) резолвер каталога пакета; 3) шесть замен; 4) тест деградации при пустом языке.
- **Проверка:** `cd engine && go build ./... && go test ./cmd/tns65/ ./internal/deepread/ ./internal/workshop/ ./internal/webapi/ ./cmd/tns65-lemmaru/ -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `workshop/editcensor.go:97` и T-30-06 (строка 94) — только свои строки; `webapi/service.go:304` и T-30-03 (строка 325).

---

### T-30-06. Манифест пакета — одно чтение через langpack (D-122)
- **Атомы:** D-122.
- **Выдержки атомов:**
  - D-122: `censor/censor.go:216` (`packLemmatizerBinary`) и его копия `workshop/editcensor.go:94` (`editPackBinary`) — обе разбирают `manifest.json` анонимной структурой вместо `langpack.LoadManifest`.
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-17-internal-langpack.md`, `internal/langpack/manifest.go` (API: `LoadManifest(path string) (*Manifest, error)`), `internal/censor/censor.go:210-240`.
- **Создаётся:** нет.
- **Правится:** `internal/censor/censor.go` (`packLemmatizerBinary` → `langpack.LoadManifest` + поле `Manifest.Lemmatizer.Binary`); `internal/workshop/editcensor.go` (`editPackBinary` → тот же вызов `langpack.LoadManifest`); анонимные структуры удалить.
- **Писатель:** нет записи.
- **Шаги:** 1) censor → langpack.LoadManifest; 2) workshop-копию заменить тем же; 3) тесты.
- **Проверка:** `cd engine && go build ./... && go test ./internal/censor/ ./internal/workshop/ ./internal/langpack/ -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `workshop/editcensor.go:94` правят и T-30-04 (строка 69), и T-30-05 (строка 97) — только свои строки.

---

### T-30-07. Секция llm: — один читатель; туннель — с тайм-аутом (D-182, D-183)
- **Атомы:** D-182, D-183.
- **Выдержки атомов:**
  - D-182: `webapi/handlers_settings.go:985` (`parseLLMSection`) дублирует `llmparams/llmparams.go:107` (`ParseSettings`).
  - D-183: `webapi/tunnel.go:279` и `:282` — `netgate.Local` без тайм-аута, при готовом `netgate.LocalTimeout` (`internal/netgate/gate.go:129`).
- **Зависит от:** нет.
- **Читать:** `digest/modules/M-40-internal-webapi.md`, `internal/llmparams/llmparams.go:100-140` (`ParseSettings`), `internal/netgate/gate.go:120-135`.
- **Создаётся:** нет.
- **Правится:** `internal/webapi/handlers_settings.go` — `parseLLMSection` заменить вызовом `llmparams.ParseSettings` (тип результата — `llmparams.Config`); `internal/webapi/tunnel.go` — `netgate.Local(addr)` на `netgate.LocalTimeout(addr, <фиксированный тайм-аут>)` (значение — по образцу D-175/`LocalTimeout`).
- **Писатель:** нет записи.
- **Шаги:** 1) llm-секция через llmparams; 2) туннель через LocalTimeout; 3) тесты webapi.
- **Проверка:** `cd engine && go build ./... && go test ./internal/webapi/ ./internal/llmparams/ -count=1 -timeout 10m` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `webapi` здесь — только `handlers_settings.go` и `tunnel.go`; `config_sections.go` — T-30-02.
