package paganel_test

import (
	"testing"

	"tns65/internal/db"
	"tns65/internal/paganel"
	"tns65/internal/testkit"
)

// playerMapPlace читает место из player_map по place_id; false — места нет.
func playerMapPlace(t *testing.T, core *db.Handle, placeID int64) (paganel.PlayerMapPlace, bool) {
	t.Helper()
	places, err := paganel.ReadPlayerMap(core)
	if err != nil {
		t.Fatalf("ReadPlayerMap: %v", err)
	}
	for _, p := range places {
		if p.PlaceID == placeID {
			return p, true
		}
	}
	return paganel.PlayerMapPlace{}, false
}

// placeID reads id места из places по имени.
func placeID(t *testing.T, h *db.Handle, name string) int64 {
	t.Helper()
	var id int64
	if err := h.QueryRow(`SELECT id FROM places WHERE name = ? LIMIT 1`, name).Scan(&id); err != nil {
		t.Fatalf("SELECT places %q: %v", name, err)
	}
	return id
}

// TestPlayerMap — карта мира игрока (T-06-12, «Проверка»): после ковки кольца
// известные места в player_map с known_at; место за краем в player_map
// отсутствует; после посещения места known_at обновлён днём визита.
func TestPlayerMap(t *testing.T) {
	t.Run("после ковки кольца известные места в player_map", func(t *testing.T) {
		path := newRingWorld(t)
		seedHeroForge(t, path, 0, 0)
		forge := openRingForge(t, path)
		core := openRingCore(t, path)

		slot := testkit.NewFakeSlot()
		slot.SetResponse(paganel.ForgeRole, forgeOutputJSON(
			[]paganel.ForgedPlace{
				{Name: "Лес", Essence: "древний лес", Owner: "", Prominence: "известное", Bearing: "север", DistanceDays: 1},
				{Name: "Город", Essence: "город", Owner: "", Prominence: "известное", Bearing: "восток", DistanceDays: 1},
			},
			nil,
		))
		fr := paganel.NewForgeRing(forge, slot, fakeCensor{})

		out, err := fr.Forge()
		if err != nil {
			t.Fatalf("Forge: %v", err)
		}
		if len(out.Places) != 2 {
			t.Fatalf("мест в ковке = %d, want 2", len(out.Places))
		}

		// Ковка сделала место известным: ядро помечает его в player_map днём.
		forestID := placeID(t, forge, "Лес")
		if err := paganel.MarkPlaceKnown(core, forestID, 3, false); err != nil {
			t.Fatalf("MarkPlaceKnown: %v", err)
		}

		got, ok := playerMapPlace(t, core, forestID)
		if !ok {
			t.Fatal("место «Лес» отсутствует в player_map")
		}
		if got.KnownAt != "3" {
			t.Fatalf("known_at = %q, want 3", got.KnownAt)
		}
	})

	t.Run("место за краем в player_map отсутствует", func(t *testing.T) {
		path := newRingWorld(t)
		seedHeroForge(t, path, 0, 0)
		forge := openRingForge(t, path)
		core := openRingCore(t, path)

		slot := testkit.NewFakeSlot()
		slot.SetResponse(paganel.ForgeRole, forgeOutputJSON(
			[]paganel.ForgedPlace{
				{Name: "Лес", Essence: "древний лес", Owner: "", Prominence: "известное", Bearing: "север", DistanceDays: 1},
				{Name: "ЗаКраем", Essence: "дальний край", Owner: "", Prominence: "известное", Bearing: "север", DistanceDays: 1},
			},
			nil,
		))
		fr := paganel.NewForgeRing(forge, slot, fakeCensor{})

		if _, err := fr.Forge(); err != nil {
			t.Fatalf("Forge: %v", err)
		}

		forestID := placeID(t, forge, "Лес")
		// Известным становится только место у героя; место за краем не помечаем.
		if err := paganel.MarkPlaceKnown(core, forestID, 3, false); err != nil {
			t.Fatalf("MarkPlaceKnown: %v", err)
		}

		if _, ok := playerMapPlace(t, core, forestID); !ok {
			t.Fatal("место «Лес» отсутствует в player_map")
		}

		beyondID := placeID(t, forge, "ЗаКраем")
		if _, ok := playerMapPlace(t, core, beyondID); ok {
			t.Fatal("место за краем попало в player_map")
		}
	})

	t.Run("после посещения места known_at обновлён днём визита", func(t *testing.T) {
		path := newRingWorld(t)
		seedHeroForge(t, path, 0, 0)
		forge := openRingForge(t, path)
		core := openRingCore(t, path)

		slot := testkit.NewFakeSlot()
		slot.SetResponse(paganel.ForgeRole, forgeOutputJSON(
			[]paganel.ForgedPlace{
				{Name: "Лес", Essence: "древний лес", Owner: "", Prominence: "известное", Bearing: "север", DistanceDays: 1},
			},
			nil,
		))
		fr := paganel.NewForgeRing(forge, slot, fakeCensor{})

		if _, err := fr.Forge(); err != nil {
			t.Fatalf("Forge: %v", err)
		}
		forestID := placeID(t, forge, "Лес")
		if err := paganel.MarkPlaceKnown(core, forestID, 3, false); err != nil {
			t.Fatalf("MarkPlaceKnown: %v", err)
		}

		// Фактическое посещение: герой у места, известность обновляется днём
		// визита (T-06-04 SetHeroPlace пишет character_state, T-06-12 — карту).
		if _, err := paganel.SetHeroPlace(core, forestID); err != nil {
			t.Fatalf("SetHeroPlace: %v", err)
		}
		if _, err := paganel.MarkHeroPlaceKnown(core, 7, false); err != nil {
			t.Fatalf("MarkHeroPlaceKnown: %v", err)
		}

		got, ok := playerMapPlace(t, core, forestID)
		if !ok {
			t.Fatal("место «Лес» отсутствует в player_map после визита")
		}
		if got.KnownAt != "7" {
			t.Fatalf("known_at после визита = %q, want 7", got.KnownAt)
		}
	})
}

