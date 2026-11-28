package cast_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"tns65/internal/cast"
	"tns65/internal/lemmarpc"
)

// fakeLemmatizer — подставной лемматизатор скана: лемма и теги из карты форм,
// иначе — лемма-форма в нижнем регистре (как в censor_test).
type fakeLemmatizer struct {
	forms map[string]fakeLemma
}

type fakeLemma struct {
	lemma string
	pos   string
	tags  []string
}

func (f fakeLemmatizer) Lemmatize(text string) ([]lemmarpc.Token, error) {
	var tokens []lemmarpc.Token
	for _, w := range strings.Fields(text) {
		w = strings.Trim(w, ".,!?;:—–-«»\"'()[]")
		info, ok := f.forms[w]
		if !ok {
			info = fakeLemma{lemma: strings.ToLower(w), pos: "NOUN"}
		}
		tokens = append(tokens, lemmarpc.Token{Form: w, Lemma: info.lemma, Pos: info.pos, Tags: info.tags})
	}
	return tokens, nil
}

// scanForms — словоформы фикстуры: падежные формы сливаются по лемме,
// служебные слова и нарицательные отсеиваются профилем.
func scanForms() map[string]fakeLemma {
	return map[string]fakeLemma{
		"Снейп":     {lemma: "снейп", pos: "NOUN", tags: []string{"Surn"}},
		"Снейпа":    {lemma: "снейп", pos: "NOUN", tags: []string{"Surn"}},
		"Снейпу":    {lemma: "снейп", pos: "NOUN", tags: []string{"Surn"}},
		"Гарри":     {lemma: "гарри", pos: "NOUN", tags: []string{"Name"}},
		"Гермиона":  {lemma: "гермиона", pos: "NOUN", tags: []string{"Name"}},
		"Гермионе":  {lemma: "гермиона", pos: "NOUN", tags: []string{"Name"}},
		"Рон":       {lemma: "рон", pos: "NOUN", tags: []string{"Name"}},
		"Рона":      {lemma: "рон", pos: "NOUN", tags: []string{"Name"}},
		"И":         {lemma: "и", pos: "CONJ"},
		"В":         {lemma: "в", pos: "PR"},
		"На":        {lemma: "на", pos: "PR"},
		"Он":        {lemma: "он", pos: "NPRO"},
		"сказал":    {lemma: "сказать", pos: "VERB"},
		"говорили":  {lemma: "говорить", pos: "VERB"},
		"спросил":   {lemma: "спросить", pos: "VERB"},
		"Профессор": {lemma: "профессор", pos: "NOUN"},
		"профессор": {lemma: "профессор", pos: "NOUN"},
	}
}

// ruProfile — русский профиль скана (полный профиль в cast.Profile).
func ruProfile(t *testing.T) cast.LangProfile {
	t.Helper()
	p, ok := cast.Profile("ru")
	if !ok {
		t.Fatalf("профиль ru не найден")
	}
	return p
}

func findCandidate(cands []cast.Candidate, name string) *cast.Candidate {
	for i := range cands {
		if cands[i].Name == name {
			return &cands[i]
		}
	}
	return nil
}

func hasAlias(c *cast.Candidate, form string) bool {
	for _, a := range c.Aliases {
		if a == form {
			return true
		}
	}
	return false
}

// aliasCount считает вхождения формы в алиасах: отчество приписывается имени
// при каждом соседстве, а хранится один раз (T-14-25).
func aliasCount(c *cast.Candidate, form string) int {
	n := 0
	for _, a := range c.Aliases {
		if a == form {
			n++
		}
	}
	return n
}

// punctLemmatizer — лемматизатор с сохранением пунктуации в форме: проверяет
// распознавание начала предложения (боевой клиент пунктуацию не срезает).
type punctLemmatizer struct {
	forms map[string]fakeLemma
}

func (p punctLemmatizer) Lemmatize(text string) ([]lemmarpc.Token, error) {
	var tokens []lemmarpc.Token
	for _, w := range strings.Fields(text) {
		key := strings.Trim(w, ".,!?;:—–-«»\"'()[]")
		info, ok := p.forms[key]
		if !ok {
			info = fakeLemma{lemma: strings.ToLower(key), pos: "NOUN"}
		}
		tokens = append(tokens, lemmarpc.Token{Form: w, Lemma: info.lemma, Pos: info.pos, Tags: info.tags})
	}
	return tokens, nil
}

// TestScanSentenceStartNoise — калибровка GOLD 17.11: слово с заглавной в начале
// предложения именем не считается, если лемматизатор не пометил его как имя
// собственным. «Однако», «Затем», «Секс» отсеяны; «Натали» и «Саймон» с тегом
// Name остаются.
func TestScanSentenceStartNoise(t *testing.T) {
	forms := map[string]fakeLemma{
		"Однако":  {lemma: "однако", pos: "CONJ"},
		"Затем":   {lemma: "затем", pos: "ADVB"},
		"Секс":    {lemma: "секс", pos: "NOUN"},
		"Натали":  {lemma: "натали", pos: "NOUN", tags: []string{"Name"}},
		"Саймон":  {lemma: "саймон", pos: "NOUN", tags: []string{"Name"}},
		"вошла":   {lemma: "войти", pos: "VERB"},
		"сказал":  {lemma: "сказать", pos: "VERB"},
		"был":     {lemma: "быть", pos: "VERB"},
		"увидел":  {lemma: "увидеть", pos: "VERB"},
		"берег":   {lemma: "берег", pos: "NOUN"},
		"молчал":  {lemma: "молчать", pos: "VERB"},
		"Дальний": {lemma: "дальний", pos: "ADJF"},
		"Сайрус":  {lemma: "сайрусый", pos: "ADJS"},
		"Потом":   {lemma: "потом", pos: "ADVB"},
	}
	chunks := []cast.Chunk{
		{Ord: 1, Text: "Однако Натали вошла в комнату. Секс был важен. Затем Саймон сказал слово."},
		{Ord: 2, Text: "Он увидел Дальний берег. Потом Сайрус молчал."},
	}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: punctLemmatizer{forms: forms},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	for _, name := range []string{"Натали", "Саймон", "Сайрусый"} {
		if findCandidate(cands, name) == nil {
			t.Errorf("имя %q не найдено; кандидаты: %+v", name, namesOf(cands))
		}
	}
	for _, name := range []string{"Однако", "Затем", "Секс", "Дальний", "Потом"} {
		if c := findCandidate(cands, name); c != nil {
			t.Errorf("шум %q не отсеян: %+v", name, c)
		}
	}
}

