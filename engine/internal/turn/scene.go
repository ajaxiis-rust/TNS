package turn

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	"tns65/internal/book"
	"tns65/internal/db"
	"tns65/internal/selector"
)

// sceneSignKey — ключ world_meta со снимком признаков сцены (D-156): датчик
// сравнивает ход с предыдущим, а снимок переживает перезапуск станка.
const sceneSignKey = "scene_sign"

// sawConfigPath — путь станкового конфига с секцией saw: тот же config.yaml,
// что читает подтверждение смысла (T-03-04).
const sawConfigPath = "config.yaml"

// sceneStage — стадия границы сцены (D-156): место, день мира и состав деятелей
// сравниваются с предыдущим ходом. Смена признака обнуляет арку сцены, иначе
// арка растёт на тот же наклон, что и Пила. Снимок признаков пишется в
// world_meta (писатель forge), арка — в scene_arc (писатель core).
type sceneStage struct {
	db      *db.Handle // core: арка сцены в scene_arc.
	forge   *db.Handle // forge: снимок признаков в world_meta; nil — снимка нет.
	cfg     selector.SawConfig
	profile selector.Profile
}

func (*sceneStage) Name() string { return "scene" }

func (s *sceneStage) Run(_ context.Context, st *TurnState) error {
	prev, hasPrev := readSceneSign(s.forge)
	sign := sceneSignOfPrev(st, prev, hasPrev, s.db)
	d := selector.NewBoundaryDetector()
	if hasPrev {
		// Прошлый снимок — предыдущий ход: датчик сравнивает с ним, а не с пустотой.
		d.Check(prev)
	}
	b := d.Check(sign)
	st.SceneBoundary = b

	// Арка живёт на месте сцены: пока герой в нём, значение продолжается; смена
	// места — граница, и арка начинается заново.
	var arcDB *db.Handle
	if sign.Place != 0 {
		arcDB = s.db
	}
	arc := selector.NewSceneArc(sign.Place, arcDB)
	if b.Changed {
		_ = arc.Reset()
	} else {
		_ = arc.Grow(s.rise())
	}
	st.SceneArc = arc.Value()
	// Сбой вспомогательного сигнала ход не валит: граница и арка — советники,
	// как и Пила; ответ игроку важнее снимка для следующего хода.
	_ = writeSceneSign(s.forge, sign)
	return nil
}

// rise — наклон арки за ход: те же границы наклона и коэффициент профиля, что у
// Пилы (LT-09.2), — арка это второй сигнал той же формы.
func (s *sceneStage) rise() float64 {
	return s.cfg.RiseMin + (s.cfg.RiseMax-s.cfg.RiseMin)*selector.K(s.profile)
}

// sceneSignOf собирает признаки сцены хода: место — рамка сцены (его же пишет
// коммит в scenes.place_id), время — день мира (минуты одного дня границей не
// считаются), деятели — состав сцены (ближний круг плюс названные в реплике),
// цитата перемещения — намерение реплики.
func sceneSignOf(st *TurnState) selector.SceneSign {
	return sceneSignOfPrev(st, selector.SceneSign{}, false, nil)
}

// sceneSignOfPrev собирает признаки сцены с учётом прошлого снимка: состав
// сцены — ближний круг NPC плюс лица, названные в реплике (детект по леммам),
// глагол выбытия (смена положения или выбытие по состоянию — канон п.22,
// класс «умер») меняет состав, прочий глагол состояния — нет.
func sceneSignOfPrev(st *TurnState, prev selector.SceneSign, hasPrev bool, h *db.Handle) selector.SceneSign {
	sign := selector.SceneSign{
		Place: st.Prepath.Frame.HeroPlaceID,
		Time:  st.WorldMin / book.DayMinutes,
	}
	if st.Prepath.Intent.Name == "перемещение" {
		sign.Move = st.Prepath.Intent.Quote
	}
	if st.Roster != nil {
		sign.Participants = sceneParticipants(st, prev, hasPrev, h)
	}
	return sign
}

// sceneToken — слово реплики для детекции имён и глаголов смены.
type sceneToken struct {
	form  string
	lemma string
}

// sceneTokensOf разворачивает резку реплики в сегменты токенов: токены
// лемматизатора, иначе леммы, иначе слова реплики как есть.
func sceneTokensOf(st *TurnState) [][]sceneToken {
	var out [][]sceneToken
	for _, seg := range st.Cut.Segments {
		var toks []sceneToken
		if len(seg.Tokens) > 0 {
			for _, t := range seg.Tokens {
				toks = append(toks, sceneToken{form: t.Form, lemma: t.Lemma})
			}
		} else if len(seg.Lemmas) > 0 {
			for i, l := range seg.Lemmas {
				form := l
				if fields := strings.Fields(seg.Text); i < len(fields) {
					form = fields[i]
				}
				toks = append(toks, sceneToken{form: form, lemma: l})
			}
		}
		if len(toks) > 0 {
			out = append(out, toks)
		}
	}
	if len(out) == 0 && strings.TrimSpace(st.Input.PlayerText) != "" {
		var toks []sceneToken
		for _, w := range strings.Fields(st.Input.PlayerText) {
			w = strings.Trim(w, ".,!?;:…\"'«»()")
			if w != "" {
				toks = append(toks, sceneToken{form: w, lemma: w})
			}
		}
		if len(toks) > 0 {
			out = append(out, toks)
		}
	}
	return out
}

