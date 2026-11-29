package paganel

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"tns65/internal/censor"
	"tns65/internal/db"
	"tns65/internal/geo"
	"tns65/internal/llmparams"
	"tns65/internal/prompts"
)

// ForgeRole — роль слота ковки кольца Паганеля (tns65 swarm forge-ring).
const ForgeRole = "forge_ring"

// forgeLang — язык заводского Цензора ковки кольца.
const forgeLang = "ru"

// RingRadiusDays — радиус кольца для блужданий (W-05.6): около недели пути.
// Промоушен отклоняет место, дальше которого от героя больше этого радиуса.
const RingRadiusDays = 7.0

// Статусы записей ковки (W-05.9/W-05.10): черновик, испечённое, в перековку.
const (
	placeStatusDraft   = "draft"
	placeStatusBaked   = "baked"
	placeStatusReforge = "reforge"
)

// placeOriginPaganel — происхождение записей Паганеля (W-05.9).
const placeOriginPaganel = "paganel"

// forgedPlaceKind — род места для черновиков Паганеля: в схеме выхода модели
// рода нет, места Паганеля пишутся родом «место».
const forgedPlaceKind = "место"

// Slot — слот генерации ковки: по роли и промпту возвращает текст ответа.
// Внедряется конструктором NewForgeRing; nil — слот не подключён.
type Slot interface {
	Generate(ctx context.Context, role, prompt string) (string, error)
}

// Censor — словарный фильтр ковки (T-04-11); в проде censor.Check, в тестах
// подменяется параметром конструктора NewForgeRing.
type Censor interface {
	Check(text string) (bool, []string)
}

// censorAdapter — заводской Цензор ковки: единый фильтр пакета по словарю ru.
type censorAdapter struct{}

func (censorAdapter) Check(text string) (bool, []string) {
	return censor.Check(text, forgeLang)
}

// llmConfigPath — файл настроек запросов LLM (llm.gen_timeout), как в проводке
// cmd/tns65: процесс запускается из каталога поставки.
const llmConfigPath = "config.yaml"

// ForgeRing — ковка кольца (T-06-08) с явными зависимостями (T-24-01, D-007):
// слот модели и словарный цензор внедряются конструктором, глобальных тестовых
// точек входа нет. Forge пишет draft-записи, Promote продвигает их в baked.
type ForgeRing struct {
	h       *db.Handle
	slot    Slot
	cen     Censor
	timeout time.Duration // тайм-аут вызова модели; 0 — без дедлайна (D-004).
}

// NewForgeRing создаёт ковку кольца: h — хэндл мира (писатель forge), slot —
// слот модели, cen — словарный фильтр; nil-цензор заменяется заводским.
// Тайм-аут вызова модели — llm.gen_timeout из config.yaml (D-004).
func NewForgeRing(h *db.Handle, slot Slot, cen Censor) *ForgeRing {
	return newForgeRing(h, slot, cen, llmparams.LoadSettings(llmConfigPath).Timeout)
}

// newForgeRing создаёт ковку с явным тайм-аутом вызова модели (D-004).
func newForgeRing(h *db.Handle, slot Slot, cen Censor, timeout time.Duration) *ForgeRing {
	if cen == nil {
		cen = censorAdapter{}
	}
	return &ForgeRing{h: h, slot: slot, cen: cen, timeout: timeout}
}

// ForgedPlace — место в строгом JSON ковки кольца (T-06-08, шаг 1): имя, строка
// сути, хозяин, известность, направление словами и дистанция числом дней.
// Координаты назначает код от положения героя (принцип «код считает», W-20).
type ForgedPlace struct {
	Name         string  `json:"name"`
	Essence      string  `json:"essence"`
	Owner        string  `json:"owner"`
	Prominence   string  `json:"prominence"`
	Bearing      string  `json:"bearing"`
	DistanceDays float64 `json:"distance_days"`
}

// ForgedPath — путь в строгом JSON ковки кольца: концы именами мест, тип —
// тракт/река/море. Длину и трение считает код (W-20).
type ForgedPath struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type"`
}

// ForgeOutput — строгий JSON ковки кольца (T-06-08, шаг 1).
type ForgeOutput struct {
	Places []ForgedPlace `json:"places"`
	Paths  []ForgedPath  `json:"paths"`
}

