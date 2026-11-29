// Оседание в очереди мастерской (T-05-16): заказ kind='sediment', поставленный
// при закрытии сцены (T-03-10) и поднятый лайком (T-04-06), исполняется
// планировщиком по порогу простоя вида. Один заказ — одна сцена; исполнение —
// прогон конвейера оседания (T-04-05) на сцену-кандидата.
package workshop

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/sediment"
)

// SedimentOrderPayload — payload заказа sediment (T-03-10, шаг 3): ссылка на
// сцену-кандидата, ветку, не вошедшую в ход, и теги сцены из разбора хода.
// До оседания кандидат существует только строкой workshop_queue.
type SedimentOrderPayload struct {
	TurnID    int64    `json:"turn_id"`
	SessionID int64    `json:"session_id"`
	Kind      string   `json:"kind"`
	Text      string   `json:"text,omitempty"`
	Tags      []string `json:"tags,omitempty"`
}

// SedimentOutcome — исход прогона конвейера оседания (T-04-05): ложится
// чекпойнтом заказа и в журнал станка (D-077).
type SedimentOutcome string

// Исходы оседания; имена совпадают с событиями журнала оседания без префикса
// «sediment.» (T-04-09).
const (
	SedimentWrite        SedimentOutcome = "write"
	SedimentDupSkip      SedimentOutcome = "dup_skip"
	SedimentCensorReject SedimentOutcome = "censor_reject"
	SedimentPrefiltered  SedimentOutcome = "prefiltered"
)

// sedimentRunEvent — событие журнала станка об исходе заказа оседания.
const sedimentRunEvent = "workshop.sediment"

// sedimentRemeltEvent — событие журнала станка об отказе переплавки осевшего
// (T-21-09): оседание состоялось, заготовка банка не создана.
const sedimentRemeltEvent = "workshop.remelt"

// SedimentRunFunc — исполнение заказа оседания: прогон конвейера на сцену
// кандидата и событие журнала с исходом; статус заказа закрывает планировщик
// (D-077).
type SedimentRunFunc func(ctx context.Context, world *db.Handle, o *Order, logger *journal.Logger) (SedimentOutcome, error)

// DefaultSedimentRun — реализация по умолчанию; в проде собирается с
// литературной базой мира и конвейером оседания, в тестах подменяется.
var DefaultSedimentRun SedimentRunFunc

// NewSedimentRunner собирает исполнитель заказов sediment (T-05-16): конвейер
// оседания (T-04-05) на литературной базе мира.
func NewSedimentRunner(lit *db.Handle, pipeline *sediment.Pipeline) SedimentRunFunc {
	return func(ctx context.Context, world *db.Handle, o *Order, logger *journal.Logger) (SedimentOutcome, error) {
		return RunSedimentOrder(ctx, world, lit, pipeline, o, logger)
	}
}

// RunSedimentOrder исполняет заказ sediment (T-05-16, шаг 2): грузит сцену
// кандидата по turn_id из payload, считает приоритет (метки, лайк, удача) и
// прогоняет конвейер оседания. Статус очереди меняет только ядро (писатель core,
// D-077); сам конвейер пишет литературную базу через sediment (T-04-05).
func RunSedimentOrder(ctx context.Context, world *db.Handle, lit *db.Handle, pipeline *sediment.Pipeline, o *Order, logger *journal.Logger) (SedimentOutcome, error) {
	if world == nil {
		return "", errors.New("workshop: нет хэндла мира для оседания")
	}
	if o == nil {
		return "", errors.New("workshop: нет заказа оседания")
	}

	scene, bindings, tags, err := loadSceneForSediment(world, o.Payload)
	if err != nil {
		return "", err
	}

	// Сигналы сцены (D-024, D-099): лайк больше не влияет на порядок очереди,
	// dislike по-прежнему отклоняет сцену до очистки. Полное удаление
	// priority-API — T-28-04.
	signals, err := sediment.SceneSignals(world, scene.ID)
	if err != nil {
		return "", err
	}
	if _, err := pipeline.SignalGate(world, scene.ID, signals); err != nil {
		return "", err
	}

	ws, runErr := pipeline.Run(ctx, lit, scene, bindings)
	outcome := outcomeFor(runErr)

	if logger != nil {
		fields := []journal.Field{{Key: "order_id", Value: strconv.FormatInt(o.ID, 10)},
			{Key: "outcome", Value: string(outcome)}}
		_ = logger.Event("workshop", sedimentRunEvent, fields...)
	}
	// Высокое доверие — запись осела без замечаний авто-критика (вердикт питает
	// уровень доверия, W-03): Гефест переплавляет её в слотную заготовку банка
	// (T-21-09). Отказ переплавки оседание не отменяет — строка уже лежит.
	if outcome == SedimentWrite && ws.Verdict == sediment.VerdictClean {
		if _, err := remeltSedimented(lit, ws.ID, tags, logger); err != nil {
			if logger != nil {
				_ = logger.Event("workshop", sedimentRemeltEvent,
					journal.Field{Key: "order_id", Value: strconv.FormatInt(o.ID, 10)},
					journal.Field{Key: "sediment_id", Value: strconv.FormatInt(ws.ID, 10)},
					journal.Field{Key: "err", Value: err.Error()})
			}
		}
	}
	// Дубль по смыслу — не сбой заказа: строка уже осела, заказ закрывается
	// успешно, исход остаётся чекпойнтом (D-077).
	if errors.Is(runErr, sediment.ErrDuplicate) {
		return outcome, nil
	}
	if runErr != nil {
		return outcome, runErr
	}
	return outcome, nil
}

