package turn

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"tns65/internal/db"
	"tns65/internal/workshop"
)

// fakeCensor — подставной Цензор живого хода: запоминает проверенные тексты.
type fakeCensor struct {
	ok      bool
	hits    []string
	checked []string
}

func (f *fakeCensor) Check(text string) (bool, []string) {
	f.checked = append(f.checked, text)
	return f.ok, f.hits
}

// newCensorWorld — мир с рейтингом цензуры в world_meta.censorship (писатель
// forge); возвращает хэндл core для чтения стадией.
func newCensorWorld(t *testing.T, rating string) *db.Handle {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world(alpha).db")
	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(raw, "world", "shared"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate: %v", err)
	}
	_ = raw.Close()

	forge, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(forge): %v", err)
	}
	rawVal, err := json.Marshal(rating)
	if err != nil {
		t.Fatalf("marshal rating: %v", err)
	}
	if _, err := forge.Exec("world_meta",
		`INSERT INTO world_meta ("key", value) VALUES ('censorship', ?)`, string(rawVal)); err != nil {
		_ = forge.Close()
		t.Fatalf("INSERT world_meta.censorship: %v", err)
	}
	_ = forge.Close()

	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	t.Cleanup(func() { _ = core.Close() })
	return core
}

// TestCensorStageChecksReply — T-37-02: ступень после execute проверяет ответ
// игроку; брак уводит ход на запасную запись и путь fallback.
func TestCensorStageChecksReply(t *testing.T) {
	t.Run("чистый ответ проходит без изменений", func(t *testing.T) {
		fake := &fakeCensor{ok: true}
		st := &TurnState{Reply: "Ветер трогает паруса.", Path: pathWeaver}
		if err := (&censorStage{censor: fake}).Run(context.Background(), st); err != nil {
			t.Fatalf("censor: %v", err)
		}
		if len(fake.checked) != 1 || fake.checked[0] != "Ветер трогает паруса." {
			t.Fatalf("цензор проверил %v, want ответ хода", fake.checked)
		}
		if st.Reply != "Ветер трогает паруса." || st.Path != pathWeaver || st.Degraded {
			t.Fatalf("ход изменён: reply=%q path=%q degraded=%v", st.Reply, st.Path, st.Degraded)
		}
	})

	t.Run("брак уводит на fallback", func(t *testing.T) {
		fake := &fakeCensor{ok: false, hits: []string{"блядь"}}
		st := &TurnState{Reply: "Блядская дорога.", Path: pathWeaver,
			Candidates: []SedimentCandidate{{TurnID: 1, Kind: BranchWeaver}}}
		if err := (&censorStage{censor: fake}).Run(context.Background(), st); err != nil {
			t.Fatalf("censor: %v", err)
		}
		if st.Reply != fallbackReply {
			t.Fatalf("reply = %q, want fallback %q", st.Reply, fallbackReply)
		}
		if st.Path != "fallback" {
			t.Fatalf("path = %q, want fallback", st.Path)
		}
		if !st.Degraded || st.DegradeReason != "censor" {
			t.Fatalf("деградация = %v/%q, want true/censor", st.Degraded, st.DegradeReason)
		}
		if len(st.Candidates) != 0 {
			t.Fatalf("брак оставлен кандидатом в оседание: %+v", st.Candidates)
		}
	})

	t.Run("слеш-команда не цензурится", func(t *testing.T) {
		fake := &fakeCensor{ok: false}
		cmd := Command{Name: "/статус"}
		st := &TurnState{Command: &cmd, Reply: "/статус", Path: "command"}
		if err := (&censorStage{censor: fake}).Run(context.Background(), st); err != nil {
			t.Fatalf("censor: %v", err)
		}
		if len(fake.checked) != 0 {
			t.Fatalf("слеш-команда ушла в цензора: %v", fake.checked)
		}
		if st.Reply != "/статус" {
			t.Fatalf("reply команды = %q, want /статус", st.Reply)
		}
	})

	t.Run("готовая запасная запись не перепроверяется", func(t *testing.T) {
		fake := &fakeCensor{ok: false}
		st := &TurnState{Reply: fallbackReply, Path: "fallback"}
		if err := (&censorStage{censor: fake}).Run(context.Background(), st); err != nil {
			t.Fatalf("censor: %v", err)
		}
		if len(fake.checked) != 0 {
			t.Fatalf("fallback-запись ушла в цензора: %v", fake.checked)
		}
	})
}

