// Package turn — конвейер реплики живого хода: из реплики игрока рождается ответ
// мира, ход доставляется всегда (T-03-01, LT-01, LT-15).
package turn

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"tns65/internal/bank"
	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/models"
	"tns65/internal/namepool"
	"tns65/internal/psychotype"
)

// TurnInput — вход хода (T-03-01, шаг 1): реплика игрока с идентификатором сессии
// и моментом приёма.
type TurnInput struct {
	SessionID  int64
	PlayerText string
	At         time.Time
}

// CorridorMove — событие перемещения героя между местами для записи коридора
// Паганелем (D-204): концы пути, дни дороги, заявленный срок и минута старта.
type CorridorMove struct {
	FromPlaceID  int64
	ToPlaceID    int64
	Days         float64
	PromisedDays float64
	StartMin     int64
}

// CorridorRecordFunc записывает коридор движения хэндлом мира; подключается
// ядром к paganel.RecordCorridor, nil — запись не выполняется.
type CorridorRecordFunc func(h *db.Handle, move CorridorMove) error

// RouteScout — прицельная разведка пути при движении к краю известного (D-204):
// механическая проверка края и вызов Fetch по теме пути. nil — разведка выключена.
type RouteScout interface {
	FetchTowardEdge(ctx context.Context, h *db.Handle, fromPlaceID, toPlaceID int64) (string, error)
}

// MarkPlacesKnownFunc помечает места подтверждённого хода известными игроку
// (D-205): место героя и места сцены днём хода.
type MarkPlacesKnownFunc func(h *db.Handle, heroPlaceID int64, scenePlaceIDs []int64, day int) error

// TurnOutput — результат хода (T-03-01, шаг 1): ответ игроку, путь, признак
// деградации и латентность.
type TurnOutput struct {
	ReplyText string
	Path      string
	Degraded  bool
	LatencyMS int64
}

// Pipeline — скелет конвейера реплики: упорядоченный реестр стадий и журнал.
// В оперативную базу мира пишет только коммит-стадия после подтверждения
// (T-03-05); до неё след хода — события журнала.
type Pipeline struct {
	Logger *journal.Logger // журнал станка; nil — события не пишутся.
	DB     *db.Handle      // писатель core оперативной базы мира; nil — коммит пропускается.
	// BaseDBPath — путь базы языка base.<lang>.db для пула имён (TUN-5); пусто —
	// шаг пула пропущен, имя карточки остаётся пустым.
	BaseDBPath string
	// Lang — язык мира для выбора имён из base.<lang>.db (TUN-5); пусто — пул
	// пропущен.
	Lang string
	// LitDB — общая литературная база инстанса (МК-6) для выбора композиции
	// (T-10-11): чтение bank_pool; nil — композиция не выбирается (деградация).
	LitDB *db.Handle
	// BankState — состояние Челнока мира (D-112, D-114, D-115): кэш узоров с
	// пределом, окно повторяемости и кэш тегов пула из зависимостей сервиса. nil —
	// общие на процесс значения пакета bank.
	BankState *bank.State
	// BankWriter — писатель счётчика выдач bank_pool (D-113): хэндл forge
	// литературной базы. nil — usage_count при выдаче не растёт.
	BankWriter *db.Handle
	// DriftDB — оперативная база мира для счётчиков дрейфа family_usage и
	// anchor_families (T-10-11); nil — дрейф не учитывается.
	DriftDB *db.Handle
	// Clock — часы паузы и возврата (T-03-13); сервер хода передаёт их в
	// returnStage. nil — системные часы.
	Clock ClockSource
	// World — часы мира (T-03-12): мировые минуты от штампа рождения мира.
	// nil — часов мира нет: пауза считает минуты Unix, день записи хода —
	// первый (D-053/D-055).
	World *WorldClock
	// PackDir — каталог языкового пакета мира (словари тегов сцены); пусто —
	// пакет поставки packs/<Lang> от корня движка (D-057).
	PackDir string
	// EngineRoot — корень движка с base/archetypes.json (выбор композиции);
	// пусто — корень поставки движка (D-057).
	EngineRoot string
	// LastActive — момент последней реплики игрока (проводка сервера хода
	// T-08-15); нулевое значение — отсутствия нет, мир не продвигается.
	LastActive time.Time
	// Weaver — слот Ткача для пути генерации прозы (T-03-08); nil — слот мёртв,
	// ход уходит на страховку.
	Weaver ProseSlot
	// Censor — фильтр цензуры ответа живого хода (T-37-02); nil — профиль
	// словаря пакета по рейтингу мира (world_meta.censorship).
	Censor Censor
	// Lemmatizer — лемматизатор резки реплики (T-03-02); nil — лемм нет, гипотеза
	// намерения не считается.
	Lemmatizer Lemmatizer
	// Embedder — эмбеддер векторов смысла реплики (T-20-02): резка векторизует
	// реплику, сегменты и ранние слова, подтверждение — векторный голос. nil —
	// резка без векторов.
	Embedder models.Embedder
	// ForgeDB — хэндл forge оперативной базы мира: подстройка психотипа пишет
	// матрицу в world_meta после коммита хода (T-22-15). nil — матрица не
	// пишется, профиль обновляется без неё.
	ForgeDB *db.Handle
	// RecordCorridor — запись коридора движения стадией timejump (D-204); nil —
	// коридоры не пишутся.
	RecordCorridor CorridorRecordFunc
	// MarkPlacesKnown — известность мест хода в player_map на коммите (D-205);
	// nil — карта игрока не пополняется.
	MarkPlacesKnown MarkPlacesKnownFunc
	// Scout — разведка пути при движении к краю известного (D-204); nil —
	// разведка выключена или маршрут не подключён.
	Scout RouteScout
	// OnChunk — получает чанки генерации Ткача по мере готовности (D-061):
	// ответ доставляется по ходу, а не после возврата конвейера. nil — чанки
	// копятся молча, поведение прежнее.
	OnChunk func(text string)
	// Providers — настройки провайдеров генерации: журнал вызовов слота и
	// заводская запаска (D-118). Нулевое значение — заводские значения models.
	Providers models.ProviderConfig
}

