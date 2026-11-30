# M-21 · internal/models — слоты моделей станка

Пакет — единственная дверь движка к моделям: локальной генерации на порту :5001 (Ткач),
локальным векторам смысла (эмбеддингам) на :5002 и внешним провайдерам. Рядом
живут бытовые вещи слота: параметры запроса, журнал вызовов, скачивание файлов
моделей.

## Ответственность

- Четыре HTTP-клиента за общими контрактами `Chat` и `Embedder`: `Weaver`
  (локальная запаска), `ProviderClient` (Gemini, `streamGenerateContent`),
  `OpenAIClient` (POST /chat/completions) и эмбеддер (`Client`).
- Параметры генерации (`GenerateParams`): незаданное поле в тело запроса не
  попадает, действует дефолт модели.
- Журнал вызовов станка: строки JSON через `AppendCall`, `AppendUsage`,
  `ReadCalls`.
- Скачивание файлов моделей (`DownloadFile`) параллельными отрезками Range.
- Чтение секции `slots:` из `engine/config.yaml` (`LoadSlotsConfig`).

## Подсистемы

| Файл | Назначение |
|---|---|
| `engine/internal/models/weaver.go` | клиент :5001 (эндпоинт /completion), сборка промпта Ткача (`BuildPrompt`), проверка токенов-заменителей |
| `engine/internal/models/provider.go` | клиент Gemini, разбор её JSON-потока, классы ошибок, деградация на запаску, журнал вызовов, секция `slots` |
| `engine/internal/models/openai.go` | клиент OpenAI-совместимых провайдеров, разбор SSE-потока, список моделей |
| `engine/internal/models/embed.go` | клиент эмбеддингов (/v1/embeddings), L2-нормировка, размерность вектора 1024 |
| `engine/internal/models/params.go` | параметры генерации; бюджет рассуждений → `reasoning_effort` |
| `engine/internal/models/fetch.go` | загрузчик файлов: проба Range, отрезки, докачка, слияние, sha256 |

## Инварианты (что проверяет ревью)

1. Весь HTTP идёт через сетевой гейт (netgate): loopback —
   `netgate.Local`, внешний хост — `netgate.Client` с проверкой белого списка.
2. Пустые параметры — тело запроса без полей генерации.
3. Ошибки разделены по классам: отказ провайдера, отказ ключа (401/403),
   кончились средства (402), сеть.
4. Тайм-аут приходит извне (`llm.gen_timeout`, `llm.embed_timeout`); ноль —
   без тайм-аута. Обрыв по тайм-ауту закреплён тестами
   `engine/internal/models/timeout_test.go`.
5. Стрим отменяется контекстом; закрывшийся без чанков стрим считается пустым
   ответом.
6. Журнал вызовов — снимок, не источник истины: битые строки и строки без роли
   пропускаются, пустой путь — запись пропускается.
7. Загрузчик не копит файл в памяти: отрезки пишутся в файлы, частичный отрезок
   обязан быть ровно своей длины, иначе слияние падает.

## Подключение к живому контуру

Из 23 экспортированных функций продакшн зовёт 18: конструкторы клиентов
(`NewClient`, `NewClientTimeout`, `NewOpenAIClient`, `NewOpenAIClientTimeout`,
`NewProviderClient`, `NewProviderClientTimeout`, `NewWeaver`,
`NewWeaverTimeout`), журнал (`AppendCall`, `ReadCalls`), настройки слотов
(`LoadSlotsConfig`, `DefaultSlotsConfig`, `ModelFor`, `ModelSettingsKey`),
промпт (`BuildPrompt`, `HasReplacementTokens`), загрузка и список моделей
(`DownloadFile`, `ListOpenAIModels`). Методы wiring не считает: `Embed`,
`StreamParams`, `SetProvider`, `ProviderName`, `LimitRemaining` живут за
интерфейсами и зовутся из `providerroute`, `turn`, `paganel`, `workshop`,
`book`, `birth`, `deepread`, `sediment`, `senses`, `embedserver`.

Тёмные подсистемы: деградация на локальную запаску — `CompleteChat`,
`degradeChat`, `fallbackChat`, константа `PathFallback`: продакшн зовёт их
ноль раз (grep по репозиторию — только тесты), откат слота делает
`internal/turn` своим событием `slot.degraded`; счётчики `Usage` и `AppendUsage`
обслуживают только этот же мёртвый путь; заводские пресеты `ProviderPresets`,
`ResetProvider` не зовутся из продакшна, `ProviderByName` — только изнутри
`parseSlotsSection`.

## Данные

Базы нет. Снаружи приходят два пути: журнал вызовов (`CallJournalPath`,
по умолчанию state/usage.jsonl относительно рабочей папки ядра) и файлы
моделей — назначение `Dest` с каталогом отрезков `Dest+".part"`. События
журнала: `model.download.start|done|fail`, `embed.fail`, `slot.degraded`.

## Зависимости и потребители

Импорты только внутренние: `journal`, `netgate`. Потребители: `cmd/tns65`,
`providerroute`, `turn`, `webapi`, `paganel`, `llmparams`, `embedserver`,
`birth`, `book`, `deepread`, `sediment`, `senses`, `workshop` — всего 43
файла продакшна и 31 тестовый (см. факты).

## Долг модуля

Находки чтения зарегистрированы записями D-127…D-134: мёртвая деградация на запаску, самописный парсер
секции `slots` вместо `internal/configyaml`, глобальные изменяемые переменные,
401 Gemini не выводит ключ из маршрута, грубая проверка токенов-заменителей.
Факты (файлы, строки, вызовы, история): digest/facts/internal-models.json.
История: 19 коммитов — от раскладки пакета (T-01-02) и пути Ткача (T-03-08)
до OpenAI-совместимых провайдеров, загрузчика моделей (T-13-01) и
`reasoning_effort` (T-23-03).
