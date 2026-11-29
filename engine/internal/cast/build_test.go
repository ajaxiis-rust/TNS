package cast_test

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"tns65/internal/cast"
	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/lemmarpc"
)

// castEvents — приёмник событий карты книги: имена событий журнала станка.
type castEvents struct{ names []string }

// count копит имена событий карты: сборка пишет начало, итоги шагов и запись.
func (e *castEvents) count(event string) { e.names = append(e.names, event) }

// has сообщает, было ли событие с таким именем.
func (e *castEvents) has(event string) bool {
	for _, name := range e.names {
		if name == event {
			return true
		}
	}
	return false
}

// reset очищает накопленные события перед следующим прогоном.
func (e *castEvents) reset() { e.names = nil }

// newCastJournal открывает журнал станка во временном каталоге с наблюдателем.
func newCastJournal(t *testing.T) (*journal.Logger, *castEvents) {
	t.Helper()
	logger, err := journal.New(filepath.Join(t.TempDir(), "engine.log"))
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}
	events := &castEvents{}
	logger.OnEvent(events.count)
	return logger, events
}

// buildChunks — синтетическая книга на три главы с четырьмя заведомыми именами
// (P12 §5.9): Снейп меняет роль по главам, описания берутся словарём.
func buildChunks() []cast.Chunk {
	return []cast.Chunk{
		{Ord: 0, Chapter: "Глава 1", Text: "Снейп был высокий и тучный. Снейп угрожал Гарри."},
		{Ord: 1, Chapter: "Глава 2", Text: "Снейпа видели у двери. Он спас Гарри, высокий и тучный. Гермиона и Рон говорили."},
		{Ord: 2, Chapter: "Глава 3", Text: "Снейпу учил Гермионе. На столе лежал пергамент."},
	}
}

// buildForms — словоформы синтетической книги: падежи сливаются по лемме,
// служебные слова отсеиваются профилем, маркеры описаний и ролей — словарём.
func buildForms() map[string]fakeLemma {
	return map[string]fakeLemma{
		"Снейп":     {lemma: "снейп", pos: "NOUN", tags: []string{"Surn"}},
		"Снейпа":    {lemma: "снейп", pos: "NOUN", tags: []string{"Surn"}},
		"Снейпу":    {lemma: "снейп", pos: "NOUN", tags: []string{"Surn"}},
		"Гарри":     {lemma: "гарри", pos: "NOUN", tags: []string{"Name"}},
		"Гермиона":  {lemma: "гермиона", pos: "NOUN", tags: []string{"Name"}},
		"Гермионе":  {lemma: "гермиона", pos: "NOUN", tags: []string{"Name"}},
		"Рон":       {lemma: "рон", pos: "NOUN", tags: []string{"Name"}},
		"Он":        {lemma: "он", pos: "NPRO"},
		"И":         {lemma: "и", pos: "CONJ"},
		"На":        {lemma: "на", pos: "PR"},
		"был":       {lemma: "быть", pos: "VERB"},
		"высокий":   {lemma: "высокий", pos: "ADJF"},
		"тучный":    {lemma: "тучный", pos: "ADJF"},
		"угрожал":   {lemma: "угрожать", pos: "VERB"},
		"видели":    {lemma: "видеть", pos: "VERB"},
		"спас":      {lemma: "спасти", pos: "VERB"},
		"говорили":  {lemma: "говорить", pos: "VERB"},
		"учил":      {lemma: "учить", pos: "VERB"},
		"лежал":     {lemma: "лежать", pos: "VERB"},
		"пергамент": {lemma: "пергамент", pos: "NOUN"},
	}
}

// buildOptions — вход сборки карты синтетической книги: словарь пака ru и
// подменённый лемматизатор.
func buildOptions(bookID int64, dictVersion string) cast.BuildOptions {
	return cast.BuildOptions{
		BookID:      bookID,
		Chunks:      buildChunks(),
		PackDir:     "../../packs/ru",
		DictVersion: dictVersion,
		Lemmatizer:  fakeLemmatizer{forms: buildForms()},
	}
}

