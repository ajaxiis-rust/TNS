# Источники — internal/langpack

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/langpack.

## Комментарии кода

### internal/langpack/build.go

```go
// Pool — базовый пул сида: имя файла результата и строки исходного пула.
→ type Pool struct {

// TranslateFunc — слот перевода (модель): исходный текст → текст на языке пакета.
// Слот принадлежит станку и вызывается только сборкой пакета.
→ type TranslateFunc func(ctx context.Context, text string) (string, error)

// BatchTranslateFunc — слот перевода пачки строк одним вызовом модели (D-123):
// порядок и длина результата совпадают со входом.
→ type BatchTranslateFunc func(ctx context.Context, texts []string) ([]string, error)

// DefaultBatchSize — строк в одной пачке, когда BatchSize не задан.
→ const DefaultBatchSize = 32

// DefaultBuildTimeout — срок сборки, когда Timeout не задан (D-123): зависший
// вызов слота не держит сборку бесконечно.
→ const DefaultBuildTimeout = 10 * time.Minute

// BuildOptions — зависимости сборки: слоты перевода, размер пачки, срок и
// журнал сборки. Нулевое значение — сборка без перевода (passthrough),
// деградация без отказа.
→ type BuildOptions struct {

// cyrillicLangs — языки пакетов с кириллической письменностью.
→ var cyrillicLangs = map[string]bool{"be": true, "bg": true, "mk": true, "ru": true, "sr": true, "uk": true}

// translateSeed — единственный шаг перевода станка: переводит строку сида на
// язык пакета одним голосом (D-15.1). Живёт только в сборке пакета — конвейер
// живого хода его не вызывает (см. TestBuildHasTranslate).
// Строка, уже написанная на языке пакета, слоту не отдаётся. Слот недоступен
// или отказал — деградация без отказа: строка остаётся как есть, в журнал
// сборки идёт пометка.
→ func translateSeed(ctx context.Context, s, lang string, opts BuildOptions) string {

// translatePool переводит строки пула пачками (D-123): строки на языке пакета
// слоту не отдаются. Пачка уходит в слот пачки одним вызовом; слота пачки нет
// или он отказал — запасной путь по строке. Срок сборки проверяется между
// пачками и после последней.
→ func translatePool(ctx context.Context, text []string, lang string, opts BuildOptions) ([]string, error) {

// acceptTranslation принимает ответ слота пачки: пустая строка — деградация
// без отказа, исходная строка остаётся.
→ func acceptTranslation(src, out string, opts BuildOptions) string {

// inLanguage сообщает, что строка уже на языке пакета: буквы его письменности
// составляют не меньше половины всех букв строки. Такую строку слот не получает.
→ func inLanguage(s, lang string) bool {

// writtenIn — буква принадлежит письменности языка пакета.
→ func writtenIn(r rune, lang string) bool {

// buildLog пишет строку в журнал сборки; nil-журнал означает молчание.
→ func buildLog(w io.Writer, format string, args ...any) {

// Build переводит базовые пулы сида одним проходом одним голосом и кладёт
// результат в каталог версии вместе с манифестом, обновляя указатель current.
→ func Build(ctx context.Context, packDir, version string, pools []Pool, opts BuildOptions) error {
```

### internal/langpack/doc.go

```go
// Package langpack — языковой пакет — манифест, версии, откат и сборка (T-01-08).
→ package langpack
```

### internal/langpack/load.go

```go
// Pack — загруженный языковой пакет.
→ type Pack struct {

// Open загружает манифест пакета из каталога dir и проверяет наличие файлов,
// суммы и версию (T-01-08, шаг 2). Расхождение — *BrokenFilesError.
→ func Open(dir string) (*Pack, error) {

// Listing — строка списка пакетов: пакет, версия и флаг текущей.
→ type Listing struct {

// List сканирует каталог пакетов и возвращает пакеты с версиями (шаг 5).
→ func List(packsDir string) ([]Listing, error) {

// DefaultLang — язык пакета поставки, когда язык мира не задан (D-102).
→ const DefaultLang = "ru"

// Dir — каталог языкового пакета по языку мира (D-102): пустой язык отдаёт
// пакет поставки. Корень (каталог с go.mod) задаёт вызывающий; пустой корень —
// пакет считается от рабочего каталога, как было до D-102.
→ func Dir(root, lang string) string {
```

