package workshop

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"

	"tns65/internal/cast"
	"tns65/internal/db"
	"tns65/internal/deepread"
	"tns65/internal/journal"
	"tns65/internal/lemmarpc"
	"tns65/internal/models"
	"tns65/internal/namepool"
	"tns65/internal/structural"
)

// ForgeBookStatusReady — статус выкованной книги в реестре (P11 §5.2).
const ForgeBookStatusReady = "ready"

// forgeBookLang — язык ковки книги: композиция, банк и векторы (P11 §5.6).
const forgeBookLang = "ru"

// forgeBookEmbedModel — имя эмбеддинг-модели векторов чанков книги (T-02-07).
const forgeBookEmbedModel = models.DefaultEmbedModel

// forgeBookOwnerTable — owner_table векторов чанков книги (P11 §5.6, шаг 4).
const forgeBookOwnerTable = "bank_pool"

// forgeBookOrigin — origin записи банка ковки книги (P11 §5.6, шаг 2): одна
// ковка — одна запись банка; повторный запуск по origin не дублирует.
func forgeBookOrigin(bookID int64, n int) string {
	return fmt.Sprintf("forge-book:%d:%d", bookID, n)
}

// ForgeBookResult — исход ковки одной книги.
type ForgeBookResult struct {
	BookID   int64
	Chunks   int
	Progress float64
}

// ForgeBookOptions — зависимости ковки книги: реестр семей композиции,
// репортёр прогресса по чанкам и признак разбора книги после цикла чанков.
type ForgeBookOptions struct {
	Families []structural.Family
	Progress func(done, total int)
	// Stage — текущая фаза ковки: «чанки» перед циклом кусков и «разбор книги»
	// перед разбором; внутри разбора фазы идут через deepread.RunInput.Stage.
	// Задача роя пишет их в карточку MCP.
	Stage func(name string)
	// Deepread — прогнать разбор книги после цикла чанков (T-14-13): разбор
	// пишет векторы в literary.db, таблица vectors приходит миграцией shared.
	Deepread bool
	// PackDir — каталог пака книги (профиль карты, словарь описаний и
	// лемматизатор); пусто — packs/ru от корня экземпляра.
	PackDir string
}

