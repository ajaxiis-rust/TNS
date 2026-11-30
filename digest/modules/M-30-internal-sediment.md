# M-30 · internal/sediment — оседание сцен в литературную базу

Оседание — переработка удачной сцены в долговременный материал: движок вырезает
из прозы подставленные имена и цены, ставит на их место заполнители, проверяет
текст моделью-критиком, отсеивает смысловые повторы, пропускает через словарный
фильтр и кладёт строку в литературную базу. Вторая часть пакета читает сигналы
игрока (лайк/дизлайк) и считает серию отказов.

## Ответственность

- Превратить завершённую сцену в строку литературной базы `sediment_scene`
  со ссылкой на исходную сцену; оригинал остаётся в `scenes.prose`.
- Заменить подставленные движком значения заполнителями из закрытого набора
  (`internal/sediment/slots.go`), чтобы запись не зависела от конкретных имён.
- Провести модельное ревью очищенной формы и записать вердикт (`Autocritic`).
- Отсеивать смысловые дубли по порогу косинусной близости.
- Отбирать сцену по сигналам игрока: дизлайк — отказ до очистки, серия
  дизлайков — уровни эскалации.

## Подсистемы

| Файл | Назначение |
|---|---|
| `internal/sediment/pipeline.go` | конвейер из шести ступеней и проверка идемпотентности |
| `internal/sediment/clean.go` | вырезание значений и подстановка заполнителей |
| `internal/sediment/slots.go` | единый реестр четырёх заполнителей и токенов-заменителей |
| `internal/sediment/autocritic.go` | разметка невырезаемого и модельное ревью строгим JSON |
| `internal/sediment/dedup.go` | порог, косинус, свой разбор секции конфигурации |
| `internal/sediment/vector.go` | вектор смысла и его BLOB-форма |
| `internal/sediment/write.go` | цензура, шкала доверия и вставка строки |
| `internal/sediment/signal.go` | чтение сигналов игрока и эскалация дизлайков |
| `internal/sediment/prefilter.go`, `internal/sediment/record.go`, `internal/sediment/journal.go` | швы: интерфейс префильтра с пропуском по умолчанию, структура записи, имена событий |

Порядок ступеней в `Pipeline.Run`: идемпотентность → префильтр → полнота →
очистка → авто-критик → вектор и дедуп → Цензор и запись. Отказ любой ступени
останавливает конвейер и возвращает причину.

## Инварианты (что проверяет ревью)

1. В очистку идёт только полная завершённая сцена: `Clean` и `Pipeline.Run`
   требуют `SceneStatusClosed`, иначе `ErrNotFullScene`.
2. Модель не меняет текст: `CleanedText` на выходе авто-критика равен входному,
   `parseVerdict` отвергает лишние поля и хвост JSON, после двух повторов —
   `VerdictDegraded`, конвейер не ломается.
3. Повторное оседание идемпотентно: `findExisting` по `source_scene_id` плюс
   UNIQUE-индекс в схеме; повтор не зовёт модель, эмбеддер и запись.
4. Заменяются только значения из привязок сцены и фактов хода; заполнитель —
   только из реестра `slotBindings`.
5. Длинные значения заменяются раньше коротких.
6. Писатель оседания ставит `TrustLevelUnchecked` (1); `TrustLevelVerified` (2)
   он выставить не может (`ErrTrustEscalation`).
7. Цензор стоит перед вставкой; отказ — `ErrCensorReject`, строка не создаётся.

## Подключение к живому контуру

Из 18 экспортированных функций продакшн зовёт 7: `NewPipeline`
(`cmd/tns65/main.go:983`), `SceneSignals` и `SignalGate`
(`internal/workshop/sediment_run.go`), `Clean`
(`internal/workshop/forge_pipeline.go`), `Autocritic`
(`internal/workshop/epoch.go`), `DislikeStreak` и `Escalation`
(`internal/turn/feedback.go`).

Тёмные подсистемы: дедуп по смыслу — вектор считается, но `Write` получает
`vectorID=0`, строки в `vectors` не пишутся, сравнивать не с чем; внешних
вызовов нет у `VectorBlob`, `ParseToken`, `BinderToken`, `DefaultDedupConfig`,
`LoadDedupConfig`; `MarkNeedsReview`, `SlotTokens` и `VectorFromBlob` живут
только внутри пакета.
Префильтр Паганеля не подключён: `NewPipeline` в `cmd/tns65/main.go` вызван без него,
`paganel.NewPrefilter` не строит ни один продакшн-вызов, поэтому в живом
контуре работает пропуск по умолчанию и исход `prefiltered` недостижим.

## Данные

- Литературная база: `sediment_scene` (`internal/db/schema/literary/0001_init.sql`,
  уникальный индекс — `internal/db/schema/literary/0002_sediment_idempotency.sql`), таблица `vectors`
  (`internal/db/schema/shared/0002_vectors.sql`) модулем не наполняется.
- База мира, только чтение: `scene_signals` (`internal/db/schema/world/0005_scene_signals.sql`).
- Файлы: `config.yaml` (секция `sediment`, поле `dedup_threshold`), золотые
  образцы сцен в `internal/sediment/testdata/golden`.
- Журнал станка: события `sediment.*` через `journal.Logger`.

## Зависимости и потребители

Внутренние импорты: db, journal, models, prompts. Потребители: cmd/tns65,
internal/workshop, internal/turn, internal/webapi, internal/paganel (только
интерфейс `Prefilter`). Тестовые потребители: e2e, internal/paganel,
internal/turn, internal/workshop.

## Долг модуля

Главное: дедуп по смыслу фактически выключен (вектор не сохраняется), префильтр
Паганеля не подключён, порог дедупа из конфигурации не читается — конвейер
всегда берёт `DefaultDedupConfig`. Найденное при чтении — записи D-148…D-154; реестр: `digest/90-DEBT.md`. Факты (файлы, строки, вызовы, история): `digest/facts/internal-sediment.json`.
История задач: волны T-04-01…T-04-10 (пакет и ступени), T-06-14 (префильтр
Паганеля), IMP-3 (эскалация дизлайка), T-25-09, T-28-04 — 15 коммитов.
