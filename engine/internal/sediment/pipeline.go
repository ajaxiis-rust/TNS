package sediment

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/langpack"
	"tns65/internal/models"
)

// ErrDuplicate — ступень дедупа: сцена повторяет смысл существующей записи
// (W-03.4), запись не создаётся.
var ErrDuplicate = errors.New("sediment: дубль по смыслу")

// Pipeline — конвейер оседания (T-04-05, шаг 1). Ступени в фиксированном порядке:
// префильтр → проверка полноты → очистка → авто-критик → дедуп → Цензор → запись.
type Pipeline struct {
	Prefilter Prefilter
	Embedder  models.Embedder
	Slot      Slot
	Censor    Censor
	Logger    *journal.Logger
	Dedup     DedupConfig
}

// NewPipeline собирает конвейер с порогом дедупа по умолчанию (config.yaml).
// Префильтр по умолчанию — pass-through (без Паганеля конвейер работает,
// T-04-07); реализацию Паганеля (T-06-14) подключает вызывающий, передав её
// последним аргументом вместо pass-through.
func NewPipeline(embedder models.Embedder, slot Slot, censor Censor, logger *journal.Logger, prefilters ...Prefilter) *Pipeline {
	pf := Prefilter(passPrefilter{})
	if len(prefilters) > 0 && prefilters[0] != nil {
		pf = prefilters[0]
	}
	return &Pipeline{
		Prefilter: pf,
		Embedder:  embedder,
		Slot:      slot,
		Censor:    censor,
		Logger:    logger,
		Dedup:     DefaultDedupConfig(),
	}
}

// WrittenScene — строка sediment_scene, созданная конвейером.
type WrittenScene struct {
	ID            int64
	SourceSceneID int64
	VectorID      int64
	Verdict       string
	TrustLevel    int
}

// Run прогоняет полную сцену через ступени и записывает строку литературной
// базы хэндлом писателя sediment (h). Отказ любой ступени останавливает конвейер:
// строка не создаётся, возвращается причина ступени. События журнала следуют
// контракту исходов (T-04-09, шаг 2): успех — in → clean → autocritic.verdict →
// dedup → write; дубль — dedup → dup_skip; отказ Цензора — censor_reject;
// отсев префильтром — in → prefiltered.
func (p *Pipeline) Run(ctx context.Context, h *db.Handle, scene Scene, bindings []Binding) (WrittenScene, error) {
	// Идемпотентность (T-04-10, шаг 2): уже осевшая сцена возвращается без
	// модельного вызова, векторизации и записи — дешёвый повтор.
	if existing, ok, err := findExisting(h, scene.ID); err != nil {
		return WrittenScene{}, fmt.Errorf("sediment: идемпотентность: %w", err)
	} else if ok {
		p.log(EventDupSkip, journal.Field{Key: "scene_id", Value: strconv.FormatInt(scene.ID, 10)})
		return existing, nil
	}

	p.log(EventIn, journal.Field{Key: "scene_id", Value: strconv.FormatInt(scene.ID, 10)})

	// Префильтр — первая ступень (W-04.7): отсев останавливает конвейер до очистки.
	if p.Prefilter != nil && !p.Prefilter.Keep(scene) {
		p.log(EventPrefiltered, journal.Field{Key: "scene_id", Value: strconv.FormatInt(scene.ID, 10)})
		return WrittenScene{}, ErrPrefiltered
	}

	// Полнота — отдельная причина отказа.
	if scene.Status != SceneStatusClosed {
		return WrittenScene{}, fmt.Errorf("%w: status=%q", ErrNotFullScene, scene.Status)
	}

	rec, err := Clean(scene, bindings)
	if err != nil {
		return WrittenScene{}, fmt.Errorf("sediment: очистка: %w", err)
	}
	p.log(EventClean)

	rec = Autocritic(ctx, p.Slot, p.Logger, rec)

	vec, err := Vectorize(ctx, p.Embedder, rec.CleanedText)
	if err != nil {
		return WrittenScene{}, fmt.Errorf("sediment: дедуп: %w", err)
	}
	existing, err := loadExistingVectors(h)
	if err != nil {
		return WrittenScene{}, fmt.Errorf("sediment: дедуп: %w", err)
	}
	p.log(EventDedup)
	if IsDuplicate(vec, existing, p.Dedup.Threshold) {
		p.log(EventDupSkip)
		return WrittenScene{}, ErrDuplicate
	}

	now := time.Now().UTC().Format(time.RFC3339)
	vectorID, err := writeVector(h, rec, vec, now)
	if err != nil {
		return WrittenScene{}, fmt.Errorf("sediment: вектор: %w", err)
	}

	// Цензор стоит перед записью внутри Write (T-04-05, шаг 2). Вектор,
	// записанный до отказа Цензора, снимается: строки-владельца не будет.
	id, err := Write(h, p.Censor, rec, vectorID, now)
	if err != nil {
		deleteVector(h, vectorID)
		if errors.Is(err, ErrCensorReject) {
			p.log(EventCensorReject, journal.Field{Key: "err", Value: err.Error()})
		}
		return WrittenScene{}, err
	}
	p.log(EventWrite, journal.Field{Key: "trust_level", Value: strconv.Itoa(TrustLevelUnchecked)})
	return WrittenScene{
		ID:            id,
		SourceSceneID: rec.SourceSceneID,
		VectorID:      vectorID,
		Verdict:       rec.Verdict,
		TrustLevel:    TrustLevelUnchecked,
	}, nil
}