// TestCensorStageInRegistry — T-37-02: стадия цензуры стоит в реестре сразу
// после execute и до коммита, поэтому брак не попадает в turns и scenes.
func TestCensorStageInRegistry(t *testing.T) {
	p, _ := newTestPipeline(t)
	names := stageNames(p)
	idx := func(name string) int {
		for i, n := range names {
			if n == name {
				return i
			}
		}
		t.Fatalf("стадия %q не найдена в реестре: %v", name, names)
		return -1
	}
	exec, censor, commit := idx("execute"), idx("censor"), idx("commit")
	if censor != exec+1 {
		t.Fatalf("цензор на позиции %d, want сразу после execute (%d): %v", censor, exec+1, names)
	}
	if censor >= commit {
		t.Fatalf("цензор на позиции %d, want до commit (%d)", censor, commit)
	}
}

// TestCensorStageProfileByWorldRating — T-37-02: профиль словаря выбирается по
// рейтингу мира: 16+ ловит слово stoplist_16.txt, 18+ — только базу, 21+ — свой
// пустой в поставке словарь; недоступный профиль — fail-closed.
func TestCensorStageProfileByWorldRating(t *testing.T) {
	packDir := filepath.Join(engineRootForTest(t), "packs", "ru")
	if _, err := os.Stat(filepath.Join(packDir, "lemmatizer", "tns65-lemmaru")); err != nil {
		t.Skip("бинарник лемматизатора недоступен — профиль по реальному словарю не проверяется")
	}

	for _, tc := range []struct {
		name     string
		rating   string
		reply    string
		rejected bool
	}{
		{"16+ ловит слово профиля 16+", workshop.Rating16Plus, "Он назвал тебя дебилом и засмеялся", true},
		{"16+ пропускает чистую прозу", workshop.Rating16Plus, "Он смотрит на тебя у ворот", false},
		{"18+ ловит слово базы", workshop.Rating18Plus, "Он сказал сука громко", true},
		{"18+ пропускает слово профиля 16+", workshop.Rating18Plus, "Он назвал тебя дебилом и засмеялся", false},
		{"21+ пропускает всё", workshop.Rating21Plus, "Он сказал сука дебил громко", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newCensorWorld(t, tc.rating)
			st := &TurnState{Reply: tc.reply, Path: pathWeaver}
			stage := &censorStage{db: h, packDir: packDir}
			if err := stage.Run(context.Background(), st); err != nil {
				t.Fatalf("censor: %v", err)
			}
			if tc.rejected {
				if st.Reply != fallbackReply || st.Path != "fallback" || !st.Degraded {
					t.Fatalf("брак не уведён на fallback: reply=%q path=%q degraded=%v",
						st.Reply, st.Path, st.Degraded)
				}
			} else if st.Reply != tc.reply || st.Path != pathWeaver || st.Degraded {
				t.Fatalf("чистый ответ изменён: reply=%q path=%q degraded=%v",
					st.Reply, st.Path, st.Degraded)
			}
		})
	}

	t.Run("недоступный профиль — fail-closed", func(t *testing.T) {
		h := newCensorWorld(t, workshop.Rating16Plus)
		st := &TurnState{Reply: "Он смотрит на тебя у ворот", Path: pathWeaver}
		stage := &censorStage{db: h, packDir: t.TempDir()}
		if err := stage.Run(context.Background(), st); err != nil {
			t.Fatalf("censor: %v", err)
		}
		if st.Reply != fallbackReply || st.Path != "fallback" {
			t.Fatalf("без профиля ответ прошёл: reply=%q path=%q", st.Reply, st.Path)
		}
	})
}