// RunForgeBook куёт одну книгу (P11 §5.6): разбор входа, регистрация книги в
// реестре, по чанку — ForgeComposition с origin forge-book:<book_id>:<n>,
// привязка book_id и вектор чанка в vectors (owner_table='bank_pool'), затем
// карта книги (P12 §5.9) и, по флагу, разбор. Прогресс репортится по мере
// чанков; повторный запуск по origin не дублирует ни записи банка, ни векторы.
func RunForgeBook(ctx context.Context, world, lit *db.Handle, inputPath string, opts ForgeBookOptions) (ForgeBookResult, error) {
	var res ForgeBookResult
	if ctx == nil {
		ctx = context.Background()
	}

	parsed, err := ParseBookInput(inputPath)
	if err != nil {
		return res, err
	}

	name := parsed.Meta.Title
	if name == "" {
		name = filepath.Base(inputPath)
	}
	bookID, err := ensureForgeBook(lit, name)
	if err != nil {
		return res, err
	}
	res.BookID = bookID
	res.Chunks = len(parsed.Chunks)

	report := func(done int) {
		if len(parsed.Chunks) == 0 {
			res.Progress = 1
		} else {
			res.Progress = float64(done) / float64(len(parsed.Chunks))
		}
		if opts.Progress != nil {
			opts.Progress(done, len(parsed.Chunks))
		}
	}
	if len(parsed.Chunks) == 0 {
		report(0)
		return res, nil
	}
	if opts.Stage != nil {
		opts.Stage("чанки")
	}

	for i, chunk := range parsed.Chunks {
		bankID, err := ForgeComposition(ctx, world, lit, ForgeMaterial{
			Origin: forgeBookOrigin(bookID, i),
			Kind:   "routine",
			Lang:   forgeBookLang,
			Text:   chunk.Text,
		}, opts.Families)
		if err != nil {
			return res, fmt.Errorf("workshop: ковка чанка %d: %w", i, err)
		}
		if err := attachBookToBank(lit, bankID, bookID); err != nil {
			return res, err
		}
		if err := writeBankVector(ctx, world, bankID, bookID, i, chunk.Text); err != nil {
			return res, err
		}
		report(i + 1)
	}
	// Карта книги собирается сразу за чанками и до разбора: герои, упоминания и
	// роли вырастают из тех же кусков, что получает разбор.
	if opts.Stage != nil {
		opts.Stage("карта книги")
	}
	if err := buildBookCast(lit, bookID, parsed.Chunks, opts); err != nil {
		return res, fmt.Errorf("workshop: карта книги %d: %w", bookID, err)
	}
	// Новая книга сразу пополняет общий пул имён героев (МК-5): мир без
	// книги-источника берёт из него имена лиц.
	if _, err := namepool.Fill(lit); err != nil {
		return res, fmt.Errorf("workshop: пул имён книги %d: %w", bookID, err)
	}
	if opts.Deepread {
		if opts.Stage != nil {
			opts.Stage("разбор книги")
		}
		runChunks := make([]deepread.RunChunk, len(parsed.Chunks))
		for i, chunk := range parsed.Chunks {
			runChunks[i] = deepread.RunChunk{Ord: i, Chapter: chunk.Chapter, Text: chunk.Text}
		}
		if _, err := deepread.RunPipeline(lit, world, deepread.RunInput{
			BookID:   bookID,
			Author:   parsed.Meta.Author,
			Chunks:   runChunks,
			Stage:    opts.Stage,
			Embedder: embedderForge(),
		}); err != nil {
			return res, fmt.Errorf("workshop: разбор книги %d: %w", bookID, err)
		}
		// Разбор — отдельная фаза после чанков: прогресс идёт тем же репортёром.
		if opts.Progress != nil {
			opts.Progress(len(parsed.Chunks)+1, len(parsed.Chunks)+1)
		}
	}
	return res, nil
}

// buildBookCast собирает карту книги (P12 §5.9, МК-2) и пишет её в
// литературную базу. Куски берутся из входа ковки с теми же номерами ord, что
// получит разбор, поэтому строки book_chunk у карты и разбора общие.
// Лемматизатор — резидент пака через deepread.OpenRun: второй процесс не
// поднимается, и при отказе резидента карта собирается по заглавным.
func buildBookCast(lit *db.Handle, bookID int64, chunks []Chunk, opts ForgeBookOptions) error {
	packDir := opts.PackDir
	if packDir == "" {
		root := editEngineRoot()
		if root == "" {
			return nil
		}
		packDir = filepath.Join(root, "packs", forgeBookLang)
	}

	castChunks := make([]cast.Chunk, len(chunks))
	for i, chunk := range chunks {
		castChunks[i] = cast.Chunk{Ord: int64(i), Chapter: chunk.Chapter, Text: chunk.Text}
	}
	// Версия словаря — та же, что у разбора книги: ключ пересчёта карты.
	dictVersion, err := deepread.DictVersion(packDir)
	if err != nil {
		dictVersion = ""
	}

	var lemmatizer cast.Lemmatizer
	run, err := deepread.OpenRun(packDir)
	switch {
	case err == nil:
		defer func() { _ = run.Close() }()
		lemmatizer = castLemmatizer{run: run}
	case !errors.Is(err, deepread.ErrNoResident):
		return fmt.Errorf("workshop: лемматизатор карты книги: %w", err)
	}

	_, err = cast.Build(lit, cast.BuildOptions{
		BookID:      bookID,
		Chunks:      castChunks,
		PackDir:     packDir,
		DictVersion: dictVersion,
		Lemmatizer:  lemmatizer,
		// Карта книги пишет события в тот же журнал станка, что и ковка.
		Logger: loggerOf(),
	})
	return err
}

// castLemmatizer переводит разбор прогона deepread в контракт cast.Lemmatizer:
// текст лемматизирует резидент OpenRun; теги OpenCorpora (Name/Surn) идут в скан
// вместе с частью речи, чтобы имена отличались от служебных слов.
type castLemmatizer struct{ run *deepread.Run }

