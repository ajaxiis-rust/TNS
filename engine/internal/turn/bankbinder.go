package turn

import "tns65/internal/bank"

// BankBinder — адаптер биндера фактов мира над SlotBinder для банка (D-111):
// банк хранит форму с токенами-заменителями, адаптер закрывает их лицами и
// местами сцены хода. Банк собирается на ход, поэтому и привязка живёт ход.
type BankBinder struct {
	binder   *SlotBinder
	mentions []Mention
}

// проверка контракта: адаптер — биндер фактов банка.
var _ bank.Binder = (*BankBinder)(nil)

// NewBankBinder — биндер банка до привязки к сцене: токены формы гасятся.
func NewBankBinder() *BankBinder { return &BankBinder{} }

// Attach привязывает биндер к сцене хода: труппа и места, названные в реплике,
// и место героя, если игрок другого места не назвал.
func (b *BankBinder) Attach(roster *Roster, text string, place *Place) {
	r := Roster{}
	if roster != nil {
		r = *roster
	}
	binder := NewSlotBinder(r)
	mentions := binder.DetectMentions(text)
	if place != nil && place.Name != "" {
		mentions = append(mentions, Mention{Place: place})
	}
	b.binder, b.mentions = binder, mentions
}

// Bind закрывает токены формы фактами сцены; до привязки формы теряют
// незакрытые токены, а не отдают их игроку как есть.
func (b *BankBinder) Bind(text string) string {
	if b.binder == nil {
		return stripUnboundTokens(text)
	}
	out, _ := b.binder.Bind(text, b.mentions, 0, 0)
	return out
}

// bankPattern — узор сцены хода для кэша банка: место, тип сцены (намерение) и
// теги хода (D-110). Ключ узора переживает ходы, теги — только выбор записи.
func bankPattern(st *TurnState, tags []string) bank.ScenePattern {
	return bank.ScenePattern{
		Location:  st.Prepath.Frame.HeroPlaceName,
		SceneType: st.Prepath.Intent.Name,
		SceneTags: tags,
	}
}

// bankScene готовит путь Челнока к отдаче (D-110, D-111): биндер получает сцену
// хода, узор — структурный ключ сцены и её теги для выбора записи.
func bankScene(binder *BankBinder, st *TurnState, tags []string) bank.ScenePattern {
	if binder != nil {
		var place *Place
		if frame := st.Prepath.Frame; frame.HeroPlaceName != "" {
			place = &Place{ID: frame.HeroPlaceID, Name: frame.HeroPlaceName}
		}
		binder.Attach(st.Roster, st.Input.PlayerText, place)
	}
	return bankPattern(st, tags)
}

// repeatable — сцена повторяема (T-03-07, D-110): рутинное намерение без эмоции
// либо узор сцены уже отдан банком из кэша хотя бы раз — тогда повтор идёт без
// слота, и решающее правило Селектора спрашивает кэш узоров, а не только свои
// сигналы.
func (s *selectStage) repeatable(st *TurnState) bool {
	if isRepeatable(st) {
		return true
	}
	if s.bank == nil {
		return false
	}
	pattern := bankPattern(st, sceneTags(st))
	return s.bank.PatternKnown(pattern) && s.bank.PatternHits(pattern) > 0
}
