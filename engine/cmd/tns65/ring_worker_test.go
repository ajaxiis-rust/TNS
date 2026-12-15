package main

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"tns65/internal/db"
	"tns65/internal/paganel"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

// testForgeJSON — строгий выход ковки кольца для подставного слота: одно место
// к северу в дне пути (T-26-01).
const testForgeJSON = `{"places":[{"name":"Новая весь","essence":"дым над крышами","owner":"староста","prominence":"малая","bearing":"север","distance_days":1}],"paths":[]}`

// newRingStepWorker — воркер с открытыми хэндлами мира и forge на свежей базе
// мира и героем в начале координат (T-26-01).
func newRingStepWorker(t *testing.T, slot paganel.Slot) *workshopWorker {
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
	if err := raw.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	world, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	t.Cleanup(func() { _ = world.Close() })
	forge, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(forge): %v", err)
	}
	t.Cleanup(func() { _ = forge.Close() })
	if _, err := world.Exec("character_state",
		`INSERT INTO character_state (character_id, place_id, x, y) VALUES (0, 0, 0, 0)`); err != nil {
		t.Fatalf("INSERT character_state: %v", err)
	}
	return &workshopWorker{world: world, forge: forge, forgeSlot: slot}
}

// enqueueTestRing ставит кольцо в очередь rings хэндлом core.
func enqueueTestRing(t *testing.T, w *workshopWorker) paganel.Ring {
	t.Helper()
	r, err := paganel.EnqueueRing(w.world, paganel.DefaultPaganelConfig())
	if err != nil {
		t.Fatalf("EnqueueRing: %v", err)
	}
	return r
}

// ringOrderID — единственный заказ кольца в очереди мастерской.
func ringOrderID(t *testing.T, h *db.Handle) int64 {
	t.Helper()
	var id int64
	if err := h.QueryRow(`SELECT id FROM workshop_queue WHERE kind = ? ORDER BY id DESC LIMIT 1`, string(workshop.KindRing)).Scan(&id); err != nil {
		t.Fatalf("SELECT заказа ring: %v", err)
	}
	return id
}

// TestRingStep — один шаг ковки кольца через заказ KindRing (T-26-01, D-195):
// тик ставит заказ, обработчик доводит кольцо до done и заполняет счётчики;
// отказ слота возвращает кольцо в очередь и не валит воркер; без слота шаг
// пропускается.
func TestRingStep(t *testing.T) {
	t.Run("ковка в тике доводит кольцо до finished", func(t *testing.T) {
		slot := testkit.NewFakeSlot()
		slot.SetResponse(paganel.ForgeRole, testForgeJSON)
		w := newRingStepWorker(t, slot)
		r := enqueueTestRing(t, w)

		if err := w.ringStep(); err != nil {
			t.Fatalf("ringStep: %v", err)
		}
		orderID := ringOrderID(t, w.world)
		if _, err := runRingOrder(context.Background(),
			workshop.RunnerDeps{World: w.world, Forge: w.forge, Slot: slot},
			&workshop.Order{ID: orderID, Kind: workshop.KindRing}); err != nil {
			t.Fatalf("runRingOrder: %v", err)
		}
		got, err := paganel.ReadRing(w.world, r.ID)
		if err != nil {
			t.Fatalf("ReadRing: %v", err)
		}
		if got.Status != paganel.RingDone || got.Progress != 1.0 {
			t.Fatalf("кольцо = %+v, want done/progress=1", got)
		}
		if got.PlacesCount != 1 {
			t.Fatalf("places_count = %d, want 1", got.PlacesCount)
		}
		// Промоушен отработал: черновиков не осталось (цензура пакета решает,
		// станет место baked или reforge — от проводки кольца это не зависит).
		var drafts int
		if err := w.forge.QueryRow(`SELECT COUNT(*) FROM places WHERE status = 'draft'`).Scan(&drafts); err != nil {
			t.Fatalf("places: %v", err)
		}
		if drafts != 0 {
			t.Fatalf("черновиков мест = %d, want 0", drafts)
		}
		var places int
		if err := w.forge.QueryRow(`SELECT COUNT(*) FROM places WHERE name = ?`, "Новая весь").Scan(&places); err != nil {
			t.Fatalf("places: %v", err)
		}
		if places != 1 {
			t.Fatalf("мест «Новая весь» = %d, want 1", places)
		}
		if _, ok, err := paganel.NextQueuedRing(w.world); err != nil || ok {
			t.Fatalf("очередь после ковки = ok %v, err %v, want пусто", ok, err)
		}
	})

	t.Run("отказ слота возвращает кольцо в очередь, воркер жив", func(t *testing.T) {
		slot := testkit.NewFakeSlot()
		slot.FailWith(errors.New("модель недоступна"))
		w := newRingStepWorker(t, slot)
		r := enqueueTestRing(t, w)

		if err := w.ringStep(); err != nil {
			t.Fatalf("ringStep: %v", err)
		}
		orderID := ringOrderID(t, w.world)
		deps := workshop.RunnerDeps{World: w.world, Forge: w.forge, Slot: slot}
		if _, err := runRingOrder(context.Background(), deps,
			&workshop.Order{ID: orderID, Kind: workshop.KindRing}); err == nil {
			t.Fatal("отказ слота не вернул ошибку шага")
		}
		if got, err := paganel.ReadRing(w.world, r.ID); err != nil || got.Status != paganel.RingQueued {
			t.Fatalf("кольцо после отказа = (%+v, %v), want queued", got, err)
		}

		slot.FailWith(nil)
		slot.SetResponse(paganel.ForgeRole, testForgeJSON)
		if err := w.ringStep(); err != nil {
			t.Fatalf("повторный ringStep: %v", err)
		}
		if _, err := runRingOrder(context.Background(), deps,
			&workshop.Order{ID: ringOrderID(t, w.world), Kind: workshop.KindRing}); err != nil {
			t.Fatalf("повторный runRingOrder: %v", err)
		}
		if got, err := paganel.ReadRing(w.world, r.ID); err != nil || got.Status != paganel.RingDone {
			t.Fatalf("кольцо после повтора = (%+v, %v), want done", got, err)
		}
	})

	t.Run("e2e-сборка без слота ковки не валит воркер", func(t *testing.T) {
		w := newRingStepWorker(t, nil)
		r := enqueueTestRing(t, w)

		if err := w.ringStep(); err != nil {
			t.Fatalf("ringStep без слота = %v, want nil", err)
		}
		if got, err := paganel.ReadRing(w.world, r.ID); err != nil || got.Status != paganel.RingQueued {
			t.Fatalf("кольцо без слота = (%+v, %v), want queued", got, err)
		}
		var orders int
		if err := w.world.QueryRow(`SELECT COUNT(*) FROM workshop_queue WHERE kind = ?`, string(workshop.KindRing)).Scan(&orders); err != nil {
			t.Fatalf("COUNT(workshop_queue): %v", err)
		}
		if orders != 0 {
			t.Fatalf("заказ ring без слота поставлен: %d, want 0", orders)
		}
	})

	t.Run("пустая очередь — шаг без работы", func(t *testing.T) {
		slot := testkit.NewFakeSlot()
		slot.SetResponse(paganel.ForgeRole, testForgeJSON)
		w := newRingStepWorker(t, slot)

		if err := w.ringStep(); err != nil {
			t.Fatalf("ringStep(пусто) = %v, want nil", err)
		}
		if slot.Calls() != 0 {
			t.Fatalf("слот вызван %d раз при пустой очереди", slot.Calls())
		}
	})
}
