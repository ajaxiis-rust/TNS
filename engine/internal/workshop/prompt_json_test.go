package workshop_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"tns65/internal/db"
	"tns65/internal/workshop"
)

// promptSlot — слот-шпион: отвечает заготовкой роли и запоминает промпты роли,
// чтобы тест видел контракт JSON в самом промпте (МК-4.1).
type promptSlot struct {
	mu        sync.Mutex
	responses map[string]string
	prompts   map[string][]string
	calls     int
}

// newPromptSlot — пустой слот-шпион: роль без заготовки отвечает пустой строкой.
func newPromptSlot() *promptSlot {
	return &promptSlot{responses: map[string]string{}, prompts: map[string][]string{}}
}

// SetResponse задаёт ответ роли.
func (s *promptSlot) SetResponse(role, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.responses[role] = text
}

// Generate запоминает промпт роли и отдаёт заготовленный ответ.
func (s *promptSlot) Generate(_ context.Context, role, prompt string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	s.prompts[role] = append(s.prompts[role], prompt)
	return s.responses[role], nil
}

// Calls — число вызовов Generate.
func (s *promptSlot) Calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

// LastPrompt — последний промпт роли; пусто — роль не звалась.
func (s *promptSlot) LastPrompt(role string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.prompts[role]
	if len(list) == 0 {
		return ""
	}
	return list[len(list)-1]
}

// fencedJSON — ответ внешнего провайдера в живом виде: проза, markdown-ограждение
// и JSON-объект внутри.
func fencedJSON(prefix, body string) string {
	return prefix + "\n```json\n" + body + "\n```\nГотово."
}

// assertJSONContractPrompt — промпт роли несёт инструкцию JSON и поля схемы, но не
// рамку художественной прозы: JSON-роль не уходит в прозу (МК-4.1).
func assertJSONContractPrompt(t *testing.T, role, prompt string, fields ...string) {
	t.Helper()
	if prompt == "" {
		t.Fatalf("слот роли %s не звался", role)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(prompt), &m); err != nil {
		t.Fatalf("промпт %s не JSON-объект: %v: %s", role, err, prompt)
	}
	if contract, _ := m["output"].(string); contract == "" {
		t.Fatalf("промпт %s без контракта вывода: %s", role, prompt)
	}
	for _, want := range append([]string{"JSON", "без пояснений"}, fields...) {
		if !strings.Contains(prompt, want) {
			t.Fatalf("промпт %s без %q: %s", role, want, prompt)
		}
	}
	if strings.Contains(prompt, "художественная проза") {
		t.Fatalf("промпт %s несёт рамку прозы: %s", role, prompt)
	}
}

// TestJSONContract — МК-4.1: контракт требует строгий JSON, несёт схему полей,
// закрытый список значений и примечание; пустой тип — строка.
func TestJSONContract(t *testing.T) {
	contract := workshop.JSONContract([]workshop.FieldSpec{
		{Name: "mood"},
		{Name: "branches", Type: "object[]", Note: "ветки ответа"},
		{Name: "forecast", Values: []string{"echo", "contrapunt"}},
	})
	for _, want := range []string{
		"Ответь только JSON-объектом",
		"без markdown-ограждения",
		`"mood": string`,
		`"branches": object[]`,
		"Допустимые значения forecast: echo, contrapunt",
		"branches: ветки ответа",
	} {
		if !strings.Contains(contract, want) {
			t.Fatalf("контракт без %q:\n%s", want, contract)
		}
	}
}