### internal/langpack/manifest.go

```go
// Lemmatizer — часть пакета «лемматизатор» (D-11), зафиксированная в манифесте.
→ type Lemmatizer struct {

	// Binary — путь бинарника резидента; относительный считается от каталога пакета.
→ 	Binary string `json:"binary,omitempty"`

	// Dict — путь словаря резидента (D-121): сборка версии не теряет его.
→ 	Dict string `json:"dict,omitempty"`

// Manifest — манифест языкового пакета (T-01-08, шаг 1).
→ type Manifest struct {

// BrokenFilesError — расхождение пакета: перечень битых файлов (шаг 2).
→ type BrokenFilesError struct {

// LoadManifest читает манифест из path.
→ func LoadManifest(path string) (*Manifest, error) {

// verifyFiles сверяет наличие и суммы файлов манифеста относительно baseDir.
// Расхождение — *BrokenFilesError с перечнем битых файлов.
→ func (m *Manifest) verifyFiles(baseDir string) error {

// writeManifest пишет манифест в path машинным JSON (2 пробела, хвостовой
// перевод строки) — один формат у сборки версии и пересчёта пинов.
→ func writeManifest(path string, m *Manifest) error {
```

### internal/langpack/pin.go

```go
// Pin пересчитывает sha256-пины файлов манифеста пакета (D-124): суммы
// считаются через Manifest и JSON-библиотеку, не по тексту файла.
// names пуст — все файлы манифеста; check — только сверка без записи.
// Возвращает имена, чьи пины обновлены (в режиме check — не совпали).
→ func Pin(packDir string, names []string, check bool) ([]string, error) {
```

### internal/langpack/versions.go

```go
// currentFileName — имя текстового файла-указателя текущей версии.
→ const currentFileName = "current"

// validateVersion — версия вида MAJOR.MINOR.PATCH (шаг 2, проверка версии).
→ func validateVersion(v string) error {

// compareVersion — -1, 0, 1 по MAJOR.MINOR.PATCH.
→ func compareVersion(a, b string) int {

// currentVersion читает указатель current — текстовый файл с именем версии.
→ func currentVersion(packDir string) (string, error) {

// writeCurrent записывает указатель current. Обычный файл, не симлинк (шаг 5).
→ func writeCurrent(packDir, version string) error {

// listVersions возвращает имена версий каталога versions/ по возрастанию.
→ func listVersions(packDir string) []string {

// Rollback переключает указатель current на предыдущую версию и проверяет её
// суммы (шаг 3). Возвращает новую текущую версию.
→ func Rollback(packDir string) (string, error) {
```

## История коммитов (14)

- T-37-18 Словарь выбытия сцены в языковой пакет (хвост T-37-03, D-193)
- T-31-01 Языковой пакет: build/rollback, поля манифеста, батчинг, pin, cwd, тест-сторож
- T-30-05 Языковой пакет из конфигурации во всех шести местах
- T-30-06 Манифест пакета — одно чтение через langpack
- T-22-10 Волна cast/scan: словоформы, семьи имён, полные имена
- feat(pack): внешний файл промптов packs/ru/prompts.json
- T-19-07 Перевод: слот сборки языка
- T-15-03 Центроиды смыслов: слой эмбеддингов
- T-15-01 senses.json и триггерный матчер
- T-18-02 Детектор сарказма
- IMP-9 Словари разбора: покрытие золотых якорей, синоним-группа violence, словарь частей тела
- T-14-01 Словари по ключам v1 и гейт лемм
- T-01-08 Языковой пакет: манифест, версии, откат, сборка
- T-01-02: package layout, import direction, ARCHITECTURE.md contracts (F-12.1, F-12.6)
