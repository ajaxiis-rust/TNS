package birth

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/lemmarpc"
	"tns65/internal/library"
	"tns65/internal/models"
	"tns65/internal/structural"
	"tns65/internal/workshop"
)

// Коды выхода подкоманды world birth (шаги 1 и 5).
const (
	ExitInvalid   = 2 // невалидная анкета: перечень причин, файлов не создано.
	ExitDuplicate = 6 // слаг уже существует: существующий мир не тронут.
)

// ErrDuplicateSlug — повторное рождение с существующим слагом.
var ErrDuplicateSlug = errors.New("birth: мир с таким слагом уже существует")

// ExitError — отказ рождения с кодом выхода команды.
type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string { return e.Err.Error() }

func (e *ExitError) Unwrap() error { return e.Err }

// Config — параметры рождения мира.
type Config struct {
	WorldsRoot           string          // корень каталога миров; пусто — db.WorldsRoot.
	PacksRoot            string          // корень каталога пакетов; пусто — "packs".
	Logger               *journal.Logger // журнал станка; может быть nil.
	FailStep             string          // тестовый крючок: имя шага, на котором упасть.
	ProseCalls           *int            // тестовый счётчик вызовов слота прозы (гвардия B-04.1).
	PackCalls            *int            // тестовый счётчик вызовов генерации пачки (T-02-09).
	Isekai               bool            // переигровка в том же мире (T-02-12).
	BaseDBPath           string          // путь к замороженной базе языка; пусто — BaseRoot/base.<lang>.db.
	BaseRoot             string          // каталог поставки баз языков; пусто — db.BaseRoot.
	LibraryDir           string          // каталог полки книг; пусто — <WorldsRoot>/library.
	Embed                models.Embedder // эмбеддер векторов смысла; nil — клиент :5002.
	EmbedURL             string          // адрес эмбеддера для клиента по умолчанию; пусто — 127.0.0.1:5002.
	MatchThreshold       float64         // порог косинусной близости якоря; 0 — 0.5.
	SeedRoot             string          // каталог поставки сида; пусто — SeedRoot.
	GazetteerPath        string          // путь к газетиру (SeedRoot/gazetteer.jsonl); пусто — от SeedRoot.
	GeoRadiusDays        float64         // радиус стартового региона в днях пути; 0 — 3.
	DayNormKm            float64         // норма дня пути в км; 0 — 25 (T-06-02).
	MaxDescriptionTokens int             // потолок описания мира в токенах; 0 — textlimit.DefaultLimit (IMP-7).
	Scout                DeepScout       // фоновая разведка при рождении; nil — выключена (B-14.4). Включается флагом paganel.scout_enabled (D-009).
	Lemmatizer           Lemmatizer      // лемматизатор синопсиса; nil — лемм нет, якорь по косинусу (шаг 2).
}

// Lemmatizer — контракт лемматизации синопсиса (шаг 2): тот же, что у резки
// реплики (turn.Lemmatizer). nil или ошибка — рождения без лемм-сигнала.
type Lemmatizer interface {
	Lemmatize(text string) ([]lemmarpc.Token, error)
}

// DefaultConfig — общий конструктор конфигурации рождения для CLI и webapi:
// каталоги поставки, журнал станка и лемматизатор синопсиса по умолчанию.
// lemmatizer — лемматизатор языкового пакета (webapi.DefaultPackLemmatizer);
// nil — лемм нет, якорь по косинусу.
func DefaultConfig(logger *journal.Logger, lemmatizer Lemmatizer) Config {
	return Config{
		PacksRoot:  DefaultPacksRoot,
		SeedRoot:   SeedRoot,
		Logger:     logger,
		Lemmatizer: lemmatizer,
	}
}

// Result — созданный мир.
type Result struct {
	Slug       string
	Dir        string
	WorldDB    string          // оперативная база <slug>.db.
	LiteraryDB string          // общая литературная база инстанса world_db/literary.db (МК-6).
	ScoutDone  <-chan struct{} // закрывается по завершении фоновой разведки; nil — разведки нет.
}

// Состояния рождения (шаг 4): creating → ready или откат.
const (
	stateCreating = "creating"
	stateReady    = "ready"
)

