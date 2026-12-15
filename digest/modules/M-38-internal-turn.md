# M-38 · internal/turn — живой ход

ID модуля — M-38, пакет `engine/internal/turn` (`internal/turn`). Обычными
словами: одна реплика игрока проходит цепочку шагов и превращается в ответ мира и
одну запись базы.

## Ответственность

- Конвейер хода: упорядоченный реестр стадий и состояние хода (`Pipeline.stages`).
- Резка реплики: сегменты по знакам, леммы лемматизатора, векторы смысла.
- Предпуть: намерение и настроение по словарю языкового пакета, рамка сцены,
  заполнение токенов-заменителей (`[NPCname]`, `[PLACE]`).
- Подтверждение смысла двумя голосами — словарным и векторным.
- Выбор и исполнение пути: готовая фраза банка или потоковая генерация прозы.
- Время и пауза: скачок времени из реплики, жизнь мира без игрока, сводка и вести.
- Состояние героя: положение, инструменты-опоры, тайны, завещание, порог смерти,
  открытый финал.
- Наблюдаемость: событие на каждую стадию и строка аудита на каждый ход.

## Подсистемы

| Файл | Назначение |
|---|---|
| `internal/turn/pipeline.go`, `internal/turn/cut.go` | реестр стадий, резка реплики, сборка состояния хода, труппа и культура мира |
| `internal/turn/stages.go` | 23 стадии хода, смерть, открытый финал, коммит |
| `internal/turn/prepath.go` | словари намерений и настроения, флирт и сарказм, предвыбор, рамка сцены |
| `internal/turn/slots.go` | биндер токенов и фабрика слота генерации (`ProviderSlotTimeout`) |
| `internal/turn/troupe.go` | лица мира, идиолект и табу речи, память реакций, ружья |
| `internal/turn/composition.go` | выбор драматической композиции и счётчики дрейфа семей |
| `internal/turn/confirm.go` | двухголосое подтверждение смысла |
| `internal/turn/stopcrane.go` | запись хода одной транзакцией |
| `internal/turn/stream.go`, `internal/turn/weaver_path.go` | потоковая доставка сцены, порции ответа, порог тишины 60 с |
| `internal/turn/timejump.go`, `internal/turn/absence.go`, `internal/turn/fate.go` | детектор времени, пауза, векторы судьбы дальнего круга |
| `internal/turn/digest.go`, `internal/turn/news_scene.go` | сводка возврата и вести, в том числе сценой с НПС |
| `internal/turn/position.go`, `internal/turn/tools.go`, `internal/turn/secrets.go` | положение героя, инструменты, тайны, порог смерти |
| `internal/turn/psychotype_drift.go`, `internal/turn/scenetags.go`, `internal/turn/sarcasm.go` | подстройка психотипа, теги сцены, словари издёвки |
| `internal/turn/safety.go`, `internal/turn/audit.go`, `internal/turn/feedback.go`, `internal/turn/clock.go`, `internal/turn/commands.go`, `internal/turn/namepool.go` | страховка, аудит, дизлайки, часы, слеш-команды, пул имён |

## Инварианты

1. Ход доставляется всегда: пустой ответ заменяется записью `fallbackReply`.
2. В мир пишет только стадия коммита после подтверждённого смысла; неподтверждённая
   ветка не оставляет записей (`shouldCommit`, `commitTurn`).
3. Коммит — одна транзакция: `turns`, `scenes`, `events`, `vectors`,
   `token_bindings`, `character_state` — всё или ничего.
4. Промпт генерации не содержит незакрытых токенов: проверка `HasReplacementTokens`
   уводит ход на страховку.
5. Молчание, отказ или незакрытый токен слота не валят ход: путь помечается
   `fallback`, событие `turn.degraded` пишется в журнал.
6. Время мира идёт темпом 1:1; пауза не замораживает мир, а продвигает его кодом.
7. Отсутствие лексикона, детектора времени, банка или литературной базы — деградация
   без отказа.
8. Реплика лица с табу-основой его идиолекта не доставляется игроку.
9. Отказ выбора композиции запрещён: нет кандидатов — композиция нулевая.

