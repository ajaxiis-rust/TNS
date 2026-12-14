package turn

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"tns65/internal/book"
	"tns65/internal/db"
	"tns65/internal/sediment"
	"tns65/internal/selector"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

// commitSceneTurn коммитит ход с заданной границей сцены и признаком закрытия
// главы, возвращает id строки turns.
func commitSceneTurn(t *testing.T, p *Pipeline, sessionID int64, reply string, boundary, chapterClosed bool) int64 {
	t.Helper()
	st := &TurnState{
		Input:         TurnInput{SessionID: sessionID, PlayerText: "ход", At: time.Now()},
		Reply:         reply,
		Path:          "fallback",
		Confirm:       Confirmation{Decision: DecisionConfirmed},
		Prepath:       Prepath{Frame: SceneFrame{HeroPlaceID: 0}, LexiconLoaded: true},
		SceneBoundary: selector.Boundary{Changed: boundary},
		ChapterClosed: chapterClosed,
	}
	if err := commitTurn(context.Background(), st, p.DB, ""); err != nil {
		t.Fatalf("commitTurn: %v", err)
	}
	var id int64
	if err := p.DB.QueryRow(`SELECT id FROM turns ORDER BY id DESC LIMIT 1`).Scan(&id); err != nil {
		t.Fatalf("id хода: %v", err)
	}
	return id
}

func sceneStatus(t *testing.T, p *Pipeline, id int64) string {
	t.Helper()
	var status string
	if err := p.DB.QueryRow(`SELECT status FROM scenes WHERE id = ?`, id).Scan(&status); err != nil {
		t.Fatalf("status сцены %d: %v", id, err)
	}
	return status
}

// TestCommitClosesScenesByBoundaryAndChapter — D-190: граница сцены закрывает
// прежние открытые сцены сессии; закрытие главы закрывает последнюю сцену.
func TestCommitClosesScenesByBoundaryAndChapter(t *testing.T) {
	p, _ := newTestPipeline(t)
	ch, err := book.OpenChapter(p.DB, 1, "2026-10-27T08:00:00Z")
	if err != nil {
		t.Fatalf("OpenChapter: %v", err)
	}

	commitSceneTurn(t, p, ch.SessionID, "первая сцена", false, false)
	if n := tableCount(t, p, "scenes"); n != 1 {
		t.Fatalf("сцен после первого хода = %d, want 1", n)
	}
	var firstID int64
	if err := p.DB.QueryRow(`SELECT id FROM scenes ORDER BY id LIMIT 1`).Scan(&firstID); err != nil {
		t.Fatalf("id первой сцены: %v", err)
	}
	if got := sceneStatus(t, p, firstID); got != "open" {
		t.Fatalf("статус первой сцены = %q, want open", got)
	}

	// Граница сцены: прежняя открытая сцена закрывается, новая остаётся open.
	commitSceneTurn(t, p, ch.SessionID, "вторая сцена", true, false)
	var secondID int64
	if err := p.DB.QueryRow(`SELECT id FROM scenes ORDER BY id DESC LIMIT 1`).Scan(&secondID); err != nil {
		t.Fatalf("id второй сцены: %v", err)
	}
	if got := sceneStatus(t, p, firstID); got != "closed" {
		t.Fatalf("статус сцены на границе = %q, want closed", got)
	}
	if got := sceneStatus(t, p, secondID); got != "open" {
		t.Fatalf("статус новой сцены = %q, want open", got)
	}

	// Закрытие главы закрывает последнюю сцену сессии.
	if err := ch.Close(p.DB, "2026-10-27T22:00:00Z"); err != nil {
		t.Fatalf("Chapter.Close: %v", err)
	}
	var open int
	if err := p.DB.QueryRow(`SELECT COUNT(*) FROM scenes WHERE session_id = ? AND status = 'open'`, ch.SessionID).Scan(&open); err != nil {
		t.Fatalf("COUNT(open): %v", err)
	}
	if open != 0 {
		t.Fatalf("открытых сцен после закрытия главы = %d, want 0", open)
	}
}

