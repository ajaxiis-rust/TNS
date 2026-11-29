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
| `internal/turn/stages.go` | 20 стадий хода, смерть, открытый финал, коммит |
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

У 19 экспортированных функций есть только два квалифицированных вызова
`turn.Func` из продакшна: `MatchSceneHoroscope` (`internal/webapi/handlers_chat.go`),
`ProviderSlotTimeout` (`internal/providerroute/router.go`). Методы и
конструктор wiring не считает: конвейер жив через `turn.Pipeline` в
`internal/webapi/handlers_chat.go:238` — там заполнены поля `Logger`, `DB`, `LitDB`,
`DriftDB`, `BaseDBPath`, `Lang`, `Clock`, `LastActive`, `Weaver`, `Lemmatizer`,
`Embedder`, а методы `Run` и `stages` работают на каждом ходе.

Тёмные подсистемы (проверено grep'ом конструкторов и типов):

- сдвиг положения героя: поле `PositionShift` не заполняет ни один продакшн-вызов,
  стадия всегда выходит без работы;
- появление лица (`Spawn`), пул имён (`PickPoolName`) и реестр ружей (`RegisterGun`,
  `NextElement`) зовутся только тестами; живой ход зовёт `LoadRoster` и
  `RecordMeeting`;
- детекторы издёвки и флирта (`DetectSarcasm`, `DetectFlirt`) вызываются только из
  тестов (`e2e/verne_test.go`);
- `ChooseFinale` не подключён: меню финала показывается, выбрать путь нечем;
- `NewWorldClock` в продакшне не создаётся, пауза считает время по Unix-минутам;
- `Assign` тайн не зовётся из продакшна — полотно тайн всегда пустое;
- `nearEdge` не вызывается вовсе;
- весовая матрица психотипа не пишется: `ForgeDB` в продакшн-конвейере не задан.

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

Записи D-048…D-059 закрыты волнами P21–P23. Открыты: D-092, D-093, D-101
(день 0, packs/ru, ружья). Реестр — `digest/90-DEBT.md`. Факты —
`digest/facts/internal-turn.json`. История: T-03…T-28, 65 коммитов.
