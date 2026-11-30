package bank_test

import (
	"context"
	"errors"
	"testing"

	"tns65/internal/bank"
	"tns65/internal/db"
	"tns65/internal/journal"
)

// openReader открывает второй читатель литературной базы фикстуры: банк
// собирается на ход, поэтому «следующий ход» — новый Банк над тем же пулом.
func openReader(t *testing.T, litPath string, logger *journal.Logger) *db.Handle {
	t.Helper()
	reader, err := db.OpenReaderAs(litPath, db.DBLiterary, db.WriterForge, logger)
	if err != nil {
		t.Fatalf("OpenReaderAs(literary): %v", err)
	}
	t.Cleanup(func() { _ = reader.Close() })
	return reader
}

// openForge открывает писатель литературной базы хэндлом forge: bank_pool пишет
// только ковка (карта писателей T-01-07).
func openForge(t *testing.T, litPath string, logger *journal.Logger) *db.Handle {
	t.Helper()
	forge, err := db.OpenWriterAs(litPath, db.DBLiterary, db.WriterForge, logger)
	if err != nil {
		t.Fatalf("OpenWriterAs(forge): %v", err)
	}
	t.Cleanup(func() { _ = forge.Close() })
	return forge
}

// TestPatternCacheLimitEvictsLeastHit — кэш узоров с пределом (D-115): место
// кончилось — уходит запись с наименьшим числом попаданий.
func TestPatternCacheLimitEvictsLeastHit(t *testing.T) {
	cache := bank.NewPatternCacheLimit(2)
	cache.Remember("a", bank.Record{ID: 1, Text: "А"})
	cache.Remember("b", bank.Record{ID: 2, Text: "Б"})
	if _, ok := cache.Lookup("a"); !ok {
		t.Fatal("узор a не найден после записи")
	}

	cache.Remember("c", bank.Record{ID: 3, Text: "В"})
	if got := cache.Len(); got != 2 {
		t.Fatalf("записей в кэше = %d, want 2 (предел)", got)
	}
	if !cache.Known("a") {
		t.Fatal("узор с попаданием вытеснен")
	}
	if cache.Known("b") {
		t.Fatal("узор без попаданий не вытеснен")
	}
	if !cache.Known("c") {
		t.Fatal("новый узор не записан")
	}
	if got := cache.Evicted(); got != 1 {
		t.Fatalf("вытеснено записей = %d, want 1", got)
	}
	if got := cache.Limit(); got != 2 {
		t.Fatalf("предел кэша = %d, want 2", got)
	}
}

// TestRecentWindowSharedAcrossBanks — окно повторяемости общее на процесс
// (D-114): банк следующего хода собран заново, но повтор набора тегов отдаёт
// прежнюю форму без чтения изменившегося пула.
func TestRecentWindowSharedAcrossBanks(t *testing.T) {
	_, _, _, litPath, logger := newTestBank(t)
	recent := bank.NewRecent()

	first := bank.New(openReader(t, litPath, logger), nil, nil, nil, bank.WithRecent(recent))
	rec, err := first.Pick([]string{"приветствие"})
	if err != nil {
		t.Fatalf("первый ход: %v", err)
	}
	if recent.Len() != 1 {
		t.Fatalf("наборов тегов в окне = %d, want 1", recent.Len())
	}

	// Форма записи в пуле меняется между ходами: окно пережило банк, если
	// следующий банк отдал прежнюю форму.
	forge := openForge(t, litPath, logger)
	if _, err := forge.Exec("bank_pool",
		`UPDATE bank_pool SET text = 'Переписанная форма.' WHERE id = ?`, rec.ID); err != nil {
		t.Fatalf("UPDATE bank_pool: %v", err)
	}

	second := bank.New(openReader(t, litPath, logger), nil, nil, nil, bank.WithRecent(recent))
	again, err := second.Pick([]string{"приветствие"})
	if err != nil {
		t.Fatalf("повтор через новый банк: %v", err)
	}
	if again.Text != rec.Text {
		t.Fatalf("окно не пережило банк: %q ≠ %q", again.Text, rec.Text)
	}
}