// TestScanCandidates — «Проверка» T-12-22: синтетическая книга на 3 главы с 4
// заведомыми именами; все найдены, служебные слова отсеяны; «Снейп», «Снейпа»,
// «Снейпу» — одна запись.
func TestScanCandidates(t *testing.T) {
	chunks := []cast.Chunk{
		{Ord: 1, Chapter: "Глава 1", Text: "Снейп вошёл в зал. В зале сидел Гарри. Он сказал мало."},
		{Ord: 2, Chapter: "Глава 2", Text: "Снейпа видели у двери. Гермиона и Рон говорили. И Снейпу передали записку."},
		{Ord: 3, Chapter: "Глава 3", Text: "Профессор Снейп сказал Гермионе. На столе лежал пергамент."},
	}

	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: scanForms()},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}

	// Все четыре заведомых имени найдены.
	for _, name := range []string{"Снейп", "Гарри", "Гермиона", "Рон"} {
		if findCandidate(cands, name) == nil {
			t.Errorf("имя %q не найдено; кандидаты: %+v", name, namesOf(cands))
		}
	}

	// Служебные слова и нарицательное отсеяны.
	for _, name := range []string{"И", "В", "На", "Он", "Профессор"} {
		if c := findCandidate(cands, name); c != nil {
			t.Errorf("служебное/нарицательное %q не отсеяно: %+v", name, c)
		}
	}

	// «Снейп», «Снейпа», «Снейпу» — одна запись, слитая по лемме.
	snape := findCandidate(cands, "Снейп")
	if snape == nil {
		t.Fatal("Снейп не найден")
	}
	if snape.Lemma != "снейп" {
		t.Errorf("Снейп.Lemma = %q, want «снейп»", snape.Lemma)
	}
	for _, form := range []string{"Снейп", "Снейпа", "Снейпу"} {
		if !hasAlias(snape, form) {
			t.Errorf("алиас %q отсутствует у Снейпа: %v", form, snape.Aliases)
		}
	}
	if snape.Mentions != 4 {
		t.Errorf("Снейп.Mentions = %d, want 4 (Снейп, Снейпа, Снейпу, Снейп)", snape.Mentions)
	}
	if snape.FirstChunk != 1 || snape.LastChunk != 3 {
		t.Errorf("Снейп first/last = %d/%d, want 1/3", snape.FirstChunk, snape.LastChunk)
	}
	if snape.ByChunk[1] != 1 || snape.ByChunk[2] != 2 || snape.ByChunk[3] != 1 {
		t.Errorf("Снейп.ByChunk = %v, want {1:1 2:2 3:1}", snape.ByChunk)
	}

	// Атрибуция реплики: «Снейп сказал» в главе 3 — глагол речи рядом.
	if snape.Speech == 0 {
		t.Errorf("Снейп.Speech = 0, want > 0 (рядом «сказал»)")
	}

	// Гермиона и Рон слиты по падежным формам в одну запись.
	herm := findCandidate(cands, "Гермиона")
	if herm == nil || herm.Mentions != 2 || !hasAlias(herm, "Гермионе") {
		t.Errorf("Гермиона = %+v, want 2 упоминания с формой «Гермионе»", herm)
	}
}

// TestScanImportsNames — импорт готового списка имён файлом добавляет
// пропущенного героя и подтверждает найденного.
func TestScanImportsNames(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "names.txt")
	if err := os.WriteFile(path, []byte("# канон\nСнейп\nДамблдор\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	names, err := cast.LoadNames(path)
	if err != nil {
		t.Fatalf("LoadNames: %v", err)
	}
	if len(names) != 2 || names[0] != "Снейп" || names[1] != "Дамблдор" {
		t.Fatalf("LoadNames = %v, want [Снейп Дамблдор]", names)
	}

	chunks := []cast.Chunk{{Ord: 1, Chapter: "Глава 1", Text: "Снейп вошёл в зал."}}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: scanForms()},
		Profile:    ruProfile(t),
		Names:      names,
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}

	snape := findCandidate(cands, "Снейп")
	if snape == nil || !snape.Imported {
		t.Errorf("импортированный Снейп должен быть подтверждён: %+v", snape)
	}
	dumb := findCandidate(cands, "Дамблдор")
	if dumb == nil || !dumb.Imported || dumb.Mentions != 0 {
		t.Errorf("Дамблдор должен быть импортирован без упоминаний: %+v", dumb)
	}
}

// writeNamesFile кладёт словарь семей имён во временный каталог.
func writeNamesFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "names.txt")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