const stateFileName = "state"

// registryKey — ключ world_meta с отпечатком канонического реестра семей
// (T-10-13, шаг 3): мир фиксирует, на каком наборе 14 он рождён.
const registryKey = "family_registry_sha256"

// Ключи штампа рождения часов мира (T-03-12, T-25-08): мировая минута начала
// мира и реальный момент рождения — якорь часов 1:1. Без штампа пауза и день
// книги жили бы разными шкалами (D-053, D-055).
const (
	worldStartMinKey  = "world_start_min"
	worldStartedAtKey = "world_started_at"
)

// defaultEmbedURL — адрес эмбеддера векторов смысла :5002 (T-02-07, «Создаётся»
// models/embed.go); подменяется полем Config.Embed в тестах.
const defaultEmbedURL = "http://127.0.0.1:5002"

// DefaultPacksRoot — каталог языковых пакетов рядом с бинарниками движка.
const DefaultPacksRoot = "packs"

// SeedRoot — каталог поставки сида (seed/) рядом с бинарниками движка, как
// db.BaseRoot для баз языков: газетир и прочие сид-файлы живут здесь.
// Переменная параметризует корень, чтобы тесты работали в t.TempDir().
var SeedRoot = "seed"

// Birth рождает мир по анкете (B-03.1): каталог worlds/<slug>/ с оперативной
// базой и литературной, 16 ключей анкеты и якорь сценарной рамки в world_meta.
// Падение любого шага удаляет частично созданный каталог; повторная попытка
// начинается с чистого состояния.
func Birth(a *Ancketa, cfg Config) (*Result, error) {
	root := cfg.WorldsRoot
	if root == "" {
		root = db.WorldsRoot
	}
	packsRoot := cfg.PacksRoot
	if packsRoot == "" {
		packsRoot = DefaultPacksRoot
	}
	libraryDir := cfg.LibraryDir
	if libraryDir == "" {
		libraryDir = filepath.Join(root, "library")
	}

	// Шаг 1: валидация до создания каталога — единственная точка входа рождения
	// (T-02-09): без неё не стартует ни один шаг цепочки — ни базы, ни пачка, ни
	// якорь.
	if err := Validate(a); err != nil {
		return nil, &ExitError{Code: ExitInvalid, Err: withSynopsisHint(a, err)}
	}

	// Описание мира ограничено по токенам (IMP-7): отказ с полем description до
	// создания каталога — форма подсвечивает поле и показывает подсказку.
	if fe := validateDescriptionForConfig(a, cfg); fe != nil {
		return nil, &ExitError{Code: ExitInvalid, Err: &ValidationError{Fields: []FieldError{*fe}}}
	}

	// Переигровка isekai (T-02-12): мир уже существует — каталог и обе базы не
	// пересоздаются, открываются новая сессия и книга в том же мире.
	if cfg.Isekai {
		return replayBirth(a, root, cfg)
	}

	dir := filepath.Join(root, "worlds", a.Slug)

	// Шаг 5: слаг уже существует — отказ кодом 6; существующий мир не трогаем.
	// Готовый мир определяется наличием оперативной базы <slug>.db, а не только
	// метки ready: потерянный файл state не должен стирать базу (D-010).
	if _, err := os.Stat(dir); err == nil {
		if worldReady(dir, a.Slug) {
			return nil, &ExitError{Code: ExitDuplicate, Err: fmt.Errorf("%w: %q", ErrDuplicateSlug, a.Slug)}
		}
		// Удаляем только остаток прерванного рождения с явной меткой creating;
		// каталог без метки — чужое состояние, его не трогаем (D-010).
		if st, _ := readState(dir); st != stateCreating {
			return nil, &ExitError{Code: ExitDuplicate, Err: fmt.Errorf("%w: %q", ErrDuplicateSlug, a.Slug)}
		}
		if err := os.RemoveAll(dir); err != nil {
			return nil, fmt.Errorf("birth: убрать остаток каталога %s: %w", dir, err)
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("birth: проверить каталог мира: %w", err)
	}

	// Язык анкеты — по установленным базам (TUN-2, T-10-03): отказ кодом 2 с
	// перечнем полей до создания каталога мира, тот же контракт, что у Validate.
	if fe := validateLangForConfig(a, cfg); fe != nil {
		return nil, &ExitError{Code: ExitInvalid, Err: &ValidationError{Fields: []FieldError{*fe}}}
	}

	// Книга-источник фанфика резолвится по id полки до создания каталога (P11
	// §5.5): id не найден — отказ кодом 2 с полем source_book.
	sourceBook, fe := resolveSourceBook(a, libraryDir)
	if fe != nil {
		return nil, &ExitError{Code: ExitInvalid, Err: &ValidationError{Fields: []FieldError{*fe}}}
	}

	// Шаг 2: каталог мира и метка состояния creating.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("birth: создать каталог мира: %w", err)
	}
	if err := writeState(dir, stateCreating); err != nil {
		_ = os.RemoveAll(dir)
		return nil, fmt.Errorf("birth: метка состояния: %w", err)
	}

	baseDBPath := cfg.BaseDBPath
	if baseDBPath == "" {
		// Базы языка — по одной на язык (base.<lang>.db) в каталоге поставки
		// db.BaseRoot рядом с бинарниками движка (D-01, D-03, T-10-02): мир
		// рождается на языке анкеты, якорь читает векторы базы этого языка.
		// Каталог world_db/ базами поставки не занимается.
		baseDBPath = filepath.Join(cfg.baseRoot(), "base."+a.Lang+".db")
	}
	embedder := cfg.Embed
	if embedder == nil {
		embedURL := cfg.EmbedURL
		if embedURL == "" {
			embedURL = defaultEmbedURL
		}
		c, err := models.NewClient(embedURL, cfg.Logger)
		if err != nil {
			return nil, err
		}
		embedder = c
	}

	seedRoot := cfg.SeedRoot
	if seedRoot == "" {
		seedRoot = SeedRoot
	}
	gazetteerPath := cfg.GazetteerPath
	if gazetteerPath == "" {
		gazetteerPath = filepath.Join(seedRoot, "gazetteer.jsonl")
	}
	geoRadiusDays := cfg.GeoRadiusDays
	if geoRadiusDays <= 0 {
		geoRadiusDays = defaultGeoRadiusDays
	}
	dayNormKm := cfg.DayNormKm
	if dayNormKm <= 0 {
		dayNormKm = defaultDayNormKm
	}

	b := &builder{
		a:              a,
		dir:            dir,
		worldDB:        filepath.Join(dir, a.Slug+".db"),
		literaryDB:     filepath.Join(root, "literary.db"),
		logger:         cfg.Logger,
		packCalls:      cfg.PackCalls,
		packsRoot:      packsRoot,
		baseRoot:       cfg.baseRoot(),
		baseDBPath:     baseDBPath,
		sourceBook:     sourceBook,
		embedder:       embedder,
		matchThreshold: cfg.MatchThreshold,
		gazetteerPath:  gazetteerPath,
		geoRadiusDays:  geoRadiusDays,
		dayNormKm:      dayNormKm,
		lemmatizer:     cfg.Lemmatizer,
	}

	if err := b.run(cfg); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}

	// Глубокая разведка — фоновая задача после готовности мира (DEC-4, B-14.4):
	// рождение не ждёт внешних вызовов и от их отказа не валится (B-14.3).
	var scoutDone <-chan struct{}
	if cfg.Scout != nil {
		done := make(chan struct{})
		scoutDone = done
		topics := deepScoutTopics(a)
		go func() {
			defer close(done)
			runDeepScout(b.worldDB, cfg.Logger, cfg.Scout, topics)
		}()
	}

	return &Result{
		Slug:       a.Slug,
		Dir:        dir,
		WorldDB:    b.worldDB,
		LiteraryDB: b.literaryDB,
		ScoutDone:  scoutDone,
	}, nil
}

