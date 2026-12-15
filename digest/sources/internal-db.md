# Источники — internal/db

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/db.

## Комментарии кода

### internal/db/baseroot.go

```go
// BaseRoot — каталог поставки баз языков (base/) рядом с бинарниками движка:
// базы base.<lang>.db поставляются разработчиком и после сборки заморожены —
// только чтение (D-01, D-03). Рабочие данные мира живут отдельно, в WorldsRoot.
// Переменная параметризует корень, чтобы тесты рождения работали в t.TempDir().
→ var BaseRoot = "base"
```

### internal/db/doc.go

```go
// Package db — хранилище трёх баз SQLite — открытие, мигратор и карта писателей (T-01-04…T-01-07).
→ package db
```

### internal/db/migrate.go

```go
// migrationsDDL — учёт миграций с составным ключом (version, name): общая
// миграция shared/0002_vectors делит номер 2 с literary/0002_sediment_idempotency,
// поэтому номер сам по себе идентичностью не является.
→ const migrationsDDL = `CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER NOT NULL, name TEXT NOT NULL, applied_at TEXT NOT NULL, PRIMARY KEY (version, name))`

// Migrate применяет SQL-файлы из schemaFS (каталоги dirs, например "world", "shared")
// в порядке возрастания ведущего номера имени файла; при равных номерах — в порядке
// перечисления dirs. Уже применённые миграции (номер и имя файла) пропускаются.
// Каждая миграция выполняется в одной транзакции вместе со вставкой строки учёта
// в schema_migrations.
→ func Migrate(db *sql.DB, dirs ...string) error {

// migration — один SQL-файл схемы с каталогом: каталог хранится ради имени
// виновника в ошибке применения (D-119).
→ type migration struct {

// file — путь миграции в дереве схемы для сообщения об ошибке.
→ func (m migration) file() string { return m.dir + "/" + m.name + ".sql" }

// migrateFS — тело Migrate над произвольным деревом схемы; тест подставляет
// сюда битый DDL, чтобы проверить имя файла в ошибке.
→ func migrateFS(db *sql.DB, tree fs.FS, dirs ...string) error {

// schemaDirs — каталоги схемы по идентичности базы: оперативная и литературная
// базы несут общие векторы (shared). Полка base.db миграций не имеет: она
// поставляется готовой и в игре только читается.
→ var schemaDirs = map[DB][]string{

// EnsureMigrated доносит миграции схемы до открытой базы (IMP-13): идемпотентно,
// уже применённые файлы пропускаются, недостающие таблицы создаются. Вызывается
// на путях открытия мира (webapi, ребёнок forge-book), чтобы существующий мир
// получил таблицы новых волн без перерождения. Хэндл должен быть на запись;
// параллельный доступ безопасен (busy_timeout в DSN).
→ func (h *Handle) EnsureMigrated() error {

// ensureMigrationsTable создаёт таблицу учёта и перестраивает легаси-версию
// (PRIMARY KEY только по version, T-01-04) под составной ключ, сохраняя строки.
// Без перестройки общая миграция shared/0002_vectors не встала бы в литературную
// базу, где номер 2 уже занят 0002_sediment_idempotency.
→ func ensureMigrationsTable(db *sql.DB) error {

// legacyMigrationsKey сообщает, что schema_migrations держит ключ только по version.
→ func legacyMigrationsKey(db *sql.DB) (bool, error) {
```

### internal/db/open.go

```go
// OpenWriter открывает базу SQLite для записи: WAL, busy_timeout=5000,
// foreign_keys включены (FK из 0001_init.sql действуют только при этой прагме),
// один коннект на писателя.
→ func OpenWriter(path string) (*sql.DB, error) {

// OpenReader открывает базу SQLite только на чтение: WAL, busy_timeout=5000,
// query_only(1). Запись через такой хэндл даёт ошибку SQLite
// «attempt to write a readonly database».
→ func OpenReader(path string) (*sql.DB, error) {

// Handle — открытая база с тегом писателя (T-01-07). Запись — только через
// Handle.Exec/Tx (writers.go), которые сверяют таблицу с картой писателей.
→ type Handle struct {

// OpenWriterAs открывает базу на запись и помечает хэндл тегом dbName/writer.
→ func OpenWriterAs(path string, dbName DB, writer Writer, logger *journal.Logger) (*Handle, error) {

// OpenReaderAs открывает базу только на чтение и помечает хэндл тегом.
→ func OpenReaderAs(path string, dbName DB, writer Writer, logger *journal.Logger) (*Handle, error) {

// Close закрывает базу.
→ func (h *Handle) Close() error { return h.db.Close() }

// QueryContext — чтение произвольным SQL с контекстом вызывающего: отмена
// контекста снимает запрос, даже если соединение держат файловая система или
// собрат-писатель (D-117).
→ func (h *Handle) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {

// QueryRowContext — чтение одной строки с контекстом вызывающего (D-117).
→ func (h *Handle) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {

// Query — чтение произвольным SQL без контекста вызывающего (запись идёт только
// через Exec/Tx); точки вызова с ctx зовут QueryContext.
→ func (h *Handle) Query(query string, args ...any) (*sql.Rows, error) {

// QueryRow — чтение одной строки без контекста вызывающего; точки вызова с ctx
// зовут QueryRowContext.
→ func (h *Handle) QueryRow(query string, args ...any) *sql.Row {
```