// normalizeSceneWord приводит слово к нижнему регистру и заменяет «ё» на «е».
func normalizeSceneWord(s string) string {
	return strings.NewReplacer("ё", "е").Replace(strings.ToLower(strings.TrimSpace(s)))
}

// departureVerbs — леммы и формы глаголов выбытия лица из активного состава
// сцены (канон п.22: покинул, ушёл, умер). Две группы: завершённые глаголы
// смены положения (отъехал, отбыл, выбежал) и выбытие по состоянию
// (отключился, заснул — деятель перестаёт действовать, как «умер» канона).
// Прочие глаголы состояния (ждёт, вскрикнул) состава не меняют.
var departureVerbs = map[string]bool{
	"покинуть": true, "уйти": true, "уехать": true, "умереть": true,
	"скончаться": true, "погибнуть": true,
	"покинул": true, "покинула": true, "ушёл": true, "ушел": true, "ушла": true,
	"умер": true, "умерла": true, "уехал": true, "уехала": true, "погиб": true,
	// завершённые глаголы смены положения.
	"отъехать": true, "отбыть": true, "убежать": true, "выйти": true,
	"выскользнуть": true, "отправиться": true, "удалиться": true,
	"отъехал": true, "отъехала": true, "отбыл": true, "отбыла": true,
	"убежал": true, "убежала": true, "вышел": true, "вышла": true,
	"выскользнул": true, "выскользнула": true, "отправился": true,
	"отправилась": true, "удалился": true, "удалилась": true,
	// выбытие по состоянию: деятель без сознания (продолжение класса «умер»).
	"отключиться": true, "заснуть": true,
	"отключился": true, "отключилась": true, "заснул": true, "заснула": true,
}

// stateExitVerbs — глаголы выбытия по состоянию: срабатывают только фразой с
// существительным («потерял сознание», «лишился чувств», «впал в
// беспамятство»), одиночный глагол слишком общий («потерял ключи»).
var stateExitVerbs = map[string]bool{
	"потерять": true, "потерял": true, "потеряла": true,
	"лишиться": true, "лишился": true, "лишилась": true,
	"впасть": true, "впал": true, "впала": true,
}

// stateExitNouns — существительные выбытия по состоянию: «потерял сознание»,
// «лишился чувств», «впал в беспамятство», «без сознания». Парой соседних
// токенов сегмента в любую сторону («сознание потерял»); «без» — только
// вперёд («без сознания»).
var stateExitNouns = map[string]bool{
	"сознание": true, "сознания": true, "беспамятство": true, "беспамятства": true,
	"чувств": true, "чувства": true, "чувство": true,
}

// stateExitPhrase сообщает, есть ли в сегменте фраза выбытия по состоянию.
// Глагол и существительное — в пределах двух токенов («потерял сознание»,
// «впал в беспамятство»), порядок любой («сознание потерял»); «без» —
// только впереди существительного («без сознания»).
func stateExitPhrase(seg []sceneToken) bool {
	norm := make([]string, 0, len(seg))
	for _, tok := range seg {
		if w := normalizeSceneWord(tok.lemma); w != "" {
			norm = append(norm, w)
		} else if w := normalizeSceneWord(tok.form); w != "" {
			norm = append(norm, w)
		}
	}
	for i, w := range norm {
		if w == "без" && i+1 < len(norm) && stateExitNouns[norm[i+1]] {
			return true
		}
		if !stateExitVerbs[w] {
			continue
		}
		for j := i + 1; j <= i+2 && j < len(norm); j++ {
			if stateExitNouns[norm[j]] {
				return true
			}
		}
		for j := i - 1; j >= i-2 && j >= 0; j-- {
			if stateExitNouns[norm[j]] {
				return true
			}
		}
	}
	return false
}