// builder — состояние одного рождения.
type builder struct {
	a              *Ancketa
	dir            string
	worldDB        string
	literaryDB     string
	logger         *journal.Logger
	packCalls      *int
	packsRoot      string
	baseRoot       string
	baseDBPath     string
	sourceBook     library.Book
	embedder       models.Embedder
	matchThreshold float64
	gazetteerPath  string
	geoRadiusDays  float64
	dayNormKm      float64
	lemmatizer     Lemmatizer
}

type birthStep struct {
	name string
	fn   func(b *builder) error
}

// steps — цепочка рождения. География (T-02-16) идёт после якоря, до готовности:
// падение любого шага откатывает рождение (T-02-03, шаг 4).
func (b *builder) steps() []birthStep {
	return []birthStep{
		{name: "world_db", fn: (*builder).createWorldDB},
		{name: "literary_db", fn: (*builder).ensureSharedLiteraryDB},
		{name: "world_meta", fn: (*builder).writeWorldMeta},
		{name: "pack", fn: (*builder).pack},
		{name: "orders", fn: (*builder).enqueueOrders},
		{name: "seed", fn: (*builder).seedLiteraryBase},
		{name: "anchor", fn: (*builder).anchor},
		{name: "anchor_material", fn: (*builder).materializeAnchor},
		{name: "geo", fn: (*builder).geoSeed},
		{name: "ready", fn: (*builder).markReady},
	}
}