// PromotionResult — итог промоушена draft → baked: сколько записей испечено,
// сколько отправлено в перековку (reforge).
type PromotionResult struct {
	Promoted int64 `json:"promoted"`
	Reforged int64 `json:"reforged"`
}

// defaultForgePrompt — дефолт промпта ковки кольца (без файла пакета): модель
// извлекает места и пути из голоса книги, называет направление словами и
// дистанцию числом дней; координаты модель не считает (W-20.2).
const defaultForgePrompt = "Ты — Паганель, ковка карты мира. Извлеки из голоса книги места и пути, включая неявные («к вечеру добрались до…»). {hero_place}Назови направление словами (север, северо-восток, восток, юго-восток, юг, юго-запад, запад, северо-запад) и дистанцию числом дней пути от героя; координаты не считай. Ответь строгим JSON без пояснений: {\"places\":[{\"name\":\"…\",\"essence\":\"…\",\"owner\":\"…\",\"prominence\":\"…\",\"bearing\":\"северо-запад\",\"distance_days\":2.5}],\"paths\":[{\"from\":\"…\",\"to\":\"…\",\"type\":\"trakt|river|sea\"}]}"

// ForgePrompt собирает промпт ковки кольца: модель извлекает места и пути из
// голоса книги, называет направление словами и дистанцию числом дней; координаты
// модель не считает (W-20.2).
func ForgePrompt(hero HeroPosition, h *db.Handle) string {
	placeName := ""
	if hero.PlaceID != 0 && h != nil {
		_ = h.QueryRow(`SELECT name FROM places WHERE id = ?`, hero.PlaceID).Scan(&placeName)
	}
	heroPlace := ""
	if placeName != "" {
		heroPlace = "Герой сейчас у места «" + placeName + "». "
	}
	return prompts.Render(ForgeRole, "forge_ring", defaultForgePrompt, map[string]any{"hero_place": heroPlace})
}

// Forge — ковка кольца (T-06-08, шаги 1–2): модель (слот) возвращает
// извлечённые места и пути строгим JSON, код назначает координаты от положения
// героя и пишет draft-записи в places/paths хэндлом forge (origin='paganel',
// status='draft'). Черновик сразу виден рантайму как состояние мира (W-05.9);
// литературную базу ковка не трогает. Мусорный ответ модели — отказ до записи.
func (fr *ForgeRing) Forge() (ForgeOutput, error) {
	if fr == nil || fr.h == nil {
		return ForgeOutput{}, errors.New("paganel: хэндл ковки не задан")
	}
	if fr.slot == nil {
		return ForgeOutput{}, errors.New("paganel: слот ковки кольца не подключён")
	}
	hero, err := ReadHeroPosition(fr.h)
	if err != nil {
		return ForgeOutput{}, err
	}
	norm, err := ReadDayNorm(fr.h)
	if err != nil {
		return ForgeOutput{}, err
	}

	ctx := context.Background()
	if fr.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, fr.timeout)
		defer cancel()
	}
	raw, err := fr.slot.Generate(ctx, ForgeRole, ForgePrompt(hero, fr.h))
	if err != nil {
		return ForgeOutput{}, err
	}
	var fo ForgeOutput
	if err := json.Unmarshal([]byte(raw), &fo); err != nil {
		return ForgeOutput{}, fmt.Errorf("paganel: выход ковки кольца не JSON: %w", err)
	}
	if err := validateForgeOutput(fo); err != nil {
		return ForgeOutput{}, err
	}
	if err := writeDrafts(fr.h, fo, hero, norm); err != nil {
		return ForgeOutput{}, err
	}
	return fo, nil
}