// TestNameFamiliesFold — «Проверка» T-14-28: «Пётр» и «Петя» по словарю семей —
// одна карточка, хотя стемы у лемм расходятся.
func TestNameFamiliesFold(t *testing.T) {
	path := writeNamesFile(t, "# семьи имён\nПётр: Петя, Петька\n")
	families, err := cast.LoadNameFamilies(path)
	if err != nil {
		t.Fatalf("LoadNameFamilies: %v", err)
	}
	if families["петя"] != "пётр" || families["пётр"] != "пётр" {
		t.Fatalf("словарь семей: %v, want петя→пётр", families)
	}

	forms := map[string]fakeLemma{
		"Пётр":   {lemma: "пётр", pos: "NOUN", tags: []string{"Name", "masc"}},
		"Петя":   {lemma: "петя", pos: "NOUN", tags: []string{"Name", "masc"}},
		"сказал": {lemma: "сказать", pos: "VERB"},
		"и":      {lemma: "и", pos: "CONJ"},
		"молчал": {lemma: "молчать", pos: "VERB"},
	}
	chunks := []cast.Chunk{
		{Ord: 1, Text: "Пётр сказал и молчал."},
		{Ord: 2, Text: "Петя молчал."},
	}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer:   fakeLemmatizer{forms: forms},
		Profile:      ruProfile(t),
		NameFamilies: families,
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(cands) != 1 {
		t.Fatalf("героев %d, want одного: %+v", len(cands), namesOf(cands))
	}
	if !hasAlias(&cands[0], "Пётр") || !hasAlias(&cands[0], "Петя") {
		t.Errorf("алиасы карточки: %v, want «Пётр» и «Петя»", cands[0].Aliases)
	}
	if cands[0].Mentions != 2 {
		t.Errorf("упоминаний %d, want 2: %+v", cands[0].Mentions, cands[0])
	}
}

// TestNameFamiliesMissingFile — «Проверка» T-14-28: словаря нет — не ошибка,
// скан работает без него.
func TestNameFamiliesMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "packs", "ru", "names.txt")
	families, err := cast.LoadNameFamilies(path)
	if err != nil {
		t.Fatalf("LoadNameFamilies без файла: %v", err)
	}
	if len(families) != 0 {
		t.Fatalf("словарь без файла не пуст: %v", families)
	}

	chunks := []cast.Chunk{{Ord: 1, Text: "Снейп вошёл в зал."}}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer:   fakeLemmatizer{forms: scanForms()},
		Profile:      ruProfile(t),
		NameFamilies: families,
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if findCandidate(cands, "Снейп") == nil {
		t.Errorf("Снейп не найден без словаря семей: %+v", namesOf(cands))
	}
}

// TestNameFamiliesNoCrossFamily — «Проверка» T-14-28: форма, стоящая в двух
// семьях («Саша»), из словаря выпадает и не склеивает чужую семью.
func TestNameFamiliesNoCrossFamily(t *testing.T) {
	path := writeNamesFile(t, "Александр: Саша\nАлександра: Саша\n")
	families, err := cast.LoadNameFamilies(path)
	if err != nil {
		t.Fatalf("LoadNameFamilies: %v", err)
	}
	if _, ok := families["саша"]; ok {
		t.Fatalf("неоднозначная форма «Саша» осталась в словаре: %v", families)
	}

	forms := map[string]fakeLemma{
		"Александр":  {lemma: "александр", pos: "NOUN", tags: []string{"Name", "masc"}},
		"Александра": {lemma: "александра", pos: "NOUN", tags: []string{"Name", "femn"}},
		"Саша":       {lemma: "саша", pos: "NOUN", tags: []string{"Name"}},
		"сказал":     {lemma: "сказать", pos: "VERB"},
		"и":          {lemma: "и", pos: "CONJ"},
	}
	chunks := []cast.Chunk{{Ord: 1, Text: "Александр сказал и Саша сказал. Александра и Саша."}}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer:   fakeLemmatizer{forms: forms},
		Profile:      ruProfile(t),
		NameFamilies: families,
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(cands) != 3 {
		t.Fatalf("героев %d, want трёх: %+v", len(cands), namesOf(cands))
	}
	for _, name := range []string{"Александр", "Александра", "Саша"} {
		if findCandidate(cands, name) == nil {
			t.Errorf("«%s» потерян: %+v", name, namesOf(cands))
		}
	}
}

// TestScanWithoutLemmatizer — без лемматизатора скан деградирует до заглавных
// (quick остаётся рабочим, слот не нужен).
func TestScanWithoutLemmatizer(t *testing.T) {
	chunks := []cast.Chunk{{Ord: 1, Chapter: "Глава 1", Text: "Снейп вошёл. И сказал."}}
	cands, err := cast.Scan(chunks, cast.ScanOptions{Profile: ruProfile(t)})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if findCandidate(cands, "Снейп") == nil {
		t.Errorf("Снейп не найден без лемматизатора: %+v", namesOf(cands))
	}
	if c := findCandidate(cands, "И"); c != nil {
		t.Errorf("служебное «И» не отсеяно без лемматизатора: %+v", c)
	}
}

// TestScanShortNames — «Проверка» T-14-21: инициалы «Д», «М» с тегом Init и
// двухрунная форма с тегом Name в карту не попадают, короткие обрывки не
// оседают в алиасах, а обычное имя остаётся.
func TestScanShortNames(t *testing.T) {
	forms := map[string]fakeLemma{
		"Д":      {lemma: "д", pos: "NOUN", tags: []string{"Init"}},
		"М":      {lemma: "м", pos: "NOUN", tags: []string{"Init"}},
		"Ли":     {lemma: "ли", pos: "NOUN", tags: []string{"Name"}},
		"Смок":   {lemma: "смок", pos: "NOUN", tags: []string{"Name"}},
		"сказал": {lemma: "сказать", pos: "VERB"},
		"и":      {lemma: "и", pos: "CONJ"},
		"молчал": {lemma: "молчать", pos: "VERB"},
	}
	chunks := []cast.Chunk{{Ord: 1, Text: "Д сказал и М. Ли молчал. Смок сказал слово."}}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: forms},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	for _, name := range []string{"Д", "М", "Ли"} {
		if c := findCandidate(cands, name); c != nil {
			t.Errorf("короткое имя %q не отсеяно: %+v", name, c)
		}
	}
	smok := findCandidate(cands, "Смок")
	if smok == nil {
		t.Fatalf("Смок не найден; кандидаты: %+v", namesOf(cands))
	}
	if len(cands) != 1 {
		t.Errorf("скан отдал %d героев, want одного: %+v", len(cands), namesOf(cands))
	}
	for _, alias := range smok.Aliases {
		if utf8.RuneCountInString(alias) < 3 {
			t.Errorf("короткий обрывок %q в алиасах Смока: %v", alias, smok.Aliases)
		}
	}
}

