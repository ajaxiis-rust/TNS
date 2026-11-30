package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"tns65/internal/journal"
)

// Writer — идентичность писателя по карте (T-01-07, шаг 1).
type Writer string

const (
	WriterCore     Writer = "core"
	WriterForge    Writer = "forge"
	WriterSediment Writer = "sediment"
)

// DB — идентичность базы в карте писателей.
type DB string

const (
	DBLiterary DB = "literary"
	DBWorld    DB = "world"
)

// ErrForeignWriter — запись в таблицу не тем писателем (или таблица вне карты).
var ErrForeignWriter = errors.New("db: foreign writer")

// ForeignWriterError — конкретное нарушение карты писателей.
type ForeignWriterError struct {
	DB     DB
	Table  string
	Writer Writer
}

func (e *ForeignWriterError) Error() string {
	return fmt.Sprintf("db: writer %q cannot write table %q of db %s", e.Writer, e.Table, e.DB)
}

func (e *ForeignWriterError) Is(target error) bool {
	return target == ErrForeignWriter
}

// writerKey — таблица одной базы.
type writerKey struct {
	db    DB
	table string
}

// writerMap — «таблица → допустимый писатель» по двум базам (T-01-07, шаг 2).
// schema_migrations сюда не входит: её пишет только мигратор (инфраструктура),
// доменным писателям она не принадлежит. base.db сюда не входит: полка языков
// поставляется готовой и в игре только читается (писателя у неё нет).
var writerMap = map[writerKey]Writer{
	// literary.db.
	{DBLiterary, "book"}:                   WriterForge,
	{DBLiterary, "book_chunk"}:             WriterForge,
	{DBLiterary, "book_character"}:         WriterForge,
	{DBLiterary, "book_character_mention"}: WriterForge,
	{DBLiterary, "book_character_role"}:    WriterForge,
	{DBLiterary, "book_chunk_tag"}:         WriterForge,
	{DBLiterary, "book_place"}:             WriterForge,
	{DBLiterary, "book_scene"}:             WriterForge,
	{DBLiterary, "book_style"}:             WriterForge,
	{DBLiterary, "dict_staging"}:           WriterForge,
	{DBLiterary, "bank_pool"}:              WriterForge,
	{DBLiterary, "lit_template"}:           WriterForge,
	{DBLiterary, "horoscope_issue"}:        WriterForge,
	{DBLiterary, "pool_names"}:             WriterForge,
	{DBLiterary, "forge_log"}:              WriterForge,
	{DBLiterary, "artifact"}:               WriterForge,
	{DBLiterary, "vectors"}:                WriterForge,
	{DBLiterary, "sediment_scene"}:         WriterSediment,

	// world db: places, paths, world_meta — forge; остальное — core (D-09.7).
	{DBWorld, "places"}:           WriterForge,
	{DBWorld, "paths"}:            WriterForge,
	{DBWorld, "world_meta"}:       WriterForge,
	{DBWorld, "vectors"}:          WriterCore,
	{DBWorld, "turns"}:            WriterCore,
	{DBWorld, "scenes"}:           WriterCore,
	{DBWorld, "events"}:           WriterCore,
	{DBWorld, "family_usage"}:     WriterCore,
	{DBWorld, "sessions"}:         WriterCore,
	{DBWorld, "characters"}:       WriterCore,
	{DBWorld, "character_layers"}: WriterCore,
	{DBWorld, "character_state"}:  WriterCore,
	{DBWorld, "memory_topics"}:    WriterCore,
	{DBWorld, "token_bindings"}:   WriterCore,
	{DBWorld, "model_bindings"}:   WriterCore,
	{DBWorld, "player_atlas"}:     WriterCore,
	{DBWorld, "player_map"}:       WriterCore,
	{DBWorld, "economy"}:          WriterCore,
	{DBWorld, "social_graph"}:     WriterCore,
	{DBWorld, "book_chapters"}:    WriterCore,
	{DBWorld, "book_claim"}:       WriterCore,
	{DBWorld, "book_text"}:        WriterCore,
	{DBWorld, "book_cuts"}:        WriterCore,
	{DBWorld, "book_peaks"}:       WriterCore,
	{DBWorld, "collisions"}:       WriterCore,
	{DBWorld, "deferred_events"}:  WriterCore,
	{DBWorld, "rings"}:            WriterCore,
	{DBWorld, "corridors"}:        WriterCore,
	{DBWorld, "workshop_queue"}:   WriterCore,
	{DBWorld, "wakeups"}:          WriterCore,
	{DBWorld, "deep_reads"}:       WriterCore,
	{DBWorld, "world_lexicon"}:    WriterCore,
	{DBWorld, "saw_state"}:        WriterCore,
	{DBWorld, "scene_arc"}:        WriterCore,
	{DBWorld, "scene_signals"}:    WriterCore,
}

