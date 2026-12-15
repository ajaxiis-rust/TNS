package turn

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"tns65/internal/lemmarpc"
	"tns65/internal/selector"
)

// loadRealScenePackDir — каталог реального пакета ru от корня движка:
// словарь выбытия сцены читается из packs/ru/lexicon_scene.json.
func loadRealScenePackDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join("..", "..", "packs", "ru")
	if _, err := os.Stat(filepath.Join(dir, sceneDictFile)); err != nil {
		t.Fatalf("словарь сцены в пакете ru: %v", err)
	}
	return dir
}

// seedSceneCast сеет лица труппы и память встреч в core-базе мира.
func seedSceneCast(t *testing.T, w *sceneWorld, names map[int64]string, met []int64) {
	t.Helper()
	for id, name := range names {
		if _, err := w.core.Exec("characters",
			`INSERT INTO characters (id, name, psychotype, estate, card_json) VALUES (?, ?, 'ENTJ', 'купец', '{}')`,
			id, name); err != nil {
			t.Fatalf("insert characters %d: %v", id, err)
		}
	}
	for _, id := range met {
		if _, err := w.core.Exec("memory_topics",
			`INSERT INTO memory_topics (character_id, theme, weight, reinforced_at) VALUES (?, 'не заметил', 0, '2026-01-01T00:00:00Z')`,
			id); err != nil {
			t.Fatalf("insert memory_topics %d: %v", id, err)
		}
	}
}

// sceneTokens собирает сегменты резки из токенов лемматизатора.
func sceneTokens(pairs ...string) Cut {
	toks := make([]lemmarpc.Token, 0, len(pairs)/2)
	lemmas := make([]string, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		toks = append(toks, lemmarpc.Token{Form: pairs[i], Lemma: pairs[i+1]})
		lemmas = append(lemmas, pairs[i+1])
	}
	return Cut{Segments: []Segment{{Text: "реплика", Lemmas: lemmas, Tokens: toks}}}
}

