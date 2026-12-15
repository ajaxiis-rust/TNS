package workshop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/models"
)

// RunnerDeps — зависимости исполнителей заказов (T-21-04): хэндлы мира,
// литературной базы и forge (world_meta), слот мастерской и источник материала
// эпохи.
type RunnerDeps struct {
	World    *db.Handle
	Literary *db.Handle
	Forge    *db.Handle
	Slot     Slot
	Source   ResearchSource
	// StoreAnalysis — разбор анализа в профиль героя и банк заявок, крючков и
	// обещаний (D-008): инъекция вместо импорта, birth уже импортирует workshop.
	// Ошибка хука заказ не валит — ответ и чекпойнт к этому моменту записаны.
	StoreAnalysis func(world, forge *db.Handle, raw string) error
	// Embedder — клиент эмбеддингов для публикации главы после редактуры
	// (T-26-08): без него заказ edit закрывается без гейта публикации.
	Embedder models.Embedder
}

// OrderRunner — исполнитель заказа вида (T-21-04): возвращает чекпойнт ответа
// заказа; ошибка закрывает заказ failed.
type OrderRunner func(ctx context.Context, deps RunnerDeps, o *Order) (string, error)

// NewOrderRunners — реестр исполнителей по виду заказа (T-21-04). Заказы
// рождения (analysis, forge_plan) исполняет ExecuteBirthOrders (T-22-14),
// остальные виды вне реестра — слот мастерской.
func NewOrderRunners() map[Kind]OrderRunner {
	return map[Kind]OrderRunner{
		KindAnalysis:   ExecuteBirthOrders,
		KindForgePlan:  ExecuteBirthOrders,
		KindHoroscope:  RunHoroscopeOrder,
		KindPythia:     RunPythiaOrder,
		KindEpoch:      RunEpochOrder,
		KindStyle:      RunStyleOrder,
		KindComplement: RunComplementOrder,
		KindEdit:       RunEditorOrder,
	}
}

// keyRing — ключ дедупа заказа кольца: живой заказ один на очередь колец.
const keyRing = "ring"

// EnsureRingOrder — спрос на ковку кольца (T-26-01, D-195): очередь колец
// просит шаг — в очередь мастерской ставится заказ KindRing. Живой заказ
// кольца один, повтор тика дублей не создаёт.
func EnsureRingOrder(h *db.Handle) (bool, error) {
	if h == nil {
		return false, nil
	}
	return ensureOrderOnce(h, KindRing, keyRing, map[string]string{"kind": string(KindRing)})
}

// PythiaOrderPayload — payload заказа pythia: день ночного прогона.
type PythiaOrderPayload struct {
	Day int `json:"day"`
}

// StyleOrderPayload — payload заказа style: черновик фоновой стилизации.
type StyleOrderPayload struct {
	Draft string `json:"draft"`
}

// orderPayload разбирает payload заказа в dst; пустой payload — нулевая структура.
func orderPayload(o *Order, dst any) error {
	if strings.TrimSpace(o.Payload) == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(o.Payload), dst); err != nil {
		return fmt.Errorf("workshop: payload заказа %s: %w", o.Kind, err)
	}
	return nil
}

// worldMetaReadEvent — событие журнала станка о сбое чтения world_meta при
// постановке фонового спроса (D-100).
const worldMetaReadEvent = "workshop.world_meta_read"

// logWorldMetaReadError пишет сбой чтения world_meta в журнал станка; журнал не
// задан — событие теряется. Ошибка чтения спрос не ставит, но тик не валит.
func logWorldMetaReadError(kind string, err error) {
	logger := loggerOf()
	if logger == nil {
		return
	}
	_ = logger.Event("workshop", worldMetaReadEvent,
		journal.Field{Key: "kind", Value: kind},
		journal.Field{Key: "error", Value: err.Error()})
}

// EnsureEpochDemand — спрос на справочник эпохи (D-071): эпоха выводится из
// описания мира, заказ epoch ставится один раз на мир. Пустое описание — спроса
// нет, сбой чтения — событие журнала и спроса нет. Повтор тика дублей не создаёт.
func EnsureEpochDemand(h *db.Handle) (bool, error) {
	desc, err := readWorldMetaString(h, metaKeyDescription)
	if err != nil {
		logWorldMetaReadError(metaKeyDescription, err)
		return false, nil
	}
	if strings.TrimSpace(DeriveEpoch(desc)) == "" {
		return false, nil
	}
	return ensureOrderOnce(h, KindEpoch, keyEpoch, map[string]string{"kind": string(KindEpoch)})
}

