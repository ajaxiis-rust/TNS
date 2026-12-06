package turn

import (
	"context"
	"encoding/json"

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
	sign := sceneSignOf(st)
	d := selector.NewBoundaryDetector()
	if prev, ok := readSceneSign(s.forge); ok {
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
// считаются), деятели — лица труппы, цитата перемещения — намерение реплики.
func sceneSignOf(st *TurnState) selector.SceneSign {
	sign := selector.SceneSign{
		Place: st.Prepath.Frame.HeroPlaceID,
		Time:  st.WorldMin / book.DayMinutes,
	}
	if st.Prepath.Intent.Name == "перемещение" {
		sign.Move = st.Prepath.Intent.Quote
	}
	if st.Roster != nil {
		sign.Participants = make([]int64, 0, len(st.Roster.NPCs))
		for _, npc := range st.Roster.NPCs {
			sign.Participants = append(sign.Participants, npc.ID)
		}
	}
	return sign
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
