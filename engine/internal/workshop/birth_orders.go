package workshop

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"tns65/internal/db"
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

// ExecuteBirthOrders исполняет заказы рождения (шаг 4.1): analysis (анализ
// данных первичного этапа) и forge_plan (план ковки всей книги). Промпт
// собирается из world_meta (пролог, описание, синопсис), ответ слота пишется в
// checkpoint_json заказа и в world_meta ключом MetaKeyFor. world — хэндл core
// (очередь), forge — хэндл forge (world_meta). Слота нет (внешний пресет не
// подключён) — заказы остаются queued, ошибки нет (B-14). Отказ слота рождение
// не валит: attempts растёт, заказ возвращается в queued.
func ExecuteBirthOrders(world, forge *db.Handle) error {
	if world == nil || forge == nil {
		return errors.New("workshop: нет хэндла мира для заказов рождения")
	}
	for _, kind := range []Kind{KindAnalysis, KindForgePlan} {
		slot := slotForProvider(DefaultProvider)
		if slot == nil {
			return nil
		}

		id, ok, err := queuedBirthOrder(world, kind)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		prompt, err := birthOrderPrompt(forge, kind)
		if err != nil {
			return err
		}

		if _, err := world.Exec("workshop_queue",
			`UPDATE workshop_queue SET status = ?, started_at = ? WHERE id = ?`,
			string(StatusRunning), nowUTC(), id); err != nil {
			return err
		}

		// Исполнитель подчиняется планировщику: слот берётся только с разрешения
		// ядра (T-03-17), как и в attempt.
		release := scheduler().AcquireWorkshop()
		out, genErr := slot.Generate(context.Background(), string(kind), prompt)
		release()

		if genErr != nil {
			if _, err := world.Exec("workshop_queue",
				`UPDATE workshop_queue SET status = ?, started_at = NULL, attempts = attempts + 1 WHERE id = ?`,
				string(StatusQueued), id); err != nil {
				return err
			}
			continue
		}

		if _, err := world.Exec("workshop_queue",
			`UPDATE workshop_queue SET status = ?, finished_at = ?, checkpoint_json = ? WHERE id = ?`,
			string(StatusDone), nowUTC(), out, id); err != nil {
			return err
		}
		metaKey, ok := MetaKeyFor(kind)
		if !ok {
			continue
		}
		if _, err := forge.Exec("world_meta",
			`INSERT OR REPLACE INTO world_meta ("key", value) VALUES (?, ?)`, metaKey, strings.TrimSpace(out)); err != nil {
			return err
		}
	}
	return nil
}

// queuedBirthOrder ищет заказ вида kind в статусе queued; второго не бывает,
// повторная постановка не дублирует (шаг 4 шага T-02-11).
func queuedBirthOrder(h *db.Handle, kind Kind) (int64, bool, error) {
	var id int64
	err := h.QueryRow(`SELECT id FROM workshop_queue WHERE kind = ? AND status = ?`,
		string(kind), string(StatusQueued)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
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