// sceneParticipants собирает состав сцены: ближний круг NPC (память встреч,
// иначе прошлый состав сцены) плюс лица, названные в реплике по леммам;
// названное с глаголом смены лицо состав покидает.
func sceneParticipants(st *TurnState, prev selector.SceneSign, hasPrev bool, h *db.Handle) []int64 {
	names := map[string]int64{}
	for _, npc := range st.Roster.NPCs {
		if npc.ID == heroCharacterID || npc.Name == "" {
			continue
		}
		for _, form := range []string{npc.Name, npc.NameActive, npc.NamePassive} {
			if key := normalizeSceneWord(form); key != "" {
				names[key] = npc.ID
			}
		}
	}

	named := make([]int64, 0)
	departed := map[int64]bool{}
	for _, seg := range sceneTokensOf(st) {
		var segNamed []int64
		hasDeparture := false
		for _, tok := range seg {
			if departureVerbs[normalizeSceneWord(tok.lemma)] || departureVerbs[normalizeSceneWord(tok.form)] {
				hasDeparture = true
			}
			for _, key := range []string{normalizeSceneWord(tok.lemma), normalizeSceneWord(tok.form)} {
				if id, ok := names[key]; ok {
					segNamed = append(segNamed, id)
				}
			}
		}
		if stateExitPhrase(seg) {
			hasDeparture = true
		}
		if len(segNamed) == 0 {
			continue
		}
		for _, id := range segNamed {
			named = append(named, id)
			if hasDeparture {
				departed[id] = true
			}
		}
	}

	cast := map[int64]bool{}
	if hasPrev {
		for _, id := range prev.Participants {
			cast[id] = true
		}
	} else if close, err := closeCircleIDs(h); err == nil {
		for _, npc := range st.Roster.NPCs {
			if npc.ID == heroCharacterID {
				continue
			}
			if close[npc.ID] {
				cast[npc.ID] = true
			}
		}
	}
	for _, id := range named {
		if departed[id] {
			delete(cast, id)
		} else {
			cast[id] = true
		}
	}

	out := make([]int64, 0, len(cast))
	for id := range cast {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// readSceneSign читает снимок признаков предыдущего хода; ключа нет, база не
// задана или значение испорчено — снимка нет (первый ход).
func readSceneSign(h *db.Handle) (selector.SceneSign, bool) {
	if h == nil {
		return selector.SceneSign{}, false
	}
	var raw string
	if err := h.QueryRow(`SELECT value FROM world_meta WHERE "key" = ?`, sceneSignKey).Scan(&raw); err != nil {
		return selector.SceneSign{}, false
	}
	var sign selector.SceneSign
	if err := json.Unmarshal([]byte(raw), &sign); err != nil {
		return selector.SceneSign{}, false
	}
	return sign, true
}

// writeSceneSign пишет снимок признаков сцены для следующего хода.
func writeSceneSign(h *db.Handle, sign selector.SceneSign) error {
	if h == nil {
		return nil
	}
	raw, err := json.Marshal(sign)
	if err != nil {
		return err
	}
	_, err = h.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES (?, ?)
		 ON CONFLICT("key") DO UPDATE SET value = excluded.value`,
		sceneSignKey, string(raw))
	return err
}

// heroProfile читает профиль психотипа героя готовым (LT-09.2): профилировщик не
// вызывается. Слоя нет или чтение не удалось — пустой профиль: K даёт середину.
func (p *Pipeline) heroProfile() selector.Profile {
	h := p.worldHandle()
	if h == nil {
		return nil
	}
	_, metrics, err := readProfileMetrics(h)
	if err != nil {
		return nil
	}
	return selector.Profile(metrics)
}

// sawConfig читает секцию saw станкового конфига (D-158): файла нет или секция
// испорчена — умолчания selector.DefaultSawConfig.
func (p *Pipeline) sawConfig() selector.SawConfig {
	cfg, err := selector.LoadSawConfig(sawConfigPath)
	if err != nil {
		return selector.DefaultSawConfig()
	}
	return cfg
}

// sawThreadOf — нить отношений хода (LT-09.3): лицо, с которым говорит герой.
// Названное в реплике лицо, иначе первое именованное лицо труппы; 0 — нити нет.
func sawThreadOf(st *TurnState) int64 {
	if st.Roster == nil {
		return 0
	}
	for _, npc := range detectMentions(*st.Roster, st.Input.PlayerText) {
		if npc.ID != heroCharacterID && !npc.Deity {
			return npc.ID
		}
	}
	for _, npc := range st.Roster.NPCs {
		if npc.ID != heroCharacterID && !npc.Deity && npc.Name != "" {
			return npc.ID
		}
	}
	return 0
}

// sawLinkOf — связь настроения реплики с психотипом (LT-09.9): настроение не
// задано — связи нет. Тип связи задаёт порог середины expressiveness (не ниже —
// эхо, ниже — контрапункт), а множитель наклона растёт линейно от веса:
// mult = 1 + 0.5·(w − 0.5), диапазон [0.75, 1.25]. Без настроения множитель не
// задан (0) — Пила берёт умолчание типа связи.
func sawLinkOf(st *TurnState) (selector.MoodLink, float64) {
	if st.Prepath.Mood == "" {
		return selector.MoodNeutral, 0
	}
	w := st.Psychotype["expressiveness"]
	if w >= 0.5 {
		return selector.MoodEcho, selector.MoodMultiplier(w)
	}
	return selector.MoodCounterpoint, selector.MoodMultiplier(w)
}
