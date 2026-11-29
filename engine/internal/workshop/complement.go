package workshop

import (
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"

	"tns65/internal/db"
	"tns65/internal/prompts"
	"tns65/internal/version"
)

//go:embed data/arcs.json
var arcsJSON []byte

// Arc — строка реестра arcs.json: требуемая арка и допустимые архетипы Юнга
// (B-12, T-05-02).
type Arc struct {
	Arc        string   `json:"arc"`
	Archetypes []string `json:"archetypes"`
}

// LoadArcs читает встроенный реестр драматических арок (12 арок с допустимыми
// архетипами). Файл живёт у владельца — workshop — и встроен в бинарник, поэтому
// в установленной поставке отдельный файл исходников не нужен (D-011).
func LoadArcs() ([]Arc, error) {
	var arcs []Arc
	if err := json.Unmarshal(arcsJSON, &arcs); err != nil {
		return nil, fmt.Errorf("workshop: arcs.json: %w", err)
	}
	return arcs, nil
}

// ComplementPayload — payload заказа complement (T-05-02, шаг 1): требуемая
// арка из arcs.json и сцена-источник спроса.
type ComplementPayload struct {
	Arc     string `json:"arc"`
	SceneID int64  `json:"scene_id"`
}

// EnsureComplementOrder ставит заказ complement (шаг 2), когда под требуемую
// арку нет подходящей карточки: подходящая — карточка characters, чей архетип
// входит в archetypes арки. Заказ ставится только на тяжёлой ступени паузы;
// повторная постановка того же спроса не создаёт дубль. Возвращает true, если
// заказ стоит в очереди после вызова.
func EnsureComplementOrder(h *db.Handle, arc Arc, sceneID int64, pause PauseStep) (bool, error) {
	if pause != PauseHeavy {
		return false, nil
	}
	ok, err := hasCardForArc(h, arc)
	if err != nil {
		return false, err
	}
	if ok {
		return false, nil
	}

	payload := ComplementPayload{Arc: arc.Arc, SceneID: sceneID}
	raw, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}
	var n int
	if err := h.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE kind = ? AND status = 'queued' AND payload_json = ?`,
		string(KindComplement), string(raw)).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	if err := Enqueue(h, KindComplement, StepHeavy, DefaultProvider, payload); err != nil {
		return false, err
	}
	return true, nil
}

// EnsureComplementDemand — доукомплектация пачки на ступени паузы (T-21-10):
// на тяжёлой ступени воркер сверяет реестр арок с пачкой и ставит заказ
// complement на каждую арку без подходящей карточки. Источник спроса — текущая
// открытая сцена: без открытой сцены доковывать нечего. Возвращает число арок,
// по которым заказ стоит в очереди; повтор тика дублей не создаёт.
func EnsureComplementDemand(h *db.Handle, arcs []Arc, pause PauseStep) (int, error) {
	if pause != PauseHeavy {
		return 0, nil
	}
	sceneID, err := openSceneID(h)
	if err != nil {
		return 0, err
	}
	if sceneID == 0 {
		return 0, nil
	}
	var placed int
	for _, a := range arcs {
		ok, err := EnsureComplementOrder(h, a, sceneID, pause)
		if err != nil {
			return placed, err
		}
		if ok {
			placed++
		}
	}
	return placed, nil
}

// ReconcileComplement снимает заказы complement, чей спрос исчез (шаг 3):
// сцена-источник закрыта или арка покрыта подходящей карточкой. Снятый заказ
// переходит в status=cancelled и недокованная карточка в пачку не появляется.
func ReconcileComplement(h *db.Handle, arcs []Arc) error {
	rows, err := h.Query(`SELECT id, payload_json FROM workshop_queue WHERE kind = ? AND status = 'queued'`,
		string(KindComplement))
	if err != nil {
		return err
	}
	type pending struct {
		id      int64
		payload string
	}
	var pend []pending
	for rows.Next() {
		var p pending
		if err := rows.Scan(&p.id, &p.payload); err != nil {
			_ = rows.Close()
			return err
		}
		pend = append(pend, p)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	for _, p := range pend {
		var payload ComplementPayload
		if err := json.Unmarshal([]byte(p.payload), &payload); err != nil {
			return err
		}
		active, err := sceneActive(h, payload.SceneID)
		if err != nil {
			return err
		}
		covered, err := arcCovered(h, arcs, payload.Arc)
		if err != nil {
			return err
		}
		if !active || covered {
			if _, err := h.Exec("workshop_queue",
				`UPDATE workshop_queue SET status = ? WHERE id = ?`,
				string(StatusCancelled), p.id); err != nil {
				return err
			}
		}
	}
	return nil
}

// openSceneID — текущая открытая сцена мира, источник спроса на доковку;
// 0 — открытой сцены нет.
func openSceneID(h *db.Handle) (int64, error) {
	var id int64
	err := h.QueryRow(`SELECT id FROM scenes WHERE status = 'open' ORDER BY id DESC LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return id, nil
}

