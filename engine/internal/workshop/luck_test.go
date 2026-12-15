package workshop_test

import (
	"math"
	"path/filepath"
	"testing"

	"tns65/internal/db"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

// TestGlobalLuck — globalLuck: вес удачи в событийных механиках (T-05-11,
// «Проверка»): таблица Weight для p=0.4; смена L меняет исход броска с
// фиксированным r; свершившееся событие не пересчитано; L=1.5 отклонено; в
// расчёте нет вызовов слота.
func TestGlobalLuck(t *testing.T) {
	// Таблица Weight для p=0.4 (шаг 2).
	table := []struct {
		L    float64
		want float64
	}{
		{0, 0.2},
		{0.4, 0.36},
		{0.5, 0.4},
		{1, 0.6},
	}
	for _, c := range table {
		if got := workshop.Weight(0.4, c.L); math.Abs(got-c.want) > 1e-9 {
			t.Fatalf("Weight(0.4, %v) = %v, want %v", c.L, got, c.want)
		}
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "world(a).db")

	w, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(w, "world", "shared"); err != nil {
		w.Close()
		t.Fatalf("Migrate: %v", err)
	}
	w.Close()

	// world_meta пишет только forge (карта писателей T-01-07).
	h, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs: %v", err)
	}
	defer h.Close()

	// Подставной слот — доказательство «без модели»: расчёт его не вызывает.
	slot := testkit.NewFakeSlot()
	workshop.SetSlot(slot)
	defer workshop.SetSlot(nil)

	// Бросок детерминирован по слагу (шаг 2): один слаг — одна последовательность.
	other := workshop.NewLuck(h, "a")
	if other.Draw() != workshop.NewLuck(h, "a").Draw() {
		t.Fatal("ГПСЧ мира не детерминирован по слагу")
	}

	luck := workshop.NewLuck(h, "a")

	// Дефолт — нейтральный 0.5 (шаг 1).
	if got, err := luck.Get(); err != nil || got != workshop.DefaultLuck {
		t.Fatalf("Get() по умолчанию = (%v, %v), want (%v, nil)", got, err, workshop.DefaultLuck)
	}

	// Значение вне диапазона [0,1] отклоняется при записи (шаг 5).
	if err := luck.Set(1.5); err == nil {
		t.Fatal("Set(1.5) принят, want отказ")
	}
	if err := luck.Set(-0.1); err == nil {
		t.Fatal("Set(-0.1) принят, want отказ")
	}

	// Запись в диапазоне применяется (шаги 1, 4).
	if err := luck.Set(0.4); err != nil {
		t.Fatalf("Set(0.4): %v", err)
	}
	if got, err := luck.Get(); err != nil || math.Abs(got-0.4) > 1e-9 {
		t.Fatalf("Get() после Set(0.4) = (%v, %v), want (0.4, nil)", got, err)
	}

	// Смена L меняет исход броска с фиксированным r (шаг 2, «Проверка»): берём
	// детерминированный бросок r из ГСЧ мира и подбираем p так, чтобы веса при
	// L=0 и L=1 легли по разные стороны от r.
	if err := luck.Set(0); err != nil {
		t.Fatalf("Set(0): %v", err)
	}
	r := luck.Draw()
	p := r
	if p <= 0 {
		p = 0.5
	}
	if firedLow := r < workshop.Weight(p, 0); firedLow {
		t.Fatalf("L=0 должен быть против (r=%v, p=%v), got fired", r, p)
	}
	if firedHigh := r < workshop.Weight(p, 1); !firedHigh {
		t.Fatalf("L=1 должен быть за (r=%v, p=%v), got not fired", r, p)
	}

	// Свершившееся событие не пересчитывается при смене L (шаг 4): исход,
	// рассчитанный при старом L, остаётся прежним.
	if err := luck.Set(0); err != nil {
		t.Fatalf("Set(0) повторно: %v", err)
	}
	first, err := luck.Roll(0.4)
	if err != nil {
		t.Fatalf("Roll(0.4): %v", err)
	}
	if err := luck.Set(1); err != nil {
		t.Fatalf("Set(1): %v", err)
	}
	if first.Fired != (first.R < workshop.Weight(0.4, 0)) {
		t.Fatalf("свершившееся событие пересчитано: Fired=%v при r=%v", first.Fired, first.R)
	}

	// Без модели: в расчёте нет вызовов слота.
	if slot.Calls() != 0 {
		t.Fatalf("вызовов слота = %d, want 0", slot.Calls())
	}
}