// TestScanCommonNoise — «Проверка» T-14-21: нарицательные «Камин», «Крест» и
// латиница без тега Name («Woman», «Wonder») отсеяны, а имена «Смок» и
// «Гастелла» на месте.
func TestScanCommonNoise(t *testing.T) {
	forms := map[string]fakeLemma{
		"Смок":     {lemma: "смок", pos: "NOUN", tags: []string{"Name"}},
		"Гастелла": {lemma: "гастелла", pos: "NOUN", tags: []string{"Name"}},
		"Камин":    {lemma: "камин", pos: "NOUN"},
		"Крест":    {lemma: "крест", pos: "NOUN"},
		"Woman":    {lemma: "woman", pos: "NOUN"},
		"Wonder":   {lemma: "wonder", pos: "NOUN"},
		"увидел":   {lemma: "увидеть", pos: "VERB"},
		"сказала":  {lemma: "сказать", pos: "VERB"},
		"и":        {lemma: "и", pos: "CONJ"},
	}
	chunks := []cast.Chunk{
		{Ord: 1, Text: "Смок увидел Камин, Крест, Woman и Wonder."},
		{Ord: 2, Text: "Гастелла сказала слово. Смок молчал."},
	}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: forms},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	for _, name := range []string{"Камин", "Крест", "Woman", "Wonder"} {
		if c := findCandidate(cands, name); c != nil {
			t.Errorf("нарицательное/латиница %q не отсеяно: %+v", name, c)
		}
	}
	for _, name := range []string{"Смок", "Гастелла"} {
		if findCandidate(cands, name) == nil {
			t.Errorf("имя %q не найдено; кандидаты: %+v", name, namesOf(cands))
		}
	}
}