// sceneActive сообщает, активна ли сцена-источник спроса: активна только open;
// закрытая или отсутствующая сцена спроса не держит.
func sceneActive(h *db.Handle, sceneID int64) (bool, error) {
	var status string
	err := h.QueryRow(`SELECT status FROM scenes WHERE id = ?`, sceneID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return status == "open", nil
}

// arcCovered сообщает, покрыта ли арка подходящей карточкой characters.
func arcCovered(h *db.Handle, arcs []Arc, arcName string) (bool, error) {
	for _, a := range arcs {
		if a.Arc == arcName {
			return hasCardForArc(h, a)
		}
	}
	return false, nil
}

// hasCardForArc сообщает, есть ли в characters карточка, чей архетип входит в
// archetypes арки.
func hasCardForArc(h *db.Handle, arc Arc) (bool, error) {
	rows, err := h.Query(`SELECT card_json FROM characters`)
	if err != nil {
		return false, err
	}
	defer rows.Close()

	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return false, err
		}
		var c struct {
			Archetype string `json:"archetype"`
		}
		if err := json.Unmarshal([]byte(raw), &c); err != nil {
			return false, err
		}
		for _, a := range arc.Archetypes {
			if c.Archetype == a {
				return true, nil
			}
		}
	}
	return false, rows.Err()
}

// ForgeCardRole — роль слота задачи ковки карточки (tns65 swarm forge-card).
const ForgeCardRole = "forge-card"

// ForgeCardKind — kind записей artifact и forge_log о ковке карточки.
const ForgeCardKind = "forge-card"

// defaultForgeCardPrompt — дефолт промпта ковки карточки (без файла пакета).
const defaultForgeCardPrompt = `{"task":"forge-card","arc":"{arc}","scene_id":"{scene_id}","pythia":""}`

// ForgeCardPrompt строит промпт задачи ковки карточки: требуемая арка,
// сцена-источник спроса и контракт вывода со схемой карточки (МК-4.1). Оценка
// Пифии добавляется задачей T-05-03.
func ForgeCardPrompt(p ComplementPayload) string {
	prompt := prompts.Render(ForgeCardRole, "forge_card", defaultForgeCardPrompt, map[string]any{
		"arc":      p.Arc,
		"scene_id": p.SceneID,
	})
	return withJSONContract(prompt, forgeCardFields())
}

// forgeCardFields — схема ответа карточки для контракта промпта: поля карточки и
// обязательные три слоя пачки P1.
func forgeCardFields() []FieldSpec {
	return []FieldSpec{
		{Name: "psychotype", Type: "string"},
		{Name: "estate", Type: "string"},
		{Name: "archetype", Type: "string"},
		{Name: "voice", Type: "string"},
		{Name: "appearance", Type: "string"},
		{Name: "weight", Type: "number"},
		{Name: "layers", Type: "object", Note: "три обязательных слоя: state (health 0–100, skills — 9 навыков, memory {halfLifeDays, similarityThreshold, maxMemoryEntries}), economy (stats — 6 статов, vices — 8 пороков, temperament — 4 гумора), hidden (psychotype, motives — пустой список допустим)"},
	}
}