## Подключение к живому контуру

Конвейер жив через `turn.Pipeline` в `internal/webapi/handlers_chat.go:214` —
заполнены `Logger`, `DB`, `LitDB`, `BankState`, `BankWriter`, `DriftDB`,
`ForgeDB`, `BaseDBPath`, `Lang`, `Clock`, `World`, `LastActive`, `Weaver`,
`Lemmatizer`, `Embedder`, `Providers`, `OnChunk`; методы `Run` и `stages`
работают на каждом ходе. Квалифицированные вызовы `turn.Func` из продакшна
других пакетов: `MatchSceneHoroscope` и `NewBankBinder`
(`internal/webapi/handlers_chat.go`), `ChooseFinale`
(`internal/webapi/handlers_finale.go:67`, меню финала), `NewWorldClockAt` и
`WorldMinute` (часы мира, `internal/webapi/chatclock.go:28`), `FireDeferred`
(`internal/webapi/e2e_clock.go:66`), `SetRingQueueHook` (`cmd/tns65/main.go`),
`NewTroupe` (рождение), `ProviderSlotTimeout`
(`internal/providerroute/router.go`).

Тёмные подсистемы (сверка grep'ом 07.12.2026, волны P33–P35): прежний список
пуст — `PositionShift` пишется в `timejump.go:266` и применяется стадией
положения; `Spawn`/`NextElement`/`PickPoolName`/`RegisterGun` работают в
живом ходе (`digest.go:168`, `stages.go:904`, `troupe.go:402`); детекторы
издёвки и флирта зовутся стадией предпути (`stages.go:476`); часы мира
собираются `NewWorldClockAt` из `world_meta`; тайны назначаются
`secrets.Assign` (`stages.go:713`); матрица психотипа пишется через `ForgeDB`
(T-33-02); `nearEdge` удалён; поле `Draw` убрано (D-187, T-35-01).

## Данные

Таблицы: `turns`, `scenes`, `events`, `vectors`, `token_bindings`, `character_state`,
`characters`, `memory_topics`, `deferred_events`, `world_meta`, `character_layers`,
`family_usage`, `player_atlas`; чтение `bank_pool` и `places`; заказ в
`workshop_queue`. Файлы: `config.yaml`, словари `packs/ru`
(`packs/ru/lexicon_intents.jsonl`, `packs/ru/detectors_mood.json`,
`packs/ru/detectors_time.json`, `packs/ru/sarcasm.json`, `packs/ru/erotic.json`),
`base/archetypes.json`; строка вызова слота
дописывается в `models.CallJournalPath`.

## Зависимости и потребители

Внутренние импорты: bank, book, cast, censor, db, deepread, journal, lemmarpc,
models, namepool, prompts, providercfg, psychotype, sediment, selector, structural,
workshop. Потребители: `internal/webapi` (`internal/webapi/handlers_chat.go`,
`internal/webapi/chatclock.go`, `internal/webapi/e2e_slot.go`,
`internal/webapi/chat_lemmatizer.go`, `internal/webapi/chat_lemmatizer_pack.go`) и
`internal/providerroute` (`internal/providerroute/router.go`,
`internal/providerroute/chat_weaver.go`). Тестовые: `e2e/verne_test.go`,
`internal/webapi/handlers_chat_test.go`.

## Долг модуля

Записи D-048…D-059 закрыты P21–P23; D-092, D-093, D-101 — P26; D-187 — P35
(T-35-01); D-189 — P36 (T-36-01): serve-режим `--fake-embed` подменяет
чатовый эмбеддер testkit-эмбеддером (гвардия в main.go), TestVerne и полный
gates.sh зелёные без станции; D-190…D-211 — P37 (T-37-01…19): закрытие сцен
и датчик границы сцены, состав/словарь выбытия в языковом пакете
`packs/ru/lexicon_scene.json` (T-37-18), цензорная ступень, параметры Ткача,
BodyState в рамке сцены. Открытых записей нет. Реестр —
`digest/90-DEBT.md`. Факты — `digest/facts/internal-turn.json`. История:
T-03…T-37, 79+19 коммитов (волна P37 «Живой ход», 15.12.2026).
