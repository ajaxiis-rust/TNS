package workshop

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"tns65/internal/core"
	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/models"
)

// Kind — вид заказа мастерской (T-02-11, шаг 1).
type Kind string

// Единый реестр видов заказов. Обязан совпадать с CHECK в
// 0003_workshop_queue.sql: новый вид добавляется правкой CHECK вместе с
// задачей-владельцем.
const (
	KindAnalysis   Kind = "analysis"
	KindForgePlan  Kind = "forge_plan"
	KindComplement Kind = "complement"
	KindHoroscope  Kind = "horoscope"
	KindPythia     Kind = "pythia"
	KindEdit       Kind = "edit"
	KindEpoch      Kind = "epoch"
	KindStyle      Kind = "style"
	KindSediment   Kind = "sediment"
	KindRing       Kind = "ring"
	KindWakeup     Kind = "wakeup"
)

// Kinds — виды заказов в порядке реестра CHECK.
var Kinds = []Kind{
	KindAnalysis, KindForgePlan, KindComplement, KindHoroscope, KindPythia,
	KindEdit, KindEpoch, KindStyle, KindSediment, KindRing, KindWakeup,
}

// Status — статус заказа; меняет только ядро.
type Status string

const (
	StatusQueued    Status = "queued"
	StatusRunning   Status = "running"
	StatusDone      Status = "done"
	StatusCancelled Status = "cancelled"
	StatusFailed    Status = "failed"
)

// Step — ступень заказа (T-05-01 сопоставляет ступени паузы весу работ).
type Step string

const (
	StepLight Step = "light"
	StepHeavy Step = "heavy"
)

// Приоритеты видов (T-02-11, шаг 1): 100 пробуждение, 60 гороскоп, 50 оседание,
// 30 доукомплектация, 20 кольца, 10 стиль. Остальные виды (в т.ч. analysis и
// forge_plan) получают defaultPriority.
const defaultPriority = 50

// KindPriority возвращает приоритет вида заказа по реестру T-02-11.
func KindPriority(k Kind) int {
	switch k {
	case KindWakeup:
		return 100
	case KindHoroscope:
		return 60
	case KindSediment:
		return 50
	case KindComplement:
		return 30
	case KindRing:
		return 20
	case KindStyle:
		return 10
	default:
		return defaultPriority
	}
}

// Provider — пресет слота мастерской (T-02-11, шаг 3).
type Provider string

const (
	ProviderLocal       Provider = "local"
	ProviderGeminiFlash Provider = "gemini-flash"
	ProviderGeminiPro   Provider = "gemini-pro"
)

// DefaultProvider — пресет по умолчанию: local.
const DefaultProvider = ProviderLocal

// Адреса локальных слотов: генерация :5001, эмбеддинги :5002 (шаг 3).
const (
	localGenAddr   = ":5001"
	localEmbedAddr = ":5002"
)

// Preset — заводской пресет слота: провайдер и адреса локальных слотов.
type Preset struct {
	Provider  Provider
	GenAddr   string
	EmbedAddr string
}

// Presets — заводской реестр пресетов (шаг 3): local (дефолт), gemini-flash,
// gemini-pro. Ключи внешних провайдеров вводятся в UI и хранятся в settings.toml
// вне world_db/; локальных адресов у внешних пресетов нет.
func Presets() []Preset {
	return []Preset{
		{Provider: ProviderLocal, GenAddr: localGenAddr, EmbedAddr: localEmbedAddr},
		{Provider: ProviderGeminiFlash},
		{Provider: ProviderGeminiPro},
	}
}

// GenSlot — адрес слота генерации для пресета; внешние пресеты локального адреса
// не имеют. Адрес пишется в model_bindings; сам генератор выбирает slotForProvider.
func GenSlot(p Provider) string {
	if p == ProviderLocal {
		return localGenAddr
	}
	return ""
}

// Slot — слот генерации (T-02-14): по роли и промпту возвращает текст ответа.
// Для пресета local это локальный станок :5001 (адрес — GenSlot); его HTTP-клиент
// подключается задачей T-03-08, до того генерация не выполняется.
type Slot interface {
	Generate(ctx context.Context, role, prompt string) (string, error)
}

// ParamsSlot — слот, принимающий параметры генерации (П1): лестница передаёт
// params, если слот их поддерживает. Прочие слоты получают прежний Generate —
// пустые params означают дефолт самой модели. Контракт Slot не меняется: один
// fake-слот testkit обслуживает интерфейсы разных пакетов.
type ParamsSlot interface {
	GenerateParams(ctx context.Context, role, prompt string, params models.GenerateParams) (string, error)
}

