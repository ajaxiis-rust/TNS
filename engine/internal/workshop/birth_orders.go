package workshop

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"tns65/internal/db"
	"tns65/internal/journal"
)

// Ключи world_meta с результатом заказов рождения (шаг 4.1): ответ модели по
// заказу analysis и план ковки всей книги по заказу forge_plan.
const (
	MetaKeyAnalysis  = "analysis"
	MetaKeyForgePlan = "forge_plan"
)

// Смещения not_before при постановке заказа (D-202): forge_plan приоритетнее
// прочих заказов, заказы, варящие цели плана из world_meta.forge_plan, получают
// приоритет плана.
const (
	forgePlanPriorityShift  = -time.Minute
	planTargetPriorityShift = -time.Minute
)

// ForgePlanChapter — глава плана варки книги из world_meta.forge_plan.
type ForgePlanChapter struct {
	Day   int    `json:"day"`
	Title string `json:"title"`
	Goal  string `json:"goal"`
}

// ForgePlanResult — план варки всей книги из world_meta.forge_plan (D-202):
// завязка, главы по дням, арки и пики. Читается при постановке заказов.
type ForgePlanResult struct {
	Premise  string             `json:"premise"`
	Chapters []ForgePlanChapter `json:"chapters"`
	Arcs     []string           `json:"arcs"`
	Peaks    []string           `json:"peaks"`
}

// ReadForgePlan читает план варки из world_meta ключом MetaKeyForgePlan: false —
// плана ещё нет, сбой разбора — ошибка.
func ReadForgePlan(world *db.Handle) (ForgePlanResult, bool, error) {
	var raw string
	err := world.QueryRow(`SELECT value FROM world_meta WHERE "key" = ?`, MetaKeyForgePlan).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return ForgePlanResult{}, false, nil
	}
	if err != nil {
		return ForgePlanResult{}, false, err
	}
	if strings.TrimSpace(raw) == "" {
		return ForgePlanResult{}, false, nil
	}
	var plan ForgePlanResult
	if err := json.Unmarshal([]byte(raw), &plan); err != nil {
		return ForgePlanResult{}, false, fmt.Errorf("workshop: разбор world_meta.%s: %w", MetaKeyForgePlan, err)
	}
	return plan, true, nil
}

// Targets — цели плана варки: заголовки и цели глав, арки, пики.
func (p ForgePlanResult) Targets() []string {
	targets := make([]string, 0, len(p.Chapters)*2+len(p.Arcs)+len(p.Peaks))
	for _, ch := range p.Chapters {
		targets = append(targets, ch.Title, ch.Goal)
	}
	targets = append(targets, p.Arcs...)
	targets = append(targets, p.Peaks...)
	return targets
}

// MatchesOrder сообщает, варит ли заказ цель плана: строковые значения его
// payload совпадают с целью плана или содержат её (без учёта регистра).
func (p ForgePlanResult) MatchesOrder(payload string) bool {
	values := payloadStrings(payload)
	if len(values) == 0 {
		return false
	}
	for _, target := range p.Targets() {
		target = strings.ToLower(strings.TrimSpace(target))
		if utf8.RuneCountInString(target) < 3 {
			continue
		}
		for _, value := range values {
			value = strings.ToLower(strings.TrimSpace(value))
			if utf8.RuneCountInString(value) < 3 {
				continue
			}
			if value == target || strings.Contains(value, target) || strings.Contains(target, value) {
				return true
			}
		}
	}
	return false
}

// payloadStrings собирает строковые значения payload заказа (вложенно).
func payloadStrings(payload string) []string {
	raw := strings.TrimSpace(payload)
	if raw == "" {
		return nil
	}
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return []string{raw}
	}
	var out []string
	var walk func(any)
	walk = func(x any) {
		switch t := x.(type) {
		case string:
			if t = strings.TrimSpace(t); t != "" {
				out = append(out, t)
			}
		case []any:
			for _, e := range t {
				walk(e)
			}
		case map[string]any:
			for _, e := range t {
				walk(e)
			}
		}
	}
	walk(v)
	return out
}

