package workshop

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"sync"
	"time"

	"tns65/internal/db"
	"tns65/internal/journal"
)

// orderFailedEvent — событие журнала станка о сбое заказа очереди (T-21-03):
// сбой одного заказа не останавливает прогон воркера.
const orderFailedEvent = "workshop.order_failed"

// Пороги простоя вида (D-095): заказ допускается, когда мир молчит не меньше
// min_idle вида. forge_plan — лёгкая подготовка, style — лёгкая проза, прочие
// виды — тяжёлые работы.
var kindMinIdle = map[Kind]time.Duration{
	KindForgePlan: 10 * time.Minute,
	KindStyle:     time.Hour,
}

// defaultMinIdle — порог простоя тяжёлых видов.
const defaultMinIdle = 3 * time.Hour

// minIdle возвращает порог простоя вида.
func minIdle(k Kind) time.Duration {
	if d, ok := kindMinIdle[k]; ok {
		return d
	}
	return defaultMinIdle
}

// pruneRetention — срок хранения закрытых строк очереди (D-096).
const pruneRetention = 7 * 24 * time.Hour

// Order — заказ очереди, выбранный планировщиком (T-05-01, шаг 5).
type Order struct {
	ID         int64
	Kind       Kind
	NotBefore  string
	Resumable  bool
	Payload    string
	Checkpoint string
	CreatedAt  string
}

// RequeueAllowed — гейт постановки незавершённого шага (шаг 6): работа с
// resumable=0 в очередь не ставится.
func (o *Order) RequeueAllowed() bool { return o.Resumable }

// Scheduler — планировщик мастерской (шаг 5): один воркер разбирает
// workshop_queue по сроку готовности (not_before) и (created_at, id), допускает
// работы по порогу простоя вида (min_idle) и исполняет их по одной (шаг 7).
// Жизненный цикл заказа (running → done/failed) пишет ядро (T-21-03):
// исполненный заказ в очередь не возвращается.
type Scheduler struct {
	db             *db.Handle
	timer          *PauseTimer
	slot           Slot
	logger         *journal.Logger
	sedimentRunner SedimentRunFunc

	mu      sync.Mutex
	runners map[Kind]OrderRunner
	deps    RunnerDeps
}

// NewScheduler создаёт планировщик мира: h — хэндл оперативной базы (чтение),
// clock — источник времени паузы, slot — единственный слот мастерской (:5001),
// logger — журнал станка (nil допустим).
func NewScheduler(h *db.Handle, clock PauseClock, slot Slot, logger *journal.Logger) *Scheduler {
	return &Scheduler{
		db:     h,
		timer:  NewPauseTimer(clock),
		slot:   slot,
		logger: logger,
	}
}

// SetSedimentRunner подменяет исполнение заказов sediment (T-05-16); nil —
// заказ sediment проходит через слот, как прочие заказы.
func (s *Scheduler) SetSedimentRunner(run SedimentRunFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sedimentRunner = run
}

// SetOrderRunners задаёт реестр исполнителей по виду заказа и их зависимости
// (T-21-04): заказы видов реестра исполняет свой runner, остальные — слот.
func (s *Scheduler) SetOrderRunners(runners map[Kind]OrderRunner, deps RunnerDeps) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runners = runners
	s.deps = deps
}

// MarkActive фиксирует активность игрока (возврат с паузы).
func (s *Scheduler) MarkActive() {
	s.timer.MarkActive()
}

// Idle — длительность молчания мира от последней активности.
func (s *Scheduler) Idle() time.Duration {
	return s.timer.Silence()
}

// Now — текущий момент часов планировщика.
func (s *Scheduler) Now() time.Time {
	return s.timer.Now()
}

// Next — следующий допустимый заказ очереди: строка готова по сроку
// (not_before), а простой мира не меньше порога вида (min_idle); порядок —
// пробуждение первым (приоритет 1, сдвиг not_before при постановке), далее
// (not_before, created_at, id). Возвращает nil, когда допустимых заказов нет.
// Состояние главы на допуск не влияет, но входит в контракт тика (Run).
func (s *Scheduler) Next(chapterClosed bool) (*Order, error) {
	return s.next(nil, chapterClosed)
}

