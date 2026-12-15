// Package censor — единый словарный фильтр пакета (T-04-11): лемматизирует
// текст и сверяет леммы со словарём запрета из языкового пакета.
package censor

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"tns65/internal/enginepath"
	"tns65/internal/langpack"
	"tns65/internal/lemmarpc"
)

// Lemmatizer — минимальный контракт клиента лемматизации (T-01-09): разбор
// текста на токены с леммой. В проде — internal/lemmarpc.Client, в тестах
// подменяется.
type Lemmatizer interface {
	Lemmatize(text string) ([]lemmarpc.Token, error)
}

// stoplistFile — имя словарного файла пакета: по лемме в строке (T-01-08, шаг 6).
const stoplistFile = "stoplist.txt"

// stoplist16File — имя дополнительного словарного файла рейтинга 16+ (T-12-05):
// усиленный словарь поверх базы.
const stoplist16File = "stoplist_16.txt"

// stoplist21File — имя файла профиля рейтинга 21+ (IMP-13): словарь игрока,
// в поставке пустой; база на 21+ не применяется.
const stoplist21File = "stoplist_21.txt"

// rating16Plus — рейтинг 16+: профиль усиливается файлом stoplist_16.txt (T-12-05).
const rating16Plus = "16+"

// rating21Plus — рейтинг 21+: только файл stoplist_21.txt, пустой словарь
// отключает цензора (IMP-13).
const rating21Plus = "21+"

// Checker — словарный фильтр: лемматизатор и множество запретных лемм.
type Checker struct {
	lemmatizer Lemmatizer
	stoplist   map[string]struct{}
}

// New собирает фильтр из лемматизатора и запретных лемм stoplist.
func New(lemmatizer Lemmatizer, stoplist []string) *Checker {
	set := make(map[string]struct{}, len(stoplist))
	for _, s := range stoplist {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		set[strings.ToLower(s)] = struct{}{}
	}
	return &Checker{lemmatizer: lemmatizer, stoplist: set}
}

// CheckErr — как Check, но возвращает причину инфра-отказа: ошибка лемматизатора
// наружу (err != nil), а не смешивается с найденной запретной леммой (E-01).
func (c *Checker) CheckErr(text string) (bool, []string, error) {
	tokens, err := c.lemmatizer.Lemmatize(text)
	if err != nil {
		return false, nil, err
	}
	var hits []string
	seen := make(map[string]struct{})
	for _, tok := range tokens {
		lemma := strings.ToLower(tok.Lemma)
		if _, bad := c.stoplist[lemma]; !bad {
			continue
		}
		if _, dup := seen[lemma]; dup {
			continue
		}
		seen[lemma] = struct{}{}
		hits = append(hits, lemma)
	}
	return len(hits) == 0, hits, nil
}

// Check лемматизирует text и сверяет леммы токенов со словарём. ok=false —
// найдена запретная лемма; hits — найденные запретные леммы без повторов.
// Отказ лемматизатора — fail-closed: (false, nil); причина — через CheckErr.
func (c *Checker) Check(text string) (bool, []string) {
	ok, hits, _ := c.CheckErr(text)
	return ok, hits
}

// Cache — кэш собранных фильтров по языку (E-01): экземпляр на сервис, а не
// пакетный глобал. Ключ — корень движка и язык: словарь пакета статичен.
// Чекер собирается один раз — резидент лемматизатора и словарь не
// пересоздаются на каждый вызов.
type Cache struct {
	mu       sync.Mutex
	checkers map[string]*Checker
}

// NewCache — пустой кэш фильтров.
func NewCache() *Cache {
	return &Cache{checkers: map[string]*Checker{}}
}

// defaultCache — кэш фильтров пакетных обёрток Check и Close.
var defaultCache = NewCache()

// DefaultCache — общий на процесс кэш фильтров; сервис может собрать свой
// через NewCache и передавать его явно.
func DefaultCache() *Cache { return defaultCache }

// engineRootOnce — корень движка вычисляется один раз, а не обходом каталогов
// на каждый вызов (E-01). В staging-папке без go.mod корнем становится рабочий
// каталог: пакеты, базы и словари раскладываются рядом с бинарником движка.
var engineRootOnce = sync.OnceValue(func() string {
	if root, err := enginepath.Root(); err == nil {
		return root
	}
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	return cwd
})

// Close останавливает кэшированных резидентов лемматизатора и очищает кэш.
func (c *Cache) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, ch := range c.checkers {
		if ch == nil {
			continue
		}
		if cl, ok := ch.lemmatizer.(interface{ Close() error }); ok {
			_ = cl.Close()
		}
	}
	c.checkers = map[string]*Checker{}
}

// checkerFor возвращает кэшированный чекер языка lang из каталога пакетов root:
// собирается при первом обращении и переиспользуется. Отказ сборки (нет словаря
// или бинарника) кэшируется nil — fail-closed без пересбора на каждый вызов.
func (c *Cache) checkerFor(root, lang string) *Checker {
	key := root + "\x00" + lang
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.checkers == nil {
		c.checkers = map[string]*Checker{}
	}
	if ch, ok := c.checkers[key]; ok {
		return ch
	}
	packDir := filepath.Join(root, "packs", lang)
	stoplist, err := LoadStoplist(packDir)
	if err != nil {
		c.checkers[key] = nil
		return nil
	}
	binary := packLemmatizerBinary(packDir)
	if binary == "" {
		c.checkers[key] = nil
		return nil
	}
	ch := New(lemmarpc.NewClient(binary, nil), stoplist)
	c.checkers[key] = ch
	return ch
}

