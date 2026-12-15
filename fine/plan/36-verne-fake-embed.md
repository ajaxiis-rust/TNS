# План P36 «Верна без станции» (T-36-01)

REG-T36, 07.12.2026. Решение владельца: «чини» — закрыть D-189. Диагностика
07.12 (журнал ядра харнесса): `TestVerne` стартует ядро с `--fake-clock
--fake-slot`, но без `--fake-embed`; чатовый Embedder остаётся реальным
клиентом к `embed_addr` (:5002). Без поднятой станции каждый ход получает
`embed.fail: connection refused`, деградирует (`cutStage.degrade`) при пути
weaver — инвариант теста «деградация ⇒ fallback» нарушается, полный
`gates.sh` красный. Волны P19–P34 проходили гейты только при поднятой
станции TNS-GOLD. Serve-режим флаг `--fake-embed` парсит, но игнорирует
(`hooks_e2e.go:112`), ветки Embedder в `applyE2EWebDeps` нет, а `main.go`
кладёт реальный клиент поверх любой подмены (`deps.Embedder = emb` без
гвардии, не как с Weaver).

Правило волны: TDD — тест (правка `verne_test.go`: флаг + страховка журнала)
первым и в красную на чистом окружении; код до зелёного; финальный гейт —
полный `gates.sh` без поднятой станции.

Исполнение: workflow `tns65-task` — кодер DeepSeek + ревьюер MiMo; закрытие
леджера — ревьюер. Задача одна, порядок не задан.

---

### T-36-01. Верна без станции: --fake-embed в serve-режиме и гвардия Embedder (D-189)

- **Атомы:** D-189 (инфраструктура e2e, атомов механики нет).
- **Выдержки атомов:** D-189 — `digest/90-DEBT.md`: харнесс стартует ядро без
  `--fake-embed` (`engine/e2e/verne_test.go:398`), чатовый Embedder —
  реальный клиент к `embed_addr` (`engine/cmd/tns65/main.go:196`); serve-режим
  флаг парсит, но игнорирует (`engine/cmd/tns65/hooks_e2e.go:112`); эскиз —
  testkit-эмбеддер в Deps.Embedder через ветку applyE2EWebDeps, флаг в
  verneLaunchCore, инвариант теста различает деградацию слота и эмбеддера.
- **Зависит от:** нет.
- **Читать:** `engine/cmd/tns65/hooks_e2e.go` (runE2ECore, applyE2EWebDeps),
  `engine/cmd/tns65/main.go` (строки 179–210 — сборка Deps и Weaver-образец
  гвардии), `engine/e2e/verne_test.go` (verneLaunchCore ~390–400, проверка
  ходов ~205–222).
- **Создаётся:** нет.
- **Правится:**
  - `engine/cmd/tns65/hooks_e2e.go` — в `runE2ECore` флаг `--fake-embed`
    получить в именованную переменную (сейчас `_ = fs.Bool(...)`, строка
    112) и при установке класть `e2eWebDeps.Embedder = testkit.NewFakeEmbed()`
    рядом с проводкой `--fake-clock`; в `applyE2EWebDeps` добавить ветку
    `if e2eWebDeps.Embedder != nil { d.Embedder = e2eWebDeps.Embedder }`.
  - `engine/cmd/tns65/main.go` — проводку чатового эмбеддера (строка 203,
    `deps.Embedder = emb`) заменить гвардией по образцу Weaver выше:
    `if deps.Embedder == nil { deps.Embedder = emb }`; комментарий дополнить
    (e2e-подмена --fake-embed не перетирается); `deps.AtlasEmbed = emb`
    не трогать.
  - `engine/e2e/verne_test.go` — в `verneLaunchCore` (строка 398) добавить
    `"--fake-embed"` в argv ядра; после цикла ходов — страховка проводки:
    прочитать журнал ядра `filepath.Join(dir, "state", "journal",
    "engine.log")` и при вхождении `embed.fail` упасть с сообщением, что
    эмбеддер харнесса не подменён (D-189); инвариант «деградация ⇒ fallback»
    (строка 215) оставить как есть — с подменённым эмбеддером деградаций
    слота достаточно.
- **Писатель:** нет записи (сборка зависимостей и харнесс, базы не пишутся).
- **Шаги:**
  1. Запустить «Проверку» до правки — красная: TestVerne, «деградация с
     путём weaver, want fallback».
  2. `verne_test.go`: флаг `--fake-embed` в argv ядра + страховка журнала
     (embed.fail → t.Fatalf).
  3. `hooks_e2e.go`: именованный флаг, проводка testkit-эмбеддера, ветка в
     `applyE2EWebDeps`.
  4. `main.go`: гвардия `deps.Embedder`.
  5. Повторить «Проверку» — зелёная; полный `gates.sh` без станции —
     зелёный.
- **Проверка:** `cd engine && go test ./e2e/ -run TestVerne -count=1 -timeout 10m` → exit 0, ok tns65/e2e; станция эмбеддинга не поднята (порт 5002 свободен).
- **Документы:** нет (канон, маршруты и DDL не меняются; реестр долга
  закрывает оркестратор отдельным коммитом).
- **Исполнитель:** код.

> ✅ закрыт 2026-12-07 — коммит 23e2597 (fake-embed в харнессе, гвардия Embedder, страховка embed.fail; ревью 1/3).