// Deps — подменяемые зависимости мастерской (D-079): слот, планировщик ядра,
// рейтинг активного мира, Цензор, эмбеддер и журнал станка. Пустое поле —
// пакетный дефолт. SetDeps — общая проводка, Set* — тестовые шимы.
type Deps struct {
	Slot     Slot
	Sched    *core.Scheduler
	Rating   string
	Censor   Censor
	Embedder models.Embedder
	Logger   *journal.Logger
}

var (
	depsMu sync.RWMutex
	deps   Deps
)

// SetDeps задаёт зависимости мастерской одним вызовом; пустые поля возвращают
// пакетные дефолты.
func SetDeps(d Deps) {
	depsMu.Lock()
	deps = d
	depsMu.Unlock()
}

// updateDeps меняет поля зависимостей под блокировкой пакета.
func updateDeps(set func(*Deps)) {
	depsMu.Lock()
	set(&deps)
	depsMu.Unlock()
}

// snapshotDeps возвращает копию текущих зависимостей пакета.
func snapshotDeps() Deps {
	depsMu.RLock()
	defer depsMu.RUnlock()
	return deps
}

// SetSlot подменяет слот очереди (тестовая точка входа T-02-14); nil — заводской.
func SetSlot(s Slot) {
	updateDeps(func(d *Deps) { d.Slot = s })
}

// SetScheduler подменяет планировщик, которому подчиняется исполнитель мастерской
// (тестовая точка входа T-03-17); nil — планировщик ядра.
func SetScheduler(s *core.Scheduler) {
	updateDeps(func(d *Deps) { d.Sched = s })
}

// scheduler — планировщик, которому подчиняется исполнитель мастерской.
func scheduler() *core.Scheduler {
	if sched := snapshotDeps().Sched; sched != nil {
		return sched
	}
	return core.DefaultScheduler
}

// slotForProvider — выбор слота по пресету (T-02-11, шаг 3; T-02-14, шаг 1).
// Подменённый слот обслуживает любой пресет; в производстве до T-03-08
// генератор не подключён, поэтому возвращается nil.
func slotForProvider(_ Provider) Slot {
	return snapshotDeps().Slot
}

// GenerationSlot отдаёт слот генерации мастерской сценовому пути вестей (IMP-5):
// nil — слот не подключён, сцена не пишется.
func GenerationSlot() Slot {
	return slotForProvider(DefaultProvider)
}

// Enqueue ставит заказ kind в очередь мира хэндлом core (статус queued) и
// привязывает его к слоту по пресету через model_bindings (шаг 3). Слот при
// постановке не зовётся: заказ исполняет воркер мастерской. Статус заказа меняет
// только ядро; снаружи заказ создаётся только queued. Ключ дедупа у публичной
// постановки пустой: Enqueue ставит строку всегда.
func Enqueue(h *db.Handle, kind Kind, step Step, provider Provider, payload any) error {
	_, err := enqueueKeyed(h, kind, step, provider, "", payload)
	return err
}

// enqueueKeyed — общая постановка заказа: key — ключ дедупа (пустой пишется NULL,
// дедуп не задан), not_before — nowUTC() плюс задержка вида. true — строка
// поставлена; живая строка с тем же key пропускается частичным UNIQUE
// workshop_queue_live_key_idx, а не предварительным COUNT (D-097).
func enqueueKeyed(h *db.Handle, kind Kind, step Step, provider Provider, key string, payload any) (bool, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return false, fmt.Errorf("workshop: payload заказа %s: %w", kind, err)
	}
	res, err := h.Exec("workshop_queue",
		`INSERT INTO workshop_queue (kind, payload_json, priority, status, step, resumable, attempts, created_at, key, not_before) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(key) WHERE status IN ('queued','running') DO NOTHING`,
		string(kind), string(raw), KindPriority(kind), string(StatusQueued), string(step), 0, 0, nowUTC(), nullKey(key), notBefore(kind))
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n == 0 {
		return false, nil
	}
	if err := bindSlot(h, kind, provider); err != nil {
		return false, err
	}
	return true, nil
}

// Cancel снимает заказ очереди (W-02.5): статус cancelled, время закрытия
// пишется в finished_at. Снимается только ждущий заказ: исполняемый и уже
// закрытый не трогается, история, попытки и чекпойнт сохраняются.
func Cancel(h *db.Handle, id int64) error {
	_, err := h.Exec("workshop_queue",
		`UPDATE workshop_queue SET status = ?, finished_at = ? WHERE id = ? AND status = ?`,
		string(StatusCancelled), nowUTC(), id, string(StatusQueued))
	return err
}

// Ключи дедупа постановок (T-28-02): живая строка с тем же key не дублируется.
const (
	keyBirthAnalysis  = "birth:analysis"
	keyBirthForgePlan = "birth:forge_plan"
	keyEpoch          = "epoch"
	keyStyle          = "style"
)

