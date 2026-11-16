package birth

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"tns65/internal/db"
	"tns65/internal/psychotype"
	"tns65/internal/workshop"
)

// ErrAnalysisContract — JSON анализа не отвечает контракту шага 4.2: разбор
// строгий, невалидный анализ остаётся сырым в world_meta, таблицы не пишутся.
var ErrAnalysisContract = errors.New("birth: JSON анализа не отвечает контракту")

// analysisBankLimit — потолок строк одной категории банка из анализа: выход
// модели не раздувает банк.
const analysisBankLimit = 24

// Категории банка двойной природы (механика №24), которые приносит анализ.
const (
	BankClaim   = "claim"
	BankHook    = "hook"
	BankPromise = "promise"
)

// AnalysisPsychotype — психотип из анализа: код типа из 16, четыре оси и 14
// метрик в диапазоне [−1, 1].
type AnalysisPsychotype struct {
	Code    string             `json:"code"`
	Axes    map[string]float64 `json:"axes"`
	Metrics map[string]float64 `json:"metrics"`
}

// AnalysisVoice — голос, язык и повествование мира из анализа.
type AnalysisVoice struct {
	Voice     string `json:"voice"`
	Language  string `json:"language"`
	Narration string `json:"narration"`
}

// Analysis — контракт world_meta.analysis (шаг 4.2): профиль психотипа, голос
// мира и три категории банка — заявки, крючки, обещания.
type Analysis struct {
	Psychotype AnalysisPsychotype `json:"psychotype"`
	Voice      AnalysisVoice      `json:"voice"`
	Claims     []string           `json:"claims"`
	Hooks      []string           `json:"hooks"`
	Promises   []string           `json:"promises"`
}

// ParseAnalysis разбирает JSON анализа строго по контракту: код типа из 16,
// ровно четыре оси и 14 метрик пачки в [−1, 1], голос, язык и повествование
// заполнены, в каждой из трёх категорий банка есть строки. Разбор без LLM:
// markdown-ограждение и проза по краям ответа снимаются.
func ParseAnalysis(raw string) (Analysis, error) {
	var a Analysis
	if err := workshop.ParseJSONOutput(raw, &a); err != nil {
		return Analysis{}, fmt.Errorf("%w: %v", ErrAnalysisContract, err)
	}
	code, err := ParseCode(strings.TrimSpace(a.Psychotype.Code))
	if err != nil {
		return Analysis{}, fmt.Errorf("%w: %v", ErrAnalysisContract, err)
	}
	a.Psychotype.Code = code.String()
	if err := validateAnalysisProfile(a.Psychotype); err != nil {
		return Analysis{}, err
	}
	for _, f := range []struct {
		name  string
		value string
	}{
		{"voice", a.Voice.Voice},
		{"language", a.Voice.Language},
		{"narration", a.Voice.Narration},
	} {
		if strings.TrimSpace(f.value) == "" {
			return Analysis{}, fmt.Errorf("%w: пустое поле voice.%s", ErrAnalysisContract, f.name)
		}
	}
	a.Claims = trimBankItems(a.Claims)
	a.Hooks = trimBankItems(a.Hooks)
	a.Promises = trimBankItems(a.Promises)
	for _, c := range []struct {
		name  string
		items []string
	}{
		{BankClaim, a.Claims},
		{BankHook, a.Hooks},
		{BankPromise, a.Promises},
	} {
		if err := validateBankCategory(c.name, c.items); err != nil {
			return Analysis{}, err
		}
	}
	return a, nil
}

// validateAnalysisProfile сверяет оси и метрики с каноном birth/data/metrics.json:
// набор обязан совпасть точно, значения — лежать в [−1, 1].
func validateAnalysisProfile(p AnalysisPsychotype) error {
	for _, ax := range Axes {
		v, ok := p.Axes[ax.Name]
		if !ok {
			return fmt.Errorf("%w: нет оси %s", ErrAnalysisContract, ax.Name)
		}
		if v < -1 || v > 1 {
			return fmt.Errorf("%w: ось %s = %v вне [−1,1]", ErrAnalysisContract, ax.Name, v)
		}
	}
	if len(p.Axes) != len(Axes) {
		return fmt.Errorf("%w: осей %d, want %d", ErrAnalysisContract, len(p.Axes), len(Axes))
	}
	metrics, err := LoadMetrics()
	if err != nil {
		return fmt.Errorf("%w: канон метрик: %v", ErrAnalysisContract, err)
	}
	for _, m := range metrics {
		v, ok := p.Metrics[m.Name]
		if !ok {
			return fmt.Errorf("%w: нет метрики %s", ErrAnalysisContract, m.Name)
		}
		if v < -1 || v > 1 {
			return fmt.Errorf("%w: метрика %s = %v вне [−1,1]", ErrAnalysisContract, m.Name, v)
		}
	}
	if len(p.Metrics) != len(metrics) {
		return fmt.Errorf("%w: метрик %d, want %d", ErrAnalysisContract, len(p.Metrics), len(metrics))
	}
	return nil
}