// TestNameStem — «Проверка» T-14-16: падежные формы имени вне словаря сводятся
// к стему, короткие имена и слова на «о» не трогаются, окончание «-ов» не
// падежное, прочие языки — лемма как есть.
func TestNameStem(t *testing.T) {
	cases := []struct{ in, want string }{
		{"смок", "смок"}, {"смока", "смок"}, {"смоку", "смок"},
		{"изольда", "изольд"}, {"изольды", "изольд"},
		{"лусква", "лускв"}, {"лусквы", "лускв"}, {"лусквой", "лускв"},
		{"джа", "джа"},
		{"джой", "джой"},
		{"волков", "волков"},
		{"мак-кэн", "мак-кэн"}, {"мак-кэна", "мак-кэн"},
		{"слово", "слово"},
	}
	for _, c := range cases {
		if got := cast.NameStem(c.in, "ru"); got != c.want {
			t.Errorf("NameStem(%q, ru) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := cast.NameStem("Смока", "en"); got != "смока" {
		t.Errorf("NameStem(«Смока», en) = %q, want «смока»", got)
	}
}

// TestFoldNameForms — «Проверка» T-14-16: три словоформы одного имени дают
// одного героя с алиасами из всех форм и суммой упоминаний; «Смок» и «Джой»
// остаются разными записями.
func TestFoldNameForms(t *testing.T) {
	cands := []cast.Candidate{
		{
			Name: "Смок", Lemma: "смок", Aliases: []string{"Смок"},
			FirstChunk: 1, LastChunk: 3, Mentions: 3, Speech: 1,
			ByChunk: map[int64]int64{1: 2, 3: 1},
		},
		{
			Name: "Смока", Lemma: "смока", Aliases: []string{"Смока"},
			FirstChunk: 3, LastChunk: 3, Mentions: 1,
			ByChunk: map[int64]int64{3: 1},
		},
		{
			Name: "Смоку", Lemma: "смоку", Aliases: []string{"Смоку"},
			FirstChunk: 3, LastChunk: 3, Mentions: 1, Imported: true,
			ByChunk: map[int64]int64{3: 1},
		},
		{
			Name: "Джой", Lemma: "джой", Aliases: []string{"Джой"},
			FirstChunk: 2, LastChunk: 2, Mentions: 1,
			ByChunk: map[int64]int64{2: 1},
		},
	}
	folded := cast.FoldNameForms(cands)
	if len(folded) != 2 {
		t.Fatalf("после склейки %d героев, want 2: %+v", len(folded), namesOf(folded))
	}
	smok := folded[0]
	if smok.Name != "Смок" {
		t.Errorf("герой = %q, want «Смок» (порядок по первому появлению)", smok.Name)
	}
	for _, form := range []string{"Смок", "Смока", "Смоку"} {
		if !hasAlias(&smok, form) {
			t.Errorf("алиас %q отсутствует: %v", form, smok.Aliases)
		}
	}
	if len(smok.Aliases) != 3 {
		t.Errorf("алиасы = %v, want три формы без повторов", smok.Aliases)
	}
	if smok.Mentions != 5 || smok.Speech != 1 {
		t.Errorf("упоминаний/речи = %d/%d, want 5/1", smok.Mentions, smok.Speech)
	}
	if smok.FirstChunk != 1 || smok.LastChunk != 3 {
		t.Errorf("first/last = %d/%d, want 1/3", smok.FirstChunk, smok.LastChunk)
	}
	if smok.ByChunk[1] != 2 || smok.ByChunk[3] != 3 {
		t.Errorf("ByChunk = %v, want {1:2 3:3}", smok.ByChunk)
	}
	if !smok.Imported {
		t.Error("импорт слитой записи потерян")
	}
	if folded[1].Name != "Джой" || folded[1].Mentions != 1 {
		t.Errorf("Джой = %+v, want отдельную запись с одним упоминанием", folded[1])
	}

	// Равные упоминания: имя — форма, меньшая лексикографически.
	tie := cast.FoldNameForms([]cast.Candidate{
		{Name: "Изольды", Lemma: "изольды", Mentions: 1, FirstChunk: 4, LastChunk: 4, ByChunk: map[int64]int64{4: 1}},
		{Name: "Изольда", Lemma: "изольда", Mentions: 1, FirstChunk: 4, LastChunk: 4, ByChunk: map[int64]int64{4: 1}},
	})
	if len(tie) != 1 || tie[0].Name != "Изольда" || tie[0].Mentions != 2 {
		t.Errorf("Изольда = %+v, want одну запись «Изольда» с двумя упоминаниями", tie)
	}

	// Общий стем от 4 рун достаточен: словоформы одного имени из разных кусков
	// дают одну запись с алиасами из обеих форм (T-14-18).
	across := cast.FoldNameForms([]cast.Candidate{
		{Name: "Лусква", Lemma: "лусква", Mentions: 2, FirstChunk: 1, LastChunk: 1, ByChunk: map[int64]int64{1: 2}},
		{Name: "Лусквой", Lemma: "лусквой", Mentions: 1, FirstChunk: 7, LastChunk: 7, ByChunk: map[int64]int64{7: 1}},
	})
	if len(across) != 1 || across[0].Name != "Лусква" || across[0].Mentions != 3 {
		t.Fatalf("словоформы из разных кусков = %+v, want одного героя «Лусква» с тремя упоминаниями", namesOf(across))
	}
	for _, form := range []string{"Лусква", "Лусквой"} {
		if !hasAlias(&across[0], form) {
			t.Errorf("алиас %q отсутствует: %v", form, across[0].Aliases)
		}
	}

	// Короткие имена без общего стема остаются разными героями.
	short := cast.FoldNameForms([]cast.Candidate{
		{Name: "Джа", Lemma: "джа", Mentions: 1, FirstChunk: 2, LastChunk: 2, ByChunk: map[int64]int64{2: 1}},
		{Name: "Джой", Lemma: "джой", Mentions: 1, FirstChunk: 5, LastChunk: 5, ByChunk: map[int64]int64{5: 1}},
	})
	if len(short) != 2 {
		t.Errorf("«Джа» и «Джой» склеены: %+v", namesOf(short))
	}
}

// TestFoldShortStemSharedChunk — «Проверка» T-14-27: «Роба», «Роб» и «Робу» —
// один человек: короткий стем в 3 руны склеивается при общем куске упоминаний.
func TestFoldShortStemSharedChunk(t *testing.T) {
	folded := cast.FoldNameForms([]cast.Candidate{
		{
			Name: "Роба", Lemma: "роба", Aliases: []string{"Роба"},
			FirstChunk: 3, LastChunk: 7, Mentions: 4,
			ByChunk: map[int64]int64{3: 2, 7: 2},
		},
		{
			Name: "Роб", Lemma: "роб", Aliases: []string{"Роб"},
			FirstChunk: 3, LastChunk: 7, Mentions: 2,
			ByChunk: map[int64]int64{3: 1, 7: 1},
		},
		{
			Name: "Робу", Lemma: "робу", Aliases: []string{"Робу"},
			FirstChunk: 7, LastChunk: 7, Mentions: 1,
			ByChunk: map[int64]int64{7: 1},
		},
	})
	if len(folded) != 1 {
		t.Fatalf("«Роба», «Роб» и «Робу» не склеены: %+v", namesOf(folded))
	}
	rob := folded[0]
	if rob.Name != "Роба" || rob.Mentions != 7 {
		t.Errorf("герой = %q с %d упоминаниями, want «Роба» с 7", rob.Name, rob.Mentions)
	}
	for _, form := range []string{"Роба", "Роб", "Робу"} {
		if !hasAlias(&rob, form) {
			t.Errorf("алиас %q отсутствует: %v", form, rob.Aliases)
		}
	}

	// Пол нарицательного разбора не мешает: «Роба» — женское слово «роба», но
	// человек тот же, поэтому пол берётся только у слова с тегом имени (T-14-27).
	forms := map[string]fakeLemma{
		"Роба": {lemma: "роба", pos: "NOUN", tags: []string{"femn"}},
		"Роб":  {lemma: "роб", pos: "NOUN", tags: []string{"masc"}},
	}
	chunks := []cast.Chunk{{Ord: 1, Text: "сказал Роба. Роба и Роб."}}
	scanned, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: forms},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(scanned) != 1 || scanned[0].Mentions != 3 {
		t.Errorf("«Роба» и «Роб» не склеены: %+v", namesOf(scanned))
	}
}

// TestFoldShortStemNoChunk — «Проверка» T-14-27: короткий стем склеивает только
// при общем куске; «Джо» и «Джон» — разные люди даже в одних кусках.
func TestFoldShortStemNoChunk(t *testing.T) {
	// Общий короткий стем, но разные куски — разные записи.
	apart := cast.FoldNameForms([]cast.Candidate{
		{Name: "Роба", Lemma: "роба", Mentions: 2, FirstChunk: 1, LastChunk: 1, ByChunk: map[int64]int64{1: 2}},
		{Name: "Роб", Lemma: "роб", Mentions: 1, FirstChunk: 9, LastChunk: 9, ByChunk: map[int64]int64{9: 1}},
	})
	if len(apart) != 2 {
		t.Fatalf("«Роба» и «Роб» из разных кусков склеены: %+v", namesOf(apart))
	}

	// Короткие имена разных людей с общими кусками не склеиваются.
	names := cast.FoldNameForms([]cast.Candidate{
		{Name: "Джо", Lemma: "джо", Mentions: 3, FirstChunk: 2, LastChunk: 4, ByChunk: map[int64]int64{2: 2, 4: 1}},
		{Name: "Джон", Lemma: "джон", Mentions: 5, FirstChunk: 2, LastChunk: 4, ByChunk: map[int64]int64{2: 3, 4: 2}},
	})
	if len(names) != 2 {
		t.Errorf("«Джо» и «Джон» склеены: %+v", namesOf(names))
	}
}

// TestFoldShortStem — «Проверка» T-14-27: короткий стем в 3 руны склеивает
// «Роба»/«Роб» при общем куске упоминаний и не склеивает «Джо»/«Джон».
func TestFoldShortStem(t *testing.T) {
	t.Run("SharedChunk", TestFoldShortStemSharedChunk)
	t.Run("NoChunk", TestFoldShortStemNoChunk)
}

// TestFoldGenderGuard — «Проверка» T-14-27: пол кандидата из тегов лемматизатора
// запрещает склейку словоформ разного пола: «Иванов» и «Иванова» — отец и дочь.
func TestFoldGenderGuard(t *testing.T) {
	cands := cast.FoldNameForms([]cast.Candidate{
		{Name: "Иванов", Lemma: "иванов", Gender: "masc", Mentions: 5, FirstChunk: 1, LastChunk: 3, ByChunk: map[int64]int64{1: 3, 3: 2}},
		{Name: "Иванова", Lemma: "иванова", Gender: "femn", Mentions: 3, FirstChunk: 2, LastChunk: 3, ByChunk: map[int64]int64{2: 1, 3: 2}},
	})
	if len(cands) != 2 {
		t.Fatalf("«Иванов» и «Иванова» склеены по общему стему: %+v", namesOf(cands))
	}

	// Один пол — словоформы одного имени по-прежнему склеиваются.
	same := cast.FoldNameForms([]cast.Candidate{
		{Name: "Смок", Lemma: "смок", Gender: "masc", Mentions: 2, FirstChunk: 1, LastChunk: 5, ByChunk: map[int64]int64{1: 1, 5: 1}},
		{Name: "Смока", Lemma: "смока", Gender: "masc", Mentions: 1, FirstChunk: 5, LastChunk: 5, ByChunk: map[int64]int64{5: 1}},
	})
	if len(same) != 1 {
		t.Errorf("формы одного пола не склеены: %+v", namesOf(same))
	}

	// Скан сам берёт пол из тегов masc/femn и не склеивает разные записи.
	forms := map[string]fakeLemma{
		"Иванов":  {lemma: "иванов", pos: "NOUN", tags: []string{"Surn", "masc"}},
		"Иванова": {lemma: "иванова", pos: "NOUN", tags: []string{"Surn", "femn"}},
	}
	chunks := []cast.Chunk{{Ord: 1, Text: "Иванов пришёл. Иванова пришла."}}
	scanned, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: forms},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(scanned) != 2 {
		t.Fatalf("скан склеил «Иванов» и «Иванова»: %+v", namesOf(scanned))
	}
	for name, want := range map[string]string{"Иванов": "masc", "Иванова": "femn"} {
		c := findCandidate(scanned, name)
		if c == nil {
			t.Errorf("кандидат %q не найден: %v", name, namesOf(scanned))
			continue
		}
		if c.Gender != want {
			t.Errorf("пол %q = %q, want %q", name, c.Gender, want)
		}
	}
}

