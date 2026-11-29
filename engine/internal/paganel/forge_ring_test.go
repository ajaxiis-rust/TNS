package paganel_test

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tns65/internal/db"
	"tns65/internal/paganel"
	"tns65/internal/testkit"
)

// openRingForge — хэндл мира от писателя forge (места и пути пишет ковка).
func openRingForge(t *testing.T, path string) *db.Handle {
	t.Helper()
	h, err := db.OpenWriterAs(path, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(forge): %v", err)
	}
	t.Cleanup(func() { h.Close() })
	return h
}

// seedHeroForge ставит героя в character_state (0, 0) без привязки к месту —
// сырым писателем, до открытия forge-хэндла (карта писателей: character_state —
// core; тест сеет напрямую).
func seedHeroForge(t *testing.T, path string, x, y float64) {
	t.Helper()
	raw, err := db.OpenWriter(path)
	if err != nil {
		t.Fatalf("OpenWriter: %v", err)
	}
	defer raw.Close()
	if _, err := raw.Exec(
		`INSERT INTO character_state (character_id, place_id, x, y) VALUES (0, 0, ?, ?)`,
		x, y); err != nil {
		t.Fatalf("INSERT character_state: %v", err)
	}
}

// forgeOutputJSON собирает строгий JSON ковки из мест и путей.
func forgeOutputJSON(places []paganel.ForgedPlace, paths []paganel.ForgedPath) string {
	raw, err := json.Marshal(paganel.ForgeOutput{Places: places, Paths: paths})
	if err != nil {
		panic(err)
	}
	return string(raw)
}

// fakeCensor — словарный фильтр фикстуры: текст с forbidden-словом отклоняется.
type fakeCensor struct {
	forbidden string
}

func (f fakeCensor) Check(text string) (bool, []string) {
	if f.forbidden != "" && strings.Contains(text, f.forbidden) {
		return false, []string{f.forbidden}
	}
	return true, nil
}

// placeStatus читает origin/status/координаты места по имени.
func placeStatus(t *testing.T, forge *db.Handle, name string) (origin, status string, x, y float64) {
	t.Helper()
	var nx, ny float64
	if err := forge.QueryRow(
		`SELECT origin, status, COALESCE(x, 0), COALESCE(y, 0) FROM places WHERE name = ?`, name).
		Scan(&origin, &status, &nx, &ny); err != nil {
		t.Fatalf("SELECT place %q: %v", name, err)
	}
	return origin, status, nx, ny
}

// countNamedPlaces возвращает число строк places с именем name.
func countNamedPlaces(t *testing.T, forge *db.Handle, name string) int {
	t.Helper()
	var n int
	if err := forge.QueryRow(`SELECT COUNT(*) FROM places WHERE name = ?`, name).Scan(&n); err != nil {
		t.Fatalf("COUNT places %q: %v", name, err)
	}
	return n
}