// validateForgeOutput проверяет строгий JSON ковки: у места имя, допустимое
// направление и неотрицательная дистанция; у пути концы и допустимый тип.
// Мусорный ответ — отказ (00-INDEX, «отказы модельных шагов»).
func validateForgeOutput(fo ForgeOutput) error {
	for _, p := range fo.Places {
		if strings.TrimSpace(p.Name) == "" {
			return errors.New("paganel: место без имени в выходе ковки")
		}
		if _, err := parseBearing(p.Bearing); err != nil {
			return err
		}
		if p.DistanceDays < 0 {
			return fmt.Errorf("paganel: место %q: distance_days = %v вне допустимого", p.Name, p.DistanceDays)
		}
	}
	for _, path := range fo.Paths {
		if strings.TrimSpace(path.From) == "" || strings.TrimSpace(path.To) == "" {
			return errors.New("paganel: путь без концов в выходе ковки")
		}
		if err := ValidPathType(path.Type); err != nil {
			return err
		}
	}
	return nil
}

// placeRef — место с координатами для разрешения концов пути.
type placeRef struct {
	id int64
	x  float64
	y  float64
}

// writeDrafts пишет draft-места и draft-пути хэндлом forge (W-05.9). Повторное
// имя не создаёт вторую строку: конфликт разрешает UNIQUE-индекс places.name
// (D-005), вставка берёт существующую строку — идемпотентность повторной ковки
// (T-06-08, «Проверка»); путь без известных концов не пишется.
func writeDrafts(forge *db.Handle, fo ForgeOutput, hero HeroPosition, norm float64) error {
	refs := make(map[string]placeRef, len(fo.Places))
	for _, p := range fo.Places {
		bearingDeg, _ := parseBearing(p.Bearing) // уже проверена validateForgeOutput
		x, y := placeCoords(hero.X, hero.Y, bearingDeg, p.DistanceDays, norm)
		res, err := forge.Exec("places",
			`INSERT INTO places (name, kind, x, y, origin, status) VALUES (?, ?, ?, ?, ?, ?)
			 ON CONFLICT(name) DO NOTHING`,
			p.Name, forgedPlaceKind, x, y, placeOriginPaganel, placeStatusDraft)
		if err != nil {
			return fmt.Errorf("paganel: записать место %q: %w", p.Name, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("paganel: место %q: %w", p.Name, err)
		}
		if n == 0 {
			id, ok, err := placeIDByName(forge, p.Name)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("paganel: место %q не найдено после конфликта имени", p.Name)
			}
			if x, y, err = readPlaceCoords(forge, id); err != nil {
				return err
			}
			refs[p.Name] = placeRef{id: id, x: x, y: y}
			continue
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("paganel: id места %q: %w", p.Name, err)
		}
		refs[p.Name] = placeRef{id: id, x: x, y: y}
	}

	for _, path := range fo.Paths {
		from, okFrom := refs[path.From]
		to, okTo := refs[path.To]
		if !okFrom || !okTo {
			continue
		}
		length := geo.Distance(geo.Place{X: from.x, Y: from.y}, geo.Place{X: to.x, Y: to.y})
		if _, err := forge.Exec("paths",
			`INSERT INTO paths (from_place_id, to_place_id, type, length_km, friction, origin, status)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			from.id, to.id, path.Type, length, TypeFriction(path.Type), placeOriginPaganel, placeStatusDraft); err != nil {
			return fmt.Errorf("paganel: записать путь %q→%q: %w", path.From, path.To, err)
		}
	}
	return nil
}

// Promote — промоушен draft → baked (T-06-08, шаг 3, W-05.10): кодом при
// следующей ковке. Место проходит словарную цензуру (T-04-11) и проверку
// координат в пределах кольца; уникальность имени держит UNIQUE-индекс
// places.name (D-005). Отклонённое получает status='reforge' и уходит в
// перековку. Пути (тип проверен при записи) продвигаются сразу. Хэндл — forge:
// пишет только places/paths, литературную базу не трогает.
func (fr *ForgeRing) Promote() (PromotionResult, error) {
	if fr == nil || fr.h == nil {
		return PromotionResult{}, errors.New("paganel: хэндл ковки не задан")
	}
	hero, err := ReadHeroPosition(fr.h)
	if err != nil {
		return PromotionResult{}, err
	}
	norm, err := ReadDayNorm(fr.h)
	if err != nil {
		return PromotionResult{}, err
	}
	cen := fr.cen
	if cen == nil {
		cen = censorAdapter{}
	}

	var result PromotionResult

	rows, err := fr.h.Query(`SELECT id, name, x, y FROM places WHERE status = ?`, placeStatusDraft)
	if err != nil {
		return result, fmt.Errorf("paganel: черновики мест: %w", err)
	}
	type draftPlace struct {
		id   int64
		name string
		x    float64
		y    float64
	}
	var drafts []draftPlace
	for rows.Next() {
		var d draftPlace
		var x, y sql.NullFloat64
		if err := rows.Scan(&d.id, &d.name, &x, &y); err != nil {
			rows.Close()
			return result, fmt.Errorf("paganel: строка черновика места: %w", err)
		}
		d.x, d.y = x.Float64, y.Float64
		drafts = append(drafts, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("paganel: черновики мест: %w", err)
	}

	for _, d := range drafts {
		status := placeStatusBaked
		switch {
		case !censorPass(cen, d.name):
			status = placeStatusReforge
		case daysToHero(hero, d.x, d.y, norm) > RingRadiusDays:
			status = placeStatusReforge
		}
		if _, err := fr.h.Exec("places",
			`UPDATE places SET status = ? WHERE id = ?`, status, d.id); err != nil {
			return result, fmt.Errorf("paganel: продвинуть место %d: %w", d.id, err)
		}
		if status == placeStatusReforge {
			result.Reforged++
		} else {
			result.Promoted++
		}
	}

	res, err := fr.h.Exec("paths",
		`UPDATE paths SET status = ? WHERE status = ?`, placeStatusBaked, placeStatusDraft)
	if err != nil {
		return result, fmt.Errorf("paganel: продвинуть пути: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		result.Promoted += n
	}
	return result, nil
}

// censorPass — словарная цензура текста (T-04-11): fail-closed, запретная лемма
// отклоняет запись.
func censorPass(cen Censor, text string) bool {
	if cen == nil {
		return true
	}
	ok, _ := cen.Check(text)
	return ok
}

// placeIDByName возвращает id места по имени; false — места нет.
func placeIDByName(h *db.Handle, name string) (int64, bool, error) {
	var id int64
	err := h.QueryRow(`SELECT id FROM places WHERE name = ? LIMIT 1`, name).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("paganel: читать место %q: %w", name, err)
	}
	return id, true, nil
}

// daysToHero — дни пути от героя до точки по геодезии и норме дня (оценка без
// известного пути, W-06.3).
func daysToHero(hero HeroPosition, x, y, norm float64) float64 {
	return geo.Distance(geo.Place{X: hero.X, Y: hero.Y}, geo.Place{X: x, Y: y}) / norm
}

// placeCoords назначает координаты места от положения героя по направлению и
// дистанции в днях (T-06-08, шаг 1, W-20): дистанция переводится в километры
// нормой дня, направление — азимут в градусах; долгота масштабируется косинусом
// широты. Дни в базу не пишутся.
func placeCoords(heroX, heroY, bearingDeg, distanceDays, norm float64) (float64, float64) {
	km := distanceDays * norm
	rad := bearingDeg * math.Pi / 180
	latRad := heroY * math.Pi / 180

	const kmPerDegLat = 110.574
	kmPerDegLon := 111.320 * math.Cos(latRad)

	dxDeg := km * math.Sin(rad) / kmPerDegLon
	dyDeg := km * math.Cos(rad) / kmPerDegLat
	return heroX + dxDeg, heroY + dyDeg
}

// bearingDeg — азимут русских слов направлений (0 — север, по часовой).
var bearingDeg = map[string]float64{
	"север":        0,
	"северовосток": 45,
	"восток":       90,
	"юговосток":    135,
	"юг":           180,
	"югозапад":     225,
	"запад":        270,
	"северозапад":  315,
}

// parseBearing разбирает русское направление модели (словами) в азимут градусов;
// вне списка восьми направлений — отказ.
func parseBearing(s string) (float64, error) {
	key := strings.ToLower(strings.TrimSpace(s))
	key = strings.ReplaceAll(key, "-", "")
	key = strings.ReplaceAll(key, " ", "")
	if deg, ok := bearingDeg[key]; ok {
		return deg, nil
	}
	return 0, fmt.Errorf("paganel: направление %q вне списка (север/восток/юг/запад и промежуточные)", s)
}