// trimBankItems снимает пустые строки категории банка.
func trimBankItems(items []string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

// validateBankCategory проверяет, что категория банка не пуста и не раздута.
func validateBankCategory(name string, items []string) error {
	if len(items) == 0 {
		return fmt.Errorf("%w: пустая категория банка %s", ErrAnalysisContract, name)
	}
	if len(items) > analysisBankLimit {
		return fmt.Errorf("%w: категория банка %s: строк %d, предел %d",
			ErrAnalysisContract, name, len(items), analysisBankLimit)
	}
	return nil
}

// StoreAnalysis пишет разбор анализа (шаг 4.2): профиль психотипа — в
// player_profile, заявки/крючки/обещания — тремя категориями банка в
// book_claim, весовая матрица — в world_meta.psychotype_matrix. Профиль и банк
// пишет хэндл core, матрицу — хэндл forge. Ошибка контракта возвращается до
// записи: сырой анализ остаётся в world_meta, таблицы не меняются. Повторный
// разбор того же анализа не дублирует строки банка.
func StoreAnalysis(world, forge *db.Handle, raw string) (Analysis, error) {
	if world == nil || forge == nil {
		return Analysis{}, errors.New("birth: нет хэндла мира для разбора анализа")
	}
	a, err := ParseAnalysis(raw)
	if err != nil {
		return Analysis{}, err
	}
	axes, err := json.Marshal(a.Psychotype.Axes)
	if err != nil {
		return Analysis{}, fmt.Errorf("birth: собрать оси профиля: %w", err)
	}
	metrics, err := json.Marshal(a.Psychotype.Metrics)
	if err != nil {
		return Analysis{}, fmt.Errorf("birth: собрать метрики профиля: %w", err)
	}
	voice, err := json.Marshal(a.Voice)
	if err != nil {
		return Analysis{}, fmt.Errorf("birth: собрать голос мира: %w", err)
	}
	known, err := existingBankRows(world)
	if err != nil {
		return Analysis{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)

	if err := world.Tx(db.WriterCore, func(tx *db.Tx) error {
		if _, err := tx.Exec("player_profile",
			`INSERT OR REPLACE INTO player_profile (id, axes_json, metrics_json, type_code, voice_json, updated_at) VALUES (1, ?, ?, ?, ?, ?)`,
			string(axes), string(metrics), a.Psychotype.Code, string(voice), now); err != nil {
			return err
		}
		for _, row := range analysisBankRows(a) {
			if known[row.kind+"\x00"+row.text] {
				continue
			}
			if _, err := tx.Exec("book_claim",
				`INSERT INTO book_claim (text, vector_id, status, created_at, kind) VALUES (?, 0, 'proposed', ?, ?)`,
				row.text, now, row.kind); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return Analysis{}, err
	}

	list, err := LoadMetrics()
	if err != nil {
		return Analysis{}, fmt.Errorf("birth: канон метрик: %w", err)
	}
	names := make([]string, 0, len(list))
	for _, m := range list {
		names = append(names, m.Name)
	}
	matrix, err := json.Marshal(psychotype.MatrixOf(names, a.Psychotype.Metrics))
	if err != nil {
		return Analysis{}, fmt.Errorf("birth: собрать весовую матрицу: %w", err)
	}
	if _, err := forge.Exec("world_meta",
		`INSERT OR REPLACE INTO world_meta ("key", value) VALUES (?, ?)`,
		psychotype.MetaKey, string(matrix)); err != nil {
		return Analysis{}, err
	}
	return a, nil
}

// bankRow — строка банка из анализа.
type bankRow struct {
	kind string
	text string
}

// analysisBankRows разворачивает три категории анализа в строки банка.
func analysisBankRows(a Analysis) []bankRow {
	var rows []bankRow
	for _, c := range []struct {
		kind  string
		items []string
	}{
		{BankClaim, a.Claims},
		{BankHook, a.Hooks},
		{BankPromise, a.Promises},
	} {
		for _, item := range c.items {
			rows = append(rows, bankRow{kind: c.kind, text: item})
		}
	}
	return rows
}

// existingBankRows читает уже записанные строки трёх категорий банка: повторный разбор
// не дублирует их.
func existingBankRows(h *db.Handle) (map[string]bool, error) {
	rows, err := h.Query(`SELECT kind, text FROM book_claim WHERE kind IN (?, ?, ?)`,
		BankClaim, BankHook, BankPromise)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	known := map[string]bool{}
	for rows.Next() {
		var kind, text string
		if err := rows.Scan(&kind, &text); err != nil {
			return nil, err
		}
		known[kind+"\x00"+text] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return known, nil
}

// ReadAnalysis читает сырой анализ из world_meta; ключа нет — пустая строка.
func ReadAnalysis(h *db.Handle) (string, error) {
	var raw string
	err := h.QueryRow(`SELECT value FROM world_meta WHERE "key" = ?`, workshop.MetaKeyAnalysis).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(raw), nil
}