// TestRollCheckpointAdvances — бросок с продолжением снапшота (D-072): два
// последовательных броска в одном мире берут разные значения потока, снапшот
// растёт, а ReplayRolls от сохранённого снапшота воспроизводит ту же
// последовательность.
func TestRollCheckpointAdvances(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")

	w, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(w, "world", "shared"); err != nil {
		w.Close()
		t.Fatalf("Migrate: %v", err)
	}
	w.Close()

	h, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs: %v", err)
	}
	defer h.Close()

	if err := workshop.NewLuck(h, "a").Set(workshop.DefaultLuck); err != nil {
		t.Fatalf("Set(DefaultLuck): %v", err)
	}

	first, err := workshop.RollCheckpoint(h, "a", 0.5)
	if err != nil {
		t.Fatalf("RollCheckpoint(1): %v", err)
	}
	second, err := workshop.RollCheckpoint(h, "a", 0.5)
	if err != nil {
		t.Fatalf("RollCheckpoint(2): %v", err)
	}
	if first.R == second.R {
		t.Fatalf("последовательные броски совпали (R=%v): поток ГСЧ не продвинулся", first.R)
	}

	c, ok, err := workshop.NewLuck(h, "a").LoadCheckpoint()
	if err != nil {
		t.Fatalf("LoadCheckpoint: %v", err)
	}
	if !ok || c.Draws != 2 {
		t.Fatalf("снапшот = (%+v, %v), want Draws=2", c, ok)
	}

	events := []workshop.RollEvent{{R: first.R}, {R: second.R}}
	if matched := workshop.ReplayRolls(workshop.Checkpoint{Seed: c.Seed}, events); matched != 2 {
		t.Fatalf("ReplayRolls совпало %d бросков, want 2", matched)
	}
}

// TestRecordRollPoint — точка входа удачи (D-194): имя точки и лицо пишутся в
// payload события luck_roll хэндлом core, а поток ГСЧ продолжается снапшотом
// forge: последовательные броски разные, ReplayRolls воспроизводит журнал.
func TestRecordRollPoint(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world(a).db")

	w, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	if err := db.Migrate(w, "world", "shared"); err != nil {
		w.Close()
		t.Fatalf("Migrate: %v", err)
	}
	w.Close()

	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	defer core.Close()
	forge, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(forge): %v", err)
	}
	defer forge.Close()

	luck := workshop.NewLuck(forge, "a")
	first, err := luck.RollCheckpoint(0.4)
	if err != nil {
		t.Fatalf("RollCheckpoint(1): %v", err)
	}
	if err := workshop.RecordRollPoint(core, 3, workshop.LuckPointEncounter, 7, 0.4, first); err != nil {
		t.Fatalf("RecordRollPoint(1): %v", err)
	}
	second, err := luck.RollCheckpoint(0.4)
	if err != nil {
		t.Fatalf("RollCheckpoint(2): %v", err)
	}
	if err := workshop.RecordRollPoint(core, 4, workshop.LuckPointSecret, 7, 0.4, second); err != nil {
		t.Fatalf("RecordRollPoint(2): %v", err)
	}
	if first.R == second.R {
		t.Fatalf("последовательные броски совпали (R=%v): поток ГСЧ не продвинулся", first.R)
	}

	events, err := workshop.LoadRollEvents(core)
	if err != nil {
		t.Fatalf("LoadRollEvents: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("событий luck_roll = %d, want 2", len(events))
	}
	got := events[0]
	if got.Day != 3 || got.Point != workshop.LuckPointEncounter || got.CharacterID != 7 ||
		got.P != 0.4 || got.R != first.R || got.Fired != first.Fired {
		t.Fatalf("событие точки = %+v", got)
	}
	c, ok, err := luck.LoadCheckpoint()
	if err != nil {
		t.Fatalf("LoadCheckpoint: %v", err)
	}
	if !ok || c.Draws != 2 {
		t.Fatalf("снапшот ГСЧ = (%+v, %v), want Draws=2", c, ok)
	}
	if matched := workshop.ReplayRolls(workshop.Checkpoint{Seed: c.Seed}, events); matched != len(events) {
		t.Fatalf("ReplayRolls совпало %d бросков из %d", matched, len(events))
	}
}
