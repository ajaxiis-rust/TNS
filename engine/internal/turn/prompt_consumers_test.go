package turn

import (
	"context"
	"strings"
	"testing"
)

// TestSecretHintsPrompt — T-37-04 (§24): тайна с флагом «намекать» доходит до
// запроса Ткача строкой намёков, без флага — не доходит.
func TestSecretHintsPrompt(t *testing.T) {
	run := func(t *testing.T, sec Secret) string {
		t.Helper()
		p, path := newToolsPipeline(t)
		seedHeroBirthMeta(t, path, "аристократ")
		if _, err := p.DB.Exec("characters",
			`INSERT INTO characters (id, name, psychotype, estate, card_json) VALUES (3, 'Иван', 'ENTJ', 'купец', '{}')`); err != nil {
			t.Fatalf("insert characters: %v", err)
		}
		if err := NewSecrets(p.DB).Assign(3, sec); err != nil {
			t.Fatalf("Assign: %v", err)
		}
		st := &TurnState{
			Input: TurnInput{SessionID: 1, PlayerText: "Я подхожу к Ивану."},
			Path:  pathWeaver,
		}
		for _, stage := range []Stage{
			&troupeStage{db: p.DB},
			&secretStage{db: p.DB},
			&toolsStage{db: p.DB},
			&prepathStage{db: p.DB},
		} {
			if err := stage.Run(context.Background(), st); err != nil {
				t.Fatalf("%s: %v", stage.Name(), err)
			}
		}
		ch := make(chan string, 1)
		ch <- "Иван смотрит на тебя."
		close(ch)
		slot := &fakeProseSlot{ch: ch}
		if err := (&executeStage{weaver: slot}).Run(context.Background(), st); err != nil {
			t.Fatalf("execute: %v", err)
		}
		prompt := slot.lastPrompt()
		if prompt == "" {
			t.Fatal("слот не получил промпт")
		}
		return prompt
	}

	t.Run("флаг hint выводит намёк в промпт", func(t *testing.T) {
		prompt := run(t, Secret{Name: "переодетый принц", Hint: true})
		if !strings.Contains(prompt, "переодетый принц") {
			t.Fatalf("в промпте нет намёка на тайну: %q", prompt)
		}
		if !strings.Contains(prompt, "Иван") {
			t.Fatalf("в промпте не названо лицо тайны: %q", prompt)
		}
		if !strings.Contains(prompt, "не раскрывай") {
			t.Fatalf("в промпте нет запрета раскрывать тайну: %q", prompt)
		}
	})

	t.Run("без флага hint намёк не выводится", func(t *testing.T) {
		prompt := run(t, Secret{Name: "агент фракции", Hint: false, Reveal: true})
		if strings.Contains(prompt, "агент фракции") {
			t.Fatalf("тайна без флага hint попала в промпт: %q", prompt)
		}
	})
}

// TestHeroToolsPrompt — T-37-04 (§55): стартовый набор пишется событием мира
// hero_tools, событие add/remove меняет набор, а набор из рамки сцены попадает в
// запрос Ткача.
func TestHeroToolsPrompt(t *testing.T) {
	p, path := newToolsPipeline(t)
	seedHeroBirthMeta(t, path, "аристократ")

	if err := (&toolsStage{db: p.DB}).Run(context.Background(), &TurnState{}); err != nil {
		t.Fatalf("tools: %v", err)
	}
	var toolEvents int
	if err := p.DB.QueryRow(`SELECT COUNT(*) FROM events WHERE kind = ?`, toolEventKind).Scan(&toolEvents); err != nil {
		t.Fatalf("счёт событий hero_tools: %v", err)
	}
	if toolEvents == 0 {
		t.Fatal("стартовый набор не записан событием hero_tools")
	}

	payload := `{"add":[{"kind":"item","name":"ключ от кабинета"}],` +
		`"remove":[{"kind":"item","name":"родовая печать"}]}`
	if _, err := p.DB.Exec("events",
		`INSERT INTO events (day, kind, payload_json, source) VALUES (0, ?, ?, ?)`,
		toolEventKind, payload, "world"); err != nil {
		t.Fatalf("событие мира: %v", err)
	}

	st := &TurnState{
		Input: TurnInput{SessionID: 1, PlayerText: "Я осматриваюсь."},
		Path:  pathWeaver,
	}
	for _, stage := range []Stage{
		&toolsStage{db: p.DB},
		&prepathStage{db: p.DB},
	} {
		if err := stage.Run(context.Background(), st); err != nil {
			t.Fatalf("%s: %v", stage.Name(), err)
		}
	}
	ch := make(chan string, 1)
	ch <- "Комната молчит."
	close(ch)
	slot := &fakeProseSlot{ch: ch}
	if err := (&executeStage{weaver: slot}).Run(context.Background(), st); err != nil {
		t.Fatalf("execute: %v", err)
	}
	prompt := slot.lastPrompt()
	for _, want := range []string{"ключ от кабинета", "speech", "покровительство рода"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("в промпте нет опоры %q: %q", want, prompt)
		}
	}
	if strings.Contains(prompt, "родовая печать") {
		t.Fatalf("в промпте осталась утраченная опора: %q", prompt)
	}
}