// TestUsageCountGrowsInPool — выдача растит колонку bank_pool.usage_count
// писателем forge (D-113): «наименее использованная рутина» меняется.
func TestUsageCountGrowsInPool(t *testing.T) {
	_, _, _, litPath, logger := newTestBank(t)
	reader := openReader(t, litPath, logger)
	forge := openForge(t, litPath, logger)

	shuttle := bank.New(reader, nil, nil, nil,
		bank.WithUsageWriter(forge), bank.WithRecent(bank.NewRecent()))
	rec, err := shuttle.Pick([]string{"приветствие"})
	if err != nil {
		t.Fatalf("Pick: %v", err)
	}
	// Второй набор тегов мимо окна повторяемости выбирает ту же запись.
	if _, err := shuttle.Pick([]string{"приветствие", "торг"}); err != nil {
		t.Fatalf("Pick(повтор): %v", err)
	}

	var usage int
	if err := reader.QueryRow(`SELECT usage_count FROM bank_pool WHERE id = ?`, rec.ID).
		Scan(&usage); err != nil {
		t.Fatalf("SELECT usage_count: %v", err)
	}
	if usage != 2 {
		t.Fatalf("usage_count = %d, want 2 (две выдачи)", usage)
	}

	// Дефолт без пересечения тегов берёт наименее использованную рутину: записи
	// с usage_count=0 — а не выданную дважды.
	next, err := bank.New(reader, nil, nil, nil, bank.WithUsageWriter(forge),
		bank.WithRecent(bank.NewRecent())).Pick([]string{"тега-нет"})
	if err != nil {
		t.Fatalf("дефолт: %v", err)
	}
	if next.ID == rec.ID {
		t.Fatalf("дефолт снова выдал дважды использованную запись id=%d", next.ID)
	}
}

// TestTagIndexCachesPool — кэш тегов в состоянии мира (D-112): выбор идёт по
// памяти, пул перечитывается один раз, рост пула кэш обновляет.
func TestTagIndexCachesPool(t *testing.T) {
	_, _, _, litPath, logger := newTestBank(t)
	reader := openReader(t, litPath, logger)
	forge := openForge(t, litPath, logger)
	state := bank.NewState()

	shuttle := bank.New(reader, nil, nil, nil, state.Options()...)
	first, err := shuttle.Pick([]string{"приветствие"})
	if err != nil {
		t.Fatalf("первый выбор: %v", err)
	}
	if got := state.TagIndex().Loads(); got != 1 {
		t.Fatalf("построений кэша тегов = %d, want 1", got)
	}

	// Повтор мимо окна повторяемости: выбор по тегам идёт из кэша, пул не читается.
	same := bank.New(reader, nil, nil, nil, state.Options()...)
	again, err := same.Pick([]string{"приветствие", "торг"})
	if err != nil {
		t.Fatalf("второй выбор: %v", err)
	}
	if again.ID != first.ID {
		t.Fatalf("кэш тегов выбрал запись id=%d, want %d", again.ID, first.ID)
	}
	if got := state.TagIndex().Loads(); got != 1 {
		t.Fatalf("кэш тегов перечитал пул без изменений: построений %d", got)
	}

	// Ковка докладывает запись — кэш обязан перечитаться и увидеть новый тег.
	if _, err := forge.Exec("bank_pool",
		`INSERT INTO bank_pool (kind, text, lang, tags, trust_level, origin, created_at)
		 VALUES ('routine', 'Запись о кузнице.', 'ru', 'ковка', 2, 'seed', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("INSERT bank_pool: %v", err)
	}
	third, err := bank.New(reader, nil, nil, nil, state.Options()...).Pick([]string{"ковка"})
	if err != nil {
		t.Fatalf("выбор новой записи: %v", err)
	}
	if third.Text != "Запись о кузнице." {
		t.Fatalf("выбрана запись %q, want «Запись о кузнице.»", third.Text)
	}
	if got := state.TagIndex().Loads(); got != 2 {
		t.Fatalf("построений кэша тегов = %d, want 2 после роста пула", got)
	}
}

// TestPickContextBudget — выборка идёт в контексте с дедлайном Budget (D-112):
// отменённый контекст даёт бюджетную ошибку, а не запись.
func TestPickContextBudget(t *testing.T) {
	b, _, _, _, _ := newTestBank(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := b.PickContext(ctx, []string{"приветствие"}); !errors.Is(err, bank.ErrBudget) {
		t.Fatalf("PickContext с отменённым контекстом = %v, want ErrBudget", err)
	}
	if _, err := b.PickSceneContext(ctx, bank.ScenePattern{SceneType: "торг"}); !errors.Is(err, bank.ErrBudget) {
		t.Fatalf("PickSceneContext с отменённым контекстом = %v, want ErrBudget", err)
	}
}