// TestSceneCastCanon — состав сцены по канону п.22 (D-191): ближний круг NPC
// плюс лица, названные в реплике (детект по лемматизатору); глагол смены
// меняет состав и даёт границу, глагол состояния состав не меняет.
func TestSceneCastCanon(t *testing.T) {
	t.Run("ближний круг плюс названные в реплике по леммам", func(t *testing.T) {
		w := newSceneWorld(t, 10)
		seedSceneCast(t, w, map[int64]string{1: "Иван", 2: "Марья", 3: "Пётр"}, []int64{1})
		stage := &sceneStage{db: w.core, forge: w.forge, cfg: selector.DefaultSawConfig()}
		st := &TurnState{
			Input:   TurnInput{PlayerText: "Иду к Петру."},
			PackDir: loadRealScenePackDir(t),
			Roster: &Roster{NPCs: []NPC{
				{ID: 1, Name: "Иван"},
				{ID: 2, Name: "Марья"},
				{ID: 3, Name: "Пётр"},
			}},
			Cut: sceneTokens("Иду", "идти", "к", "к", "Петру", "пётр"),
		}
		if err := stage.Run(context.Background(), st); err != nil {
			t.Fatalf("scene: %v", err)
		}
		sign, ok := readSceneSign(w.forge)
		if !ok {
			t.Fatal("снимок сцены не записан")
		}
		want := []int64{1, 3}
		got := slices.Clone(sign.Participants)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("состав сцены = %v, want %v (ближний круг + названный)", got, want)
		}
	})

	t.Run("глагол состояния не меняет состав, уход меняет и даёт границу", func(t *testing.T) {
		w := newSceneWorld(t, 10)
		seedSceneCast(t, w, map[int64]string{1: "Иван", 2: "Марья"}, nil)
		stage := &sceneStage{db: w.core, forge: w.forge, cfg: selector.DefaultSawConfig()}
		roster := &Roster{NPCs: []NPC{{ID: 1, Name: "Иван"}, {ID: 2, Name: "Марья"}}}

		st := &TurnState{
			Input:   TurnInput{PlayerText: "Иван ждёт."},
			Roster:  roster,
			PackDir: loadRealScenePackDir(t),
			Cut:     sceneTokens("Иван", "иван", "ждёт", "ждать"),
		}
		if err := stage.Run(context.Background(), st); err != nil {
			t.Fatalf("scene первый ход: %v", err)
		}
		if st.SceneBoundary.Changed {
			t.Fatalf("первый ход дал границу: %+v", st.SceneBoundary)
		}
		sign, _ := readSceneSign(w.forge)
		if !slices.Equal(sign.Participants, []int64{1}) {
			t.Fatalf("состав после называния = %v, want [1]", sign.Participants)
		}

		// Глагол состояния: тот же деятель — состав не меняется, границы нет.
		st2 := &TurnState{
			Input:   TurnInput{PlayerText: "Иван ждёт."},
			Roster:  roster,
			PackDir: loadRealScenePackDir(t),
			Cut:     sceneTokens("Иван", "иван", "ждёт", "ждать"),
		}
		if err := stage.Run(context.Background(), st2); err != nil {
			t.Fatalf("scene state: %v", err)
		}
		if st2.SceneBoundary.Changed {
			t.Fatalf("глагол состояния дал границу: %+v", st2.SceneBoundary)
		}

		// Глагол смены: Иван ушёл — состав меняется, граница по участникам.
		st3 := &TurnState{
			Input:   TurnInput{PlayerText: "Иван ушёл."},
			Roster:  roster,
			PackDir: loadRealScenePackDir(t),
			Cut:     sceneTokens("Иван", "иван", "ушёл", "уйти"),
		}
		if err := stage.Run(context.Background(), st3); err != nil {
			t.Fatalf("scene leave: %v", err)
		}
		if !st3.SceneBoundary.Changed || st3.SceneBoundary.Reason != selector.ReasonParticipants {
			t.Fatalf("уход лица: %+v, want границу по участникам", st3.SceneBoundary)
		}
		sign, _ = readSceneSign(w.forge)
		if len(sign.Participants) != 0 {
			t.Fatalf("состав после ухода = %v, want пусто", sign.Participants)
		}
	})
}

// TestSceneExitVerbsCanon — расширение словаря выбытия (канон п.22): завершённые
// глаголы смены положения (отъехал, выбежал) и выбытие по состоянию
// (отключился, потерял сознание, без чувств) убирают лицо из активного состава
// и дают границу по участникам; «потерял» без существительного выбытия не даёт.
func TestSceneExitVerbsCanon(t *testing.T) {
	cases := []struct {
		name  string
		words []string
		exit  bool
	}{
		{"отъехал к ферме", []string{"отъехал", "отъехать"}, true},
		{"отправился домой", []string{"отправился", "отправиться"}, true},
		{"выскользнул из зала", []string{"выскользнул", "выскользнуть"}, true},
		{"отключился", []string{"отключился", "отключиться"}, true},
		{"заснул", []string{"заснул", "заснуть"}, true},
		{"потерял сознание", []string{"потерял", "потерять", "сознание", "сознание"}, true},
		{"лишился чувств", []string{"лишился", "лишиться", "чувств", "чувств"}, true},
		{"впал в беспамятство", []string{"впал", "впасть", "в", "в", "беспамятство", "беспамятство"}, true},
		{"без сознания", []string{"без", "без", "сознания", "сознание"}, true},
		{"потерял ключи", []string{"потерял", "потерять", "ключи", "ключ"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newSceneWorld(t, 10)
			seedSceneCast(t, w, map[int64]string{1: "Иван", 2: "Марья"}, nil)
			stage := &sceneStage{db: w.core, forge: w.forge, cfg: selector.DefaultSawConfig()}
			roster := &Roster{NPCs: []NPC{{ID: 1, Name: "Иван"}, {ID: 2, Name: "Марья"}}}

			// Первый ход: Иван назван — в составе.
			st := &TurnState{
				Input:   TurnInput{PlayerText: "Иван рядом."},
				Roster:  roster,
				PackDir: loadRealScenePackDir(t),
				Cut:     sceneTokens("Иван", "иван", "рядом", "рядом"),
			}
			if err := stage.Run(context.Background(), st); err != nil {
				t.Fatalf("scene первый ход: %v", err)
			}

			// Второй ход: глагол выбытия в сегменте с именем.
			words := append([]string{"Иван", "иван"}, tc.words...)
			st2 := &TurnState{
				Input:   TurnInput{PlayerText: "Иван " + tc.name + "."},
				Roster:  roster,
				PackDir: loadRealScenePackDir(t),
				Cut:     sceneTokens(words...),
			}
			if err := stage.Run(context.Background(), st2); err != nil {
				t.Fatalf("scene exit: %v", err)
			}
			changed := st2.SceneBoundary.Changed && st2.SceneBoundary.Reason == selector.ReasonParticipants
			if changed != tc.exit {
				t.Fatalf("«%s»: граница=%v (%+v), want exit=%v", tc.name, changed, st2.SceneBoundary, tc.exit)
			}
			sign, _ := readSceneSign(w.forge)
			hasIvan := slices.Contains(sign.Participants, int64(1))
			if hasIvan == tc.exit {
				t.Fatalf("«%s»: Иван в составе=%v, want %v", tc.name, hasIvan, !tc.exit)
			}
		})
	}
}