// log пишет событие оседания в журнал станка; nil-журнал — пропуск события.
func (p *Pipeline) log(event string, fields ...journal.Field) {
	if p.Logger == nil {
		return
	}
	_ = p.Logger.Event(Source, event, fields...)
}

// sedimentVectorModel и sedimentVectorLang — модель и язык векторов оседания:
// вектор строится клиентом эмбеддингов стенда (bge-m3), язык по умолчанию пакета.
const (
	sedimentVectorModel = models.DefaultEmbedModel
	sedimentVectorLang  = langpack.DefaultLang
)

// writeVector пишет BLOB вектора смысла в vectors литературной базы
// (owner_table='sediment_scene', owner_id — номер исходной сцены) и возвращает
// id строки для sediment_scene.vector_id (D-148).
func writeVector(h *db.Handle, rec SedimentRecord, vec []float32, now string) (int64, error) {
	blob, err := VectorBlob(vec)
	if err != nil {
		return 0, err
	}
	res, err := h.Exec("vectors",
		`INSERT INTO vectors (owner_table, owner_id, model, dim, lang, source_text, vec, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"sediment_scene", rec.SourceSceneID, sedimentVectorModel, models.EmbedDim,
		sedimentVectorLang, rec.CleanedText, blob, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// deleteVector снимает вектор, оставшийся без строки sediment_scene: отказ
// Цензора после записи вектора не должен плодить сирот.
func deleteVector(h *db.Handle, id int64) {
	if id <= 0 {
		return
	}
	_, _ = h.Exec("vectors", `DELETE FROM vectors WHERE id = ?`, id)
}

// loadExistingVectors возвращает векторы существующих записей sediment_scene для
// дедупа. Базы без shared-миграции vectors (легаси) сравнивать не с чем: первая
// запись проходит всегда.
func loadExistingVectors(h *db.Handle) ([][]float32, error) {
	var n int
	if err := h.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'vectors'`).Scan(&n); err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, nil
	}

	rows, err := h.Query(`SELECT vec FROM vectors WHERE owner_table = 'sediment_scene'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out [][]float32
	for rows.Next() {
		var blob []byte
		if err := rows.Scan(&blob); err != nil {
			return nil, err
		}
		vec, err := VectorFromBlob(blob)
		if err != nil {
			return nil, err
		}
		out = append(out, vec)
	}
	return out, rows.Err()
}