// next — выбор следующего допустимого заказа; skip — уже исполненные в этом
// прогоне заказы, повторно не возвращаются.
func (s *Scheduler) next(skip map[int64]bool, chapterClosed bool) (*Order, error) {
	if s.db == nil {
		return nil, nil
	}
	idle := s.Idle()
	now := s.Now().UTC().Format(time.RFC3339)
	wakeupNow := s.Now().UTC().Add(wakeupPriorityShift).Format(time.RFC3339)
	rows, err := s.db.Query(
		`SELECT id, kind, not_before, payload_json, resumable, checkpoint_json, created_at
		 FROM workshop_queue
		 WHERE status = 'queued' AND (not_before <= ? OR (kind = 'wakeup' AND not_before <= ?))
		 ORDER BY CASE WHEN kind = 'wakeup' THEN 0 ELSE 1 END, not_before ASC, created_at ASC, id ASC`, now, wakeupNow)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var o Order
		var kind string
		var resumable int
		var checkpoint sql.NullString
		if err := rows.Scan(&o.ID, &kind, &o.NotBefore, &o.Payload, &resumable, &checkpoint, &o.CreatedAt); err != nil {
			return nil, err
		}
		o.Kind = Kind(kind)
		o.Resumable = resumable == 1
		if checkpoint.Valid {
			o.Checkpoint = checkpoint.String
		}
		if skip != nil && skip[o.ID] {
			continue
		}
		if idle < minIdle(o.Kind) {
			continue
		}
		return &o, nil
	}
	return nil, rows.Err()
}

// Run — воркер мастерской (шаг 7): исполняет допустимые заказы по одному, без
// параллельных запросов к слоту. Заказ закрывается исходом (T-21-03): перед
// исполнением running, после — done с чекпойнтом ответа или failed. Сбой одного
// заказа не валит прогон: он пишется в журнал станка, воркер идёт дальше.
// chapterClosed — состояние главы на тике, общее с Next.
func (s *Scheduler) Run(ctx context.Context, chapterClosed bool) error {
	seen := make(map[int64]bool)
	for {
		o, err := s.next(seen, chapterClosed)
		if err != nil {
			return err
		}
		if o == nil {
			return nil
		}
		seen[o.ID] = true
		if err := s.runOne(ctx, o); err != nil {
			s.logOrderFailed(o, err)
		}
	}
}

// Prune удаляет закрытые строки очереди старше pruneRetention (D-096): живые
// queued/running и снятые cancelled не трогаются, недавние done/failed остаются
// для чтения снимков и плана ковки.
func (s *Scheduler) Prune(ctx context.Context) error {
	if s.db == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	cutoff := s.Now().Add(-pruneRetention).UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, "workshop_queue",
		`DELETE FROM workshop_queue WHERE status IN (?, ?) AND finished_at IS NOT NULL AND finished_at < ?`,
		string(StatusDone), string(StatusFailed), cutoff)
	return err
}

// runOne исполняет один заказ через исполнителя вида (T-21-04) или слот
// мастерской, подчиняясь планировщику ядра (T-03-17): слот ковки берётся только
// с разрешения ядра. Заказ sediment исполняется конвейером оседания (T-05-16),
// если подключён его исполнитель; без исполнителя заказ проходит через слот, как
// прочие заказы. Статус заказа ведёт ядро: running перед исполнением, done/failed
// после.
func (s *Scheduler) runOne(ctx context.Context, o *Order) error {
	run := s.executor(o)
	if run == nil {
		return nil
	}
	if err := s.markRunning(o); err != nil {
		return err
	}
	release := scheduler().AcquireWorkshop()
	defer release()
	out, err := run(ctx)
	if ferr := s.markFinished(o, out, err); ferr != nil {
		return ferr
	}
	return err
}

// fallbackSlot — тестовая шина исполнения видов вне реестра (T-29-03): в проде
// все виды с раннером, поэтому сырой слот запасным путём нужен только тестам.
var (
	fallbackMu   sync.RWMutex
	fallbackSlot Slot
)

// SetFallbackSlot подменяет тестовую шину видов вне реестра (T-29-03); nil —
// шины нет, заказ закрывается отказом.
func SetFallbackSlot(s Slot) {
	fallbackMu.Lock()
	fallbackSlot = s
	fallbackMu.Unlock()
}