### internal/db/worldroot.go

```go
// WorldsRoot — корень рабочих данных мира (world_db/): оперативная и
// литературная базы живут в worlds/<slug>/, модели — в models/ (T-01-16).
// Базы языков — не рабочие данные, а поставка разработчика: замороженная
// база языка base.<lang>.db лежит в каталоге base/ рядом с бинарниками,
// только чтение, см. BaseRoot (T-10-02). Переменная параметризует корень,
// чтобы тесты рождения работали в t.TempDir().
→ var WorldsRoot = "world_db"

// WorldDBPath — путь к оперативной базе мира по корню миров и слагу:
// <root>/worlds/<slug>/<slug>.db (B-01.1). Пустой root — db.WorldsRoot.
→ func WorldDBPath(root, slug string) string {
```

### internal/db/writers.go

```go
// Writer — идентичность писателя по карте (T-01-07, шаг 1).
→ type Writer string

// DB — идентичность базы в карте писателей.
→ type DB string

// ErrForeignWriter — запись в таблицу не тем писателем (или таблица вне карты).
→ var ErrForeignWriter = errors.New("db: foreign writer")

// ForeignWriterError — конкретное нарушение карты писателей.
→ type ForeignWriterError struct {

// writerKey — таблица одной базы.
→ type writerKey struct {

// writerMap — «таблица → допустимый писатель» по двум базам (T-01-07, шаг 2).
// schema_migrations сюда не входит: её пишет только мигратор (инфраструктура),
// доменным писателям она не принадлежит. base.db сюда не входит: полка языков
// поставляется готовой и в игре только читается (писателя у неё нет).
→ var writerMap = map[writerKey]Writer{

	// literary.db.
→ 	{DBLiterary, "book"}:                   WriterForge,

	// world db: places, paths, world_meta — forge; остальное — core (D-09.7).
→ 	{DBWorld, "places"}:           WriterForge,

// sharedWriterTables — таблицы с двумя допустимыми писателями: vectors
// литературной базы пишут разбор (forge) и оседание (sediment), каждая сторона
// только своими owner_table. Основной писатель таблицы остаётся в writerMap.
→ var sharedWriterTables = map[writerKey][]Writer{

// writerForTable возвращает допустимого писателя таблицы table базы dbName.
→ func writerForTable(dbName DB, table string) (Writer, bool) {

// writerAllowed сообщает, допущен ли писатель writer к таблице table.
→ func writerAllowed(dbName DB, table string, writer Writer) bool {

// ExecContext выполняет запись в таблицу table с контекстом вызывающего: отмена
// контекста снимает запрос, даже если соединение держат файловая система или
// собрат-писатель (D-117). Запись проходит, только если писатель хэндла допущен
// к table по карте; иначе — ErrForeignWriter и событие db.foreign_writer.
→ func (h *Handle) ExecContext(ctx context.Context, table, query string, args ...any) (sql.Result, error) {

// Exec выполняет запись в таблицу table без контекста вызывающего; точки вызова
// с ctx зовут ExecContext. Запись проходит, только если писатель хэндла допущен
// к table по карте; иначе — ErrForeignWriter и событие db.foreign_writer
// (шаги 3–4).
→ func (h *Handle) Exec(table, query string, args ...any) (sql.Result, error) {

// BeginTx — транзакция записей от писателя writer с контекстом вызывающего:
// отмена контекста снимает транзакцию и все её записи (D-117). Каждая запись в
// fn сверяется с картой; ошибка любой записи откатывает всю транзакцию (шаг 3).
→ func (h *Handle) BeginTx(ctx context.Context, writer Writer, fn func(tx *Tx) error) error {

// Tx — транзакция записей от писателя writer без контекста вызывающего; точки
// вызова с ctx зовут BeginTx.
→ func (h *Handle) Tx(writer Writer, fn func(tx *Tx) error) error {

// Tx — транзакционная запись в одну базу.
→ type Tx struct {

// ExecContext выполняет запись в таблицу table внутри транзакции с заданным
// контекстом, сверяя с картой.
→ func (tx *Tx) ExecContext(ctx context.Context, table, query string, args ...any) (sql.Result, error) {

// Exec выполняет запись в таблицу table внутри транзакции, сверяя с картой.
// Контекст — из BeginTx: отмена транзакции снимает и запись.
→ func (tx *Tx) Exec(table, query string, args ...any) (sql.Result, error) {
```

