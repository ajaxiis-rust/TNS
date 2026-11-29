// Общий слой повторов генерации (T-12-08): GenerateWithRetry пробует слот по
// лестнице из четырёх ступеней (п.6.2, шаг 4), пишет строку forge_log на каждый
// модельный отказ и умеет двухпроходный режим ролей прозы «факты → проза»
// (шаг 5).
package workshop

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"tns65/internal/censor"
	"tns65/internal/db"
	"tns65/internal/llmparams"
	"tns65/internal/models"
	"tns65/internal/prompts"
	"tns65/internal/version"
)

// ErrForgeDegraded — все ступени лестницы повторов отказали (п.6.2, шаг 4):
// ковка деградирует, ход не отменяется.
var ErrForgeDegraded = errors.New("workshop: все ступени генерации отказали")

// refusalKind / refusalTask — kind и task строк forge_log о модельном отказе
// (п.6.2, шаг 6).
const (
	refusalKind = "censor"
	refusalTask = "refusal"
)

// Ключи промпта ступеней лестницы (п.6.2, шаг 4): ступень 1 — художественная
// рамка и рейтинг в системном промпте, ступени 2–3 — трудная часть уходит за
// кадр.
const (
	frameKey     = "frame"
	ratingKey    = "rating"
	offscreenKey = "offscreen"
)

// artisticFrame — художественная рамка ступени 1.
const artisticFrame = "художественная проза"

// GenerateOptions — параметры общего слоя повторов генерации.
type GenerateOptions struct {
	// Role — роль слота; она же пишется в строку forge_log отказа.
	Role string
	// Lang — язык детектора отказа (packs/<lang>/refusals.txt).
	Lang string
	// Provider — пресет слота первых двух ступеней; третья — локальный.
	Provider Provider
	// TwoPass — двухпроходный режим ролей прозы: сначала сухие факты, затем
	// проза (п.6.2, шаг 5).
	TwoPass bool
	// JSONOutput — роль отвечает строгим JSON: ступень 1 не добавляет
	// художественную рамку, иначе модель уходит в прозу (МК-4.1).
	JSONOutput bool
	// Params — параметры запроса генерации роли (П1); пусто — дефолт модели.
	Params models.GenerateParams
}

// PromptFunc — строитель промпта прохода: pass 1 — сухие факты «что происходит»,
// pass 2 — проза. facts — текст прохода фактов (пуст в проходе фактов и для
// однопроходных ролей).
type PromptFunc func(pass int, facts string) string

// GenerateWithRetry пробует слот по лестнице из четырёх ступеней (п.6.2, шаг 4)
// и пишет строку forge_log на каждый модельный отказ. Двухпроходный режим
// сначала куёт факты, затем прозу; отказ прозы оставляет факты (шаг 5).
func GenerateWithRetry(ctx context.Context, lit *db.Handle, opts GenerateOptions, prompt PromptFunc) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if opts.Lang == "" {
		opts.Lang = "ru"
	}

	if !opts.TwoPass {
		return ladder(ctx, lit, opts, prompt(2, ""))
	}

	facts, err := ladder(ctx, lit, opts, prompt(1, ""))
	if err != nil {
		return "", err
	}
	prose, err := ladder(ctx, lit, opts, prompt(2, facts))
	if err != nil {
		return facts, nil //nolint:nilerr // отказ прозы — факты выживают (шаг 5).
	}
	return prose, nil
}

// ladder — лестница повторов одного прохода (п.6.2, шаг 4): три генеративные
// ступени и деградация четвёртой.
func ladder(ctx context.Context, lit *db.Handle, opts GenerateOptions, base string) (string, error) {
	for step := 1; step <= 3; step++ {
		provider := opts.Provider
		if step == 3 {
			provider = ProviderLocal
		}
		slot := slotForProvider(provider)
		if slot == nil {
			return "", errors.New("workshop: слот генерации не подключён")
		}
		out, err := slotGenerate(ctx, slot, opts.Role, ladderPrompt(base, step, opts.JSONOutput), paramsFor(opts))
		if err != nil {
			return "", err
		}
		if ok, _ := censor.IsRefusal(out, opts.Lang); !ok {
			return out, nil
		}
		if err := writeRefusalLog(lit, opts.Role); err != nil {
			return "", err
		}
	}
	// Шаг 4 — деградация: сцена без выкованного фрагмента, отказ в журнал.
	if err := writeRefusalLog(lit, opts.Role); err != nil {
		return "", err
	}
	return "", ErrForgeDegraded
}

// paramsFor отдаёт параметры запроса роли: явные opts.Params главнее, пусто —
// состав роли (world_meta) и llm: config.yaml из снимка llmparams (П3).
func paramsFor(opts GenerateOptions) models.GenerateParams {
	if !opts.Params.Empty() {
		return opts.Params
	}
	return llmparams.Params(opts.Role)
}