// orderPriorityShiftFor возвращает смещение срока готовности заказа при
// постановке в очередь мира h: forge_plan приоритетнее прочих, заказы, варящие
// цели плана (главы, арки, пики), получают приоритет плана смещением not_before.
func orderPriorityShiftFor(h *db.Handle, kind Kind, payload string) time.Duration {
	if kind == KindForgePlan {
		return forgePlanPriorityShift
	}
	if h == nil {
		return 0
	}
	plan, ok, err := ReadForgePlan(h)
	if err != nil || !ok || !plan.MatchesOrder(payload) {
		return 0
	}
	return planTargetPriorityShift
}

// Ключи анкеты, из которых собираются промпты заказов рождения (B-03.5).
const (
	metaKeyDescription = "description"
	metaKeySynopsis    = "synopsis"
	metaKeyPrologue    = "prologue"
)

// psychotypeMetrics — 14 метрик профиля в каноническом порядке
// birth/data/metrics.json: промпт анализа называет их явно, разбор в birth
// сверяет имена с тем же файлом.
var psychotypeMetrics = []string{
	"extraversion", "sociability", "expressiveness", "initiative",
	"intuition", "abstractness", "foresight", "imagination",
	"rationality", "logic", "analysis",
	"orderliness", "decisiveness", "structure",
}

// analysisStoreEvent — сбой разбора анализа в профиль и банк (D-008): заказ
// остаётся done, ответ и чекпойнт к этому моменту уже записаны.
const analysisStoreEvent = "workshop.analysis_store_failed"

// MetaKeyFor сообщает ключ world_meta с результатом заказа: analysis и
// forge_plan пишут итог, прочие виды ключа не имеют.
func MetaKeyFor(k Kind) (string, bool) {
	switch k {
	case KindAnalysis:
		return MetaKeyAnalysis, true
	case KindForgePlan:
		return MetaKeyForgePlan, true
	default:
		return "", false
	}
}

// ExecuteBirthOrders — исполнитель заказов рождения (шаг 4.1, T-22-14): analysis
// (анализ данных первичного этапа) и forge_plan (план ковки всей книги).
// Промпт собирается из world_meta (пролог, описание, синопсис), ответ слота
// возвращается чекпойнтом заказа и пишется в world_meta ключом MetaKeyFor.
// Зарегистрирован в реестре исполнителей (T-21-04): статус заказа ведёт воркер
// (T-21-03 running → done/failed), отказ слота закрывает заказ failed.
func ExecuteBirthOrders(ctx context.Context, deps RunnerDeps, o *Order) (string, error) {
	if o == nil {
		return "", errors.New("workshop: нет заказа рождения")
	}
	if deps.World == nil || deps.Forge == nil || deps.Slot == nil {
		return "", errors.New("workshop: заказ рождения без хэндлов мира, forge и слота мастерской")
	}
	metaKey, ok := MetaKeyFor(o.Kind)
	if !ok {
		return "", fmt.Errorf("workshop: вид %s не заказ рождения", o.Kind)
	}
	out, resumed := checkpointOutput(o)
	if !resumed {
		prompt, err := birthOrderPrompt(deps.Forge, deps.Literary, o.Kind)
		if err != nil {
			return "", err
		}
		out, err = deps.Slot.Generate(ctx, string(o.Kind), prompt)
		if err != nil {
			return "", err
		}
		out = strings.TrimSpace(out)
	}
	if _, err := deps.Forge.ExecContext(ctx, "world_meta",
		`INSERT OR REPLACE INTO world_meta ("key", value) VALUES (?, ?)`, metaKey, out); err != nil {
		// Ответ уже получен: он уходит чекпойнтом, чтобы продолжение
		// forge_plan дошло до записи без повторной генерации (D-201).
		return out, err
	}
	// Анализ после записи ответа доходит до профиля героя и банка (D-008), в том
	// числе после скачка времени (turn/timejump.go): банк дедуплицирован. Отказ
	// разбора не фатален — заказ закрывается done с чекпойнтом.
	if o.Kind == KindAnalysis && deps.StoreAnalysis != nil {
		if err := deps.StoreAnalysis(deps.World, deps.Forge, out); err != nil {
			logAnalysisStoreFailed(o, err)
		}
	}
	return out, nil
}

