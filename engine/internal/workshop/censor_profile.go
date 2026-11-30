// Профиль цензуры и слота по рейтингу мира (T-12-07, W-14.3, IMP-13): рейтинг
// world_meta.censorship выбирает словарь (16+ — база + stoplist_16.txt, 18+ —
// база, 21+ — только stoplist_21.txt) и ограничивает пресет слота (18+ — только
// локальный).
package workshop

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"tns65/internal/censor"
	"tns65/internal/db"
	"tns65/internal/enginepath"
	"tns65/internal/lemmarpc"
)

// Rating16Plus / Rating18Plus / Rating21Plus — рейтинги цензуры мира (B-01,
// W-14.3, IMP-13).
const (
	Rating16Plus = "16+"
	Rating18Plus = "18+"
	Rating21Plus = "21+"
)

// censorshipKey — ключ world_meta с рейтингом цензуры мира (T-02-01, поле 14).
const censorshipKey = "censorship"

// censorPackLang — язык заводского Цензора ковки: словарь читается из packs/ru.
const censorPackLang = "ru"

// WorldRating читает рейтинг цензуры мира из world_meta.censorship (значение —
// JSON-строка, T-02-03, шаг 3). Записи нет или значение пусто — дефолт 16+
// (расширенный словарь; пресеты слота не ограничены).
func WorldRating(world *db.Handle) (string, error) {
	if world == nil {
		return "", errors.New("workshop: нет хэндла мира для чтения рейтинга")
	}
	var raw string
	err := world.QueryRow(`SELECT value FROM world_meta WHERE "key" = ?`, censorshipKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return Rating16Plus, nil
	}
	if err != nil {
		return "", err
	}
	var rating string
	if err := json.Unmarshal([]byte(raw), &rating); err != nil {
		return "", fmt.Errorf("workshop: разбор world_meta.%s: %w", censorshipKey, err)
	}
	if rating == "" {
		return Rating16Plus, nil
	}
	return rating, nil
}

// ProviderForRating ограничивает пресет слота рейтингом мира (W-14.3, шаг 3):
// 18+ — только локальный слот, внешние провайдеры для мира исключены; 16+ и
// прочие рейтинги используют запрошенный пресет.
func ProviderForRating(rating string, requested Provider) Provider {
	if rating == Rating18Plus {
		return ProviderLocal
	}
	return requested
}

// ProviderForWorld читает рейтинг мира и возвращает допустимый пресет слота для
// запрошенного провайдера (18+ → local).
func ProviderForWorld(world *db.Handle, requested Provider) (Provider, error) {
	rating, err := WorldRating(world)
	if err != nil {
		return "", err
	}
	return ProviderForRating(rating, requested), nil
}

// SetRating задаёт рейтинг активного мира (проводка при открытии мира, T-12-07):
// 16+ — расширенный словарь, 18+ — только локальный слот. Пустая строка снимает
// рейтинг (базовый словарь).
func SetRating(rating string) {
	updateDeps(func(d *Deps) { d.Rating = rating })
}

// ActiveRating возвращает рейтинг активного мира; "" — не задан.
func ActiveRating() string {
	return snapshotDeps().Rating
}

// checkerCensor — обёртка *censor.Checker в контракт Censor; nil — fail-closed,
// чтобы отказ сборки профиля не ронял ковку (E-01).
type checkerCensor struct {
	c *censor.Checker
}

func (w checkerCensor) Check(text string) (bool, []string) {
	if w.c == nil {
		return false, nil
	}
	return w.c.Check(text)
}

// censorProfiles — кэш собранных профилей цензуры по рейтингу: экземпляр на
// сервис, а не пакетный глобал; резидент лемматизатора и словарь не
// пересоздаются на каждый вызов. nil-сборка кэшируется (fail-closed).
type censorProfiles struct {
	mu    sync.Mutex
	built map[string]*censor.Checker
	done  map[string]bool
}

// newCensorProfiles — пустой кэш профилей.
func newCensorProfiles() *censorProfiles {
	return &censorProfiles{
		built: map[string]*censor.Checker{},
		done:  map[string]bool{},
	}
}

// checker отдаёт профиль рейтинга из кэша; собирает при первом обращении.
func (p *censorProfiles) checker(rating string) *censor.Checker {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.done[rating] {
		return p.built[rating]
	}
	p.built[rating] = buildRatingCensor(rating)
	p.done[rating] = true
	return p.built[rating]
}

// defaultCensorProfiles — кэш профилей для censorForRating без своего кэша.
var defaultCensorProfiles = newCensorProfiles()

// buildRatingCensor собирает чекер профиля рейтинга из пакета ru; nil — пакет
// или резидент лемматизатора недоступны (fail-closed).
func buildRatingCensor(rating string) *censor.Checker {
	root, _ := enginepath.Root()
	if root == "" {
		root, _ = os.Getwd() // развёрнутая папка без go.mod — рабочий каталог
	}
	if root == "" {
		return nil
	}
	packDir := filepath.Join(root, "packs", censorPackLang)
	stoplist, err := censor.LoadStoplistProfile(packDir, rating)
	if err != nil {
		return nil
	}
	binary := editPackBinary(root)
	if binary == "" {
		return nil
	}
	return censor.New(lemmarpc.NewClient(binary, nil), stoplist)
}

// censorForRating возвращает Цензора рейтинга: 16+ — база + stoplist_16.txt,
// 21+ — только stoplist_21.txt (пустой словарь отключает цензора), остальные
// (18+, пустой) — только база. Тестовая подмена (SetCensor) имеет приоритет и
// разрешается в censorForWorld.
func censorForRating(rating string) Censor {
	return censorForRatingOn(defaultCensorProfiles, rating)
}

// censorForRatingOn — censorForRating на заданном кэше профилей: сервис держит
// свой экземпляр, подмена в тестах не затрагивает остальных потребителей.
func censorForRatingOn(profiles *censorProfiles, rating string) Censor {
	switch rating {
	case Rating16Plus:
		return checkerCensor{c: profiles.checker(Rating16Plus)}
	case Rating21Plus:
		return checkerCensor{c: profiles.checker(Rating21Plus)}
	default:
		return censorAdapter{}
	}
}

// censorForWorld возвращает Цензора ковки по рейтингу мира: тестовая подмена
// (SetCensor) имеет приоритет, иначе рейтинг выбирает профиль словаря.
func censorForWorld(world *db.Handle) Censor {
	if override := snapshotDeps().Censor; override != nil {
		return override
	}
	rating, err := WorldRating(world)
	if err != nil {
		return censorAdapter{}
	}
	return censorForRating(rating)
}
