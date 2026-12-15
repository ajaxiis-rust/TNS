# ARCHITECTURE

## 1. Три слоя станка

- **Ядро-надзиратель** — единственный процесс-хозяин: держит конвейер живого хода, очередь мастерской, таймеры отложенных событий и приоритет хода игрока; порождает, лечит и останавливает остальные процессы станка. Код: cmd/tns65, internal/core, internal/supervisor.
- **Резидентные сервисы горячего пути** — постоянные дети ядра: генерация llama.cpp :5001, эмбеддинги BGE-M3 :5002, лемматизатор tns65-lemmaru; запуск, лечение и остановка — обязанность ядра, готовность проверяется health-запросом без фиксированного короткого бюджета. Клиенты в коде ядра: internal/models, internal/lemmarpc.
- **Рой задач** — каждая ковка, доукомплектация, коллизия, оседание сцены, разбор книги — однозадачный запуск с началом и концом; завершился — результат в базу, процесс умер; между паузами в памяти ничего не висит. Код: internal/swarm, internal/workshop, internal/deepread.

## 2. Направление импортов

Направление: `cmd/* → core/* → доменные пакеты → инфраструктура (db, journal, netgate, portgate)`.
Обратные импорты и циклы запрещены. Контроль — тест TestNoImportCycles и ревью.

Сверку статических SQL-запросов со схемой баз делает `bash scripts/sqlcheck.sh`:
собирает временные базы из миграций и готовит каждый запрос через EXPLAIN;
`--prod` — только production-файлы, тесты — по умолчанию.

## 3. Эталон каталогов internal/

| Каталог | Назначение |
| --- | --- |
| version | пакет версии ядра и роя — Version и BuildDate, переопределяемые через -ldflags (F-12.5) |
| journal | журнал станка — события ядра и вывод резидентов, одна JSON-строка — одно событие (T-01-03) |
| db | хранилище трёх баз SQLite — открытие, мигратор и карта писателей (T-01-04…T-01-07) |
| netgate | единый сетевой гейт — весь наружный трафик только через белый список хостов (T-01-11) |
| portgate | порт-гейт при старте — слушающие сокеты ядра сверяются с белым списком портов (T-01-12) |
| supervisor | ядро-надзиратель — запуск, лечение и остановка детей-резидентов (T-01-13, T-01-14) |
| swarm | рой однозадачных задач — контракт задачи и версионная сверка с ядром (T-01-15) |
| langpack | языковой пакет — манифест, версии, откат и сборка (T-01-08) |
| lemmarpc | протокол лемматизатора stdio/JSON и его клиент (T-01-09) |
| models | слоты моделей станка — эмбеддинги :5002, генерация :5001 и внешний провайдер |
| core | ядро станка — конвейер живого хода, планировщик приоритета хода, очередь мастерской и таймеры (F-12.1) |
| birth | рождение мира — анкета, пачка карточек и якорь сценарной рамки (P1) |
| structural | реестр 14 семей структурной композиции и загрузчик archetypes.json (T-10-01) |
| workshop | фоновая мастерская — очередь, ступени паузы, ночное окно и ковка; счётчик вызовов и отказов слота в карточке MCP (P4, T-22-04) |
| paganel | геомодель мира — места, пути, кольца и разведка карты (P5) |
| book | книга игрока — главы, публикация, дайджест и экспорт (P6) |
| cast | карта книги — имена, описания, характеры и роли действующих лиц (P12) |
| namepool | общий пул имён героев книг — сбор в `pool_names` и выбор имени лицу мира по культуре и описанию, без модели (МК-5, T-22-05…07) |
| psychotype | весовая матрица хода — метрики профиля в веса [0,1] и `world_meta.psychotype_matrix`, ноль LLM (T-22-02) |
| library | глобальная полка книг — импорт txt/fb2, манифест library.json и статусы (P11, T-12-09) |
| deepread | первичный разбор книги — словари категорий, лемма-слой, salience и теги чанков, персонажи, места и сцены, стиль и staging, спорные слоту (места карты и смыслы омонимов, `forge_log` kind `deepread_sense`); оркестратор RunPipeline и задача роя deepread (P13) |
| webapi | JSON/WS-интерфейс на loopback для веба игрока (P7) |