// profileCheckerFor возвращает кэшированный чекер профиля рейтинга rating из
// каталога пакета packDir (T-37-02): словарь — LoadStoplistProfile, резидент
// лемматизатора — из манифеста пакета. Отказ сборки кэшируется nil (fail-closed).
func (c *Cache) profileCheckerFor(packDir, rating string) *Checker {
	key := "profile\x00" + packDir + "\x00" + rating
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.checkers == nil {
		c.checkers = map[string]*Checker{}
	}
	if ch, ok := c.checkers[key]; ok {
		return ch
	}
	stoplist, err := LoadStoplistProfile(packDir, rating)
	if err != nil {
		c.checkers[key] = nil
		return nil
	}
	binary := packLemmatizerBinary(packDir)
	if binary == "" {
		c.checkers[key] = nil
		return nil
	}
	ch := New(lemmarpc.NewClient(binary, nil), stoplist)
	c.checkers[key] = ch
	return ch
}

// ProfileChecker возвращает кэшированный чекер профиля рейтинга rating из
// каталога пакета packDir (T-37-02); nil — профиль недоступен (fail-closed).
// Общий чекер для живого хода и ковки: резидент лемматизатора один на процесс.
func (c *Cache) ProfileChecker(packDir, rating string) *Checker {
	return c.profileCheckerFor(packDir, rating)
}

// CheckProfileIn проверяет text профилем запретных лемм рейтинга rating из
// каталога пакета packDir (T-37-02): живой ход выбирает профиль по рейтингу
// мира. Чекер и резидент лемматизатора кэшируются; отказ сборки — fail-closed.
func (c *Cache) CheckProfileIn(text, packDir, rating string) (bool, []string) {
	if packDir == "" {
		return false, nil
	}
	ch := c.profileCheckerFor(packDir, rating)
	if ch == nil {
		return false, nil
	}
	return ch.Check(text)
}

// Check — единый словарный фильтр пакета (T-04-11): лемматизирует text клиентом
// T-01-09 и сверяет леммы со stoplist.txt пакета lang. Совпадение по лемме
// ловит и словоформу. Чекер и резидент лемматизатора кэшируются в Cache —
// бинарник запускается один раз, не на каждый вызов (E-01). Словарь читается из
// packs/<lang>/stoplist.txt, не из базы.
func (c *Cache) Check(text string, lang string) (bool, []string) {
	root := engineRootOnce()
	if root == "" {
		return false, nil
	}
	ch := c.checkerFor(root, lang)
	if ch == nil {
		return false, nil
	}
	return ch.Check(text)
}

// Check — пакетная обёртка над общим кэшем DefaultCache.
func Check(text string, lang string) (bool, []string) {
	return defaultCache.Check(text, lang)
}

// Close останавливает резидентов общего кэша DefaultCache.
func Close() {
	defaultCache.Close()
}

// LoadStoplist читает запретные леммы из stoplist.txt пакета (по лемме в строке,
// T-01-08, шаг 6); пустые строки пропускаются.
func LoadStoplist(packDir string) ([]string, error) {
	return loadStoplistFile(filepath.Join(packDir, stoplistFile))
}

// LoadStoplistProfile читает профиль запретных лемм рейтинга rating (T-12-05).
// База — stoplist.txt; рейтинг 16+ усиливается файлом stoplist_16.txt (база + 16+);
// рейтинг 21+ берёт только файл stoplist_21.txt (пустой словарь отключает
// цензора, база не применяется); остальные рейтинги (18+) используют только базу.
// Отсутствие файла профиля — ошибка, а не тихое ослабление словаря (fail-closed).
func LoadStoplistProfile(packDir, rating string) ([]string, error) {
	if rating == rating21Plus {
		return loadStoplistFile(filepath.Join(packDir, stoplist21File))
	}
	base, err := LoadStoplist(packDir)
	if err != nil {
		return nil, err
	}
	if rating != rating16Plus {
		return base, nil
	}
	extra, err := loadStoplistFile(filepath.Join(packDir, stoplist16File))
	if err != nil {
		return nil, err
	}
	return append(base, extra...), nil
}

// loadStoplistFile читает леммы из файла: по одной лемме в строке, пустые строки
// пропускаются.
func loadStoplistFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		out = append(out, line)
	}
	return out, sc.Err()
}

// packLemmatizerBinary возвращает путь бинарника лемматизатора из manifest.json
// пакета (lemmatizer.binary). Бинарник лежит внутри каталога пакета: путь в
// манифесте считается относительно каталога пакета, поэтому staging-папка без
// go.mod находит его рядом со словарём. Пустая строка — бинарник не задан.
func packLemmatizerBinary(packDir string) string {
	m, err := langpack.LoadManifest(filepath.Join(packDir, "manifest.json"))
	if err != nil || m.Lemmatizer.Binary == "" {
		return ""
	}
	name := m.Lemmatizer.Binary
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(packDir, filepath.FromSlash(name))
}