func (b *builder) run(cfg Config) error {
	for _, s := range b.steps() {
		if cfg.FailStep == s.name {
			return fmt.Errorf("birth: шаг %q упал (инъекция теста)", s.name)
		}
		if err := s.fn(b); err != nil {
			return fmt.Errorf("birth: шаг %q: %w", s.name, err)
		}
	}
	// Гвардия B-04.1: рождение не создаёт готовой прозы и не зовёт слот прозы.
	return checkNoProseAtBirth(b.worldDB, cfg.ProseCalls)
}

// createWorldDB — оперативная база <slug>.db по схеме world + shared vectors.
func (b *builder) createWorldDB() error {
	return createDB(b.worldDB, "world", "shared")
}

// ensureSharedLiteraryDB — общая литературная база инстанса world_db/literary.db
// (МК-6): книги, герои, банк и пул имён видны всем мирам, папка мира держит
// только оперативную <slug>.db. База создаётся и мигрирует идемпотентно:
// повторное рождение того же или другого мира лишь доводит схему до текущей.
func (b *builder) ensureSharedLiteraryDB() error {
	return createDB(b.literaryDB, "literary", "shared")
}

// createDB ставит схему мигратором и закрывает служебный хэндл записи.
func createDB(path string, dirs ...string) error {
	raw, err := db.OpenWriter(path)
	if err != nil {
		return err
	}
	defer raw.Close()
	if err := db.Migrate(raw, dirs...); err != nil {
		return err
	}
	return nil
}