// TestScanGluesNameForms — скан сам отдаёт склейку словоформ вне словаря: у
// неизвестного лемматизатору имени каждая форма — отдельная лемма (T-14-16).
func TestScanGluesNameForms(t *testing.T) {
	forms := map[string]fakeLemma{
		"Смок":  {lemma: "смок", pos: "NOUN", tags: []string{"Name"}},
		"Смока": {lemma: "смока", pos: "NOUN", tags: []string{"Name"}},
		"Смоку": {lemma: "смоку", pos: "NOUN", tags: []string{"Name"}},
		"вошёл": {lemma: "войти", pos: "VERB"},
	}
	chunks := []cast.Chunk{{Ord: 1, Text: "Смок вошёл. Смока ждали. Смоку сказали."}}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: forms},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(cands) != 1 {
		t.Fatalf("скан отдал %d героев, want одного: %+v", len(cands), namesOf(cands))
	}
	if cands[0].Name != "Смок" || cands[0].Mentions != 3 {
		t.Errorf("герой = %+v, want «Смок» с тремя упоминаниями", cands[0])
	}
}

// fullNameForms — словоформы фикстуры полного имени «Зеб Стумп» (кн. 8 GOLD,
// T-14-23): имя и фамилия одного героя.
func fullNameForms() map[string]fakeLemma {
	return map[string]fakeLemma{
		"Зеб":    {lemma: "зеб", pos: "NOUN", tags: []string{"Name"}},
		"Стумп":  {lemma: "стумп", pos: "NOUN", tags: []string{"Surn"}},
		"сказал": {lemma: "сказать", pos: "VERB"},
		"молчал": {lemma: "молчать", pos: "VERB"},
		"вошёл":  {lemma: "войти", pos: "VERB"},
		"слово":  {lemma: "слово", pos: "NOUN"},
		"Потом":  {lemma: "потом", pos: "ADVB"},
	}
}

