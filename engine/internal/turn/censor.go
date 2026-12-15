package turn

import (
	"context"

	"tns65/internal/censor"
	"tns65/internal/db"
	"tns65/internal/selector"
	"tns65/internal/workshop"
)

// Censor — словарный фильтр цензуры живого хода (T-37-02): в проде профиль
// пакета по рейтингу мира, в тестах подменяется.
type Censor interface {
	Check(text string) (bool, []string)
}

// censorStage — цензорная ступень живого хода (D-209): после исполнения пути
// проверяет ответ игроку до коммита. Брак уводит ход на запасную запись и путь
// fallback; профиль словаря выбирается по рейтингу мира (world_meta.censorship).
type censorStage struct {
	db      *db.Handle // writer core: рейтинг мира в world_meta.censorship.
	packDir string     // каталог языкового пакета мира.
	censor  Censor     // тестовая подмена; nil — профиль по рейтингу мира.
}

func (*censorStage) Name() string { return "censor" }

func (s *censorStage) Run(_ context.Context, st *TurnState) error {
	if st.Command != nil || st.Reply == "" || st.Reply == fallbackReply {
		return nil
	}
	cen := s.censor
	if cen == nil {
		cen = censorProfile{packDir: s.packDir, rating: worldCensorRating(s.db)}
	}
	if ok, _ := cen.Check(st.Reply); ok {
		return nil
	}
	st.Reply = fallbackReply
	st.Path = string(selector.PathFallback)
	st.Degraded = true
	st.DegradeReason = "censor"
	// Бракованная ветка не становится кандидатом в оседание: в сцену уйдёт
	// запасная запись, а не отвергнутая проза.
	st.Candidates = nil
	return nil
}

// censorProfile — Цензор профиля рейтинга мира (T-37-02): словарь читается по
// профилю пакета (16+ — база + stoplist_16.txt, 18+ — база, 21+ — stoplist_21.txt),
// словарь и резидент лемматизатора кэширует censor.DefaultCache; отказ сборки —
// fail-closed.
type censorProfile struct {
	packDir string
	rating  string
}

func (c censorProfile) Check(text string) (bool, []string) {
	return censor.DefaultCache().CheckProfileIn(text, c.packDir, c.rating)
}

// worldCensorRating читает рейтинг цензуры мира из world_meta.censorship; нет
// записи или ошибка чтения — консервативный дефолт 16+ (как WorldRating).
func worldCensorRating(h *db.Handle) string {
	if h == nil {
		return workshop.Rating16Plus
	}
	rating, err := workshop.WorldRating(h)
	if err != nil || rating == "" {
		return workshop.Rating16Plus
	}
	return rating
}
