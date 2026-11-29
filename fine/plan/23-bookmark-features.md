# План T-23: фичи закладки дистилляции, оставшиеся без задачи T-22

Дата: 28.11.2026. Регистрация: REG-T23 (ledger). Источник — закладка
`dry/16-distillation-full` (тег `backup/distillation-full-20261121`), коммиты
перечислены в задачах. Волна идёт после закрытия T-22: задачи T-23 читают
общую литературную базу `world_db/literary.db` (T-22-00) и не трогают
перенесённые пакеты T-22.

## Почему отдельная волна

Девять коммитов закладки не входят в перенос T-22 и не были ни в одной задаче:
они меняют интерфейс, глобальный `providers.toml` и хеш-манифест статики, а
T-22 — перенос баз, психотипа и карты книги. Смешивать их в одной волне
дорого для ревью: `providers.toml` меняется только по явному приказу
владельца, `manifest.json` пересобирается сборкой и в переносе не участвует.
Ветки закладки удаляются только после закрытия T-23 (D-22-5, T-22-16).

## Пакет A. Устойчивость провайдеров

### T-23-01. 402 выводит провайдера из маршрута

- Суть: ответ 402 от провайдера снимает его с маршрута до смены ключа;
  цепочка идёт дальше, состояние видно в настройках.
- Закладка: `3d159a0`.
- Файлы: `engine/internal/models/provider.go` (+12), `providerroute/router.go`,
  `engine/internal/webapi/handlers_provider_models.go` + тесты.
- Проверка: `cd engine && go test ./internal/models ./internal/providerroute
  ./internal/webapi -count=1` — PASS.

> ✅ закрыт 2026-11-29 — коммит 29d4d93 (402 снимает провайдера с маршрута, цепочка идёт дальше; ревью 1/3).

### T-23-02. Разбор JSON-потока Gemini

- Суть: `streamGenerateContent` Gemini отдаёт JSON-массив, а не SSE-строки;
  клиент разбирает оба вида потока.
- Закладка: `6c5ae67`.
- Файлы: `engine/internal/models/provider.go` (+156), `provider_test.go`.
- Проверка: `cd engine && go test ./internal/models -run Gemini -count=1` —
  PASS.

> ✅ закрыт 2026-11-29 — коммит c49e88d (разбор JSON-массива и SSE-потока Gemini; ревью 1/3).

### T-23-03. Кнопка стопа ковки и `reasoning_effort`

- Суть: `POST /api/mcp/forge/stop` отменяет контекст роя, ребёнок получает
  SIGTERM, карточки возвращаются в очередь; без идущей очереди кнопка чинит
  застрявшие forging-карточки. `providers.toml` получает необязательный
  `reasoning_effort` для openai-провайдеров (DeepSeek — low).
- Закладка: `853b3e6`.
- Файлы: `engine/internal/webapi/{routes.go,handlers_mcp.go,ROUTES.md}`,
  `engine/internal/swarm/launch.go`, `engine/internal/models/openai.go`,
  `engine/internal/providercfg/providercfg.go`, `engine/internal/journal/events.go`,
  `engine/internal/turn/slots.go`, `engine/web/mcp.html`,
  `engine/web/static/{app.css,app.js,i18n.js}`, `DOCS/10-STATION-SETTINGS.md`,
  `engine/providers.toml` (только по отдельному приказу владельца).
  `engine/web/manifest.json` не переносится — пересобирается сборкой.
- Проверка: `cd engine && go test ./internal/webapi ./internal/swarm
  ./internal/models ./internal/providercfg -count=1` — PASS; кнопка на живой
  ковке останавливает рой.

> ✅ закрыт 2026-11-29 — коммит 3c7bf7e (стоп-кнопка ковки и reasoning_effort; ревью 1/3).

## Пакет B. Интерфейс

### T-23-04. Анкета: синопсис 350, поля по 2000, модальные редакторы

- Суть: счётчики и лимиты полей анкеты, модальные редакторы текста, подсказки
  к полям; спека рождения синхронизирована.
- Закладка: `d8e980f`.
- Файлы: `engine/web/{settings.html,wizard.html}`,
  `engine/web/static/{app.js,app.css,i18n.js,tokenlimit.js}`,
  `engine/internal/birth/ancketa.go` (серверные потолки: `synopsisLimit`
  350 рун, `validateForConfig` с настройками рождения — ревизия 28.11: без
  движковой валидации счётчики UI останутся без гарда),
  `fine/04-spec/03-birth.md`.