// EnqueueBirthOrders — постановка двух заказов рождения (шаг 2): analysis
// (анализ данных первичного этапа) и forge_plan (план ковки всей книги), оба
// через слот мастерской, пресет по умолчанию local. Заказы ставятся только
// queued: исполняет их ExecuteBirthOrders (шаг 4.1) воркером планировщика.
// Повторная постановка того же заказа для того же мира не создаёт дубль (шаг 4).
// Данные первичного анализа несут любимые книги героя (T-19-06): психотип
// выводится по ним один раз и не пересчитывается
// (W-12.4).
func EnqueueBirthOrders(h *db.Handle) error {
	for _, o := range []struct {
		kind Kind
		step Step
		key  string
	}{
		{KindAnalysis, StepHeavy, keyBirthAnalysis},
		{KindForgePlan, StepLight, keyBirthForgePlan},
	} {
		payload := map[string]string{"kind": string(o.kind)}
		if o.kind == KindAnalysis {
			books, err := favoriteBooks(h)
			if err != nil {
				return err
			}
			if books != "" {
				payload["favorite_books"] = books
			}
		}
		if err := enqueueOnce(h, o.kind, o.step, o.key, payload); err != nil {
			return err
		}
	}
	return nil
}

// favoriteBooks читает любимые книги героя из world_meta.favorite_books
// (T-19-06); значение хранится JSON-строкой, как прочие ключи анкеты. Ключа нет
// (анкета без книг) — пустая строка без ошибки.
func favoriteBooks(h *db.Handle) (string, error) {
	var raw string
	err := h.QueryRow(`SELECT value FROM world_meta WHERE "key" = 'favorite_books'`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	// Пустое поле анкеты пишется в world_meta пустой строкой, не JSON-строкой.
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}
	var books string
	if err := json.Unmarshal([]byte(raw), &books); err != nil {
		return "", fmt.Errorf("workshop: разбор favorite_books: %w", err)
	}
	return books, nil
}

// enqueueOnce ставит заказ с ключом дедупа; живая строка с тем же key уже есть —
// пропуск. Через слот заказ здесь не гоняется: его исполняет ExecuteBirthOrders
// (шаг 4.1).
func enqueueOnce(h *db.Handle, kind Kind, step Step, key string, payload any) error {
	_, err := ensureOrderOnce(h, kind, step, key, payload)
	return err
}

// ensureOrderOnce ставит заказ с ключом дедупа, если живого заказа с тем же key
// в очереди мира ещё нет; true — заказ поставлен этим вызовом. Проверка и
// вставка не расходятся: конфликт решает частичный UNIQUE, а не COUNT (D-097).
func ensureOrderOnce(h *db.Handle, kind Kind, step Step, key string, payload any) (bool, error) {
	return enqueueKeyed(h, kind, step, DefaultProvider, key, payload)
}

// bindSlot привязывает вид заказа к слоту: строка model_bindings role=kind,
// model_ref=адрес слота, provider=пресет. Повторная привязка не дублирует строку.
func bindSlot(h *db.Handle, kind Kind, provider Provider) error {
	var n int
	if err := h.QueryRow(`SELECT COUNT(*) FROM model_bindings WHERE role = ?`, string(kind)).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	if _, err := h.Exec("model_bindings",
		`INSERT INTO model_bindings (role, model_ref, provider, updated_at) VALUES (?, ?, ?, ?)`,
		string(kind), GenSlot(provider), string(provider), nowUTC()); err != nil {
		return err
	}
	return nil
}

// kindDelay — задержка готовности строки по видам заказа (T-28-02): сейчас нули
// у всех видов, карта — место будущих задержек. not_before строки — nowUTC()
// плюс эта задержка.
var kindDelay = map[Kind]time.Duration{
	KindAnalysis:   0,
	KindForgePlan:  0,
	KindComplement: 0,
	KindHoroscope:  0,
	KindPythia:     0,
	KindEdit:       0,
	KindEpoch:      0,
	KindStyle:      0,
	KindSediment:   0,
	KindRing:       0,
	KindWakeup:     0,
}

// notBefore — срок готовности строки очереди в RFC3339 UTC.
func notBefore(kind Kind) string {
	return time.Now().UTC().Add(kindDelay[kind]).Format(time.RFC3339)
}

// nullKey — значение колонки key: пустой ключ пишется NULL, иначе частичный
// UNIQUE workshop_queue_live_key_idx схлопывал бы не-дедуп заказы в один.
func nullKey(key string) any {
	if key == "" {
		return nil
	}
	return key
}

func nowUTC() string {
	return time.Now().UTC().Format(time.RFC3339)
}
