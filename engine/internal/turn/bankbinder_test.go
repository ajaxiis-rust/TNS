package turn

import (
	"context"
	"strings"
	"testing"

	"tns65/internal/bank"
	"tns65/internal/selector"
)

// TestBankBinderClosesForm — адаптер биндера банка закрывает токены формы
// лицами и местом сцены, а незакрытые токены гасит (D-111).
func TestBankBinderClosesForm(t *testing.T) {
	roster := Roster{
		NPCs:   []NPC{{ID: 1, Name: "Иван", Role: "кузнец"}},
		Places: []Place{{ID: 10, Name: "город"}},
	}
	binder := NewBankBinder()
	binder.Attach(&roster, "Иван у ворот", &Place{ID: 10, Name: "город"})

	got := binder.Bind("[NPCname] ждёт тебя у [PLACE]. [NPCroleDeity]")
	if strings.ContainsAny(got, "[]") {
		t.Fatalf("в тексте остались токены-заменители: %q", got)
	}
	if !strings.Contains(got, "Иван") || !strings.Contains(got, "город") {
		t.Fatalf("факты сцены не подставлены: %q", got)
	}

	// До привязки форма фактов не несёт: токены гасятся, а не отдаются игроку.
	fresh := NewBankBinder()
	if text := fresh.Bind("[NPCname] молчит."); strings.ContainsAny(text, "[]") {
		t.Fatalf("токены до привязки не погашены: %q", text)
	}
}

// TestBankScenePattern — узор сцены для банка: структурный ключ (место и тип
// сцены) и теги сцены для выбора записи; биндер получает факты хода.
func TestBankScenePattern(t *testing.T) {
	binder := NewBankBinder()
	st := &TurnState{
		Input: TurnInput{PlayerText: "Иван у ворот"},
		Prepath: Prepath{
			Intent: Intent{Name: "торг"},
			Frame:  SceneFrame{HeroPlaceID: 10, HeroPlaceName: "город"},
		},
		Roster: &Roster{NPCs: []NPC{{ID: 1, Name: "Иван"}}},
	}

	pattern := bankScene(binder, st, []string{"торг", "сенсорика"})
	if pattern.Location != "город" || pattern.SceneType != "торг" {
		t.Fatalf("ключ узора = %q|%q, want город|торг", pattern.Location, pattern.SceneType)
	}
	tags := pattern.Tags()
	for _, want := range []string{"торг", "сенсорика", "город"} {
		if !containsString(tags, want) {
			t.Fatalf("теги узора = %v, want тег %q", tags, want)
		}
	}
	if got := binder.Bind("[PLACE] и [NPCname]"); got != "город и Иван" {
		t.Fatalf("биндер узора отдал %q, want «город и Иван»", got)
	}
}

// TestExecuteBankSubstitutesFacts — путь Челнока на конвейере отдаёт запись банка
// с подставленными фактами сцены, растит таблицу выдач и кэш узоров (D-110, D-111).
func TestExecuteBankSubstitutesFacts(t *testing.T) {
	f := newCompositionFixture(t)
	if _, err := f.litForge.Exec("bank_pool",
		`INSERT INTO bank_pool (kind, text, lang, tags, trust_level, origin, created_at)
		 VALUES ('routine', '[NPCname] ждёт у [PLACE].', 'ru', 'торг', 2, 'seed', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("seed bank_pool: %v", err)
	}

	cache, recent, tags := bank.NewPatternCache(), bank.NewRecent(), bank.NewTagIndex()
	binder := NewBankBinder()
	shuttle := bank.New(f.litReader, nil, nil, binder,
		bank.WithPatternCache(cache), bank.WithRecent(recent), bank.WithTagIndex(tags),
		bank.WithUsageWriter(f.litForge))

	st := &TurnState{
		Input: TurnInput{PlayerText: "Иван у ворот"},
		Prepath: Prepath{
			Intent: Intent{Name: "торг"},
			Frame:  SceneFrame{HeroPlaceID: 10, HeroPlaceName: "город"},
		},
		Roster: &Roster{NPCs: []NPC{{ID: 1, Name: "Иван"}}},
	}
	if err := (&executeStage{bank: shuttle, binder: binder}).Run(context.Background(), st); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if st.Reply != "Иван ждёт у город." {
		t.Fatalf("ответ Челнока = %q, want форму с подставленными фактами", st.Reply)
	}
	var usage int
	if err := f.litReader.QueryRow(`SELECT usage_count FROM bank_pool WHERE id = 1`).Scan(&usage); err != nil {
		t.Fatalf("SELECT usage_count: %v", err)
	}
	if usage != 1 {
		t.Fatalf("usage_count записи = %d, want 1 (счётчик выдач растёт)", usage)
	}

	// Повтор сцены идёт через кэш узоров, а не обычный выбор по тегам.
	pattern := bank.ScenePattern{Location: "город", SceneType: "торг", SceneTags: []string{"торг"}}
	if !shuttle.PatternKnown(pattern) {
		t.Fatal("узор сцены не записан из стадии исполнения")
	}
}

// TestSelectStageRepeatableAsksPatternCache — решающее правило «сцена
// повторяема» спрашивает кэш узоров (D-110): сцена с эмоцией, уже отданная
// банком из кэша, идёт путём Челнока, а не Ткача.
func TestSelectStageRepeatableAsksPatternCache(t *testing.T) {
	f := newCompositionFixture(t)
	if _, err := f.litForge.Exec("bank_pool",
		`INSERT INTO bank_pool (kind, text, lang, tags, trust_level, origin, created_at)
		 VALUES ('routine', 'Торг идёт своим чередом.', 'ru', 'торг', 2, 'seed', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("seed bank_pool: %v", err)
	}
	shuttle := bank.New(f.litReader, nil, nil, nil, bank.NewState().Options()...)
	stage := &selectStage{bank: shuttle}

	st := &TurnState{
		Input: TurnInput{PlayerText: "Я злюсь и торгуюсь."},
		Prepath: Prepath{
			Intent: Intent{Name: "торг"},
			Mood:   "ярость", // эмоция: свои сигналы Селектора дают Ткача.
			Frame:  SceneFrame{HeroPlaceID: 10, HeroPlaceName: "город"},
		},
	}
	if isRepeatable(st) {
		t.Fatal("эмоциональная сцена не должна быть повторяемой по своим сигналам")
	}
	if stage.repeatable(st) {
		t.Fatal("узор не отдан из кэша, а сцена уже повторяема")
	}

	// Промах узора и повтор: попадание из кэша растит счётчик узора.
	pattern := bankPattern(st, sceneTags(st))
	if _, err := shuttle.PickScene(pattern); err != nil {
		t.Fatalf("первый PickScene: %v", err)
	}
	if _, err := shuttle.PickScene(pattern); err != nil {
		t.Fatalf("повтор PickScene: %v", err)
	}
	if !shuttle.PatternKnown(pattern) || shuttle.PatternHits(pattern) == 0 {
		t.Fatalf("узор не отдан из кэша: known=%v hits=%d",
			shuttle.PatternKnown(pattern), shuttle.PatternHits(pattern))
	}
	if !stage.repeatable(st) {
		t.Fatal("решающее правило не спросило кэш узоров: сцена не повторяема")
	}

	// Повторяемое важнее эмоции — путь Челнока без слота.
	dec := selector.Select(selector.Input{Repeatable: stage.repeatable(st), Emotional: isEmotional(st)})
	if dec.Path != selector.PathBank || dec.Rule != selector.RuleRepeatable {
		t.Fatalf("решение = %s %s, want повторяемое → банк", dec.Path, dec.Rule.Name())
	}
}