// countCastRows считает строки литературной базы по запросу.
func countCastRows(t *testing.T, lit *db.Handle, query string, args ...any) int {
	t.Helper()
	var n int
	if err := lit.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("COUNT: %v", err)
	}
	return n
}

// countLemmatizer считает вызовы лемматизатора: токенизация должна идти одним
// проходом на книгу, а не заново на каждом герое (D-033).
type countLemmatizer struct {
	fakeLemmatizer
	calls int
}

func (c *countLemmatizer) Lemmatize(text string) ([]lemmarpc.Token, error) {
	c.calls++
	return c.fakeLemmatizer.Lemmatize(text)
}

// heroByName читает героя карты по имени книги.
func heroByName(t *testing.T, lit *db.Handle, bookID int64, name string) cast.BookCharacter {
	t.Helper()
	var c cast.BookCharacter
	err := lit.QueryRow(
		`SELECT id, book_id, name, aliases, forms, appearance, description, traits, confidence, first_chunk, last_chunk, mentions, status, created_at
		 FROM book_character WHERE book_id = ? AND name = ?`, bookID, name).
		Scan(&c.ID, &c.BookID, &c.Name, &c.Aliases, &c.Forms, &c.Appearance, &c.Description,
			&c.Traits, &c.Confidence, &c.FirstChunk, &c.LastChunk, &c.Mentions, &c.Status, &c.CreatedAt)
	if err != nil {
		t.Fatalf("герой %q: %v", name, err)
	}
	return c
}

