# M-13 · internal/deepread — программный разбор книги

Обычными словами: модуль читает готовую книгу и раскладывает её на измеримые
части — темы кусков, героев с окнами упоминаний, места и сцены, стиль, кандидатов
в словари. Модель спрашивают только о спорном, ответ проверяется по цитате.
Результат — материал банка готовых фраз, карта книги-источника и сводка.

## Ответственность

- Словари категорий (восемь файлов пака), части речи, severity и канон стиля;
  лемматизация резидентом — один процесс на прогон, леммы только в памяти.
- Теги кусков: IDF по книге, скор категории, полосы confident/uncertain/reject,
  до трёх цитат-якорей.
- Смыслы омонимов из senses.json и векторного счёта контекстов; нерешённое
  уходит вопросом модели.
- Герои: окна упоминаний, центроиды, слияние алиасов, профиль эмоций.
- Места и сцены: границы по смене места, времени и состава, профиль сцены.
- Стиль, драматичность кусков, автор, предложенный рейтинг 16+/18+.
- Кандидаты в словари (`dict_staging`) и карта книги-источника.
- Спорные вопросы модели: очередь, бюджет, батчи, проверка, применение решений;
  ключ пересчёта и сводка в `forge_log`.

## Подсистемы

| Файл | Назначение |
|---|---|
| `internal/deepread/dicts.go` | Восемь словарей категорий, проверка, части речи, severity, канон стиля |
| `internal/deepread/configkeys.go` | Реестр ключей секции `deepread` |
| `internal/deepread/lemmas.go` | Резидент лемматизатора на прогон |
| `internal/deepread/key.go` | Ключ пересчёта и гейт идемпотентности через `forge_log` |
| `internal/deepread/salience.go` | IDF, скор категории, полосы, якоря, деление на предложения |
| `internal/deepread/senses.go` | Смысловой слой омонимов и векторный счёт |
| `internal/deepread/senses_dispute.go` | Вопросы модели о смысле, запись ответов, правка словарей |
| `internal/deepread/characters.go` | Кандидаты карты, центроиды, слияние, эмоции, запись |
| `internal/deepread/window.go` | Текст окна упоминания героя |
| `internal/deepread/scenes.go` | Места, границы сцен, профиль, запись |
| `internal/deepread/style.go` | Признаки стиля, ярлыки, драматичность, запись |
| `internal/deepread/staging.go` | Якоря категорий и кандидаты в словари |
| `internal/deepread/dispute.go` | Очередь спорных мест, ответы модели, решения |
| `internal/deepread/bookmap.go` | Проход картографа по местам и сценам |
| `internal/deepread/run.go` | Оркестратор слоёв, продолжение после обрыва, сводка |
| `internal/deepread/store.go` | Замена тегов кусков одной транзакцией |

## Инварианты

1. Ключ пересчёта — хеш текста, версия манифеста пака, модель эмбеддинга;
   неизменный ключ пропускает прогон (`NewKey`, `RunOnce`).
2. Модель не выдумывает: варианты закрыты, цитата — подстрока окна, уверенность
   0..1; иначе повтор, после трёх попыток — failed.
3. Бюджет один: вопросы о смыслах вычитаются из `slot_budget` до вопросов о
   местах (`RemainingDisputeConfig`).
4. Текст книги в базу не пишется: `book_chunk` хранит только `text_hash`.
5. Пустой словарь, словарь времени или стиль без предложений — ошибка,
   нулевого профиля молча нет.
6. Сцены идут по ord без пропусков, диапазоны не пересекаются, ключи мест
   уникальны (`validateScenes`).
7. Вектор — только `models.EmbedDim`; повторная запись заменяет строки: теги
   куска целиком, места и сцены по книге, стиль upsert.

## Подключение к живому контуру

Из 67 экспортированных функций продакшн вызывает 9: `RunPipeline` (задачи роя
`deepread` и `forge-book`: `cmd/tns65/main.go`, `internal/workshop/forge_book.go`),
`BuildBookMap` (задача `deepread`, `cmd/tns65/main.go`), `OpenRun` и
`DictVersion` (`internal/workshop/forge_book.go`), `TextHash`
(`internal/webapi/handlers_mcp.go`), `TagChunksWithSenses`, `LoadDictionaries`,
`LoadSenseLayer`, `DefaultSalienceConfig` (`internal/turn/scenetags.go`).

Wiring считает только `pkg.Func`, поэтому методы `(*Run).Lemmatize`,
`ChunkLemmas`, `Err`, `Close` в нём ноль, хотя работают. Конвейер живой: задача
`forge-book` всегда идёт с `Deepread: true`, и слои исполняются на настоящей
книге; тёмной подсистемы, как кольца у Паганеля, нет.

Незадействованное: `LoadBookMap` без продакшн-читателя (вкладка читает
`forge_log` напрямую); `AttachWindowVectors` — только при `alias_auto_merge: true`
(в `config.yaml` false); `BuildDictAnchors` и `BuildStagingCandidates` — только
через `StageDictionaries`; карта книги строится лишь задачей `deepread`.

## Данные

Литературная база: `book_chunk` (куски и `text_hash`), `book_chunk_tag`,
`book_character` (строки создаёт `internal/cast`), `book_character_role`,
`book_place`, `book_scene`, `book_style`, `dict_staging`, `vectors` (владельцы
`book_character`, `book_scene`, `dict_anchor`), `forge_log` (kinds `deepread`,
`deepread_sense`, `book_map`). База мира только читается: векторы `bank_pool`.
Пак `packs/ru`: manifest.json, восемь словарей, detectors_mood.json,
detectors_time.json, senses.json, senses_contexts.json, styles.json,
prompts.json. В исходники пакета разбор не пишет.

## Зависимости и потребители

Импорты: `cast`, `db`, `journal`, `lemmarpc`, `models`, `prompts`, `senses`,
`version`. Потребители: `cmd/tns65`, `internal/workshop` (разбор и теги сцен
книги), `internal/turn` (живые теги), `internal/webapi` (наблюдение, карточка
героев, хеш).

## Долг модуля

Главное: слои считаются готовыми по старым строкам — смена текста или модели
эмбеддинга оставляет старые теги и стиль; профиль эмоций пишется в колонку
внешности; вызовы модели без дедлайна; секцию `deepread` разбирают пять
парсеров; запись векторов обходит карту писателей. Девять кандидатов со
свидетельствами — записи D-039…D-047 в реестре `digest/90-DEBT.md`.
Факты: `digest/facts/internal-deepread.json`. История: волны T-14…T-22, 21 коммит.