// TestBodyStatePrompt — T-37-19 (D-200): строка телесного состояния героя из
// слоя state попадает в рамку сцены и промпт Ткача; тело в покое строки не даёт.
func TestBodyStatePrompt(t *testing.T) {
	run := func(t *testing.T, seed bodyStateSeed) string {
		t.Helper()
		p, _ := newTestPipeline(t)
		seedBodyState(t, p, seed)
		st := &TurnState{
			Input:    TurnInput{SessionID: 1, PlayerText: "Я осматриваюсь."},
			Path:     pathWeaver,
			WorldMin: 600,
		}
		if err := (&prepathStage{db: p.DB}).Run(context.Background(), st); err != nil {
			t.Fatalf("prepath: %v", err)
		}
		if st.Prepath.Frame.BodyState == "" {
			t.Fatal("рамка сцены не несёт строку телесного состояния")
		}
		ch := make(chan string, 1)
		ch <- "Тишина."
		close(ch)
		slot := &fakeProseSlot{ch: ch}
		if err := (&executeStage{weaver: slot}).Run(context.Background(), st); err != nil {
			t.Fatalf("execute: %v", err)
		}
		return slot.lastPrompt()
	}

	t.Run("здоровье 40 и усталость 65 — строка в промпте", func(t *testing.T) {
		prompt := run(t, bodyStateSeed{Health: 40, Fatigue: 65, Comfort: 100, Spirit: 100, AppliedMin: 600})
		if !strings.Contains(prompt, "Тело: здоровье 40 из 100, усталость 65 из 100") {
			t.Fatalf("в промпте нет строки телесного состояния: %q", prompt)
		}
	})

	t.Run("тело в покое — строки нет", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		seedBodyState(t, p, bodyStateSeed{Health: 100, Comfort: 100, Spirit: 100, AppliedMin: 600})
		st := &TurnState{
			Input:    TurnInput{SessionID: 1, PlayerText: "Я осматриваюсь."},
			Path:     pathWeaver,
			WorldMin: 600,
		}
		if err := (&prepathStage{db: p.DB}).Run(context.Background(), st); err != nil {
			t.Fatalf("prepath: %v", err)
		}
		if st.Prepath.Frame.BodyState != "" {
			t.Fatalf("тело в покое дало строку: %q", st.Prepath.Frame.BodyState)
		}
	})

	t.Run("строка хода перекрывает слой state", func(t *testing.T) {
		p, _ := newTestPipeline(t)
		seedBodyState(t, p, bodyStateSeed{Health: 100, Comfort: 100, Spirit: 100, AppliedMin: 600})
		const body = "Тело: здоровье 40 из 100, усталость 65 из 100, голод 0, жажда 0."
		st := &TurnState{
			Input:     TurnInput{SessionID: 1, PlayerText: "Я осматриваюсь."},
			Path:      pathWeaver,
			WorldMin:  600,
			BodyState: body,
		}
		if err := (&prepathStage{db: p.DB}).Run(context.Background(), st); err != nil {
			t.Fatalf("prepath: %v", err)
		}
		if st.Prepath.Frame.BodyState != body {
			t.Fatalf("строка рамки = %q, want %q", st.Prepath.Frame.BodyState, body)
		}
	})
}