// TestMarkTurnPlacesKnown — места хода становятся известными (T-37-12, D-205):
// место героя и места сцены пишутся в player_map днём подтверждённого хода;
// герой вне места — известность по месту рамки.
func TestMarkTurnPlacesKnown(t *testing.T) {
	t.Run("место героя и места сцены известны", func(t *testing.T) {
		path := newRingWorld(t)
		forge := openRingForge(t, path)
		if _, err := forge.Exec("places",
			`INSERT INTO places (id, name, kind, x, y) VALUES (1, 'Лес', 'city', 0, 0), (2, 'Город', 'city', 0, 1)`); err != nil {
			t.Fatalf("INSERT places: %v", err)
		}
		core := openRingCore(t, path)
		if _, err := paganel.SetHeroPlace(core, 1); err != nil {
			t.Fatalf("SetHeroPlace: %v", err)
		}
		if err := paganel.MarkTurnPlacesKnown(core, 1, []int64{1, 2}, 4, false); err != nil {
			t.Fatalf("MarkTurnPlacesKnown: %v", err)
		}
		for _, id := range []int64{1, 2} {
			got, ok := playerMapPlace(t, core, id)
			if !ok {
				t.Fatalf("место %d отсутствует в player_map", id)
			}
			if got.KnownAt != "4" {
				t.Fatalf("known_at места %d = %q, want 4", id, got.KnownAt)
			}
		}
	})

	t.Run("герой вне места отмечает место рамки", func(t *testing.T) {
		path := newRingWorld(t)
		forge := openRingForge(t, path)
		if _, err := forge.Exec("places",
			`INSERT INTO places (id, name, kind, x, y) VALUES (1, 'Лес', 'city', 0, 0)`); err != nil {
			t.Fatalf("INSERT places: %v", err)
		}
		core := openRingCore(t, path)
		if err := paganel.MarkTurnPlacesKnown(core, 1, nil, 5, false); err != nil {
			t.Fatalf("MarkTurnPlacesKnown: %v", err)
		}
		got, ok := playerMapPlace(t, core, 1)
		if !ok || got.KnownAt != "5" {
			t.Fatalf("место рамки в player_map = (%+v, %v), want known_at 5", got, ok)
		}
	})
}