// sharedWriterTables — таблицы с двумя допустимыми писателями: vectors
// литературной базы пишут разбор (forge) и оседание (sediment), каждая сторона
// только своими owner_table. Основной писатель таблицы остаётся в writerMap.
var sharedWriterTables = map[writerKey][]Writer{
	{DBLiterary, "vectors"}: {WriterForge, WriterSediment},
}

// writerForTable возвращает допустимого писателя таблицы table базы dbName.
func writerForTable(dbName DB, table string) (Writer, bool) {
	w, ok := writerMap[writerKey{db: dbName, table: table}]
	return w, ok
}

// writerAllowed сообщает, допущен ли писатель writer к таблице table.
func writerAllowed(dbName DB, table string, writer Writer) bool {
	if allowed, ok := writerForTable(dbName, table); ok && allowed == writer {
		return true
	}
	for _, w := range sharedWriterTables[writerKey{db: dbName, table: table}] {
		if w == writer {
			return true
		}
	}
	return false
}

// ExecContext выполняет запись в таблицу table с контекстом вызывающего: отмена
// контекста снимает запрос, даже если соединение держат файловая система или
// собрат-писатель (D-117). Запись проходит, только если писатель хэндла допущен
// к table по карте; иначе — ErrForeignWriter и событие db.foreign_writer.
func (h *Handle) ExecContext(ctx context.Context, table, query string, args ...any) (sql.Result, error) {
	if err := h.check(table); err != nil {
		return nil, err
	}
	return h.db.ExecContext(ctx, query, args...)
}

// Exec выполняет запись в таблицу table без контекста вызывающего; точки вызова
// с ctx зовут ExecContext. Запись проходит, только если писатель хэндла допущен
// к table по карте; иначе — ErrForeignWriter и событие db.foreign_writer
// (шаги 3–4).
func (h *Handle) Exec(table, query string, args ...any) (sql.Result, error) {
	return h.ExecContext(context.Background(), table, query, args...)
}

func (h *Handle) check(table string) error {
	if !writerAllowed(h.dbName, table, h.writer) {
		h.logForeign(table)
		return &ForeignWriterError{DB: h.dbName, Table: table, Writer: h.writer}
	}
	return nil
}

func (h *Handle) logForeign(table string) {
	if h.logger == nil {
		return
	}
	_ = h.logger.Event("db", journal.EventDBForeignWriter,
		journal.Field{Key: "table", Value: table},
		journal.Field{Key: "writer", Value: string(h.writer)})
}

// BeginTx — транзакция записей от писателя writer с контекстом вызывающего:
// отмена контекста снимает транзакцию и все её записи (D-117). Каждая запись в
// fn сверяется с картой; ошибка любой записи откатывает всю транзакцию (шаг 3).
func (h *Handle) BeginTx(ctx context.Context, writer Writer, fn func(tx *Tx) error) error {
	if writer != h.writer {
		return &ForeignWriterError{DB: h.dbName, Table: "", Writer: writer}
	}
	t, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	tx := &Tx{tx: t, ctx: ctx, dbName: h.dbName, writer: writer, logger: h.logger}
	if err := fn(tx); err != nil {
		_ = t.Rollback()
		return err
	}
	return t.Commit()
}

// Tx — транзакция записей от писателя writer без контекста вызывающего; точки
// вызова с ctx зовут BeginTx.
func (h *Handle) Tx(writer Writer, fn func(tx *Tx) error) error {
	return h.BeginTx(context.Background(), writer, fn)
}

// Tx — транзакционная запись в одну базу.
type Tx struct {
	tx     *sql.Tx
	ctx    context.Context // контекст транзакции из BeginTx; nil — без отмены.
	dbName DB
	writer Writer
	logger *journal.Logger
}

// ExecContext выполняет запись в таблицу table внутри транзакции с заданным
// контекстом, сверяя с картой.
func (tx *Tx) ExecContext(ctx context.Context, table, query string, args ...any) (sql.Result, error) {
	if !writerAllowed(tx.dbName, table, tx.writer) {
		if tx.logger != nil {
			_ = tx.logger.Event("db", journal.EventDBForeignWriter,
				journal.Field{Key: "table", Value: table},
				journal.Field{Key: "writer", Value: string(tx.writer)})
		}
		return nil, &ForeignWriterError{DB: tx.dbName, Table: table, Writer: tx.writer}
	}
	return tx.tx.ExecContext(ctx, query, args...)
}

// Exec выполняет запись в таблицу table внутри транзакции, сверяя с картой.
// Контекст — из BeginTx: отмена транзакции снимает и запись.
func (tx *Tx) Exec(table, query string, args ...any) (sql.Result, error) {
	ctx := tx.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return tx.ExecContext(ctx, table, query, args...)
}