// TestBuildCastMap — «Проверка» МК-2: синтетическая книга из трёх глав с четырьмя
// заведомыми именами даёт строки карты — героев, упоминания по кускам, описания
// и роли отрезками; повторный прогон по тому же ключу дублей не даёт и карту не
// пересчитывает.
func TestBuildCastMap(t *testing.T) {
	lit := newLit(t)
	defer lit.Close()
	bookID := insertBook(t, lit, "Карта книги")

	logger, events := newCastJournal(t)
	opts := buildOptions(bookID, "dict-1")
	opts.Logger = logger
	rep, err := cast.Build(lit, opts)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if rep.Skipped {
		t.Fatalf("первая сборка пропущена: %+v", rep)
	}
	if rep.Characters != 4 {
		t.Fatalf("героев = %d, want 4 (Снейп, Гарри, Гермиона, Рон)", rep.Characters)
	}
	if got := countCastRows(t, lit, `SELECT COUNT(*) FROM book_chunk WHERE book_id = ?`, bookID); got != 3 {
		t.Fatalf("кусков карты = %d, want 3", got)
	}
	// События сборки идут в журнал станка: начало каста, итоги Scan и
	// Describe/ChunkRoles, запись карты.
	for _, event := range []string{
		journal.EventCastStart, journal.EventCastScan,
		journal.EventCastDescribe, journal.EventCastWrite,
	} {
		if !events.has(event) {
			t.Errorf("события %q нет в журнале станка: %v", event, events.names)
		}
	}

	snape := heroByName(t, lit, bookID, "Снейп")
	if snape.Mentions != 4 || snape.FirstChunk != 0 || snape.LastChunk != 2 {
		t.Fatalf("Снейп: упоминаний %d, куски %d-%d; want 4, 0-2", snape.Mentions, snape.FirstChunk, snape.LastChunk)
	}
	var forms []string
	if err := json.Unmarshal([]byte(snape.Forms), &forms); err != nil {
		t.Fatalf("словоформы Снейпа %q: %v", snape.Forms, err)
	}
	if len(forms) != 3 {
		t.Fatalf("словоформ Снейпа = %v, want три словоформы", forms)
	}
	if snape.Aliases != "[]" {
		t.Errorf("алиасы Снейпа = %q, want пусто: колонка принадлежит слиянию разбора", snape.Aliases)
	}
	if snape.Description != "рост — высокий; телосложение — тучный" {
		t.Errorf("описание Снейпа = %q, want оси роста и телосложения", snape.Description)
	}
	if snape.Status != cast.StatusConfirmed {
		t.Errorf("статус Снейпа = %q, want %q (4 упоминания выше порога)", snape.Status, cast.StatusConfirmed)
	}

	if got := countCastRows(t, lit,
		`SELECT COUNT(*) FROM book_character_mention WHERE character_id = ?`, snape.ID); got != 3 {
		t.Errorf("упоминаний Снейпа по кускам = %d, want 3", got)
	}
	roles := heroRoles(t, lit, snape.ID)
	if len(roles) != 3 {
		t.Fatalf("ролей Снейпа = %v, want три отрезка", roles)
	}
	want := []string{"антагонист", "союзник", "наставник"}
	for i, r := range roles {
		if r != want[i] {
			t.Errorf("роль на отрезке %d = %q, want %q", i, r, want[i])
		}
	}
	if rep.Roles < 3 {
		t.Errorf("записано ролей = %d, want ≥ 3 (отрезки Снейпа)", rep.Roles)
	}

	// Повтор по тому же ключу: карта не пересчитывается, дублей нет.
	events.reset()
	rep2, err := cast.Build(lit, opts)
	if err != nil {
		t.Fatalf("Build (повтор): %v", err)
	}
	if !rep2.Skipped || rep2.Reason != cast.ReasonUnchangedKey {
		t.Fatalf("повтор по тому же ключу: %+v, want пропуск по неизменному ключу", rep2)
	}
	if !events.has(journal.EventCastSkip) {
		t.Errorf("события %q нет в журнале станка: %v", journal.EventCastSkip, events.names)
	}
	assertNoDuplicates(t, lit, bookID, 3)
	if got := countCastRows(t, lit, `SELECT COUNT(*) FROM forge_log WHERE kind = ?`, cast.KindCast); got != 1 {
		t.Errorf("строк forge_log kind='cast' = %d, want 1", got)
	}

	// Смена версии словаря — новый ключ: карта пересобирается без дублей.
	opts.DictVersion = "dict-2"
	rep3, err := cast.Build(lit, opts)
	if err != nil {
		t.Fatalf("Build (новая версия словаря): %v", err)
	}
	if rep3.Skipped {
		t.Fatalf("сборка по новой версии словаря пропущена: %+v", rep3)
	}
	assertNoDuplicates(t, lit, bookID, 3)
	if got := countCastRows(t, lit, `SELECT COUNT(*) FROM forge_log WHERE kind = ?`, cast.KindCast); got != 2 {
		t.Errorf("строк forge_log kind='cast' = %d, want 2 (два ключа)", got)
	}

	// Потолок карты: Limit сужает карту до ведущих героев по упоминаниям.
	opts.DictVersion = "dict-3"
	opts.Limit = 2
	rep4, err := cast.Build(lit, opts)
	if err != nil {
		t.Fatalf("Build (потолок карты): %v", err)
	}
	if rep4.Characters != 2 {
		t.Errorf("героев при потолке 2 = %d, want 2", rep4.Characters)
	}
	if got := countCastRows(t, lit, `SELECT COUNT(*) FROM book_character WHERE book_id = ?`, bookID); got != 2 {
		t.Errorf("строк героев при потолке = %d, want 2", got)
	}
}

// TestBuildConfirmMentions — «Проверка» МК-5.1: герой с порогом упоминаний и выше
// пишется в карту подтверждённым, редкие имена — кандидатами; промоушен в мир
// берёт только подтверждённых.
func TestBuildConfirmMentions(t *testing.T) {
	lit := newLit(t)
	defer lit.Close()
	bookID := insertBook(t, lit, "Порог подтверждения")

	if _, err := cast.Build(lit, buildOptions(bookID, "dict-1")); err != nil {
		t.Fatalf("Build: %v", err)
	}

	// Снейп упомянут четыре раза, Гарри и Гермиона — по два, Рон — один.
	want := map[string]string{
		"Снейп":    cast.StatusConfirmed,
		"Гарри":    cast.StatusCandidate,
		"Гермиона": cast.StatusCandidate,
		"Рон":      cast.StatusCandidate,
	}
	for name, status := range want {
		if got := heroByName(t, lit, bookID, name).Status; got != status {
			t.Errorf("статус %q = %q, want %q", name, got, status)
		}
	}

	top, err := cast.PromoteTopConfirmed(lit, bookID, 0)
	if err != nil {
		t.Fatalf("PromoteTopConfirmed: %v", err)
	}
	if len(top) != 1 || top[0].Name != "Снейп" {
		t.Fatalf("промоушен = %+v, want только подтверждённый Снейп", top)
	}
	for _, c := range top {
		if c.Status != cast.StatusConfirmed {
			t.Errorf("в промоушене кандидат %q со статусом %q", c.Name, c.Status)
		}
	}
}