// writeWorldMeta — 16 ключей анкеты в world_meta хэндлом forge (B-03.5, карта
// писателей T-01-07). После рождения world_meta пишет только forge: запись из
// интерфейса (писатель core) отклоняется картой писателей (D-07, B-03.8).
func (b *builder) writeWorldMeta() error {
	h, err := db.OpenWriterAs(b.worldDB, db.DBWorld, db.WriterForge, b.logger)
	if err != nil {
		return err
	}
	defer h.Close()

	values, err := ancketaValues(b.a)
	if err != nil {
		return err
	}
	for _, k := range Fields {
		if _, err := h.Exec("world_meta",
			`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, k, values[k]); err != nil {
			return err
		}
	}
	// Отпечаток реестра семей (T-10-13, шаг 3) — тем же хэндлом forge, что и
	// прочие ключи world_meta при рождении. Реестр не найден — ключ не пишется
	// (рождение мира от отпечатка не зависит).
	if sum := registrySHA256(b.baseRoot); sum != "" {
		if _, err := h.Exec("world_meta",
			`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, registryKey, sum); err != nil {
			return err
		}
	}
	// Штамп рождения часов мира: мировая минута начала — ноль, реальный момент
	// рождения — якорь темпа 1:1 (T-03-12). День мира и день главы считаются от
	// него одной формулой (book.DayOfWorld).
	born := time.Now().UTC().Format(time.RFC3339)
	for _, kv := range [][2]string{{worldStartMinKey, "0"}, {worldStartedAtKey, born}} {
		if _, err := h.Exec("world_meta",
			`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, kv[0], kv[1]); err != nil {
			return err
		}
	}
	// Привязка фанфика (P11 §5.5): книга полки регистрируется в общем реестре
	// literary.db инстанса, а в world_meta пишутся source_book_id и source_book_name.
	return b.writeSourceBookBinding(h)
}

// writeSourceBookBinding пишет привязку книги-источника фанфика тем же хэндлом
// forge, что и остальные ключи world_meta. Без книги-источника (жанр не фанфик)
// ничего не делает.
func (b *builder) writeSourceBookBinding(world *db.Handle) error {
	if b.sourceBook.ID == "" {
		return nil
	}
	lit, err := db.OpenWriterAs(b.literaryDB, db.DBLiterary, db.WriterForge, b.logger)
	if err != nil {
		return err
	}
	defer lit.Close()

	// Общий реестр инстанса (МК-6): книга-источник вставляется по shelf_id без
	// дублей, второй мир-фанфик той же книги переиспользует строку реестра.
	id, err := ensureShelfBook(lit, b.sourceBook, b.a.Lang)
	if err != nil {
		return err
	}
	if _, err := world.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, "source_book_id", strconv.FormatInt(id, 10)); err != nil {
		return err
	}
	_, err = world.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES (?, ?)`, "source_book_name", b.sourceBook.Name)
	return err
}

// ensureShelfBook — строка общего реестра книг по shelf_id: строки нет —
// вставляется, есть — имя обновляется, id сохраняется (upsert без дублей).
func ensureShelfBook(lit *db.Handle, book library.Book, lang string) (int64, error) {
	var id int64
	err := lit.QueryRow(`SELECT id FROM book WHERE shelf_id = ? ORDER BY id LIMIT 1`, book.ID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return workshop.InsertBook(lit, workshop.Book{
			ShelfID: book.ID,
			Name:    book.Name,
			Lang:    lang,
			Status:  library.StatusReady,
		})
	}
	if err != nil {
		return 0, err
	}
	if _, err := lit.Exec("book", `UPDATE book SET name = ? WHERE id = ?`, book.Name, id); err != nil {
		return 0, err
	}
	return id, nil
}

// resolveSourceBook резолвит книгу-источник фанфика по id полки (P11 §5.5).
// Пустое значение — книги нет, не ошибка; id не найден в манифесте полки —
// ошибка поля source_book. Возвращает запись полки для привязки при рождении.
func resolveSourceBook(a *Ancketa, libraryDir string) (library.Book, *FieldError) {
	if a.SourceBook == "" {
		return library.Book{}, nil
	}
	books, err := library.Load(libraryDir)
	if err != nil {
		return library.Book{}, &FieldError{Field: "source_book", Reason: "полка книг недоступна: " + err.Error()}
	}
	for _, bk := range books {
		if bk.ID == a.SourceBook {
			return bk, nil
		}
	}
	return library.Book{}, &FieldError{Field: "source_book", Reason: "книга полки не найдена: " + a.SourceBook}
}

// registrySHA256 — отпечаток канонического реестра семей, который лежит в
// каталоге поставки db.BaseRoot рядом с базами языков (D-012). Ошибка загрузки —
// пустая строка: ключ не пишется, рождение не падает.
func registrySHA256(baseRoot string) string {
	fams, err := structural.LoadFamilies(filepath.Join(baseRoot, "archetypes.json"))
	if err != nil {
		return ""
	}
	return structural.RegistrySHA256(fams)
}

// pack — пачка из 96 карточек (T-02-04): 16 психотипов × 6 сословий в characters
// оперативной базы хэндлом core (карта писателей T-01-07). Падение здесь
// откатывает рождение (шаг 4).
func (b *builder) pack() error {
	if b.packCalls != nil {
		*b.packCalls++
	}
	cards, err := Pack(b.a)
	if err != nil {
		return err
	}

	h, err := db.OpenWriterAs(b.worldDB, db.DBWorld, db.WriterCore, b.logger)
	if err != nil {
		return err
	}
	defer h.Close()

	// Имя NPC — не часть пачки (B-05.3): поле characters.name пусто, имя
	// назначается в живом ходе.
	return h.Tx(db.WriterCore, func(tx *db.Tx) error {
		for _, c := range cards {
			raw, err := json.Marshal(c)
			if err != nil {
				return err
			}
			if _, err := tx.Exec("characters",
				`INSERT INTO characters (name, psychotype, estate, card_json) VALUES (?, ?, ?, ?)`,
				"", c.Psychotype, c.Estate, string(raw)); err != nil {
				return err
			}
		}
		return nil
	})
}

// markReady — финальное состояние ready (шаг 4).
func (b *builder) markReady() error {
	return writeState(b.dir, stateReady)
}

// enqueueOrders — постановка двух заказов мастерской при рождении (T-02-11,
// шаг 2): analysis и forge_plan хэндлом core. Заказы живут со статусом queued:
// исполняет их воркер планировщика через ExecuteBirthOrders (T-22-14), при
// рождении слот не вызывается.
func (b *builder) enqueueOrders() error {
	h, err := db.OpenWriterAs(b.worldDB, db.DBWorld, db.WriterCore, b.logger)
	if err != nil {
		return err
	}
	defer h.Close()
	return workshop.EnqueueBirthOrders(h)
}

// checkNoProseAtBirth — гвардия B-04.1: при рождении не создаётся ни одной
// готовой сцены, реплики или главы живого хода. Три таблицы оперативной базы
// пусты, а слот прозы цепочкой рождения не вызывался (счётчик 0).
func checkNoProseAtBirth(worldDB string, proseCalls *int) error {
	if proseCalls != nil && *proseCalls != 0 {
		return fmt.Errorf("birth: вызовов слота прозы %d, ожидалось 0", *proseCalls)
	}
	d, err := db.OpenReader(worldDB)
	if err != nil {
		return fmt.Errorf("birth: открыть базу для гвардии прозы: %w", err)
	}
	defer d.Close()
	for _, table := range []string{"scenes", "turns", "book_text"} {
		var n int
		if err := d.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
			return fmt.Errorf("birth: проверить %s: %w", table, err)
		}
		if n != 0 {
			return fmt.Errorf("birth: %s непуста: %d строк", table, n)
		}
	}
	return nil
}