## История коммитов (42)

- T-37-14 Сохранение главы через Цензор правок (D-210)
- T-31-09 Базы: контекст запросов и имя файла миграции
- T-31-08 Банк: кэш узоров, биндер фактов, выборка, счётчик, окно, вытеснение
- T-31-07 Запуск ядра: ошибки сервера, журнал ребёнка, ковка, пути, задачи, гонка, бюджеты
- T-31-04 Осаждение: вектор дедупа, префильтр, порог, имена событий, границы слов, slots
- db: удалить пишущие блоки base.db — полка только для чтения (указание владельца)
- T-28-04 Финал: удаление priority/step, единая постановка и чистка тестов
- T-28-01 Схема: key, not_before и частичная уникальность живых строк
- T-25-06 Deepread: профиль эмоций, дедлайны, единый разбор, векторы по карте, кэш провалов, готовность профилей
- T-24-01 Паганель: индекс имён мест, журнал вне исходников, слот в конструкторе
- T-22-13 birth/analysis + миграция world 0014_book_claim_kind
- T-22-08 `deepread/window` + `configkeys` + Forms + политика алиасов D-22-6
- T-22-05 Миграция literary 0009: pool_names + писатель
- fix(bank): теги записей банка из разбора книги + миграция 0008
- T-17-06 Гефест в записях литбазы
- T-17-04 Профиль игрока: психотип и привычки
- IMP-13 Ковка книги: свап deepread, цензор без фатала, рейтинг 21+, миграции на открытии
- T-14-03 Миграция 0006: таблицы разбора
- T-14-02 Векторы литературной базы
- T-12-21 Миграция 0005: карта книги
- T-12-10 Реестр книг
- T-10-14 Легаси tns65-bake и сообщения base.<lang>.db
- T-10-10 Миграция world 0012: счётчики дрейфа family_usage
- T-10-08 Миграция literary 0003: колонки композиции bank_pool
- T-10-02 Каталог поставки engine/base/: путь базы языка по умолчанию (D-01, D-03)
- E-05: базы языков base.<lang>.db вместо одной base.db (решение владельца 30.10) — birth строит путь <root>/base/base.<lang>.db по языку анкеты (webapi/атлас — atlasBirthConfig по a.Lang), якорь читает векторы с фильтром AND lang=? (база языка несёт только свою секцию, фильтр страхует от смешанной); миграция schema/base/0003_characters_lang.sql — characters.lang TEXT NOT NULL, пул имён на язык, user_version=3; варит базы соседний devForge (bake -lang L → base.<L>.db: векторы всех нарративов + переведённый пул имён, заморозка sha256 + verify; слияние в одну base.db отменено, см. devForge/PLAN.md); TestBaseSchema — 3 миграции и колонка lang, TestAnchorLangFilter — чужой язык не участвует в подборе якоря; gates.sh exit 0, старый tns65-bake сидом characters не пишет — не тронут
- T-07-13 Эпилог и метки пиков
- T-07-09 Заявка книги
- T-07-05 Правки игрока и Цензор правок
- T-07-03 Глубокий разбор первой реплики
- T-07-02 Утро главы: пробуждение
- T-06-05 Кольца: очередь, текущая работа, прогресс
- T-04-10 Идемпотентность повторного оседания
- T-04-06 Сигналы лайк/дизлайк и отбор сцены
- T-03-06 Пила
- T-02-11 Очередь мастерской и заказ рождения
- T-02-03 Рождение: папка мира и две базы
- T-01-07 Карта писателей и запрет второго писателя
- T-01-06: DDL оперативной базы мира — world_meta, characters, character_layers, character_state, memory_topics, sessions, turns, scenes, collisions, events, deferred_events, places, paths, rings, corridors, player_atlas, player_map, economy, social_graph, model_bindings, token_bindings, book_chapters, book_text, book_cuts; TestWorldSchema; реестр миграций
- T-01-05: DDL literary.db — bank_pool, lit_template, sediment_scene, horoscope_issue, forge_log, artifact; TestLiterarySchema; реестр миграций
- T-01-04: base.db DDL, migrator, open.go, TestBaseSchema
- T-01-02: package layout, import direction, ARCHITECTURE.md contracts (F-12.1, F-12.6)