// remeltSedimented переплавляет осевшую запись высокого доверия в слотную
// заготовку bank_pool (T-21-09): RemeltScene поднимает trust_level до 2.
// Хэндл оседания помечен писателем sediment и bank_pool писать не может (карта
// писателей T-01-07), поэтому переплавка идёт отдельным хэндлом forge на ту же
// литературную базу. Теги сцены приходят из разбора payload заказа (D-080):
// без них запись банка не выбирается Челноком при ходе.
func remeltSedimented(lit *db.Handle, sedimentID int64, tags []string, logger *journal.Logger) (int64, error) {
	forge, err := forgeHandle(lit, logger)
	if err != nil {
		return 0, err
	}
	defer forge.Close()
	return RemeltScene(forge, sedimentID, tags...)
}

// forgeHandle открывает хэндл писателя forge на литературную базу хэндла h:
// путь базы (файл main) читается у самого хэндла, чтобы не тащить его через
// заказ оседания.
func forgeHandle(h *db.Handle, logger *journal.Logger) (*db.Handle, error) {
	path, err := mainDBPath(h)
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, errors.New("workshop: литературная база без файла для переплавки")
	}
	return db.OpenWriterAs(path, db.DBLiterary, db.WriterForge, logger)
}

// mainDBPath читает путь основной базы у хэндла (PRAGMA database_list).
func mainDBPath(h *db.Handle) (string, error) {
	rows, err := h.Query(`PRAGMA database_list`)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	var path string
	for rows.Next() {
		var seq int
		var name, file string
		if err := rows.Scan(&seq, &name, &file); err != nil {
			return "", err
		}
		if name == "main" {
			path = file
		}
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return path, nil
}

// outcomeFor сопоставляет причину отказа конвейера исходу оседания; успех — write.
func outcomeFor(err error) SedimentOutcome {
	switch {
	case err == nil:
		return SedimentWrite
	case errors.Is(err, sediment.ErrDuplicate):
		return SedimentDupSkip
	case errors.Is(err, sediment.ErrCensorReject):
		return SedimentCensorReject
	case errors.Is(err, sediment.ErrPrefiltered):
		return SedimentPrefiltered
	default:
		return ""
	}
}

// loadSceneForSediment читает сцену кандидата из оперативной базы по payload
// заказа: turn_id ссылается на сцену, чья ветка не вошла в ход. Вместе со
// сценой и привязками возвращаются теги сцены из разбора payload (D-080).
func loadSceneForSediment(world *db.Handle, payload string) (sediment.Scene, []sediment.Binding, []string, error) {
	var p SedimentOrderPayload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return sediment.Scene{}, nil, nil, fmt.Errorf("workshop: payload заказа sediment: %w", err)
	}
	if p.TurnID == 0 {
		return sediment.Scene{}, nil, nil, errors.New("workshop: заказ sediment без turn_id")
	}

	var scene sediment.Scene
	err := world.QueryRow(
		`SELECT id, status, prose FROM scenes WHERE turn_id = ? ORDER BY id DESC LIMIT 1`,
		p.TurnID).Scan(&scene.ID, &scene.Status, &scene.Prose)
	if errors.Is(err, sql.ErrNoRows) {
		return sediment.Scene{}, nil, nil, fmt.Errorf("workshop: сцена заказа sediment (turn_id=%d) не найдена", p.TurnID)
	}
	if err != nil {
		return sediment.Scene{}, nil, nil, err
	}

	bindings, err := loadSceneBindings(world, scene.ID)
	if err != nil {
		return sediment.Scene{}, nil, nil, err
	}
	return scene, bindings, p.Tags, nil
}

// loadSceneBindings читает привязки биндера сцены из token_bindings и
// подставляет значение из characters (имя) или places (топоним). Значение вне
// этих источников заменой не считается — его просто нет в привязках.
func loadSceneBindings(world *db.Handle, sceneID int64) ([]sediment.Binding, error) {
	rows, err := world.Query(
		`SELECT token, character_id FROM token_bindings WHERE scene_id = ?`, sceneID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type rawBinding struct {
		token       string
		characterID int64
	}
	var raws []rawBinding
	for rows.Next() {
		var b rawBinding
		if err := rows.Scan(&b.token, &b.characterID); err != nil {
			return nil, err
		}
		raws = append(raws, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var out []sediment.Binding
	for _, b := range raws {
		if b.characterID == 0 {
			continue
		}
		var name string
		if err := world.QueryRow(`SELECT name FROM characters WHERE id = ?`, b.characterID).Scan(&name); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			return nil, err
		}
		out = append(out, sediment.Binding{Token: b.token, Value: name})
	}
	return out, nil
}