Новый каталог добавляется только задачей с правкой этого списка. Будущие каталоги: bake (T-01-16), testkit (T-02-15), turn и selector (P2), sediment (P3), geo (T-05-13), bank (P2).

## 4. Реестр миграций db/schema/

| Номер | База | Задача-владелец |
| --- | --- | --- |
| 0002_vectors | shared | T-01-04 |
| 0001_init | literary | T-01-05 |
| 0002_sediment_idempotency | literary | T-04-10 |
| 0003_composition | literary | T-10-08 |
| 0004_book | literary | T-12-10 |
| 0005_cast | literary | T-12-21 |
| 0006_book_deepread | literary | T-14-03 |
| 0007_gefest_rename | literary | T-17-06 |
| 0008_bank_tags | literary | T-05-07 |
| 0009_pool_names | literary | T-22-05 |
| 0010_character_forms | literary | T-22-08 |
| 0011_character_emotion | literary | T-25-06 |
| 0012_sediment_slots | literary | T-31-04 |
| 0001_init | world | T-01-06 |
| 0003_workshop_queue | world | T-02-11 |
| 0004_saw | world | T-03-06 |
| 0005_scene_signals | world | T-04-06 |
| 0006_paganel | world | T-06-05 |
| 0007_book_wakeup | world | T-07-02 |
| 0008_book_deepread | world | T-07-03 |
| 0009_book_claim | world | T-07-09 |
| 0010_book_epilogue | world | T-07-13 |
| 0011_world_lexicon | world | T-07-05 |
| 0012_structural_drift | world | T-10-10 |
| 0013_player_profile | world | T-17-04 |
| 0014_book_claim_kind | world | T-22-13 |
| 0015_places_name_unique | world | T-24-01 |
| 0016_workshop_queue_fields | world | T-28-01 |
| 0017_workshop_queue_drop | world | T-28-04 |
| 0018_book_text_censor_passed | world | T-37-14 |

Общая миграция `0002_vectors` (shared) подключается к базам base и world; с
T-14-02 — и к literary: векторы разбора лежат в литературной базе (D-20.2).
Номер 0002 у неё общий с literary/0002_sediment_idempotency, поэтому учёт
миграций ведётся по паре «номер + имя файла».

Каждая новая миграция вписывается задачей, которая её создаёт.

Поставка баз — devForge в `engine/base/`: базы `base.<lang>.db` приходят
готовыми, движок их не печёт (TUN-8, T-10-14).

## 5. Контракты общих пакетов

Следующие задачи реализуют эти сигнатуры, не изобретая.

```go
// journal — реализуется T-01-03
type Field struct{ Key, Value string }
type Logger struct{ /* один писатель: мьютекс, O_APPEND, ротация 50 МБ, хранить 5 файлов */ }
func New(path string) (*Logger, error)
func (l *Logger) Event(source, event string, fields ...Field) error
func Pipe(name string, w io.Writer) (io.Writer, error) // w == nil → ErrNoWriter
var ErrNoWriter = errors.New("journal: no writer")

// db — реализуется T-01-04 и T-01-07
type Writer string // "core" | "forge" | "sediment" | "bake"
func Open(path string, w Writer) (*DB, error)  // писатель: WAL, busy_timeout=5000, SetMaxOpenConns(1)
func OpenRead(path string) (*DB, error)        // чтение: _pragma=query_only(1); запись — ошибка SQLite
func (d *DB) Tx(w Writer, fn func(tx *Tx) error) error // w обязан совпадать с тегом хэндла
func (tx *Tx) Exec(table, query string, args ...any) (sql.Result, error) // таблица сверяется с картой писателей
var ErrForeignWriter = errors.New("db: foreign writer")

// netgate — реализуется T-01-11
func Client(host string) *http.Client // единственный путь наружного HTTP; сверка хоста с белым списком до соединения
func Local(addr string) *http.Client  // явный хук loopback (:5001, :5002, httptest)
var ErrDeniedHost = errors.New("netgate: denied host")
```

## 6. Раскладка каталогов engine/

| Каталог | Назначение |
| --- | --- |
| bin/ | бинарники станка |
| base/ | поставка баз языков base.<lang>.db и реестра archetypes.json — рядом с бинарниками, заморожена, только чтение (D-01, D-03, T-10-02) |
| world_db/literary.db | литературная база инстанса — одна на все миры: книги, герои, банк и пул имён (МК-6) |
| world_db/worlds/<slug>/ | рабочие данные мира: только оперативная база <slug>.db (литературной базы папка мира не держит, МК-6) |
| world_db/models/ | модели менеджера моделей (MD-09.5) |
| seed/ | сид-нарративы и газетир |
| packs/ | языковые пакеты |
| web/ | статика интерфейса игрока |