// RunForgeCard — однозадачная задача ковки карточки (шаг 4): модель по арке и
// оценке Пифии варит карточку; результат — артефакт в литературной базе и строка
// forge_log (писатель forge). Карточка валидируется теми же правилами, что и
// пачка P1 (три слоя, T-02-06); карточка без слоя отвергается.
func RunForgeCard(ctx context.Context, literary *db.Handle, payload ComplementPayload) (string, error) {
	if slotForProvider(DefaultProvider) == nil {
		return "", errors.New("workshop: слот ковки карточки не подключён")
	}
	ctx, cancel := slotContext(ctx)
	defer cancel()
	out, err := GenerateWithRetry(ctx, literary, GenerateOptions{
		Role:       ForgeCardRole,
		Lang:       "ru",
		Provider:   DefaultProvider,
		JSONOutput: true,
	}, func(_ int, _ string) string { return ForgeCardPrompt(payload) })
	if err != nil {
		return "", err
	}
	var raw json.RawMessage
	if err := ParseJSONOutput(out, &raw); err != nil {
		return "", err
	}
	card := string(raw)
	if err := validateCard(card); err != nil {
		return "", err
	}

	checksum := fmt.Sprintf("%x", sha256.Sum256([]byte(card)))
	now := nowUTC()
	err = literary.Tx(db.WriterForge, func(tx *db.Tx) error {
		if _, err := tx.Exec("artifact",
			`INSERT INTO artifact (kind, path, checksum) VALUES (?, ?, ?)`,
			ForgeCardKind, fmt.Sprintf("cards/complement-%d.json", payload.SceneID), checksum); err != nil {
			return err
		}
		_, err := tx.Exec("forge_log",
			`INSERT INTO forge_log (kind, task, status, started_at, finished_at, log_path, package_version) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			ForgeCardKind, ForgeCardRole, "done", now, now, "", version.Version)
		return err
	})
	if err != nil {
		return "", err
	}
	return card, nil
}

// WriteComplementCard — ядро пишет готовую карточку в characters оперативной
// базы (шаг 5). Имя NPC, как и в пачке, остаётся пустым (B-05.3). В живом ходе
// карточки не куются — постановку исполнения закрывает исполнитель очереди.
func WriteComplementCard(world *db.Handle, cardJSON string) error {
	var c forgeCard
	if err := json.Unmarshal([]byte(cardJSON), &c); err != nil {
		return fmt.Errorf("workshop: карточка не JSON: %w", err)
	}
	if c.Psychotype == "" || c.Estate == "" {
		return errors.New("workshop: карточка без психотипа или сословия")
	}
	_, err := world.Exec("characters",
		`INSERT INTO characters (name, psychotype, estate, card_json) VALUES (?, ?, ?, ?)`,
		"", c.Psychotype, c.Estate, cardJSON)
	return err
}

// WriteComplementCardIfAbsent пишет карточку в characters, если карточки той же
// арки (архетипа) ещё нет: повторная попытка заказа не плодит дубли.
func WriteComplementCardIfAbsent(world *db.Handle, cardJSON string) error {
	var c forgeCard
	if err := json.Unmarshal([]byte(cardJSON), &c); err != nil {
		return fmt.Errorf("workshop: карточка не JSON: %w", err)
	}
	rows, err := world.Query(`SELECT card_json FROM characters`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		var have forgeCard
		if err := json.Unmarshal([]byte(raw), &have); err != nil {
			return fmt.Errorf("workshop: карточка characters не JSON: %w", err)
		}
		if have.Archetype != "" && have.Archetype == c.Archetype {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return WriteComplementCard(world, cardJSON)
}

// forgeCard — карточка, сваренная задачей ковки; слои — контракт пачки P1 (B-07).
type forgeCard struct {
	Psychotype string     `json:"psychotype"`
	Estate     string     `json:"estate"`
	Archetype  string     `json:"archetype"`
	Voice      string     `json:"voice"`
	Appearance string     `json:"appearance"`
	Weight     float64    `json:"weight"`
	Backstory  string     `json:"backstory,omitempty"`
	Layers     cardLayers `json:"layers"`
}

type cardLayers struct {
	State   *cardStateLayer   `json:"state"`
	Economy *cardEconomyLayer `json:"economy"`
	Hidden  *cardHiddenLayer  `json:"hidden"`
}

type cardStateLayer struct {
	Health int            `json:"health"`
	Skills map[string]int `json:"skills"`
	Memory cardMemory     `json:"memory"`
}

type cardMemory struct {
	HalfLifeDays        float64 `json:"halfLifeDays"`
	SimilarityThreshold float64 `json:"similarityThreshold"`
	MaxMemoryEntries    int     `json:"maxMemoryEntries"`
}

type cardEconomyLayer struct {
	Stats       map[string]int     `json:"stats"`
	Vices       map[string]int     `json:"vices"`
	Temperament map[string]float64 `json:"temperament"`
}

type cardHiddenLayer struct {
	Psychotype string   `json:"psychotype"`
	Motives    []string `json:"motives"`
}

// validateCard проверяет карточку теми же правилами, что и пачка P1 (B-07,
// T-02-06): три слоя на месте, состояние 0–100 и девять навыков, шесть статов,
// восемь пороков, четыре гумора, память заполнена, скрытый слой с психотипом и
// явными пустыми мотивами. Карточка без слоя отвергается.
func validateCard(raw string) error {
	var c forgeCard
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return fmt.Errorf("workshop: карточка не JSON: %w", err)
	}
	if c.Archetype == "" {
		return errors.New("workshop: карточка без архетипа")
	}
	l := c.Layers
	if l.State == nil || l.Economy == nil || l.Hidden == nil {
		return errors.New("workshop: карточка без слоёв")
	}
	if l.State.Health < 0 || l.State.Health > 100 {
		return fmt.Errorf("workshop: здоровье вне 0–100: %d", l.State.Health)
	}
	if got := len(l.State.Skills); got != 9 {
		return fmt.Errorf("workshop: навыков %d, want 9", got)
	}
	if l.State.Memory.HalfLifeDays <= 0 || l.State.Memory.SimilarityThreshold <= 0 || l.State.Memory.MaxMemoryEntries <= 0 {
		return errors.New("workshop: параметры памяти не заполнены")
	}
	if got := len(l.Economy.Stats); got != 6 {
		return fmt.Errorf("workshop: статов %d, want 6", got)
	}
	if got := len(l.Economy.Vices); got != 8 {
		return fmt.Errorf("workshop: пороков %d, want 8", got)
	}
	if got := len(l.Economy.Temperament); got != 4 {
		return fmt.Errorf("workshop: гуморов %d, want 4", got)
	}
	if l.Hidden.Psychotype == "" {
		return errors.New("workshop: скрытый слой без психотипа")
	}
	if l.Hidden.Motives == nil {
		return errors.New("workshop: скрытый слой без мотивов")
	}
	return nil
}