// ancketaValues — пары «ключ — JSON-значение» для 16 полей анкеты в порядке Fields.
func ancketaValues(a *Ancketa) (map[string]string, error) {
	raw, err := json.Marshal(a)
	if err != nil {
		return nil, fmt.Errorf("birth: маршалинг анкеты: %w", err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("birth: разбор анкеты: %w", err)
	}
	out := make(map[string]string, len(Fields))
	for _, k := range Fields {
		v, ok := m[k]
		if !ok {
			// Необязательные поля помечены omitempty: при пустом значении их
			// нет в JSON — в world_meta пишем пустую строку.
			if contains(optionalFields, k) {
				out[k] = ""
				continue
			}
			return nil, fmt.Errorf("birth: ключ %q отсутствует в анкете", k)
		}
		out[k] = string(v)
	}
	return out, nil
}

func writeState(dir, state string) error {
	return os.WriteFile(filepath.Join(dir, stateFileName), []byte(state+"\n"), 0o644)
}

func readState(dir string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(dir, stateFileName))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

// worldReady сообщает, что каталог мира готов: метка ready или оперативная база
// <slug>.db на месте (D-010). Потеря state не делает готовый мир остатком.
func worldReady(dir, slug string) bool {
	if st, err := readState(dir); err == nil && st == stateReady {
		return true
	}
	_, err := os.Stat(filepath.Join(dir, slug+".db"))
	return err == nil
}

// withSynopsisHint добавляет к отказу подсказку «заполните синопсис», когда
// синопсис пуст (T-02-09): пользователь должен понять, как исправить анкету, а
// не только что поле пусто.
func withSynopsisHint(a *Ancketa, err error) error {
	if strings.TrimSpace(a.Synopsis) == "" {
		return fmt.Errorf("%w — заполните синопсис", err)
	}
	return err
}