Настройки станка — раскладка по `config.yaml`, `settings.toml`, `world_meta` и настройка Telegram/туннеля — описаны в `DOCS/10-STATION-SETTINGS.md` (от корня репозитория).

## 7. Состав языкового пакета packs/ru

| Файл | Назначение |
| --- | --- |
| manifest.json | манифест пака: лемматизатор и sha256 пинимых файлов |
| stoplist.txt | базовый словарь запретных лемм цензора |
| stoplist_16.txt | усилитель словаря цензора для рейтинга 16+ |
| refusals.txt | фразы-маркеры отказов LLM |
| descriptions.json | оси описаний внешности, одежды и характера (W-22.2) |
| detectors_mood.json | словари эмоций (W-22.2) |
| detectors_time.json | маркеры времени (W-22.2) |
| lexicon_intents.jsonl | лексикон интентов хода |
| nature.json, architecture.json, social.json, action_dramatic.json, erotic.json, violence.json, battle.json | словари категорий разбора книги: ключ категории → леммы с весом 1–3 (W-22.1) |
| styles.json | канон ярлыков стиля и пороги их признаков (W-27.2) |

Полнота поставки: каждый файл пака перечислен в `REQUIRED_PACK_FILES` сборки
`scripts/build.sh`, пинимые файлы сверяются по sha256 из `manifest.json`.

## 8. Разбор книги: окно упоминания и слияние карточек

Ключи секции `deepread` файла `config.yaml`:

| Ключ | Значение |
| --- | --- |
| alias_auto_merge | союз кандидатов по косинусу центроидов окон; по умолчанию `false` (T-14-24) |
| alias_cosine | порог косинуса слияния, 0.92 |
| alias_min_mentions | гард упоминаний: кандидат ниже порога не сливается и окна не эмбеддит, 2 |
| window_chars | длина окна упоминания героя, рун: 600 |
| window_paragraphs | абзацев окна на чанк: 2 |

Окно упоминания героя — не весь чанк, а 1–2 подряд идущих абзаца начиная с
абзаца, где встретилось слово имени или словоформы скана (`window.go`, W-25.1):
иначе у героев одного чанка один вектор, косинус 1.0 и ложное слияние алиасов.
Словоформы скана живут в `book_character.forms` (миграция 0010), в
`book_character.aliases` — только результат слияния разбора.

Секцию читают пять парсеров (`parseCharacterSection`, `parseDisputeSection`,
`parseStagingSection`, `parseRatingSection`, `parseSalienceSection`): каждый
берёт свои ключи, а полный реестр держит `internal/deepread/configkeys.go` —
плоские `alias_auto_merge`, `alias_cosine`, `alias_min_mentions`, `window_chars`,
`window_paragraphs`, `slot_budget`, `slot_batch`, `slot_min_confidence`,
`senses_margin`, `senses_embed_weight`, `staging_cosine`, `rating_16`,
`rating_18`, `golden_min_precision` и поля блока `thresholds` (`confident`,
`reject`). Неизвестный плоский ключ, неизвестный вложенный блок или неизвестное
поле `thresholds` — ошибка конфигурации с именем ключа (T-14-32): опечатка вроде
`window_char` больше не даёт тихий дефолт.

При `alias_auto_merge: false` союз по косинусу не выполняется: пара с общим
чанком упоминаний и косинусом не ниже `alias_cosine − 0.05` попадает в очередь
спорных, решение принимает слот в пределах `slot_budget`. Окна упоминаний тогда
не эмбеддятся — окно живёт вектором своего чанка, а центроид персонажа
остаётся средним векторов чанков его окон. При `true` действует прежнее
правило: косинус ≥ `alias_cosine` (0.92 — калиброванная 17.11 рабочая точка)
сливает пару в старшую запись, спорные — от `alias_cosine − 0.05` (0.87).
Полоса спорных одна в обоих режимах (T-14-29): при выключенном автослиянии
она видит и уверенные пары, поэтому дыра [0.92, 0.97) слияния ничего не теряет.