// TestScanFullNameJoins — «Проверка» T-14-23: «Зеб Стумп» дважды рядом — одна
// карточка «Имя Фамилия», а не два героя.
func TestScanFullNameJoins(t *testing.T) {
	chunks := []cast.Chunk{
		{Ord: 1, Chapter: "Глава 1", Text: "Зеб Стумп сказал слово."},
		{Ord: 2, Chapter: "Глава 2", Text: "Потом Зеб Стумп молчал."},
	}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: fullNameForms()},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(cands) != 1 {
		t.Fatalf("скан отдал %d героев, want одну карточку «Зеб Стумп»: %+v", len(cands), namesOf(cands))
	}
	full := cands[0]
	if full.Name != "Зеб Стумп" {
		t.Errorf("карточка = %q, want «Зеб Стумп»", full.Name)
	}
	// Лемма карточки — лемма первого слова пары: по ней описание и роли ищут
	// упоминания в тексте (поиск идёт по одному токену).
	if full.Lemma != "зеб" {
		t.Errorf("Lemma = %q, want «зеб»", full.Lemma)
	}
	for _, form := range []string{"Зеб", "Стумп"} {
		if !hasAlias(&full, form) {
			t.Errorf("алиас %q отсутствует: %v", form, full.Aliases)
		}
	}
	if full.Mentions != 4 {
		t.Errorf("Mentions = %d, want 4 (оба соседства целиком)", full.Mentions)
	}
	if full.FirstChunk != 1 || full.LastChunk != 2 {
		t.Errorf("first/last = %d/%d, want 1/2", full.FirstChunk, full.LastChunk)
	}
}

// TestScanFullNameNeedsRepeat — одно соседство «Зеб Стумп» полным именем не
// считается: карточки остаются раздельными.
func TestScanFullNameNeedsRepeat(t *testing.T) {
	chunks := []cast.Chunk{
		{Ord: 1, Chapter: "Глава 1", Text: "Зеб Стумп сказал слово. Потом Зеб вошёл."},
	}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: fullNameForms()},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(cands) != 2 {
		t.Fatalf("скан отдал %d героев, want двух по одиночному соседству: %+v", len(cands), namesOf(cands))
	}
	for _, name := range []string{"Зеб", "Стумп"} {
		if c := findCandidate(cands, name); c == nil {
			t.Errorf("карточка %q потеряна: %+v", name, namesOf(cands))
		}
	}
}

// TestScanFullNameKeepsSingles — одиночные упоминания имени и фамилии уходят в
// составную карточку и остаются её формами, отдельной карточки «Стумп» нет.
func TestScanFullNameKeepsSingles(t *testing.T) {
	chunks := []cast.Chunk{
		{Ord: 1, Chapter: "Глава 1", Text: "Зеб Стумп сказал слово."},
		{Ord: 2, Chapter: "Глава 2", Text: "Потом Стумп молчал."},
		{Ord: 3, Chapter: "Глава 3", Text: "Зеб Стумп вошёл."},
	}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: fullNameForms()},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(cands) != 1 {
		t.Fatalf("скан отдал %d героев, want одну карточку: %+v", len(cands), namesOf(cands))
	}
	full := cands[0]
	if full.Name != "Зеб Стумп" {
		t.Errorf("карточка = %q, want «Зеб Стумп»", full.Name)
	}
	if full.Mentions != 5 {
		t.Errorf("Mentions = %d, want 5 (одиночное «Стумп» не потеряно)", full.Mentions)
	}
	if full.ByChunk[2] != 1 {
		t.Errorf("ByChunk = %v, want упоминание одиночного «Стумп» в куске 2", full.ByChunk)
	}
	for _, form := range []string{"Зеб", "Стумп"} {
		if !hasAlias(&full, form) {
			t.Errorf("алиас %q отсутствует: %v", form, full.Aliases)
		}
	}
}

// patronymicForms — словоформы фикстуры отчества (кн. 6 GOLD, T-14-25):
// лемматизатор метит отчество тегом Patr без Name, имя — тегом Name.
func patronymicForms() map[string]fakeLemma {
	return map[string]fakeLemma{
		"Аркадий":  {lemma: "аркадий", pos: "NOUN", tags: []string{"Name"}},
		"Павел":    {lemma: "павел", pos: "NOUN", tags: []string{"Name"}},
		"Павлович": {lemma: "павлович", pos: "NOUN", tags: []string{"Patr"}},
		"Иванович": {lemma: "иванович", pos: "NOUN", tags: []string{"Patr"}},
		"вы":       {lemma: "вы", pos: "NPRO"},
		"сказал":   {lemma: "сказать", pos: "VERB"},
		"молчал":   {lemma: "молчать", pos: "VERB"},
		"вошёл":    {lemma: "войти", pos: "VERB"},
		"слово":    {lemma: "слово", pos: "NOUN"},
		"Потом":    {lemma: "потом", pos: "ADVB"},
	}
}

// TestScanPatronymicAttaches — золотой пример T-14-25: «Аркадий Павлович»
// дважды рядом — одна карточка «Аркадий», отчество её форма, а не герой.
func TestScanPatronymicAttaches(t *testing.T) {
	chunks := []cast.Chunk{
		{Ord: 1, Chapter: "Глава 1", Text: "Аркадий Павлович сказал слово."},
		{Ord: 2, Chapter: "Глава 2", Text: "Потом Аркадий Павлович молчал."},
	}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: patronymicForms()},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(cands) != 1 {
		t.Fatalf("скан отдал %d героев, want одну карточку «Аркадий»: %+v", len(cands), namesOf(cands))
	}
	ark := cands[0]
	if ark.Name != "Аркадий" {
		t.Errorf("карточка = %q, want «Аркадий»", ark.Name)
	}
	if ark.Mentions != 2 {
		t.Errorf("Mentions = %d, want 2 (отчество упоминанием имени не считается)", ark.Mentions)
	}
	if !hasAlias(&ark, "Павлович") {
		t.Errorf("отчество не приписано формой: %v", ark.Aliases)
	}
}

// TestScanPatronymicAloneKept — «— Иванович, вы?»: отчество без имени слева
// остаётся отдельной карточкой, как обращение по отчеству.
func TestScanPatronymicAloneKept(t *testing.T) {
	chunks := []cast.Chunk{{Ord: 1, Chapter: "Глава 1", Text: "— Иванович, вы?"}}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: patronymicForms()},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(cands) != 1 || cands[0].Name != "Иванович" {
		t.Fatalf("скан = %+v, want одну карточку «Иванович»", namesOf(cands))
	}
	if cands[0].Mentions != 1 {
		t.Errorf("Mentions = %d, want 1", cands[0].Mentions)
	}
}