// TestForgeRing — ковка кольца (T-06-08, T-24-01, «Проверка»): после ковки в
// places строка origin='paganel' со status='draft', координаты назначены кодом
// от bearing/distance_days; после промоушена status='baked'; запись с запретным
// словом отклонена в промоушене (reforge); повторная ковка не создаёт дубль,
// конфликт имени разрешает UNIQUE-индекс; зависимости (слот, цензор) внедряются
// конструктором NewForgeRing; обращений к literary.db нет.
func TestForgeRing(t *testing.T) {
	t.Run("ковка пишет draft-место с координатами от bearing/distance_days", func(t *testing.T) {
		path := newRingWorld(t)
		seedHeroForge(t, path, 0, 0)
		forge := openRingForge(t, path)

		slot := testkit.NewFakeSlot()
		slot.SetResponse(paganel.ForgeRole, forgeOutputJSON(
			[]paganel.ForgedPlace{
				{Name: "Лес", Essence: "древний лес на пути", Owner: "леший", Prominence: "известное", Bearing: "север", DistanceDays: 2},
			},
			nil,
		))
		fr := paganel.NewForgeRing(forge, slot, fakeCensor{})

		if _, err := fr.Forge(); err != nil {
			t.Fatalf("Forge: %v", err)
		}
		if slot.Calls() != 1 {
			t.Fatalf("вызовов слота = %d, want 1", slot.Calls())
		}

		origin, status, x, y := placeStatus(t, forge, "Лес")
		if origin != "paganel" || status != "draft" {
			t.Fatalf("origin/status = %q/%q, want paganel/draft", origin, status)
		}
		// «север» на 2 дня (норма 25 км/день → 50 км) — севернее героя: x≈0, y>0.
		if math.Abs(x) > 1e-6 || y <= 0 {
			t.Fatalf("координаты = (%v, %v), want север от героя (x≈0, y>0)", x, y)
		}
	})

	t.Run("ковка пишет draft-путь между извлечёнными местами", func(t *testing.T) {
		path := newRingWorld(t)
		seedHeroForge(t, path, 0, 0)
		forge := openRingForge(t, path)

		slot := testkit.NewFakeSlot()
		slot.SetResponse(paganel.ForgeRole, forgeOutputJSON(
			[]paganel.ForgedPlace{
				{Name: "Лес", Essence: "лес", Owner: "", Prominence: "известное", Bearing: "север", DistanceDays: 2},
				{Name: "Город", Essence: "город", Owner: "", Prominence: "известное", Bearing: "восток", DistanceDays: 2},
			},
			[]paganel.ForgedPath{{From: "Лес", To: "Город", Type: "trakt"}},
		))
		fr := paganel.NewForgeRing(forge, slot, fakeCensor{})

		if _, err := fr.Forge(); err != nil {
			t.Fatalf("Forge: %v", err)
		}

		var pathType, origin, status string
		var fromID, toID int64
		var length float64
		if err := forge.QueryRow(
			`SELECT from_place_id, to_place_id, type, length_km, origin, status
			 FROM paths WHERE type = 'trakt'`).
			Scan(&fromID, &toID, &pathType, &length, &origin, &status); err != nil {
			t.Fatalf("SELECT path: %v", err)
		}
		if origin != "paganel" || status != "draft" {
			t.Fatalf("origin/status пути = %q/%q, want paganel/draft", origin, status)
		}
		if pathType != "trakt" || length <= 0 {
			t.Fatalf("путь = type %q length %v, want trakt и length>0", pathType, length)
		}
		if fromID == 0 || toID == 0 || fromID == toID {
			t.Fatalf("концы пути = (%d, %d), want разные известные места", fromID, toID)
		}
	})

	t.Run("промоушен переводит draft в baked", func(t *testing.T) {
		path := newRingWorld(t)
		seedHeroForge(t, path, 0, 0)
		forge := openRingForge(t, path)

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
		res, err := fr.Promote()
		if err != nil {
			t.Fatalf("Promote: %v", err)
		}
		if res.Promoted < 1 || res.Reforged != 0 {
			t.Fatalf("PromotionResult = %+v, want promoted≥1, reforged=0", res)
		}

		_, status, _, _ := placeStatus(t, forge, "Лес")
		if status != "baked" {
			t.Fatalf("статус после промоушена = %q, want baked", status)
		}
	})

	t.Run("запись с запретным словом в промоушене отклонена (reforge)", func(t *testing.T) {
		path := newRingWorld(t)
		seedHeroForge(t, path, 0, 0)
		forge := openRingForge(t, path)

		slot := testkit.NewFakeSlot()
		slot.SetResponse(paganel.ForgeRole, forgeOutputJSON(
			[]paganel.ForgedPlace{
				{Name: "дурак-лес", Essence: "лес", Owner: "", Prominence: "известное", Bearing: "север", DistanceDays: 1},
			},
			nil,
		))
		fr := paganel.NewForgeRing(forge, slot, fakeCensor{forbidden: "дурак"})

		if _, err := fr.Forge(); err != nil {
			t.Fatalf("Forge: %v", err)
		}
		res, err := fr.Promote()
		if err != nil {
			t.Fatalf("Promote: %v", err)
		}
		if res.Reforged < 1 {
			t.Fatalf("PromotionResult = %+v, want reforged≥1", res)
		}

		_, status, _, _ := placeStatus(t, forge, "дурак-лес")
		if status != "reforge" {
			t.Fatalf("статус записи с запретным словом = %q, want reforge", status)
		}
	})

	t.Run("повторная ковка того же места не создаёт дубль", func(t *testing.T) {
		path := newRingWorld(t)
		seedHeroForge(t, path, 0, 0)
		forge := openRingForge(t, path)

		slot := testkit.NewFakeSlot()
		slot.SetResponse(paganel.ForgeRole, forgeOutputJSON(
			[]paganel.ForgedPlace{
				{Name: "Лес", Essence: "древний лес", Owner: "", Prominence: "известное", Bearing: "север", DistanceDays: 1},
			},
			nil,
		))
		fr := paganel.NewForgeRing(forge, slot, fakeCensor{})

		for i := 0; i < 2; i++ {
			if _, err := fr.Forge(); err != nil {
				t.Fatalf("Forge #%d: %v", i+1, err)
			}
		}
		if n := countNamedPlaces(t, forge, "Лес"); n != 1 {
			t.Fatalf("мест с именем «Лес» = %d, want 1 (без дубля)", n)
		}
	})

	t.Run("существующее имя переиспользуется при конфликте UNIQUE", func(t *testing.T) {
		path := newRingWorld(t)
		seedHeroForge(t, path, 0, 0)

		// Место уже есть в мире до ковки (повторная волна): ковка не должна
		// создать вторую строку и обязана взять её id для концов пути.
		raw, err := db.OpenWriter(path)
		if err != nil {
			t.Fatalf("OpenWriter: %v", err)
		}
		res, err := raw.Exec(
			`INSERT INTO places (name, kind, x, y, origin, status) VALUES ('Лес', 'место', 0, 5, 'forge', 'baked')`)
		if err != nil {
			raw.Close()
			t.Fatalf("INSERT существующего места: %v", err)
		}
		existingID, err := res.LastInsertId()
		if err != nil {
			raw.Close()
			t.Fatalf("id существующего места: %v", err)
		}
		raw.Close()

		forge := openRingForge(t, path)
		slot := testkit.NewFakeSlot()
		slot.SetResponse(paganel.ForgeRole, forgeOutputJSON(
			[]paganel.ForgedPlace{
				{Name: "Лес", Essence: "древний лес", Owner: "", Prominence: "известное", Bearing: "север", DistanceDays: 1},
				{Name: "Город", Essence: "город", Owner: "", Prominence: "известное", Bearing: "восток", DistanceDays: 1},
			},
			[]paganel.ForgedPath{{From: "Лес", To: "Город", Type: "trakt"}},
		))
		fr := paganel.NewForgeRing(forge, slot, fakeCensor{})

		if _, err := fr.Forge(); err != nil {
			t.Fatalf("Forge при конфликте имени: %v", err)
		}
		if n := countNamedPlaces(t, forge, "Лес"); n != 1 {
			t.Fatalf("мест с именем «Лес» = %d, want 1", n)
		}
		origin, status, _, _ := placeStatus(t, forge, "Лес")
		if origin != "forge" || status != "baked" {
			t.Fatalf("существующее место перезаписано: origin/status = %q/%q", origin, status)
		}

		var fromID int64
		if err := forge.QueryRow(`SELECT from_place_id FROM paths WHERE type = 'trakt'`).Scan(&fromID); err != nil {
			t.Fatalf("SELECT path: %v", err)
		}
		if fromID != existingID {
			t.Fatalf("конец пути = %d, want существующее место %d", fromID, existingID)
		}
	})

	t.Run("конструктор без слота отказывает", func(t *testing.T) {
		path := newRingWorld(t)
		forge := openRingForge(t, path)

		fr := paganel.NewForgeRing(forge, nil, fakeCensor{})
		if _, err := fr.Forge(); err == nil {
			t.Fatal("Forge без слота = nil, want ошибку «слот не подключён»")
		}
	})

	t.Run("обращений к literary.db нет", func(t *testing.T) {
		path := newRingWorld(t)
		dir := filepath.Dir(path)
		seedHeroForge(t, path, 0, 0)
		forge := openRingForge(t, path)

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
		if _, err := fr.Promote(); err != nil {
			t.Fatalf("Promote: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "literary.db")); !os.IsNotExist(err) {
			t.Fatalf("literary.db создан/открыт ковкой: %v", err)
		}
	})
}
