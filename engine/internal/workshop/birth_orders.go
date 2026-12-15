package workshop

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"tns65/internal/db"
	"tns65/internal/journal"
)

// Ключи world_meta с результатом заказов рождения (шаг 4.1): ответ модели по
// заказу analysis и план ковки всей книги по заказу forge_plan.
const (
	MetaKeyAnalysis  = "analysis"
	MetaKeyForgePlan = "forge_plan"
)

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
		prompt, err := birthOrderPrompt(deps.Forge, o.Kind)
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
// описание и синопсис, forge_plan — описание, синопсис и пролог всей книги.
func birthOrderPrompt(forge *db.Handle, kind Kind) (string, error) {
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
		return forgePlanPrompt(prologue, description, synopsis), nil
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

// forgePlanPrompt — промпт плана ковки всей книги (шаг 4.1).
func forgePlanPrompt(prologue, description, synopsis string) string {
	var b strings.Builder
	b.WriteString("Составь план ковки всей книги мира: завязка, главы по дням, арки и пики.")
	b.WriteString("\nОписание мира:\n")
	b.WriteString(strings.TrimSpace(description))
	b.WriteString("\nСинопсис:\n")
	b.WriteString(strings.TrimSpace(synopsis))
	b.WriteString("\nПролог:\n")
	b.WriteString(strings.TrimSpace(prologue))
	b.WriteString("\n")
	b.WriteString(JSONContract([]FieldSpec{
		{Name: "premise", Type: "string", Note: "завязка книги"},
		{Name: "chapters", Type: "array", Note: `[{"day": день, "title": заголовок, "goal": цель главы}]`},
		{Name: "arcs", Type: "array", Note: "арки книги строками"},
		{Name: "peaks", Type: "array", Note: "пики книги строками"},
	}))
	return b.String()
}