// Run прогоняет реплику по реестру стадий и возвращает результат. Каждая стадия
// отмечается событием turn.stage; после стадий коммит пишет строку в turns.
func (p *Pipeline) Run(ctx context.Context, in TurnInput) (TurnOutput, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	started := in.At
	if started.IsZero() {
		started = time.Now()
	}

	st := p.newTurnState(in, started)

	for _, stage := range p.stages() {
		p.logStage(stage.Name(), st)
		if err := stage.Run(ctx, st); err != nil {
			return TurnOutput{}, err
		}
	}

	return TurnOutput{
		ReplyText: st.Reply,
		Path:      st.Path,
		Degraded:  st.Degraded,
		LatencyMS: st.LatencyMS,
	}, nil
}

// newTurnState собирает состояние хода на входе: команда, труппа и весовая
// матрица психотипа из world_meta (T-22-02). Пул имён (TUN-5, МК-5): труппа
// подключается при полной проводке базы языка или при литературной базе мира —
// иначе труппа рождается без имени (деградация без отказа). Матрицу стадии,
// выбирающие вес и приоритет, пока не потребляют — живой ход идёт прежним путём.
func (p *Pipeline) newTurnState(in TurnInput, started time.Time) *TurnState {
	st := &TurnState{Input: in, StartedAt: started}
	st.Lemmatizer = p.Lemmatizer
	st.Embedder = p.Embedder
	st.PackDir = p.packDir()
	if p.World != nil {
		st.WorldMin = p.World.Now()
	}
	if cmd, ok := parseCommand(in.PlayerText); ok {
		st.Command = &cmd
	}
	st.Troupe = p.troupeFor()
	st.Psychotype = psychotype.Read(p.worldHandle())
	return st
}

// worldHandle — хэндл оперативной базы мира для чтения весовой матрицы: DB,
// затем DriftDB; nil — матрицы нет (веса по умолчанию).
func (p *Pipeline) worldHandle() *db.Handle {
	if p.DB != nil {
		return p.DB
	}
	return p.DriftDB
}

// logStage — событие turn.stage в журнал станка до прогона стадии (шаг 3).
func (p *Pipeline) logStage(name string, st *TurnState) {
	if p.Logger == nil {
		return
	}
	_ = p.Logger.Event("turn", journal.EventTurnStage,
		journal.Field{Key: "stage", Value: name},
		journal.Field{Key: "session_id", Value: strconv.FormatInt(st.Input.SessionID, 10)})
}

// troupeFor собирает труппу конвейера: пул имён базы языка (TUN-5), литературная
// база и культура мира (МК-5). Ни базы языка, ни литературной базы — nil
// (деградация без отказа).
func (p *Pipeline) troupeFor() *Troupe {
	if (p.BaseDBPath == "" || p.Lang == "") && p.LitDB == nil {
		return nil
	}
	world := p.DB
	if world == nil {
		world = p.DriftDB
	}
	culture, sourceBook := worldNaming(world)
	return NewTroupe(p.DB).WithNamePool(p.BaseDBPath, p.Lang).WithLiterary(p.LitDB).
		WithJournal(p.Logger).WithWorldCulture(culture, sourceBook)
}

// worldNaming определяет культуру мира и признак книги-источника по world_meta
// (МК-5): культура — страна из заголовка, описания и синопсиса; книга-источник —
// запись source_book_id. Хэндл не подключён — ("", false).
func worldNaming(world *db.Handle) (string, bool) {
	if world == nil {
		return "", false
	}
	culture := namepool.WorldCulture(metaText(world, "title"), metaText(world, "description"), metaText(world, "synopsis"))
	return culture, readSourceBookID(world) != 0
}

// metaText читает строку world_meta: значения хранятся JSON-строками (T-02-03),
// но ключи без кодирования отдаются как есть.
func metaText(h *db.Handle, key string) string {
	var raw string
	if err := h.QueryRow(`SELECT value FROM world_meta WHERE "key" = ?`, key).Scan(&raw); err != nil {
		return ""
	}
	var text string
	if err := json.Unmarshal([]byte(raw), &text); err != nil {
		return strings.TrimSpace(raw)
	}
	return text
}