func (l castLemmatizer) Lemmatize(text string) ([]lemmarpc.Token, error) {
	lemmas, err := l.run.Lemmatize(text)
	if err != nil {
		return nil, err
	}
	tokens := make([]lemmarpc.Token, len(lemmas))
	for i, lemma := range lemmas {
		tokens[i] = lemmarpc.Token{
			Form:   lemma.Form,
			Lemma:  lemma.Lemma,
			Pos:    lemma.POS,
			Tags:   lemma.Tags,
			Parses: lemma.Parses,
		}
	}
	return tokens, nil
}

// ensureForgeBook находит строку реестра книги по имени (не книгу игрока) или
// создаёт её со статусом ready; повторный запуск той же книги дубля не создаёт.
func ensureForgeBook(lit *db.Handle, name string) (int64, error) {
	var id int64
	err := lit.QueryRow(
		`SELECT id FROM book WHERE name = ? AND status != ? LIMIT 1`, name, BookStatusPlayer).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	return InsertBook(lit, Book{Name: name, Lang: forgeBookLang, Status: ForgeBookStatusReady})
}

// EnsureBook находит строку реестра книги по имени (не книгу игрока) или
// создаёт её status='ready': задача роя deepread адресует книгу по имени
// заголовка входа, когда в заказе нет book_id (T-14-13).
func EnsureBook(lit *db.Handle, name string) (int64, error) {
	return ensureForgeBook(lit, name)
}

// attachBookToBank привязывает выкованную запись банка к книге реестра (P11
// §5.6, шаг 3): ForgeComposition пишет запись без book_id, привязку ставит ковка.
func attachBookToBank(lit *db.Handle, bankID, bookID int64) error {
	_, err := lit.Exec("bank_pool",
		`UPDATE bank_pool SET book_id = ? WHERE id = ?`, bookID, bankID)
	return err
}

// writeBankVector пишет вектор чанка в vectors мира (owner_table='bank_pool',
// P11 §5.6, шаг 4). Эмбеддер не подключён — вектор пропускается (резка без
// векторов, как в ходе); повторная ковка по origin вектор не дублирует.
// Отказ слота и чужая размерность вектора книгу не валят (MD-06): чанк остаётся
// без вектора, событие embed.fail уходит в журнал ковки. Фатальны только ошибки
// самой базы (SELECT/INSERT).
func writeBankVector(ctx context.Context, world *db.Handle, bankID, bookID int64, ord int, text string) error {
	var n int
	if err := world.QueryRow(
		`SELECT COUNT(*) FROM vectors WHERE owner_table = ? AND owner_id = ?`,
		forgeBookOwnerTable, bankID).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}

	emb := embedderForge()
	if emb == nil {
		return nil
	}
	vec, err := emb.Embed(ctx, text)
	if err != nil {
		logEmbedSkip(bookID, ord, err)
		return nil
	}
	if len(vec) != models.EmbedDim {
		logEmbedSkip(bookID, ord, fmt.Errorf("workshop: вектор чанка книги dim=%d, want %d", len(vec), models.EmbedDim))
		return nil
	}

	_, err = world.Exec("vectors",
		`INSERT INTO vectors (owner_table, owner_id, model, dim, lang, source_text, vec, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		forgeBookOwnerTable, bankID, forgeBookEmbedModel, models.EmbedDim, forgeBookLang, text, horoscopeVecBlob(vec), nowUTC())
	return err
}

// logEmbedSkip пишет embed.fail в журнал ковки (книга, ord чанка, ошибка) и
// оставляет чанк без вектора: векторы чанков вспомогательные, как в ходе.
func logEmbedSkip(bookID int64, ord int, err error) {
	l := loggerOf()
	if l == nil {
		return
	}
	_ = l.Event("workshop", journal.EventEmbedFail,
		journal.Field{Key: "book_id", Value: strconv.FormatInt(bookID, 10)},
		journal.Field{Key: "ord", Value: strconv.Itoa(ord)},
		journal.Field{Key: "err", Value: err.Error()})
}