// TestSceneDictDegrades — пустой PackDir: словаря выбытия нет, детекция
// выбытия не срабатывает, ход не прерывается.
func TestSceneDictDegrades(t *testing.T) {
	w := newSceneWorld(t, 10)
	seedSceneCast(t, w, map[int64]string{1: "Иван", 2: "Марья"}, nil)
	stage := &sceneStage{db: w.core, forge: w.forge, cfg: selector.DefaultSawConfig()}
	roster := &Roster{NPCs: []NPC{{ID: 1, Name: "Иван"}, {ID: 2, Name: "Марья"}}}
	st := &TurnState{
		Input:  TurnInput{PlayerText: "Иван рядом."},
		Roster: roster,
		Cut:    sceneTokens("Иван", "иван", "рядом", "рядом"),
	}
	if err := stage.Run(context.Background(), st); err != nil {
		t.Fatalf("scene первый ход: %v", err)
	}
	st2 := &TurnState{
		Input:  TurnInput{PlayerText: "Иван ушёл."},
		Roster: roster,
		Cut:    sceneTokens("Иван", "иван", "ушёл", "уйти"),
	}
	if err := stage.Run(context.Background(), st2); err != nil {
		t.Fatalf("scene без словаря: %v", err)
	}
	if st2.SceneBoundary.Changed {
		t.Fatalf("без словаря граница не ожидалась: %+v", st2.SceneBoundary)
	}
	sign, _ := readSceneSign(w.forge)
	if !slices.Contains(sign.Participants, int64(1)) {
		t.Fatalf("без словаря состав = %v, want Иван в составе", sign.Participants)
	}
}

// TestMovementLexiconCanon — лексикон движка пополнен глаголами движения из
// канона п.22: «вышли», «прошли», «перешли», «проехали» (и их леммы) дают
// намерение «перемещение».
func TestMovementLexiconCanon(t *testing.T) {
	lex := loadRealLexicon(t)
	for _, words := range [][]string{
		{"вышли"}, {"прошли"}, {"перешли"}, {"проехали"},
		{"выйти"}, {"пройти"}, {"перейти"}, {"проехать"},
	} {
		if got := hypothesizeIntent(words, lex); got.Name != "перемещение" {
			t.Errorf("слова %v: намерение = %q, want перемещение", words, got.Name)
		}
	}
}
