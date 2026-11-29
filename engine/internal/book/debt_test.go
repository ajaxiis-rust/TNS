package book

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"tns65/internal/testkit"
)

// TestProposeClaimIdempotent — D-021: ночной тик не плодит предложения; уже
// предложенная и действующая заявки возвращаются без нового вызова слота.
func TestProposeClaimIdempotent(t *testing.T) {
	world := newClaimWorld(t, "Герой ищет дорогу домой.")
	embed := testkit.NewFakeEmbed()
	slot := testkit.NewFakeSlot()
	slot.SetResponse(ClaimProposalRole, proposalText)

	for i := 0; i < ClaimMinSessions; i++ {
		insertOpenSession(t, world)
	}

	first, err := ProposeClaim(context.Background(), world, slot, embed)
	if err != nil {
		t.Fatalf("ProposeClaim: %v", err)
	}
	second, err := ProposeClaim(context.Background(), world, slot, embed)
	if err != nil {
		t.Fatalf("ProposeClaim(повтор): %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("повторное предложение = id %d, want %d", second.ID, first.ID)
	}
	if slot.Calls() != 1 {
		t.Fatalf("вызовов слота = %d, want 1 (повтор не зовёт модель)", slot.Calls())
	}

	// Утверждённая заявка — действующая: новый тик её и возвращает.
	if err := ApproveClaim(world, first.ID); err != nil {
		t.Fatalf("ApproveClaim: %v", err)
	}
	cur, err := ProposeClaim(context.Background(), world, slot, embed)
	if err != nil {
		t.Fatalf("ProposeClaim(после утверждения): %v", err)
	}
	if cur.ID != first.ID || cur.Status != ClaimApproved {
		t.Fatalf("действующая заявка = %+v, want id %d approved", cur, first.ID)
	}
	if slot.Calls() != 1 {
		t.Fatalf("вызовов слота после утверждения = %d, want 1", slot.Calls())
	}
}

// TestWindowRawLogLatestSession — D-027: сырой лог читает только последнюю
// сессию и ограничен пределом окна.
func TestWindowRawLogLatestSession(t *testing.T) {
	world := newBookWorld(t)
	older := insertOpenSession(t, world)
	latest := insertOpenSession(t, world)

	if _, err := world.Exec("turns",
		`INSERT INTO turns (session_id, player_text, reply_text, saw_recommendation, trust_level, latency_ms, degraded) VALUES (?, 'старая реплика', 'старый ответ', 0, 1, 1, 0)`, older); err != nil {
		t.Fatalf("INSERT turns (older): %v", err)
	}
	if _, err := world.Exec("scenes",
		`INSERT INTO scenes (session_id, day, status, prose) VALUES (?, 1, 'closed', 'старая сцена')`, older); err != nil {
		t.Fatalf("INSERT scenes (older): %v", err)
	}
	if _, err := world.Exec("turns",
		`INSERT INTO turns (session_id, player_text, reply_text, saw_recommendation, trust_level, latency_ms, degraded) VALUES (?, 'новая реплика', 'новый ответ', 0, 1, 1, 0)`, latest); err != nil {
		t.Fatalf("INSERT turns (latest): %v", err)
	}

	win, err := OpenWindow(world, EntryBookButton)
	if err != nil {
		t.Fatalf("OpenWindow: %v", err)
	}
	if len(win.RawLog) != 2 {
		t.Fatalf("строк сырого лога = %d, want 2 (только последняя сессия)", len(win.RawLog))
	}
	if win.RawLog[0].Text != "новая реплика" || win.RawLog[1].Text != "новый ответ" {
		t.Fatalf("сырой лог = %+v, want реплику и ответ последней сессии", win.RawLog)
	}

	// Предел окна: больше rawLogLimit ходов — в лог попадают последние.
	for i := 0; i < rawLogLimit+5; i++ {
		if _, err := world.Exec("turns",
			`INSERT INTO turns (session_id, player_text, reply_text, saw_recommendation, trust_level, latency_ms, degraded) VALUES (?, 'реплика', 'ответ', 0, 1, 1, 0)`, latest); err != nil {
			t.Fatalf("INSERT turns (limit): %v", err)
		}
	}
	win, err = OpenWindow(world, EntryBookButton)
	if err != nil {
		t.Fatalf("OpenWindow(limit): %v", err)
	}
	if len(win.RawLog) != rawLogLimit*2 {
		t.Fatalf("строк сырого лога при переполнении = %d, want %d", len(win.RawLog), rawLogLimit*2)
	}
}

// TestWindowClaimDrift — D-021: полоса дайджеста несёт зазор «заявка ↔ книга».
func TestWindowClaimDrift(t *testing.T) {
	world := newBookWorld(t)
	embed := testkit.NewFakeEmbed()

	if _, err := SaveClaim(context.Background(), world, embed, claimText, ClaimApproved); err != nil {
		t.Fatalf("SaveClaim: %v", err)
	}
	seedAndPublishChapter(t, world, insertOpenSession(t, world), 1, "Глава 1")

	win, err := OpenWindow(world, EntryBookButton)
	if err != nil {
		t.Fatalf("OpenWindow: %v", err)
	}
	if win.ClaimDrift == nil {
		t.Fatal("ClaimDrift = nil, want зазор заявки и книги")
	}
	if *win.ClaimDrift < 0 {
		t.Fatalf("ClaimDrift = %v, want >= 0", *win.ClaimDrift)
	}
}

// TestBookConfigSections — D-026: секции wakeup/deepread читаются одним
// разбором; ключи из файла заменяют дефолты.
func TestBookConfigSections(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := "wakeup:\n  passive_timeout: 45s  # таймер\n\ndeepread:\n  confidence_threshold: 0.7\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	wake, err := LoadWakeConfig(path)
	if err != nil {
		t.Fatalf("LoadWakeConfig: %v", err)
	}
	if wake.PassiveTimeout != 45*time.Second {
		t.Fatalf("PassiveTimeout = %v, want 45s", wake.PassiveTimeout)
	}

	deep, err := LoadDeepReadConfig(path)
	if err != nil {
		t.Fatalf("LoadDeepReadConfig: %v", err)
	}
	if deep.ConfidenceThreshold != 0.7 {
		t.Fatalf("ConfidenceThreshold = %v, want 0.7", deep.ConfidenceThreshold)
	}
}

// TestSlotContextDeadline — D-028: контекст слота получает дедлайн.
func TestSlotContextDeadline(t *testing.T) {
	ctx, cancel := slotContext(context.Background())
	defer cancel()
	if _, ok := ctx.Deadline(); !ok {
		t.Fatal("slotContext без дедлайна")
	}
}
