# План P34 «Станция: флаги бенча» (T-34-01)

REG-T34, 06.12.2026. Решение владельца: «да» — подключить результаты прогонов
локальных моделей к спавну станций. Замеры 26.11
(`engine/bench/results/20261126-055930-quick/summary.md`, llama-bench) и
03–04.12 (отчёт станции TNS-GOLD/state/bench/REPORT.md, вне репозитория)
дали оптимальные параметры llama-server: потоки gen 4 / embed 3; флаги
`-tb 8 -fa on --load-mode mmap+mlock --cache-type-k f16 --cache-type-v f16`;
KV-кэш f16 (квантизация KV вредит). Ни один не подключён: спавн gen-станции
несёт только `--model --host --port -c --threads --parallel`, дефолты потоков
3/4 против оптимума 4/3, а `gen_temperature: 0` уходит в запрос как 0.0 —
greedy, на котором малые модели уходят в петли повторов (живой прогон 06.12
по raw-протоколу Ткача). Зарегистрирована D-188.

Живой прогон 06.12 уточнил рамку: Ткач ходит в raw `/completion` без
chat-шаблона, мышление моделей в этом пути не включается (chat_template_kwargs
не применяется) — правка не касается reasoning, проблема только в greedy.

Правило волны (решение владельца 06.12): TDD. В задаче тест по «Проверке» и
требованиям пишется первым и запускается в красную; кодер реализует код до
зелёного теста; ревьюер проверяет, что тест действительно гоняет ожидания
«Проверки».

Исполнение: workflow `tns65-task` — кодер DeepSeek + ревьюер MiMo; закрытие
леджера — ревьюер. Задача одна, порядок не задан.

---

### T-34-01. Станция: флаги бенча, потоки 4/3, температура без greedy-ловушки (D-188)

- **Атомы:** D-188 (инфраструктура станции, атомов механики нет).
- **Выдержки атомов:** D-188 — читать в `digest/90-DEBT.md`. Кратко: спавн
  gen-станции несёт только `--model --host --port -c --threads --parallel`;
  оптимальные флаги бенча (`-tb 8 -fa on --load-mode mmap+mlock
  --cache-type-k f16 --cache-type-v f16`) не подключены; дефолт потоков gen —
  ядра−1 (3 на этой машине), эмбеддера — 4, замеры дают 4 и 3;
  `gen_temperature: 0` парсится и уходит в запрос как 0.0 (greedy) — малые
  модели на greedy зацикливаются.
- **Зависит от:** нет.
- **Читать:** `engine/internal/webapi/handlers_settings.go` (buildModelChildSpec,
  defaultGenContext, defaultEmbedThreads, genThreadsDefault, physicalCPUs),
  `engine/internal/llmparams/llmparams.go` (Config, ParseSettings, Resolve),
  `engine/bench/results/20261126-055930-quick/summary.md` (раздел
  «Рекомендации для config.yaml»).
- **Создаётся:** нет.
- **Правится:**
  - `engine/internal/webapi/handlers_settings.go` — buildModelChildSpec: аргументы
    gen-станции получают флаги `-tb 8 -fa on --load-mode mmap+mlock
    --cache-type-k f16 --cache-type-v f16` (фиксированный список, константа рядом
    с defaultGenContext, комментарий — на замеры 26.11 и 03–04.12); прежние
    `--model --host --port -c --threads --parallel` сохраняются; argv эмбеддера
    не меняется. defaultEmbedThreads = 3 (комментарий — лучший pp эмбеддера на
    3 потоках). Дефолт gen-потоков — физические ядра, не ядра−1: чистая функция
    `genThreadsFrom(physical, logical int) int` — physical > 0 → physical, иначе
    logical, минимум 1; genThreadsDefault() вызывает её с physicalCPUs() и
    runtime.NumCPU(); комментарии дефолтов переписать по замерам.
  - `engine/internal/llmparams/llmparams.go` — ParseSettings: `gen_temperature`
    ≤ 0 не заполняет Temperature (nil = поле не отправляется, работает дефолт
    модели — так уже сделано для gen_top_p/gen_top_k); комментарий Config
    обновить («0 — не отправлять»). Resolve не меняется.
  - `engine/config.yaml` — `llm.gen_temperature: 0` → `0.8`, комментарий
    (greedy-ловушка: при 0 малые модели уходят в петли повторов); комментарий
    `gen_threads` дополнить результатом бенча (оптимум 4); `embed_threads: 0` →
    `3` с комментарием.
  - Тесты: `engine/internal/llmparams/llmparams_test.go`,
    `engine/internal/webapi/handlers_settings_test.go` — случаи шага 1.
- **Писатель:** нет записи (конфиг и спавн станции, базы не пишутся).
- **Шаги:**
  1. Тест первым (красный): ParseSettings при `gen_temperature: 0` не заполняет
     Temperature, при `0.8` даёт 0.8; buildModelChildSpec gen-роли содержит
     `-tb 8`, `-fa on`, `--load-mode mmap+mlock`, `--cache-type-k f16`,
     `--cache-type-v f16` наряду с прежними аргументами, argv эмбеддера прежний;
     defaultEmbedThreads == 3; genThreadsFrom(4, 8) == 4, genThreadsFrom(0, 8) == 8,
     genThreadsFrom(0, 1) == 1.
  2. Флаги спавна gen-станции (константа argv).
  3. Дефолты потоков: gen — физические ядра, embed — 3.
  4. Температура: ≤ 0 не отправляется; дефолт config.yaml 0.8.
  5. Зеркало `DOCS/10-STATION-SETTINGS.md`.
  6. Зелёная «Проверка».
- **Проверка:** `cd engine && go build ./... && go test ./internal/llmparams/ ./internal/webapi/ -count=1 -timeout 20m` → exit 0.
- **Документы:** `DOCS/10-STATION-SETTINGS.md` — строка таблицы «LLM — температура
  (`llm.gen_temperature`)»: дефолт 0.0 → 0.8; абзац о доставке параметров
  `llm.gen_*` дополнить: `gen_temperature` ≤ 0 поле не отправляет (как
  `gen_top_p`/`gen_top_k`).
- **Исполнитель:** код.
- **Не пересекайся:** argv эмбеддера (`engine/internal/embedserver/embedserver.go`)
  не трогается — меняется только дефолт потоков вызывающей стороны;
  `gen_reasoning`/reasoning не трогаются (в raw-пути Ткача мышление не
  включается); приоритет температуры роли из world_meta (`Resolve`) не
  трогается; `engine/bench/` и скрипты бенча не трогаются; миграции не нужны.

> ✅ закрыт 2026-12-06 — коммит 22e848f (флаги бенча станции, gen-потоки физические ядра, embed 3, температура без greedy-ловушки; ревью 1/3).

---