// EnsureStyleDemand — спрос на фоновую стилизацию (D-071): черновик берётся из
// пролога мира, запасной — описание. Заказ style ставится один раз на мир;
// пустой черновик — спроса нет, сбой чтения — событие журнала. Повтор тика
// дублей не создаёт.
func EnsureStyleDemand(h *db.Handle) (bool, error) {
	draft, err := readWorldMetaString(h, metaKeyPrologue)
	if err != nil {
		logWorldMetaReadError(metaKeyPrologue, err)
		draft = ""
	}
	if strings.TrimSpace(draft) == "" {
		draft, err = readWorldMetaString(h, metaKeyDescription)
		if err != nil {
			logWorldMetaReadError(metaKeyDescription, err)
			return false, nil
		}
	}
	if strings.TrimSpace(draft) == "" {
		return false, nil
	}
	return ensureOrderOnce(h, KindStyle, keyStyle, StyleOrderPayload{Draft: draft})
}

// RunHoroscopeOrder — заказ horoscope: ковка гороскопа слотом (W-13).
func RunHoroscopeOrder(ctx context.Context, deps RunnerDeps, o *Order) (string, error) {
	if deps.World == nil || deps.Literary == nil {
		return "", errors.New("workshop: заказ horoscope без хэндлов мира и литературной базы")
	}
	var p HoroscopePayload
	if err := orderPayload(o, &p); err != nil {
		return "", err
	}
	id, err := RunHoroscopeForge(ctx, deps.World, deps.Literary, p)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(id, 10), nil
}

// RunPythiaOrder — заказ pythia: ночной прогон карты игрока (W-12).
func RunPythiaOrder(ctx context.Context, deps RunnerDeps, o *Order) (string, error) {
	if deps.World == nil || deps.Literary == nil {
		return "", errors.New("workshop: заказ pythia без хэндлов мира и литературной базы")
	}
	var p PythiaOrderPayload
	if err := orderPayload(o, &p); err != nil {
		return "", err
	}
	if p.Day <= 0 {
		return "", errors.New("workshop: заказ pythia без дня прогона")
	}
	return "", RunPythia(ctx, deps.World, deps.Literary, p.Day)
}

// RunEpochOrder — заказ epoch: ковка справочника эпохи (W-19); эпоха выводится
// из описания мира, payload заказа не нужен.
func RunEpochOrder(ctx context.Context, deps RunnerDeps, _ *Order) (string, error) {
	if deps.World == nil || deps.Literary == nil {
		return "", errors.New("workshop: заказ epoch без хэндлов мира и литературной базы")
	}
	id, err := ForgeEpoch(ctx, deps.World, deps.Literary, deps.Source)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(id, 10), nil
}

// RunStyleOrder — заказ style: фоновая стилизация черновика под классика (W-21.4).
func RunStyleOrder(ctx context.Context, deps RunnerDeps, o *Order) (string, error) {
	if deps.Literary == nil {
		return "", errors.New("workshop: заказ style без литературной базы")
	}
	var p StyleOrderPayload
	if err := orderPayload(o, &p); err != nil {
		return "", err
	}
	id, err := StylizeClassic(ctx, deps.Literary, p.Draft)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(id, 10), nil
}

// RunComplementOrder — заказ complement: ковка карточки арки (T-05-02) и сверка
// спроса: заказы, чей спрос закрыт новой карточкой, снимаются.
func RunComplementOrder(ctx context.Context, deps RunnerDeps, o *Order) (string, error) {
	if deps.World == nil || deps.Literary == nil {
		return "", errors.New("workshop: заказ complement без хэндлов мира и литературной базы")
	}
	var p ComplementPayload
	if err := orderPayload(o, &p); err != nil {
		return "", err
	}
	card, err := RunForgeCard(ctx, deps.Literary, p)
	if err != nil {
		return "", err
	}
	// Карточка ложится в characters до сверки спроса: hasCardForArc читает
	// characters, и без записи свежая карточка не закроет заказ.
	if err := WriteComplementCardIfAbsent(deps.World, card); err != nil {
		return card, err
	}
	arcs, err := LoadArcs()
	if err != nil {
		return card, err
	}
	if err := ReconcileComplement(deps.World, arcs); err != nil {
		return card, err
	}
	return card, nil
}

// RunEditorOrder — заказ edit: пакетная редактура главы (T-05-08).
func RunEditorOrder(ctx context.Context, deps RunnerDeps, o *Order) (string, error) {
	if deps.World == nil || deps.Slot == nil {
		return "", errors.New("workshop: заказ edit без мира и слота мастерской")
	}
	var p EditorQueuePayload
	if err := orderPayload(o, &p); err != nil {
		return "", err
	}
	if p.ChapterID <= 0 {
		return "", errors.New("workshop: заказ edit без id главы")
	}
	res, err := RunEditorTask(ctx, deps.World, deps.Slot, &EditorQueueTask{ID: o.ID, ChapterID: p.ChapterID})
	if err != nil {
		return "", err
	}
	return res.Summary, nil
}