// TestScanPatronymicNoDuplicate — отчества двух героев не дают ни своих
// карточек, ни составной «Имя Отчество», а форма в алиасах не задваивается.
func TestScanPatronymicNoDuplicate(t *testing.T) {
	chunks := []cast.Chunk{
		{Ord: 1, Chapter: "Глава 1", Text: "Аркадий Павлович сказал слово."},
		{Ord: 2, Chapter: "Глава 2", Text: "Павел Иванович молчал."},
		{Ord: 3, Chapter: "Глава 3", Text: "Потом Аркадий Павлович вошёл."},
	}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: patronymicForms()},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(cands) != 2 {
		t.Fatalf("скан отдал %d героев, want «Аркадий» и «Павел»: %+v", len(cands), namesOf(cands))
	}
	ark, pav := findCandidate(cands, "Аркадий"), findCandidate(cands, "Павел")
	if ark == nil || pav == nil {
		t.Fatalf("карточки героев потеряны: %+v", namesOf(cands))
	}
	if ark.Mentions != 2 || pav.Mentions != 1 {
		t.Errorf("упоминания = %d/%d, want 2/1", ark.Mentions, pav.Mentions)
	}
	if n := aliasCount(ark, "Павлович"); n != 1 {
		t.Errorf("форма «Павлович» в алиасах %d раз, want 1: %v", n, ark.Aliases)
	}
	if n := aliasCount(pav, "Иванович"); n != 1 {
		t.Errorf("форма «Иванович» в алиасах %d раз, want 1: %v", n, pav.Aliases)
	}
	for _, name := range namesOf(cands) {
		if name == "Павлович" || name == "Иванович" || strings.Contains(name, " ") {
			t.Errorf("лишняя карточка %q: %+v", name, namesOf(cands))
		}
	}
}

// TestScanCommonCensusDrops — «Проверка» T-14-26: «Собор» отброшен. Стоп-лист
// берёт «Собор», ценз строчных берёт «Купол» (4 заглавных против 20 строчных):
// тест на стоп-листе прошёл бы и без ценза, поэтому проверяются оба слова.
func TestScanCommonCensusDrops(t *testing.T) {
	forms := map[string]fakeLemma{
		"Гастеллу": {lemma: "гастелла", pos: "NOUN", tags: []string{"Name"}},
	}
	chunks := []cast.Chunk{
		{Ord: 1, Text: "Мы видели Гастеллу " + strings.Repeat("Купол ", 4) + strings.Repeat("купол ", 20)},
		{Ord: 2, Text: "Потом они увидели Собор и ещё Собор."},
	}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: forms},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	for _, name := range []string{"Купол", "Собор"} {
		if c := findCandidate(cands, name); c != nil {
			t.Errorf("нарицательное %q стало героем: %+v", name, c)
		}
	}
	if findCandidate(cands, "Гастелла") == nil {
		t.Errorf("имя «Гастелла» потеряно; кандидаты: %v", namesOf(cands))
	}
}

// TestScanCommonCensusKeepsName — «Надежда» и «Вера» остаются: тега Name у них
// нет, но заглавных вхождений впятеро больше строчных («надежда» — нарицательное
// в языке, имя пишут с заглавной).
func TestScanCommonCensusKeepsName(t *testing.T) {
	chunks := []cast.Chunk{
		{Ord: 1, Text: "Мы видели " + strings.Repeat("Надежда шла ", 25) + strings.Repeat("надежда шла ", 4) +
			strings.Repeat("Вера шла ", 20) + strings.Repeat("вера шла ", 3)},
	}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	for _, name := range []string{"Надежда", "Вера"} {
		if findCandidate(cands, name) == nil {
			t.Errorf("имя %q потеряно цензом; кандидаты: %v", name, namesOf(cands))
		}
	}
}

// TestScanCommonStoplist — стоп-лист ru по T-14-26: названия храмов и строений
// карточкой не становятся даже с тегом Name лемматизатора.
func TestScanCommonStoplist(t *testing.T) {
	forms := map[string]fakeLemma{
		"Церковь":    {lemma: "церковь", pos: "NOUN", tags: []string{"Name"}},
		"Монастырь":  {lemma: "монастырь", pos: "NOUN"},
		"Дворец":     {lemma: "дворец", pos: "NOUN"},
		"Замок":      {lemma: "замок", pos: "NOUN"},
		"Богоматерь": {lemma: "богоматерь", pos: "NOUN", tags: []string{"Name"}},
		"Собор":      {lemma: "собор", pos: "NOUN"},
		"Гастелла":   {lemma: "гастелла", pos: "NOUN", tags: []string{"Name"}},
	}
	chunks := []cast.Chunk{
		{Ord: 1, Text: "Мы видели Церковь, Монастырь, Дворец, Замок, Богоматерь и Собор, а Гастелла молчала."},
	}
	cands, err := cast.Scan(chunks, cast.ScanOptions{
		Lemmatizer: fakeLemmatizer{forms: forms},
		Profile:    ruProfile(t),
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	for _, name := range []string{"Церковь", "Монастырь", "Дворец", "Замок", "Богоматерь", "Собор"} {
		if c := findCandidate(cands, name); c != nil {
			t.Errorf("нарицательное %q стало героем: %+v", name, c)
		}
	}
	if findCandidate(cands, "Гастелла") == nil {
		t.Errorf("имя «Гастелла» потеряно; кандидаты: %v", namesOf(cands))
	}
}

func namesOf(cands []cast.Candidate) []string {
	out := make([]string, len(cands))
	for i := range cands {
		out[i] = cands[i].Name
	}
	return out
}