// TestParseJSONOutput — МК-4.1: разбор снимает markdown-ограждение, берёт первый
// объект, пусто и мусор — ошибка.
func TestParseJSONOutput(t *testing.T) {
	type sample struct {
		Mood string `json:"mood"`
	}
	cases := []struct {
		name    string
		out     string
		want    string
		wantErr bool
	}{
		{name: "голый JSON", out: `{"mood":"спокойное"}`, want: "спокойное"},
		{name: "markdown-ограждение", out: "```json\n{\"mood\":\"спокойное\"}\n```", want: "спокойное"},
		{name: "проза по краям", out: "Вот ответ: {\"mood\":\"спокойное\"} — готово", want: "спокойное"},
		{name: "первый объект", out: `{"mood":"первый"} {"mood":"второй"}`, want: "первый"},
		{name: "пусто", out: "", wantErr: true},
		{name: "мусор", out: "не JSON вовсе", wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got sample
			err := workshop.ParseJSONOutput(c.out, &got)
			if c.wantErr {
				if err == nil {
					t.Fatalf("ParseJSONOutput(%q) без ошибки, want ошибку", c.out)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseJSONOutput(%q): %v", c.out, err)
			}
			if got.Mood != c.want {
				t.Fatalf("mood = %q, want %q", got.Mood, c.want)
			}
		})
	}
}

// TestComposeJSONContract — МК-4.1: промпт compose требует строгий JSON со схемой,
// а ответ провайдера в ограждении и с прозой по краям разбирается.
func TestComposeJSONContract(t *testing.T) {
	dir := t.TempDir()
	litPath := filepath.Join(dir, "literary.db")
	newDB(t, litPath, "literary")

	lit, err := db.OpenWriterAs(litPath, db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(literary): %v", err)
	}
	defer lit.Close()

	slot := newPromptSlot()
	slot.SetResponse(workshop.ComposeRole, fencedJSON("Вот разбор чанка:",
		`{"family_primary":"escape_liberation","pattern_secondary":"rescue","technique":"slow_revelation","moral_stance":"tragic","inversion":false}`))
	workshop.SetSlot(slot)
	defer workshop.SetSlot(nil)

	comp, err := workshop.Compose(context.Background(), lit, "They planned to escape and flee.", composeFamilies(), "escape_liberation")
	if err != nil {
		t.Fatalf("Compose(ограждение): %v", err)
	}
	if comp.Technique != "slow_revelation" || comp.MoralStance != "tragic" || comp.Inversion {
		t.Fatalf("композиция из ограждённого JSON = %+v, want slow_revelation/tragic/false", comp)
	}

	assertJSONContractPrompt(t, workshop.ComposeRole, slot.LastPrompt(workshop.ComposeRole),
		"family_primary", "technique", "slow_revelation", "moral_stance")
}

// TestGenerateJSONOutputNoFrame — МК-4.1: JSON-роль на ступени 1 не получает
// художественную рамку лестницы, прозаическая роль получает.
func TestGenerateJSONOutputNoFrame(t *testing.T) {
	dir := t.TempDir()
	litPath := filepath.Join(dir, "literary.db")
	newDB(t, litPath, "literary")

	lit, err := db.OpenWriterAs(litPath, db.DBLiterary, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(literary): %v", err)
	}
	defer lit.Close()

	const role = "json-role"
	slot := newPromptSlot()
	slot.SetResponse(role, `{"ok":true}`)
	workshop.SetSlot(slot)
	defer workshop.SetSlot(nil)

	out, err := workshop.GenerateWithRetry(context.Background(), lit, workshop.GenerateOptions{
		Role:       role,
		Lang:       "ru",
		Provider:   workshop.DefaultProvider,
		JSONOutput: true,
	}, func(_ int, _ string) string { return `{"task":"json-role"}` })
	if err != nil {
		t.Fatalf("GenerateWithRetry(JSONOutput): %v", err)
	}
	if out != `{"ok":true}` {
		t.Fatalf("выход слота = %q, want JSON-объект", out)
	}
	prompt := slot.LastPrompt(role)
	if !strings.Contains(prompt, `"task":"json-role"`) {
		t.Fatalf("промпт %s потерял базу: %s", role, prompt)
	}
	if strings.Contains(prompt, "художественная проза") {
		t.Fatalf("JSON-роль получила рамку прозы: %s", prompt)
	}
}