// slotGenerate отдаёт запрос слоту: слот с параметрами получает opts.Params,
// остальные — прежний вызов Generate (совместимость со старыми слотами).
func slotGenerate(ctx context.Context, slot Slot, role, prompt string, params models.GenerateParams) (string, error) {
	if ps, ok := slot.(ParamsSlot); ok {
		return ps.GenerateParams(ctx, role, prompt, params)
	}
	return slot.Generate(ctx, role, prompt)
}

// defaultSlotTimeout — тайм-аут вызова слота, когда llm.gen_timeout не задан.
const defaultSlotTimeout = 30 * time.Second

// slotContext возвращает контекст вызова слота с дедлайном llm.gen_timeout
// (D-075): зависший провайдер обрывает вызов, а не держит заказ мастерской.
func slotContext(parent context.Context) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	d := llmparams.Timeout()
	if d <= 0 {
		d = defaultSlotTimeout
	}
	return context.WithTimeout(parent, d)
}

// ladderPrompt строит промпт ступени лестницы: ступень 1 добавляет художественную
// рамку и рейтинг, ступени 2–3 уводят трудную часть за кадр. Тексты ступеней —
// из файла промптов пакета (ladder.step1|step2|step3), дефолт Go — fallback.
// JSON-роли рамку прозы не получают — контракт JSON в промпте удерживает форму
// ответа (МК-4.1).
func ladderPrompt(base string, step int, jsonOutput bool) string {
	var m map[string]any
	if err := json.Unmarshal([]byte(base), &m); err != nil || m == nil {
		m = map[string]any{"prompt": base}
	}
	patch := prompts.Render("", "ladder.step"+strconv.Itoa(step), defaultLadderPatch(step), map[string]any{"step": step})
	var extra map[string]any
	if err := json.Unmarshal([]byte(patch), &extra); err == nil {
		for k, v := range extra {
			if jsonOutput && k == frameKey {
				continue
			}
			m[k] = v
		}
	}
	if step == 1 {
		if jsonOutput {
			delete(m, frameKey)
		} else {
			m[frameKey] = artisticFrame
		}
		if r := ActiveRating(); r != "" {
			m[ratingKey] = r
		}
	}
	raw, _ := json.Marshal(m)
	return string(raw)
}

// defaultLadderPatch — дефолт правки промпта ступени (без файла пакета).
func defaultLadderPatch(step int) string {
	if step == 1 {
		return `{"` + frameKey + `":"` + artisticFrame + `"}`
	}
	return `{"` + offscreenKey + `":true}`
}

// writeRefusalLog помечает модельный отказ строкой forge_log (п.6.2, шаг 6,
// писатель forge). Роль отказавшего слота пишется в status — колонки провайдера
// и роли в forge_log нет.
func writeRefusalLog(lit *db.Handle, role string) error {
	now := nowUTC()
	return lit.Tx(db.WriterForge, func(tx *db.Tx) error {
		_, err := tx.Exec("forge_log",
			`INSERT INTO forge_log (kind, task, status, started_at, finished_at, log_path, package_version) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			refusalKind, refusalTask, role, now, now, "", version.Version)
		return err
	})
}

// CastRole — роль слота разбора спорного случая роли героя (P12 §5.9 п.5):
// словарные маркеры дали ничью, слот решает по куску; отказ — маркеры остаются.
const CastRole = "cast-role"

// ResolveCastRole решает спорный случай роли слотом (P12 §5.9 п.5): промпт с
// именем героя, текстом куска и спорными ролями; слот отвечает одной ролью из
// закрытого списка. Отказ лестницы/пустой выход — пустая строка без ошибки, то
// есть маркеры остаются. Допустимость роли проверяет вызывающий (закрытый
// список живёт в cast).
func ResolveCastRole(ctx context.Context, lit *db.Handle, name, chunkText string, tied []string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if slotForProvider(DefaultProvider) == nil {
		return "", nil
	}
	out, err := GenerateWithRetry(ctx, lit, GenerateOptions{
		Role:     CastRole,
		Lang:     "ru",
		Provider: DefaultProvider,
	}, func(_ int, _ string) string { return castRolePrompt(name, chunkText, tied) })
	if err != nil {
		return "", nil //nolint:nilerr // отказ слота — маркеры остаются (P12 §5.9 п.5).
	}
	return strings.TrimSpace(out), nil
}

// castRolePrompt строит промпт спорного случая роли: герой, кусок и спорные
// роли из словаря. Слот должен ответить одной ролью из списка.
func castRolePrompt(name, chunkText string, tied []string) string {
	return prompts.Render(CastRole, "cast", defaultCastPrompt, map[string]any{
		"hero":  name,
		"chunk": chunkText,
		"roles": tied,
	})
}

// defaultCastPrompt — дефолт промпта спорного случая роли (без файла пакета).
const defaultCastPrompt = `{"task":"cast-role","hero":"{hero}","chunk":"{chunk}","roles":"{roles}"}`
