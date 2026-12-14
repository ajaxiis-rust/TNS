package turn

import (
	"context"
	"strings"
	"time"

	"tns65/internal/llmparams"
	"tns65/internal/models"
)

// Путь Ткача (T-03-08, LT-01): генерация прозы слотом модели со стримингом чанков
// и порогом тишины. Мир считает код, модель проговаривает — промпт собирается из
// фактов сцены (уже закрытых биндером, без токенов-заменителей) и инструкций движка.

// pathWeaver — путь Ткача в конвейере: проза генерируется слотом модели.
const pathWeaver = "weaver"

// roleWeaver — роль слота Ткача в журнале вызовов (FIX-4).
const roleWeaver = "weaver"

// slotMeta — слот, знающий провайдера и остаток лимита из ответа (FIX-4).
// Метаданные пишутся в журнал вызовов вместе с вызовом слота.
type slotMeta interface {
	ProviderName() string
	LimitRemaining() string
}

// recordCall пишет строку вызова слота Ткача в журнал вызовов: время, роль,
// провайдер, длительность, ошибка и остаток лимита из ответа. Слот без
// метаданных провайдера (подставной в тестах) не пишется — журнал ведётся для
// сконфигурированного слота станка. Путь журнала берётся из настроек провайдеров
// хода (D-118), а не из пакетной переменной.
func (s *executeStage) recordCall(started time.Time, degraded bool) {
	meta, ok := s.weaver.(slotMeta)
	if !ok || meta.ProviderName() == "" {
		return
	}
	rec := models.CallRecord{
		TS:             started.UTC().Format(time.RFC3339),
		Role:           roleWeaver,
		Provider:       meta.ProviderName(),
		Calls:          1,
		DurationMS:     time.Since(started).Milliseconds(),
		LimitRemaining: meta.LimitRemaining(),
	}
	if degraded {
		rec.Error = "slot degraded"
	}
	_ = models.AppendCall(s.providers.CallJournal(), rec)
}

// SilenceThreshold — порог тишины Ткача (LT-14.1, T-03-08, шаг 3): «молчание» —
// ни одного нового чанка за это время от последнего чанка (или от старта, если
// чанков не было).
const SilenceThreshold = 60 * time.Second

// ProseSlot — слот прозы для пути Ткача: стриминг чанков построчно. Реализация в
// проде — models.Weaver, в тестах подменяется.
type ProseSlot interface {
	Stream(ctx context.Context, prompt string) (<-chan string, error)
}

// proseParamsSlot — слот, принимающий параметры генерации (T-37-07, П1): путь
// Ткача передаёт params, если слот их поддерживает; прочие слоты получают
// прежний Stream (пустые params — дефолт модели).
type proseParamsSlot interface {
	StreamParams(ctx context.Context, prompt string, params models.GenerateParams) (<-chan string, error)
}

// paramsForWeaver — параметры запроса Ткача по роли weaver из снимка настроек:
// состав роли главнее станковых llm: (llmparams.Resolve, как в мастерской).
func paramsForWeaver() models.GenerateParams {
	return llmparams.Params(roleWeaver)
}

// Clock — источник времени порога тишины: канал срабатывает по пересечении
// дедлайна на инжектируемых часах (testkit.Clock удовлетворяет контракту).
type Clock interface {
	After(d time.Duration) <-chan time.Time
}

// wallClock — реальные часы по умолчанию (когда тест не подставил testkit.Clock).
type wallClock struct{}

func (wallClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

// streamWeaver стримит чанки слота и применяет порог тишины: select по чанку и
// clock.After(SilenceThreshold). Каждый чанк уходит в onChunk до накопления
// (D-061): ответ доставляется по ходу генерации, а не после возврата конвейера.
// При молчании или отказе слота возвращает запасную запись fallback — ход не
// прерван; degraded помечает деградацию слота (молчание, отказ или пустой ответ).
func streamWeaver(ctx context.Context, slot ProseSlot, prompt string, clock Clock, fallback string, onChunk func(string)) (string, bool) {
	if ctx == nil {
		ctx = context.Background()
	}
	if slot == nil {
		return fallback, false
	}
	var (
		ch  <-chan string
		err error
	)
	if ps, ok := slot.(proseParamsSlot); ok {
		ch, err = ps.StreamParams(ctx, prompt, paramsForWeaver())
	} else {
		ch, err = slot.Stream(ctx, prompt)
	}
	if err != nil {
		return fallback, true
	}
	var b strings.Builder
	silence := clock.After(SilenceThreshold)
	for {
		select {
		case chunk, ok := <-ch:
			if !ok {
				if b.Len() == 0 {
					return fallback, true
				}
				return b.String(), false
			}
			if onChunk != nil {
				onChunk(chunk)
			}
			b.WriteString(chunk)
			// Порог отсчитывается от момента последнего чанка.
			silence = clock.After(SilenceThreshold)
		case <-silence:
			return fallback, true
		case <-ctx.Done():
			return fallback, true
		}
	}
}