// TestClosedLiveSceneSedimentsToDone — D-190: живой ход сам закрывает сцену, и
// заказ оседания доходит до done конвейером без ручного UPDATE статуса.
func TestClosedLiveSceneSedimentsToDone(t *testing.T) {
	p, logPath := newTestPipeline(t)
	ch, err := book.OpenChapter(p.DB, 1, "2026-10-27T08:00:00Z")
	if err != nil {
		t.Fatalf("OpenChapter: %v", err)
	}

	commitSceneTurn(t, p, ch.SessionID, "Он шагает навстречу.", false, false)
	var sceneID, turnID int64
	if err := p.DB.QueryRow(`SELECT id, turn_id FROM scenes ORDER BY id DESC LIMIT 1`).Scan(&sceneID, &turnID); err != nil {
		t.Fatalf("сцена хода: %v", err)
	}
	if err := ch.Close(p.DB, "2026-10-27T22:00:00Z"); err != nil {
		t.Fatalf("Chapter.Close: %v", err)
	}
	if got := sceneStatus(t, p, sceneID); got != "closed" {
		t.Fatalf("статус живой сцены = %q, want closed", got)
	}

	payload, err := json.Marshal(workshop.SedimentOrderPayload{
		TurnID: turnID, SessionID: ch.SessionID, Kind: "bank", Tags: []string{"перемещение"},
	})
	if err != nil {
		t.Fatalf("payload: %v", err)
	}
	res, err := p.DB.Exec("workshop_queue",
		`INSERT INTO workshop_queue (kind, payload_json, status, resumable, attempts, created_at, not_before)
		 VALUES ('sediment', ?, 'queued', 0, 0, '1970-01-01T00:00:01Z', '1970-01-01T00:00:01Z')`,
		string(payload))
	if err != nil {
		t.Fatalf("INSERT workshop_queue: %v", err)
	}
	orderID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("order id: %v", err)
	}

	litPath := filepath.Join(filepath.Dir(logPath), "literary.db")
	raw, err := db.OpenWriter(litPath)
	if err != nil {
		t.Fatalf("OpenWriter(literary): %v", err)
	}
	if err := db.Migrate(raw, "literary", "shared"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate(literary): %v", err)
	}
	_ = raw.Close()
	lit, err := db.OpenWriterAs(litPath, db.DBLiterary, db.WriterSediment, p.Logger)
	if err != nil {
		t.Fatalf("OpenWriterAs(literary): %v", err)
	}
	defer lit.Close()

	slot := testkit.NewFakeSlot()
	slot.SetResponse("autocritic", `{"verdict":"clean"}`)
	pipeline := sediment.NewPipeline(testkit.NewFakeEmbed(), slot, passSedimentCensor{}, p.Logger)

	clk := testkit.NewClock()
	sched := workshop.NewScheduler(p.DB, clk, nil, p.Logger)
	sched.SetSedimentRunner(workshop.NewSedimentRunner(lit, pipeline))
	clk.Advance(time.Since(time.Unix(0, 0).UTC()) + 4*time.Hour)
	if err := sched.Run(context.Background(), true); err != nil {
		t.Fatalf("scheduler.Run: %v", err)
	}

	var status string
	if err := p.DB.QueryRow(`SELECT status FROM workshop_queue WHERE id = ?`, orderID).Scan(&status); err != nil {
		t.Fatalf("статус заказа: %v", err)
	}
	if status != string(workshop.StatusDone) {
		t.Fatalf("статус заказа оседания = %q, want done", status)
	}
	var sedimented int64
	if err := lit.QueryRow(`SELECT source_scene_id FROM sediment_scene`).Scan(&sedimented); err != nil {
		t.Fatalf("sediment_scene: %v", err)
	}
	if sedimented != sceneID {
		t.Fatalf("source_scene_id = %d, want %d", sedimented, sceneID)
	}
}
