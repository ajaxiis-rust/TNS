package turn

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"tns65/internal/db"
	"tns65/internal/psychotype"
)

// TestPsychotypeMatrixTurn — мир без матрицы: на входе хода матрица пуста, ход
// проходит (шаг 4.3).
func TestPsychotypeMatrixTurn(t *testing.T) {
	p, _ := newTestPipeline(t)

	st := p.newTurnState(TurnInput{SessionID: 1, PlayerText: "Я иду по дороге."}, time.Now())
	if st.Psychotype == nil {
		t.Fatal("матрица весов не инициализирована")
	}
	if len(st.Psychotype) != 0 {
		t.Fatalf("матрица без ключа world_meta = %v, want пусто", st.Psychotype)
	}

	out, err := p.Run(context.Background(), TurnInput{
		SessionID:  1,
		PlayerText: "Я иду по дороге к городу.",
		At:         time.Now(),
	})
	if err != nil {
		t.Fatalf("ход без матрицы: %v", err)
	}
	if out.ReplyText == "" {
		t.Fatal("reply_text пуст")
	}
}

// TestPsychotypeMatrixFromWorldMeta — матрица из world_meta.psychotype_matrix
// читается в состояние хода, и ход с ней проходит без изменений поведения.
func TestPsychotypeMatrixFromWorldMeta(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "world(beta).db")

	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(raw, "world", "shared"); err != nil {
		_ = raw.Close()
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := raw.Exec(`INSERT INTO world_meta ("key", value) VALUES (?, ?)`,
		psychotype.MetaKey, `{"extraversion": 0.75, "structure": 0.1}`); err != nil {
		_ = raw.Close()
		t.Fatalf("INSERT world_meta: %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	h, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs: %v", err)
	}
	defer h.Close()
	p := &Pipeline{DB: h}

	st := p.newTurnState(TurnInput{SessionID: 2, PlayerText: "Я иду по дороге."}, time.Now())
	if got := st.Psychotype["extraversion"]; got != 0.75 {
		t.Errorf("вес extraversion = %v, want 0.75", got)
	}
	if got := st.Psychotype["structure"]; got != 0.1 {
		t.Errorf("вес structure = %v, want 0.1", got)
	}

	if _, err := p.Run(context.Background(), TurnInput{
		SessionID:  2,
		PlayerText: "Я иду по дороге к городу.",
		At:         time.Now(),
	}); err != nil {
		t.Fatalf("ход с матрицей: %v", err)
	}
}