// logAnalysisStoreFailed пишет сбой разбора анализа в журнал станка; прогон
// продолжается, заказ остаётся done.
func logAnalysisStoreFailed(o *Order, err error) {
	logger := loggerOf()
	if logger == nil {
		return
	}
	_ = logger.Event("workshop", analysisStoreEvent,
		journal.Field{Key: "order_id", Value: strconv.FormatInt(o.ID, 10)},
		journal.Field{Key: "error", Value: err.Error()})
}

// birthOrderPrompt собирает промпт заказа из world_meta: analysis — пролог,
// описание и синопсис, forge_plan — описание, синопсис, пролог всей книги и
// справочник эпохи из банка (D-202).
func birthOrderPrompt(forge, literary *db.Handle, kind Kind) (string, error) {
	prologue, err := readWorldMetaString(forge, metaKeyPrologue)
	if err != nil {
		return "", err
	}
	description, err := readWorldMetaString(forge, metaKeyDescription)
	if err != nil {
		return "", err
	}
	synopsis, err := readWorldMetaString(forge, metaKeySynopsis)
	if err != nil {
		return "", err
	}
	switch kind {
	case KindAnalysis:
		return analysisPrompt(prologue, description, synopsis), nil
	case KindForgePlan:
		// Справочник эпохи — дополнение промпта: сбой чтения плана не валит.
		epochRef, err := EpochReferenceText(literary)
		if err != nil {
			epochRef = ""
		}
		return forgePlanPrompt(prologue, description, synopsis, epochRef), nil
	default:
		return "", fmt.Errorf("workshop: у заказа %s нет промпта рождения", kind)
	}
}

// analysisPrompt — промпт анализа данных первичного этапа (шаг 4.1): профиль
// психотипа, голос мира и банк заявок, крючков и обещаний.
func analysisPrompt(prologue, description, synopsis string) string {
	var b strings.Builder
	b.WriteString("Проанализируй мир и опиши героя: профиль психотипа, голос мира и банк заявок, крючков и обещаний.")
	b.WriteString("\nОписание мира:\n")
	b.WriteString(strings.TrimSpace(description))
	b.WriteString("\nСинопсис:\n")
	b.WriteString(strings.TrimSpace(synopsis))
	b.WriteString("\nПролог:\n")
	b.WriteString(strings.TrimSpace(prologue))
	b.WriteString("\nМетрики психотипа: ")
	b.WriteString(strings.Join(psychotypeMetrics, ", "))
	b.WriteString("\n")
	b.WriteString(JSONContract([]FieldSpec{
		{Name: "psychotype", Type: "object",
			Note: `{"code": код из четырёх букв E/I, N/S, T/F, J/P, "axes": ось → значение −1..1, "metrics": метрика → значение −1..1}`},
		{Name: "voice", Type: "object", Note: `{"voice": голос, "language": язык, "narration": повествование}`},
		{Name: "claims", Type: "array", Note: "заявки героя, 1–3 строки"},
		{Name: "hooks", Type: "array", Note: "крючки мира, 1–3 строки"},
		{Name: "promises", Type: "array", Note: "обещания мира, 1–3 строки"},
	}))
	return b.String()
}

// forgePlanPrompt — промпт плана ковки всей книги (шаг 4.1): при наличии
// справочника эпохи в банке реалии и география идут в промпт плана (D-202).
func forgePlanPrompt(prologue, description, synopsis, epochRef string) string {
	var b strings.Builder
	b.WriteString("Составь план ковки всей книги мира: завязка, главы по дням, арки и пики.")
	b.WriteString("\nОписание мира:\n")
	b.WriteString(strings.TrimSpace(description))
	b.WriteString("\nСинопсис:\n")
	b.WriteString(strings.TrimSpace(synopsis))
	b.WriteString("\nПролог:\n")
	b.WriteString(strings.TrimSpace(prologue))
	if ref := strings.TrimSpace(epochRef); ref != "" {
		b.WriteString("\nСправочник эпохи:\n")
		b.WriteString(ref)
	}
	b.WriteString("\n")
	b.WriteString(JSONContract([]FieldSpec{
		{Name: "premise", Type: "string", Note: "завязка книги"},
		{Name: "chapters", Type: "array", Note: `[{"day": день, "title": заголовок, "goal": цель главы}]`},
		{Name: "arcs", Type: "array", Note: "арки книги строками"},
		{Name: "peaks", Type: "array", Note: "пики книги строками"},
	}))
	return b.String()
}