- Проверка: `cd engine && bash scripts/ui-check.sh` — PASS; в браузере
  счётчики 0/350 и 0/2000, сохранение не теряет текст.
> ✅ закрыт 2026-11-29 — коммит 438ae87 (синопсис 350, потолки 2000, модальные редакторы и подсказки; ревью 1/3).

### T-23-05. Подсказки на кнопках интерфейса

- Суть: `data-tip` на кнопках чата, мастера и настроек (в main подсказки есть
  только у полей настроек).
- Закладка: `4ae818d`.
- Файлы: `engine/web/static/{app.js,chat.js,wizard.js,i18n.js}`.
- Проверка: `cd engine && bash scripts/ui-lint.sh` — PASS; подсказка
  появляется на кнопках чата и мастера.
> ✅ закрыт 2026-11-29 — коммит 70af526 (подсказки data-tip на кнопках чата, мастера и настроек; ревью 1/3).

### T-23-06. Пролог в чате и «Челнок» при молчании

- Суть: пролог выдаётся в чате до первого хода; при молчании игрока срабатывает
  «Челнок» — сцена двигается без реплики.
- Закладка: `59ab287`.
- Файлы: `engine/internal/webapi/handlers_chat.go` (+133), `routes.go`,
  `ROUTES.md`, `engine/web/static/chat.js`, `handlers_chat_test.go`.
- Проверка: `cd engine && go test ./internal/webapi -count=1` — PASS; пролог
  виден в чате, молчание даёт ход.
> ✅ закрыт 2026-11-29 — коммит 49ec2b6 (пролог в чате и Челнок при молчании; ревью 1/3).

## Пакет C. Книжный конвейер

### T-23-07. Лемматизация синопсиса для выбора нарратива

- Суть: леммы синопсиса и пересечение с банком дают буст 0.15 к косинусу
  выбора якоря; ключи `synopsis_lemmas` и `bankHit` пишутся только при живом
  лемматизаторе.
- Закладка: `8e78779`.
- Файлы: `engine/internal/birth/anchor.go` (+204), `birth.go`,
  `engine/cmd/tns65/main.go`, `anchor_test.go`.
- Проверка: `cd engine && go test ./internal/birth -count=1` — PASS; живой
  лемматизатор поднимает целевой нарратив, без него поведение прежнее.
> ✅ закрыт 2026-11-29 — коммит 0844a1e (леммы синопсиса дают буст 0.15 якорю; лемм-ключи при живом лемматизаторе; ревью 1/3).

### T-23-08. МК-3: повторная обработка готовой книги

- Суть: `POST /api/mcp/reforge?id=<карточка>` очищает строки книги (векторы,
  банк, герои, журнал), пишет снимок и запускает ковку заново.
- Закладка: `a696de9`.
- Файлы: `engine/internal/webapi/handlers_mcp.go` (+431),
  `handlers_mcp_test.go`, `engine/web/static/{app.js,i18n.js}`.
- Проверка: `cd engine && go test ./internal/webapi -count=1` — PASS; на копии
  мира повторная обработка не оставляет дублей.
- Зависимость: общая литературная база T-22-00.
> ✅ закрыт 2026-11-29 — коммит d08e280 (очистка книги со снимком и повторная ковка без дублей; ревью 1/3).

### T-23-09. Закрытый список `pattern_secondary`

- Суть: `pattern_secondary` проверяется по закрытому списку семей; неверное
  значение не валит ковку, а уходит в спорные.
- Закладка: `2b746d4`.
- Файлы: `engine/internal/workshop/compose.go`, `compose_test.go`.
- Проверка: `cd engine && go test ./internal/workshop -run Compose -count=1` —
  PASS.
> ✅ закрыт 2026-11-29 — коммит 7c7ffbd (pattern_secondary по закрытому списку семей, неверное значение не валит ковку; ревью 1/3).

## DoD волны

- Задачи T-23-01…T-23-09 закрыты, чеки стоят, ledger обновлён.
- `cd engine && bash scripts/gates.sh` зелёный; UI проверен в браузере на
  десктопе и телефоне.
- `providers.toml` изменён только по отдельному приказу владельца.
- После закрытия T-23 ветки закладок удалены, теги `backup/*` остаются.

## Порядок

Пакеты A и C независимы; пакет B после A (общий `app.js`). Внутри пакета A:
01→02→03; пакет B: 04→05→06; пакет C: 07→08→09. Источник кода —
`git show backup/distillation-full-20261121:<путь>`.