// currentFallbackSlot возвращает текущую тестовую шину; nil — шины нет.
func currentFallbackSlot() Slot {
	fallbackMu.RLock()
	defer fallbackMu.RUnlock()
	return fallbackSlot
}

// executor — исполнение заказа: конвейер оседания (T-05-16), исполнитель вида из
// реестра (T-21-04) или тестовая шина; отказ — исполнять нечем.
func (s *Scheduler) executor(o *Order) func(context.Context) (string, error) {
	if o.Kind == KindSediment {
		s.mu.Lock()
		run := s.sedimentRunner
		s.mu.Unlock()
		if run != nil {
			return func(ctx context.Context) (string, error) {
				// Исход оседания — чекпойнт заказа (D-077): dup_skip не сбой,
				// остальные отказы закрывают заказ failed с исходом.
				outcome, err := run(ctx, s.db, o, s.logger)
				if outcome == SedimentDupSkip {
					err = nil
				}
				return string(outcome), err
			}
		}
	}
	s.mu.Lock()
	run := s.runners[o.Kind]
	deps := s.deps
	s.mu.Unlock()
	if run != nil {
		if deps.World == nil {
			deps.World = s.db
		}
		if deps.Slot == nil {
			deps.Slot = s.slot
		}
		return func(ctx context.Context) (string, error) {
			return run(ctx, deps, o)
		}
	}
	// Вид вне реестра в проде не встречается: без тестовой шины заказ
	// закрывается отказом, слот не зовётся (T-29-03).
	if slot := currentFallbackSlot(); slot != nil {
		return func(ctx context.Context) (string, error) {
			return slot.Generate(ctx, string(o.Kind), o.Payload)
		}
	}
	return func(context.Context) (string, error) {
		return "", fmt.Errorf("workshop: вид %s без исполнителя", o.Kind)
	}
}

// markRunning открывает исполнение заказа: running, время старта и счётчик
// попыток (ядро — единственный писатель workshop_queue).
func (s *Scheduler) markRunning(o *Order) error {
	if s.db == nil {
		return nil
	}
	_, err := s.db.Exec("workshop_queue",
		`UPDATE workshop_queue SET status = ?, started_at = ?, attempts = attempts + 1 WHERE id = ?`,
		string(StatusRunning), nowUTC(), o.ID)
	return err
}

// markFinished закрывает заказ исходом: успех — done, ошибка — failed; ответ
// или исход оседания ложится чекпойнтом (D-077). Возврат заказа в очередь по
// чекпойнту (продолжение с места остановки) разрешён только возобновляемому
// заказу (RequeueAllowed, D-201); исполненный заказ в очередь не вернётся.
func (s *Scheduler) markFinished(o *Order, checkpoint string, runErr error) error {
	if s.db == nil {
		return nil
	}
	if runErr != nil && checkpoint != "" && o.RequeueAllowed() {
		_, err := s.db.Exec("workshop_queue",
			`UPDATE workshop_queue SET status = ?, started_at = NULL, finished_at = NULL, checkpoint_json = ?, not_before = ? WHERE id = ?`,
			string(StatusQueued), checkpoint, notBefore(o.Kind, 0), o.ID)
		return err
	}
	status := StatusDone
	if runErr != nil {
		status = StatusFailed
	}
	if checkpoint == "" {
		_, err := s.db.Exec("workshop_queue",
			`UPDATE workshop_queue SET status = ?, finished_at = ? WHERE id = ?`,
			string(status), nowUTC(), o.ID)
		return err
	}
	_, err := s.db.Exec("workshop_queue",
		`UPDATE workshop_queue SET status = ?, finished_at = ?, checkpoint_json = ? WHERE id = ?`,
		string(status), nowUTC(), checkpoint, o.ID)
	return err
}

// logOrderFailed пишет сбой заказа в журнал станка; прогон продолжается.
func (s *Scheduler) logOrderFailed(o *Order, err error) {
	if s.logger == nil {
		return
	}
	_ = s.logger.Event("workshop", orderFailedEvent,
		journal.Field{Key: "order_id", Value: strconv.FormatInt(o.ID, 10)},
		journal.Field{Key: "kind", Value: string(o.Kind)},
		journal.Field{Key: "error", Value: err.Error()})
}