// TestCastFormsField — «Проверка» T-14-19: словоформы скана и алиасы слияния —
// разные поля. Строки карты несут словоформы в forms, aliases остаётся пустым:
// его пишет только разбор (deepread.WriteCharacterProfiles).
func TestCastFormsField(t *testing.T) {
	lit := newLit(t)
	defer lit.Close()
	bookID := insertBook(t, lit, "Словоформы карты")

	if _, err := cast.Build(lit, buildOptions(bookID, "dict-1")); err != nil {
		t.Fatalf("Build: %v", err)
	}

	snape := heroByName(t, lit, bookID, "Снейп")
	var forms []string
	if err := json.Unmarshal([]byte(snape.Forms), &forms); err != nil {
		t.Fatalf("словоформы Снейпа %q: %v", snape.Forms, err)
	}
	have := make(map[string]bool, len(forms))
	for _, form := range forms {
		have[form] = true
	}
	for _, want := range []string{"Снейп", "Снейпа", "Снейпу"} {
		if !have[want] {
			t.Errorf("в словоформах Снейпа нет %q: %v", want, forms)
		}
	}
	if snape.Aliases != "[]" {
		t.Errorf("aliases Снейпа = %q, want пусто", snape.Aliases)
	}

	// Каждая строка карты: формы непусты, алиасы пусты.
	rows, err := lit.Query(`SELECT name, forms, aliases FROM book_character WHERE book_id = ?`, bookID)
	if err != nil {
		t.Fatalf("SELECT строк карты: %v", err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var name, rawForms, rawAliases string
		if err := rows.Scan(&name, &rawForms, &rawAliases); err != nil {
			t.Fatalf("SELECT строк карты scan: %v", err)
		}
		count++
		var rowForms []string
		if err := json.Unmarshal([]byte(rawForms), &rowForms); err != nil {
			t.Errorf("словоформы %q = %q: %v", name, rawForms, err)
			continue
		}
		if len(rowForms) == 0 {
			t.Errorf("у героя %q пустые словоформы", name)
		}
		if rawAliases != "[]" {
			t.Errorf("aliases героя %q = %q, want пусто", name, rawAliases)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("SELECT строк карты rows: %v", err)
	}
	if count == 0 {
		t.Fatal("карта книги пуста: строк карты нет")
	}
}

// TestBuildTokenizesOnce — «Проверка» D-033: описания и роли получают готовые
// предложения, поэтому лемматизатор зовётся по разу на кусок скана и на
// предложение, а не умноженно на число героев.
func TestBuildTokenizesOnce(t *testing.T) {
	lit := newLit(t)
	defer lit.Close()
	bookID := insertBook(t, lit, "Один разбор")

	lem := &countLemmatizer{fakeLemmatizer: fakeLemmatizer{forms: buildForms()}}
	opts := buildOptions(bookID, "dict-1")
	opts.Lemmatizer = lem
	if _, err := cast.Build(lit, opts); err != nil {
		t.Fatalf("Build: %v", err)
	}
	// Три куска скана и семь предложений трёх глав карты (2+3+2).
	const wantCalls = 3 + 7
	if lem.calls != wantCalls {
		t.Errorf("вызовов лемматизатора = %d, want %d: текст лемматизируется заново на герое", lem.calls, wantCalls)
	}
}

// TestBuildTieResolver — «Проверка» D-031: ничья маркеров без слота пишется в
// журнал станка и решается по алфавиту, слот выбирает роль сам.
func TestBuildTieResolver(t *testing.T) {
	lit := newLit(t)
	defer lit.Close()
	bookID := insertBook(t, lit, "Спор ролей")

	chunks := []cast.Chunk{{Ord: 0, Chapter: "Глава 1", Text: "Снейп угрожал и спас Гарри."}}
	logger, events := newCastJournal(t)
	opts := cast.BuildOptions{
		BookID:      bookID,
		Chunks:      chunks,
		PackDir:     "../../packs/ru",
		DictVersion: "dict-1",
		Lemmatizer:  fakeLemmatizer{forms: buildForms()},
		Logger:      logger,
	}
	if _, err := cast.Build(lit, opts); err != nil {
		t.Fatalf("Build: %v", err)
	}
	roles := heroRoles(t, lit, heroByName(t, lit, bookID, "Снейп").ID)
	if len(roles) != 1 || roles[0] != string(cast.RoleAntagonist) {
		t.Fatalf("роль без слота = %v, want [%s] (первый по алфавиту)", roles, cast.RoleAntagonist)
	}
	if !events.has(journal.EventCastTie) {
		t.Errorf("ничья ролей не записана в журнал станка: %v", events.names)
	}

	events.reset()
	opts.DictVersion = "dict-2"
	opts.Resolver = pickResolver{role: cast.RoleAlly}
	if _, err := cast.Build(lit, opts); err != nil {
		t.Fatalf("Build(резолвер): %v", err)
	}
	roles = heroRoles(t, lit, heroByName(t, lit, bookID, "Снейп").ID)
	if len(roles) != 1 || roles[0] != string(cast.RoleAlly) {
		t.Errorf("роль со слотом = %v, want [%s]", roles, cast.RoleAlly)
	}
	if events.has(journal.EventCastTie) {
		t.Errorf("при подключённом слоте ничья пишется в журнал: %v", events.names)
	}
}

// TestBuildNamesList — «Проверка» D-037: готовый список имён подтверждает
// встреченного героя и добавляет пропущенного.
func TestBuildNamesList(t *testing.T) {
	lit := newLit(t)
	defer lit.Close()
	bookID := insertBook(t, lit, "Список имён")

	opts := buildOptions(bookID, "dict-1")
	opts.Names = []string{"Седрик", "Гарри"}
	rep, err := cast.Build(lit, opts)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if rep.Characters != 5 {
		t.Errorf("героев = %d, want 5 (четыре из текста и Седрик из списка)", rep.Characters)
	}
	cedric := heroByName(t, lit, bookID, "Седрик")
	if cedric.Status != cast.StatusConfirmed || cedric.Mentions != 0 {
		t.Errorf("Седрик = status %q, mentions %d; want confirmed без упоминаний", cedric.Status, cedric.Mentions)
	}
	if got := heroByName(t, lit, bookID, "Гарри").Status; got != cast.StatusConfirmed {
		t.Errorf("Гарри из текста = %q, want %q (импорт подтверждает встреченное имя)", got, cast.StatusConfirmed)
	}
}

// assertNoDuplicates проверяет, что карта книги держит четыре героя и не растит
// строк при пересборке.
func assertNoDuplicates(t *testing.T, lit *db.Handle, bookID int64, wantRoles int) {
	t.Helper()
	if got := countCastRows(t, lit, `SELECT COUNT(*) FROM book_character WHERE book_id = ?`, bookID); got != 4 {
		t.Errorf("героев карты = %d, want 4", got)
	}
	snape := heroByName(t, lit, bookID, "Снейп")
	if got := countCastRows(t, lit,
		`SELECT COUNT(*) FROM book_character_mention WHERE character_id = ?`, snape.ID); got != 3 {
		t.Errorf("упоминаний Снейпа = %d, want 3", got)
	}
	if got := countCastRows(t, lit,
		`SELECT COUNT(*) FROM book_character_role WHERE character_id = ?`, snape.ID); got != wantRoles {
		t.Errorf("ролей Снейпа = %d, want %d", got, wantRoles)
	}
}

// heroRoles читает роли героя по отрезкам в порядке кусков.
func heroRoles(t *testing.T, lit *db.Handle, characterID int64) []string {
	t.Helper()
	rows, err := lit.Query(
		`SELECT role FROM book_character_role WHERE character_id = ? ORDER BY from_chunk, id`, characterID)
	if err != nil {
		t.Fatalf("SELECT роли: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			t.Fatalf("Scan роли: %v", err)
		}
		out = append(out, role)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("роли: %v", err)
	}
	return out
}
