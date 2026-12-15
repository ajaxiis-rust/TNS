package turn

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"tns65/internal/bank"
	"tns65/internal/book"
	"tns65/internal/db"
	"tns65/internal/geo"
	"tns65/internal/journal"
	"tns65/internal/models"
	"tns65/internal/prompts"
	"tns65/internal/psychotype"
	"tns65/internal/selector"
	"tns65/internal/structural"
	"tns65/internal/workshop"
)

// Stage — одна стадия конвейера хода (T-03-01, шаг 2).
type Stage interface {
	Name() string
	Run(ctx context.Context, st *TurnState) error
}

// TurnState — состояние хода, проходящее по стадиям конвейера.
type TurnState struct {
	Input     TurnInput
	Command   *Command // не nil для слеш-команды.
	StartedAt time.Time
	Path      string // выбранный путь хода.
	Reply     string // накапливаемый ответ игроку.
	Degraded  bool
	LatencyMS int64
	// DegradeReason — причина деградации слота (T-03-16, шаг 2): пишется полем
	// reason события turn.degraded.
	DegradeReason string

	// TurnID — номер хода в памяти: связывает векторы резки (T-03-02, шаг 2).
	TurnID int64
	// Embedder — эмбеддер векторов смысла (T-02-07); nil — резка без векторов.
	Embedder models.Embedder
	// Lemmatizer — клиент лемматизации (T-01-09); nil — резка без лемм.
	Lemmatizer Lemmatizer
	// WorldMin — мировая минута хода из часов мира (D-053): по ней коммит пишет
	// день в scenes и events. 0 — часов мира нет, день первый.
	WorldMin int64
	// PackDir — каталог языкового пакета из конфигурации конвейера (D-057);
	// пусто — пакет не подключён, теги сцены деградируют до намерения.
	PackDir string
	// Cut — результат резки реплики (T-03-02) в памяти хода.
	Cut Cut
	// EarlyVectors — ранние векторы слов реплики (T-37-05, D-198): читаются
	// стадией выбора пути как факт скоринга момента Селектора.
	EarlyVectors []WordVector
	// Prepath — результат предварительного пути (T-03-03): намерение, настроение,
	// рамка сцены, предвыбор и собранный промпт без токенов-заменителей.
	Prepath Prepath
	// HypothesisLemmas — леммы гипотезы намерения (T-03-04): основа словарного
	// голоса подтверждения. Заполняет предпуть из лексикона.
	HypothesisLemmas []string
	// Confirm — результат двухголосия подтверждения (T-03-04) в памяти хода.
	Confirm Confirmation
	// Composition — выбранная композиция хода (T-10-11): family_primary,
	// secondary, technique, moral_stance, inversion, mood. FamilyPrimary пусто —
	// деградация (пул без композиции), ход идёт прежним теговым путём.
	Composition structural.Composition
	// Bindings — привязки токенов биндера до подтверждения (T-03-03); на коммите
	// хода пишутся в token_bindings (T-03-05).
	Bindings []Binding
	// SawRecommendation — код рекомендации Пилы (T-03-06) для turns.saw_recommendation:
	// 0 — нет, 1 — Ткач, 2 — Челнок. Заполняет Селектор (T-03-09).
	SawRecommendation int
	// SceneBoundary — итог датчика границы сцены (D-156): сменился ли признак
	// места, времени или деятелей на этом ходе.
	SceneBoundary selector.Boundary
	// SceneArc — значение арки сцены на этом ходе (D-192): факт сцены для
	// скоринга момента Селектора.
	SceneArc float64
	// SelectorDecision — решение Селектора (T-03-09): номер сработавшего правила
	// и его имя, пишется в turns.selector_decision.
	SelectorDecision string
	// Candidates — ветки, не вошедшие в ход (T-03-10, шаг 3): после закрытия
	// сцены ставятся заказом sediment в workshop_queue, в игровые таблицы не
	// пишутся. Заполняет стадия исполнения.
	Candidates []SedimentCandidate
	// Roster — труппа и места сцены (T-03-11): наполняет труппа до предпути,
	// предпуть закрывает токены биндера по этим лицам.
	Roster *Roster
	// Troupe — лица мира в живом ходе (T-03-11): появление персонажа и память
	// реакций; nil — труппа не подключена.
	Troupe *Troupe
	// TimeJump — декларация времени в реплике (T-03-12): детектор времени на
	// входе и скачок; пустой Span — декларации не было.
	TimeJump TimeJump
	// Absence — итог прогона паузы на возврате (T-03-13): заполняет returnStage,
	// сводку и вести из него строит T-03-14.
	Absence AbsenceReport
	// AbsentFor — длительность отсутствия до текущего хода (T-03-14, шаг 1).
	AbsentFor time.Duration
	// DigestSummary — сводка «пока тебя не было» (T-03-14); пусто — сводки нет.
	DigestSummary string
	// DigestNews — запаздывающие вести, накопленные в отсутствие (T-03-14, шаг 2).
	DigestNews []string
	// DigestScene — весть, поданная сценой с диалогом НПС (IMP-5); NewsIndex=-1 —
	// все вести поданы текстом.
	DigestScene NewsScene
	// PositionShift — сдвиг положения героя событием хода (T-03-15); nil — сдвига
	// нет. Заполняет timejumpStage (скачок движения, D-048), стадия position
	// применяет его кодом.
	PositionShift *PositionShift
	// Position — положение героя, вычисленное стадией сдвига (T-03-15); Shifted —
	// координаты сдвинуты событием и пишутся коммитом одной транзакцией с ответом.
	Position HeroPosition
	// Secrets — назначенные тайны лиц труппы в этом ходе (T-03-19): стадия тайны
	// читает их в память хода, флаги при живом ходе не меняет.
	Secrets []AssignedSecret
	// Farewell — сцена прощания выдана: здоровье героя упало до порога смерти
	// (T-03-19, LT-16.7). До порога — false, смерть не навязывается.
	Farewell bool
	// Finale — открытый финал (T-19-10): после сцены прощания мир однажды
	// предлагает меню «принять финал / переиграть / новый мир»; Open — меню
	// предложено в этом ходе.
	Finale FinaleMenu
	// ChapterClosed — реплика закрывает главу сном или обмороком (D-019):
	// предпуть дал короткий ответ и пропуск исполнения, сама глава закрывается
	// на коммите после записи хода.
	ChapterClosed bool
	// WillHook — завещание героя в мире есть (T-19-03): стадия выбора пути читает
	// его как крючок следующей сцены; мир сам решает, как его использовать.
	WillHook bool
	// Feedback — план хода по сигналам игрока о последних сценах (W-04.3/4):
	// дизлайк подряд даёт регенерацию или откат к сырому ходу игрока.
	Feedback FeedbackPlan
	// Psychotype — весовая матрица хода из world_meta.psychotype_matrix (T-22-02):
	// имя метрики → вес [0,1]. Читает конвейер на входе; потребители — связь
	// настроения с Пилой (sawLinkOf, LT-09.9) и сигнальная подстройка психотипа
	// (psychotypeDriftStage, механика №39).
	Psychotype psychotype.Matrix
	// HeroTools — инструменты героя (T-19-09): стартовый набор из hero_birth и
	// события мира; стадия tools заполняет их до сборки рамки сцены.
	HeroTools HeroTools
	// BodyState — строка телесного состояния героя (T-33-01) после движения
	// статов по мировым часам; пусто — тело в покое. Для рамки сцены.
	BodyState string
}

// fallbackReply — нейтральная запись fallback из банка (T-03-01, шаг 5): до путей
// (T-03-07/08) это заглушка, отвечающая непустым текстом с первого дня.
const fallbackReply = "Мир слушает, но пока не находит ответа. Скажи иначе."

// reaskReply — переспрос при неподтверждённом смысле (T-03-04, шаг 2):
// dict_match ниже порога — ход уходит на переспрос нейтральной записью.
const reaskReply = "Я не уверен, что верно понял тебя. Скажи иначе."

// stages — упорядоченный реестр стадий (шаг 2): возврат → резка → предварительный
// путь → подтверждение → выбор пути → исполнение → цензура ответа (T-37-02) →
// время 1:1 → страховка → сводка/вести → коммит → статы тела (T-33-01) →
// подстройка психотипа (T-22-15). Каждая задача P2 добавляет свою стадию
// отдельным файлом и одной строкой реестра.
func (p *Pipeline) stages() []Stage {
	// Челнок (T-03-07): банк рутины над литературной базой мира. Банк выбирает
	// запись кодом и слот генерации не вызывает; без LitDB банк не подключён —
	// путь Челнока падает на страховку. Биндер фактов закрывает токены формы
	// лицами и местами сцены (D-111).
	var shuttle *bank.Bank
	var bankBinder *BankBinder
	if p.LitDB != nil {
		bankBinder = NewBankBinder()
		opts := append(p.BankState.Options(), bank.WithUsageWriter(p.BankWriter))
		shuttle = bank.New(p.LitDB, p.Clock, nil, bankBinder, opts...)
	}
	// Пила (T-03-06, D-155): профиль героя, секция saw и нити из saw_state —
	// советник Селектора на этом ходе, а не мёртвый конструктор.
	profile, cfg := p.heroProfile(), p.sawConfig()
	saw := selector.NewSaw(profile, cfg, heroCharacterID, p.DB, p.Logger)
	return []Stage{
		&returnStage{db: p.DB, forge: p.ForgeDB, clock: p.Clock, world: p.World, lastActive: p.LastActive,
			slot: workshop.GenerationSlot(), logger: p.Logger},
		&cutStage{logger: p.Logger},
		&troupeStage{db: p.DB, lit: p.LitDB, logger: p.Logger},
		&secretStage{db: p.DB},
		&toolsStage{db: p.DB},
		&prepathStage{db: p.DB, forge: p.ForgeDB},
		&sceneStage{db: p.DB, forge: p.ForgeDB, cfg: cfg, profile: profile},
		&compositionStage{lit: p.LitDB, world: p.DriftDB, logger: p.Logger, root: p.engineRoot(), cfg: p.compositionConfig()},
		&confirmStage{configPath: "config.yaml"},
		&selectStage{db: p.DB, weaver: p.Weaver, bank: shuttle, saw: saw, logger: p.Logger},
		&feedbackStage{db: p.DB, logger: p.Logger},
		&executeStage{weaver: p.Weaver, onChunk: p.OnChunk, bank: shuttle, binder: bankBinder, logger: p.Logger, providers: p.Providers},
		&censorStage{db: p.worldHandle(), packDir: p.packDir(), censor: p.Censor},
		&timejumpStage{db: p.DB, corridor: p.RecordCorridor, scout: p.Scout, logger: p.Logger},
		&safetyStage{},
		&digestStage{db: p.DB, forge: p.ForgeDB, scene: workshop.GenerationSlot(), sceneCfg: DefaultNewsSceneConfig()},
		&positionStage{db: p.DB},
		&deathStage{db: p.DB},
		&finaleStage{db: p.DB},
		&commitStage{db: p.DB, logger: p.Logger, placesKnown: p.MarkPlacesKnown},
		&bodyStatsStage{db: p.DB},
		&psychotypeDriftStage{db: p.DB, forge: p.ForgeDB},
		&auditStage{logger: p.Logger},
	}
}

// returnStage — возврат игрока (T-03-13, «Правится» stages.go): на входе нового
// хода мир продвигается за время отсутствия той же скоростью, что и при игре
// (пауза ≠ заморозка). Отсутствие отсчитывается от lastActive; в реестре стадий
// lastActive пуст — проводку последней активности ведут сервер хода (T-08-15) и
// книга (T-07-01), здесь — крючок без ложного продвижения.
type returnStage struct {
	db         *db.Handle
	forge      *db.Handle // forge: снапшот ГСЧ мира при прогоне паузы (D-194).
	clock      ClockSource
	world      *WorldClock
	lastActive time.Time
	// slot — слот разбора первой реплики главы (D-023); nil — генератор
	// мастерской не подключён, разбор пропускается.
	slot   book.Slot
	logger *journal.Logger
}

func (*returnStage) Name() string { return "return" }

func (s *returnStage) Run(_ context.Context, st *TurnState) error {
	// Глубокий разбор первой реплики (D-023): один вызов слота на главу,
	// повторные реплики читают сохранённый результат (book.DeepRead мемоизирован).
	s.deepRead(st)

	if s.lastActive.IsZero() {
		return nil
	}
	rep, err := advanceAbsenceWithForge(s.db, s.forge, s.clock, s.world, s.lastActive)
	if err != nil {
		return err
	}
	now := time.Now()
	if s.clock != nil {
		now = s.clock.Now()
	}
	st.Absence = rep
	st.AbsentFor = now.Sub(s.lastActive)
	return nil
}

// deepRead зовёт разбор первой реплики открытой главы хода (D-023). Ошибка
// разбора — деградация без отказа: ход идёт прежним путём, реплика не теряется.
func (s *returnStage) deepRead(st *TurnState) {
	if s.db == nil || st.Command != nil || strings.TrimSpace(st.Input.PlayerText) == "" {
		return
	}
	slot := s.slot
	if slot == nil {
		slot = workshop.GenerationSlot()
	}
	if slot == nil {
		return
	}
	ch, ok, err := openChapterForSession(s.db, st.Input.SessionID)
	if err != nil || !ok {
		return
	}
	if _, err := book.DeepRead(s.db, ch, st.Input.PlayerText,
		book.DefaultDeepReadConfig(), slot, s.logger); err != nil {
		// Сбой разбора (нет слота, нечитаемый ответ) ход не валит.
		return
	}
}

// openChapterForSession ищет открытую главу, привязанную к сессии хода: связь
// главы и сессии держит ядро (колонки в book_chapters нет), поэтому глава
// выбирается среди открытых при открытой сессии с этим id.
func openChapterForSession(h *db.Handle, sessionID int64) (book.Chapter, bool, error) {
	if h == nil || sessionID <= 0 {
		return book.Chapter{}, false, nil
	}
	var ch book.Chapter
	var status, kind string
	err := h.QueryRow(
		`SELECT c.id, c.day, c.title, c.status, c.kind
		 FROM book_chapters c, sessions s
		 WHERE c.status = ? AND s.ended_at IS NULL AND s.id = ?
		 ORDER BY c.id DESC LIMIT 1`,
		string(book.StatusOpen), sessionID).
		Scan(&ch.ID, &ch.Day, &ch.Title, &status, &kind)
	if errors.Is(err, sql.ErrNoRows) {
		return book.Chapter{}, false, nil
	}
	if err != nil {
		return book.Chapter{}, false, err
	}
	ch.Status = book.ChapterStatus(status)
	ch.Kind = book.ChapterKind(kind)
	ch.SessionID = sessionID
	return ch, true, nil
}

// cutStage — резка реплики (T-03-02): сегменты по знакам препинания, лемматизация
// и векторизация — вектор целой реплики, по вектору на сегмент и ранние векторы
// по словам. Писатель отсутствует: векторы живут в st.Cut до подтверждения
// (T-03-05).
type cutStage struct {
	logger *journal.Logger
}

func (*cutStage) Name() string { return "cut" }

func (s *cutStage) Run(ctx context.Context, st *TurnState) error {
	if st.TurnID == 0 {
		st.TurnID = nextTurnID()
	}
	cut := Cut{TurnID: st.TurnID}
	st.EarlyVectors = nil

	segments := cutReplica(st.Input.PlayerText)
	embedder := st.Embedder
	lemmatizer := st.Lemmatizer

	// Вектор целой реплики (шаг 2): контроль — по точке целой реплики (LT-02.3).
	if embedder != nil {
		if v, err := embedder.Embed(ctx, st.Input.PlayerText); err != nil {
			s.degrade(st, err)
		} else {
			cut.Whole = v
		}
	}

	for _, text := range segments {
		seg := Segment{Text: text}
		if lemmatizer != nil {
			if toks, err := lemmatizer.Lemmatize(stripPunct(text)); err == nil {
				seg.Tokens = toks
				for _, tok := range toks {
					seg.Lemmas = append(seg.Lemmas, tok.Lemma)
				}
			}
			// Ошибка лемматизатора оставляет леммы пустыми; событие lemma.fail
			// пишет клиент (T-01-09).
		}
		if embedder != nil {
			if v, err := embedder.Embed(ctx, text); err != nil {
				s.degrade(st, err)
			} else {
				seg.Vector = v
			}
		}
		cut.Segments = append(cut.Segments, seg)
	}

	// Ранние векторы по словам (шаг 3): идут на входе без слота генерации,
	// промежуточные векторы коммит не снимает.
	if embedder != nil {
		for _, w := range splitWords(st.Input.PlayerText) {
			if v, err := embedder.Embed(ctx, w); err != nil {
				s.degrade(st, err)
			} else {
				vec := WordVector{Word: w, Vector: v}
				cut.Words = append(cut.Words, vec)
				st.EarlyVectors = append(st.EarlyVectors, vec)
			}
		}
	}

	st.Cut = cut
	return nil
}

// degrade — ошибка эмбеддера: событие embed.fail в журнал и пометка деградации
// хода (деградацию обрабатывает T-03-08).
func (s *cutStage) degrade(st *TurnState, err error) {
	st.Degraded = true
	st.DegradeReason = err.Error()
	if s.logger != nil {
		_ = s.logger.Event("turn", journal.EventEmbedFail,
			journal.Field{Key: "err", Value: err.Error()})
	}
}

// troupeStage — труппа (T-03-11): наполняет лиц мира из карточек characters до
// предпути, чтобы биндер слотов видел появившихся персонажей. Реакция игрока на
// встречу фиксируется предпутём по названным именам (память реакций — в
// memory_topics).
type troupeStage struct {
	db     *db.Handle
	lit    *db.Handle
	logger *journal.Logger
}

func (*troupeStage) Name() string { return "troupe" }

func (s *troupeStage) Run(_ context.Context, st *TurnState) error {
	if st.Troupe == nil {
		st.Troupe = NewTroupe(s.db)
	}
	if s.lit != nil {
		st.Troupe = st.Troupe.WithLiterary(s.lit)
	}
	if s.logger != nil {
		st.Troupe = st.Troupe.WithJournal(s.logger)
	}
	if s.db == nil {
		return nil
	}
	roster, err := st.Troupe.LoadRoster()
	if err != nil {
		return err
	}
	st.Roster = &roster
	return nil
}

// secretStage — тайны лиц труппы (T-03-19): назначенные тайны читаются в память
// хода. Живой ход флаги не меняет — смена флагов остаётся распоряжением Селектора
// при планировании (LT-16.5).
type secretStage struct {
	db      *db.Handle
	secrets *Secrets
}

func (*secretStage) Name() string { return "secret" }

func (s *secretStage) Run(_ context.Context, st *TurnState) error {
	if s.secrets == nil {
		s.secrets = NewSecrets(s.db)
	}
	if st.Roster == nil {
		return nil
	}
	for _, npc := range st.Roster.NPCs {
		if npc.ID == heroCharacterID {
			continue
		}
		sec, ok, err := s.secrets.Assigned(npc.ID)
		if err != nil {
			return err
		}
		if ok {
			st.Secrets = append(st.Secrets, AssignedSecret{CharacterID: npc.ID, Secret: sec})
		}
	}
	return nil
}

// prepathStage — предварительный путь (T-03-03): гипотеза намерения лексиконом
// языкового пакета без LLM, настроение реплики, рамка сцены из механики и
// предвыбор; биндер закрывает токены-заменители, привязки живут в памяти до
// подтверждения.
type prepathStage struct {
	db      *db.Handle
	forge   *db.Handle // forge: снапшот ГСЧ мира (world_meta.prng, D-194).
	lexicon *Lexicon
	binder  *SlotBinder
}

func (*prepathStage) Name() string { return "prepath" }

// chapterSleepReply и chapterFaintReply — короткий ответ на закрытие главы
// явной репликой игрока (D-019): генерация в этом ходе не вызывается.
const (
	chapterSleepReply = "Ты засыпаешь. День закончен, глава книги закрыта."
	chapterFaintReply = "Ты теряешь сознание. Глава книги закрыта."
)

func (s *prepathStage) Run(_ context.Context, st *TurnState) error {
	lex := s.lexicon
	if lex == nil {
		lex = loadLexicon(st.PackDir)
	}
	// Явное закрытие главы (D-019) — до генерации пути: сон или обморок
	// закрывают день, ответ даётся кодом.
	s.closeChapterOnSleep(st, bookCloseLexicon(lex))
	binder := s.binder
	if binder == nil {
		roster := Roster{}
		if st.Roster != nil {
			roster = *st.Roster
		}
		binder = NewSlotBinder(roster)
	}

	lemmas := collectLemmas(st.Cut)
	intent := hypothesizeIntent(lemmas, lex)
	mood := detectMood(st.Input.PlayerText, lemmas, lex)
	// Вердикты издёвки и флирта (D-050) — в живом предпути, после настроения:
	// словари пакета спрашиваются один раз на реплику и живут в памяти хода.
	sarcasm := lex.DetectSarcasm(st.Input.PlayerText)
	flirt := lex.DetectFlirt(st.Input.PlayerText)
	frame := s.assembleFrame(st)
	sel := preselect(intent, mood)
	template := promptTemplate(sel)

	mentions := binder.DetectMentions(st.Input.PlayerText)
	// Место героя — факт рамки сцены: если игрок не назвал другого места,
	// [PLACE] закрывается им, а не вырезается как незакрытый токен.
	if frame.HeroPlaceName != "" {
		mentions = append(mentions, Mention{Place: &Place{ID: frame.HeroPlaceID, Name: frame.HeroPlaceName}})
	}
	prompt, bindings := binder.Bind(template, mentions, 0, 0)

	// Память реакций (T-03-11, LT-16.2): каждая встреча названного лица
	// фиксируется как реакция «не заметил» — механика, не генерация; повторная
	// встреча читает запись в полосе отношения.
	if st.Troupe != nil {
		for _, n := range detectMentions(binder.Roster(), st.Input.PlayerText) {
			// Удача мира (D-194): повторное обращение к лицу — точка назначения
			// тайны, первая встреча/появление лица — точка встречи.
			if metBefore(s.db, n.ID) {
				if err := luckRoll(s.db, s.forge, st.WorldMin, workshop.LuckPointSecret, n.ID, workshop.LuckSecretChance); err != nil {
					return err
				}
			} else {
				if err := luckRoll(s.db, s.forge, st.WorldMin, workshop.LuckPointEncounter, n.ID, workshop.LuckEncounterChance); err != nil {
					return err
				}
			}
			_ = st.Troupe.RecordMeeting(n.ID, ReactionIgnored)
		}
	}

	st.Prepath = Prepath{
		Intent:        intent,
		Mood:          mood,
		Sarcasm:       sarcasm,
		Flirt:         flirt,
		Frame:         frame,
		Preselect:     sel,
		Template:      template,
		Prompt:        prompt,
		LexiconLoaded: lex != nil,
	}
	// Леммы гипотезы намерения — словарный голос подтверждения (T-03-04).
	st.HypothesisLemmas = intentLemmas(lex, intent.Name)
	st.Bindings = append(st.Bindings, bindings...)
	return nil
}

// luckRoll — бросок удачи мира в точке входа (D-194): поток ГСЧ продолжается
// через снапшот мира (world_meta.prng пишет forge), исход пишется событием
// luck_roll хэндлом core. Без forge-хэндла поток продолжается по числу уже
// записанных luck_roll; сбой возвращается вызывающему, а не теряет бросок.
func luckRoll(h, forge *db.Handle, worldMin int64, point string, characterID int64, p float64) error {
	if h == nil {
		return nil
	}
	slug := metaText(h, "slug")
	day := int(book.DayOfWorld(worldMin))
	var r workshop.Roll
	if forge != nil {
		luck := workshop.NewLuck(forge, slug)
		var err error
		r, err = luck.RollCheckpoint(p)
		if err != nil {
			return err
		}
	} else {
		// Запасной путь без world_meta-писателя: позиция потока — число уже
		// записанных бросков, чтобы последовательные R не замерзали.
		luck := workshop.NewLuck(h, slug)
		prev, err := workshop.LoadRollEvents(h)
		if err != nil {
			return err
		}
		for i := 0; i < len(prev); i++ {
			luck.Draw()
		}
		var errRoll error
		r, errRoll = luck.Roll(p)
		if errRoll != nil {
			return errRoll
		}
	}
	return workshop.RecordRollPoint(h, day, point, characterID, p, r)
}

// metBefore — лицо уже встречалось игроку (запись в памяти реакций memory_topics).
func metBefore(h *db.Handle, characterID int64) bool {
	if h == nil || characterID == 0 {
		return false
	}
	var n int
	if err := h.QueryRow(`SELECT COUNT(*) FROM memory_topics WHERE character_id = ?`, characterID).Scan(&n); err != nil {
		return false
	}
	return n > 0
}

// closeChapterOnSleep распознаёт закрытие главы явной репликой игрока (D-019):
// DetectClose по лексикону сон/обморок, короткий ответ и флаг ChapterClosed.
// Durable-запись здесь запрещена — главу закрывает commitStage после записи хода.
func (s *prepathStage) closeChapterOnSleep(st *TurnState, lex *book.Lexicon) bool {
	if lex == nil || st.Command != nil || st.Lemmatizer == nil {
		return false
	}
	intent, ok, err := book.DetectClose(st.Lemmatizer, lex, st.Input.PlayerText)
	if err != nil || !ok {
		return false
	}
	// Закрывать нечего, если у сессии нет открытой главы: ход идёт обычным путём.
	if _, found, err := openChapterForSession(s.db, st.Input.SessionID); err != nil || !found {
		return false
	}
	st.ChapterClosed = true
	st.Reply = chapterSleepReply
	if intent == book.UnconsciousIntent {
		st.Reply = chapterFaintReply
	}
	return true
}

// bookCloseLexicon переводит лексикон намерений хода в форму book для
// распознавания закрытия главы: файл лексикона у пакетов общий, типы разные.
func bookCloseLexicon(lex *Lexicon) *book.Lexicon {
	if lex == nil || len(lex.Intents) == 0 {
		return nil
	}
	out := &book.Lexicon{Intents: make([]book.IntentEntry, 0, len(lex.Intents))}
	for _, e := range lex.Intents {
		out.Intents = append(out.Intents, book.IntentEntry{Intent: e.Intent, Lemmas: e.Lemmas, Verbs: e.Verbs})
	}
	return out
}

// intentLemmas возвращает леммы и глаголы намерения из лексикона — гипотезу,
// которую подтверждает словарный голос (T-03-04, шаг 1). Пусто, если лексикона
// нет или намерение не определено.
func intentLemmas(lex *Lexicon, name string) []string {
	if lex == nil || name == "" {
		return nil
	}
	for _, e := range lex.Intents {
		if e.Intent != name {
			continue
		}
		out := make([]string, 0, len(e.Lemmas)+len(e.Verbs))
		out = append(out, e.Lemmas...)
		out = append(out, e.Verbs...)
		return out
	}
	return nil
}

// assembleFrame собирает рамку сцены из механики: место и настроение героя из
// character_state, инструменты героя из слоя tools, строку телесного состояния
// героя из хода или слоя state, от слов реплики не зависят.
func (s *prepathStage) assembleFrame(st *TurnState) SceneFrame {
	var f SceneFrame
	if s.db == nil {
		if st != nil {
			f.BodyState = st.BodyState
		}
		return f
	}
	_ = s.db.QueryRow(`SELECT place_id, mood FROM character_state WHERE character_id = 0`).
		Scan(&f.HeroPlaceID, &f.HeroMood)
	if f.HeroPlaceID != 0 {
		_ = s.db.QueryRow(`SELECT name FROM places WHERE id = ?`, f.HeroPlaceID).
			Scan(&f.HeroPlaceName)
	}
	if tools, ok, err := readHeroTools(s.db); err == nil && ok {
		f.HeroTools = tools.Tools
	}
	// Тело героя (T-37-19, D-200): строка хода, а без неё — текущий слой state,
	// который bodyStatsStage двигает после коммита прошлого хода.
	if st != nil && st.BodyState != "" {
		f.BodyState = st.BodyState
	} else if body, ok, err := readHeroBodyStats(s.db); err == nil && ok {
		f.BodyState = bodyStateLine(body)
	}
	return f
}

// loadLexicon загружает лексикон языкового пакета из packDir; пустой каталог —
// пакет не подключён, ошибка загрузки — лексикона нет: гипотеза намерения и
// настроение не считаются, ход при этом не прерывается.
func loadLexicon(packDir string) *Lexicon {
	if packDir == "" {
		return nil
	}
	lex, err := LoadLexicon(packDir)
	if err != nil {
		return nil
	}
	return lex
}

// confirmStage — подтверждение смысла (T-03-04): словарный и векторный голоса,
// решение по таблице с числами из config.yaml. Писатель отсутствует: результат
// живёт в st.Confirm до подтверждения; при неподтверждении ход уходит на переспрос.
type confirmStage struct {
	Config     ConfirmConfig // пороги; нулевые значения заменяются дефолтами.
	configPath string        // путь к config.yaml; пусто — не читать файл.
}

func (*confirmStage) Name() string { return "confirm" }

func (s *confirmStage) Run(ctx context.Context, st *TurnState) error {
	// Слеш-команда не имеет гипотезы смысла — подтверждать нечего.
	if st.Command != nil {
		return nil
	}
	cfg := s.Config
	if cfg.DictThreshold <= 0 && s.configPath != "" {
		if loaded, err := LoadConfirmConfig(s.configPath); err == nil {
			cfg = loaded
		}
	}
	st.Confirm = confirm(ctx, st, cfg)
	// Явное закрытие главы — механическое намерение: считаем его подтверждённым,
	// чтобы закрывающая реплика дошла до журнала хода (D-019).
	if st.ChapterClosed {
		st.Confirm.Decision = DecisionConfirmed
	}
	return nil
}

// selectStage — выбор пути (T-03-09): Селектор сводит сигналы хода в единую
// таблицу решений, первое сработавшее правило выигрывает. Рекомендация Пилы и
// решение Селектора живут в состоянии хода и пишутся в turns на коммите (T-03-05).
// bank и weaver опциональны: без них жёсткое ограничение уводит ход на страховку;
// saw опционален — без Пилы рекомендации нет.
type selectStage struct {
	db        *db.Handle    // оперативная база мира: слой завещания (T-19-03); nil — завещания не видно.
	bank      *bank.Bank    // Челнок (T-03-07); nil — банк не подключён.
	weaver    ProseSlot     // Ткач (T-03-08); nil — слот мёртв.
	saw       *selector.Saw // Пила (T-03-06); nil — рекомендации нет.
	sawThread int64         // нить отношений; 0 — нить хода (sawThreadOf).
	sawLink   selector.MoodLink
	logger    *journal.Logger // журнал станка; nil — сбой назначения тайны не пишется.
}

func (*selectStage) Name() string { return "select" }

func (s *selectStage) Run(_ context.Context, st *TurnState) error {
	// Сбой фазы Пилы событием мира (D-199): смерть, разрыв связи, весть.
	if s.saw != nil {
		if _, err := s.saw.ApplyWorldEvents(); err != nil && s.logger != nil {
			_ = s.logger.Event("turn", journal.EventSawPhaseBreak,
				journal.Field{Key: "err", Value: err.Error()})
		}
	}
	rec := s.recommendation(st)
	_, hasWill, err := readWill(s.db)
	if err != nil {
		return err
	}
	st.WillHook = hasWill
	// Завещание — крючок следующей сцены (T-19-03): сцена с ним уникальна, поэтому
	// в таблицу решений она уходит эмоцией/уникальностью, а не повторяемой.
	// Вердикты издёвки и флирта (T-37-05, D-198): детекторы предпути читает
	// стадия выбора пути — эмоциональная реплика уходит Ткачу.
	verdict := st.Prepath.Sarcasm.Verdict()
	flirt := st.Prepath.Flirt.Verdict()
	verdict.Flirt = flirt.Flirt
	verdict.Erotica = flirt.Erotica
	// Ранние векторы слов — факт скоринга момента Селектора (T-37-05, D-198).
	early := make([][]float32, 0, len(st.EarlyVectors))
	for _, w := range st.EarlyVectors {
		early = append(early, w.Vector)
	}
	in := selector.Input{
		Command:      s.commandName(st),
		Stop:         st.Confirm.Decision == DecisionReask,
		HardFallback: s.slotDead() && s.bankEmpty(),
		Repeatable:   s.repeatable(st) && !st.WillHook,
		Emotional:    isEmotional(st) || st.WillHook || verdict.Emotional(),
		Saw:          rec,
		BankEmpty:    s.bankEmpty(),
		Scene:        selector.SceneFactsOf(st.SceneBoundary, st.SceneArc).WithEarlyVectors(early),
		Preselect:    st.Prepath.Preselect.SelectorPath(),
	}
	dec := selector.Select(in)
	st.Path = string(dec.Path)
	st.SawRecommendation = selector.RecommendationCode(rec)
	st.SelectorDecision = dec.Encode()
	// Тайна лица — распоряжение Селектора (D-054): уникальная сцена (путь Ткача)
	// с названным лицом даёт ему первую свободную тайну полотна.
	if err := s.assignSecret(st, dec); err != nil && s.logger != nil {
		_ = s.logger.Event("turn", "turn.secret_assign_fail",
			journal.Field{Key: "err", Value: err.Error()})
	}
	return nil
}

// assignSecret назначает тайну лицу труппы (D-054): только на пути Ткача,
// только лицу без тайны и только если в полотне осталась свободная тайна.
// Ошибка записи ход не валит — тайна необязательна.
func (s *selectStage) assignSecret(st *TurnState, dec selector.Decision) error {
	if s.db == nil || st.Roster == nil || st.ChapterClosed || dec.Path != selector.PathWeaver {
		return nil
	}
	secrets := NewSecrets(s.db)
	taken := make(map[string]bool, len(st.Secrets))
	for _, a := range st.Secrets {
		taken[a.Secret.Name] = true
	}
	// Названное лицо — цель первого выбора; если реплика никого не назвала,
	// тайна достаётся первому лицу труппы без тайны.
	targets := detectMentions(*st.Roster, st.Input.PlayerText)
	if len(targets) == 0 {
		targets = st.Roster.NPCs
	}
	for _, npc := range targets {
		if npc.ID == heroCharacterID || npc.Deity || npc.Name == "" {
			continue
		}
		if _, ok, err := secrets.Assigned(npc.ID); err != nil {
			return err
		} else if ok {
			continue
		}
		for _, sec := range secretCanvas {
			if taken[sec.Name] {
				continue
			}
			if err := secrets.Assign(npc.ID, sec); err != nil {
				return err
			}
			st.Secrets = append(st.Secrets, AssignedSecret{CharacterID: npc.ID, Secret: sec})
			return nil
		}
		return nil
	}
	return nil
}

// recommendation — рекомендация Пилы на ход (T-03-06, шаг 3): шаг на нити
// отношений с настроением реплики (D-155); без Пилы её нет.
func (s *selectStage) recommendation(st *TurnState) selector.Recommendation {
	if s.saw == nil {
		return selector.RecommendNone
	}
	thread := s.sawThread
	if thread == 0 {
		thread = sawThreadOf(st)
	}
	link, mult := s.sawLink, 0.0
	if link == selector.MoodNeutral {
		link, mult = sawLinkOf(st)
	}
	rec, err := s.saw.Step(thread, link, mult)
	if err != nil {
		// Сбой записи нити в saw_state не отменяет уже посчитанной рекомендации,
		// но виден в журнале (D-160): иначе память и база расходятся молча.
		if s.logger != nil {
			_ = s.logger.Event("turn", journal.EventTurnSawRecommendation,
				journal.Field{Key: "err", Value: err.Error()})
		}
	}
	return rec
}

// commandName — имя слеш-команды; пусто для прозы.
func (*selectStage) commandName(st *TurnState) string {
	if st.Command == nil {
		return ""
	}
	return st.Command.Name
}

// slotDead — слот Ткача не подключён (жёсткое ограничение, T-03-09, шаг 1.3).
func (s *selectStage) slotDead() bool { return s.weaver == nil }

// bankEmpty — банк не подключён (пул недоступен).
func (s *selectStage) bankEmpty() bool { return s.bank == nil }

// isEmotional — эмоция или уникальность реплики (LT-05.4): настроение из лексикона
// либо намерение, требующее уникальной генерации (речь, перемещение).
func isEmotional(st *TurnState) bool {
	if st.Prepath.Mood != "" {
		return true
	}
	return st.Prepath.Intent.Name == "речь" || st.Prepath.Intent.Name == "перемещение"
}

// isRepeatable — сцена повторяема (T-03-07): рутинное намерение без эмоции и
// уникальности — банк обслуживает её записью из пула.
func isRepeatable(st *TurnState) bool {
	if isEmotional(st) {
		return false
	}
	return st.Prepath.Intent.Name != ""
}

// executeStage — исполнение выбранного пути (T-03-07/08). Путь Челнока отвечает
// записью из банка рутины (T-03-07), путь Ткача — генерацией прозы с порогом
// тишины (T-03-08). До путей и при пустом банке — нейтральная запись fallback;
// reply_text непуст с первого дня.
type executeStage struct {
	bank    *bank.Bank      // Челнок (T-03-07); nil — банк не подключён, ответ заглушкой.
	binder  *BankBinder     // биндер фактов банка (D-111); nil — форма без подстановки.
	weaver  ProseSlot       // Ткач (T-03-08); nil — слот не подключён, ответ заглушкой.
	clock   Clock           // часы порога тишины Ткача; nil — реальное время.
	logger  *journal.Logger // журнал станка; nil — события деградации не пишутся.
	onChunk func(string)    // получатель чанков Ткача по ходу (D-061); nil — без рассылки.
	// providers — журнал вызовов слота (D-118); нулевое значение — заводской путь.
	providers models.ProviderConfig
}

func (*executeStage) Name() string { return "execute" }

func (s *executeStage) Run(ctx context.Context, st *TurnState) error {
	if st.Command != nil {
		st.Reply = commandReply(st.Command.Name)
		return nil
	}
	// Глава закрыта сном или обмороком (D-019): предпуть уже дал короткий ответ,
	// генерация пути не нужна.
	if st.ChapterClosed {
		return nil
	}
	// Неподтверждённый смысл — переспрос нейтральной записью (T-03-04, шаг 2).
	if st.Confirm.Decision == DecisionReask {
		st.Reply = reaskReply
		return nil
	}
	// Второй дизлайк подряд — откат к сырому ходу игрока (W-04.3/4): сцена не
	// генерируется, второй отказ возвращает ход игрока и останавливает движок.
	if st.Feedback.RollbackReady() {
		st.Reply = st.Feedback.Rollback
		return nil
	}
	// Путь Ткача (T-03-08): генерация прозы со стримингом и порогом тишины.
	if st.Path == pathWeaver {
		reply, degraded := s.weaverReply(ctx, st)
		st.Reply = reply
		if degraded {
			st.Degraded = true
			st.DegradeReason = "slot"
			// Деградировавший слот прозы: ход доставлен запаской, путь помечается
			// fallback (MD-07); slot.degraded различимо от child.degraded.
			st.Path = string(selector.PathFallback)
			if s.logger != nil {
				_ = s.logger.Event("turn", journal.EventSlotDegraded)
			}
			return nil
		}
		// Отрицательная ветка — готовая запись из БД — не вошла в ход и
		// становится кандидатом в оседание (T-03-10, шаги 2–3).
		st.Candidates = append(st.Candidates, SedimentCandidate{
			TurnID: st.TurnID, SessionID: st.Input.SessionID, Kind: BranchBank,
			Tags: sceneTags(st),
		})
		return nil
	}
	// Путь Челнока (T-03-07): запись из банка рутины по узору сцены (D-110).
	if s.bank != nil {
		// Мягкая регенерация на рутине (W-04.3/4): тег перевыбора меняет ключ
		// окна повторяемости — банк выбирает запись заново, слот не вызывается.
		tags := sceneTags(st)
		// Кандидат несёт теги сцены без тега перевыбора: он нужен только окну
		// повторяемости банка, а не записи оседания (D-080).
		candidateTags := tags
		var (
			rec bank.Record
			err error
		)
		if st.Feedback.Regenerating() {
			// Регенерация мимо узора: тег перевыбора меняет ключ окна, и банк
			// выбирает запись заново; бюджет тот же (D-112).
			rec, err = s.bank.PickContext(ctx, append(tags, feedbackTag))
		} else {
			// Узор сцены — структурный ключ кэша: повтор сцены отдаётся без
			// чтения пула; у узора нет структуры — обычный выбор по тегам.
			rec, err = s.bank.PickSceneContext(ctx, bankScene(s.binder, st, tags))
			if errors.Is(err, bank.ErrEmptyPattern) {
				rec, err = s.bank.PickContext(ctx, tags)
			}
		}
		if err == nil {
			st.Reply = rec.Text
			// Положительная ветка — живой ответ модели — не вошла в ход и
			// становится кандидатом в оседание (T-03-10, шаги 2–3).
			st.Candidates = append(st.Candidates, SedimentCandidate{
				TurnID: st.TurnID, SessionID: st.Input.SessionID, Kind: BranchWeaver,
				Tags: candidateTags,
			})
			return nil
		}
	}
	st.Reply = fallbackReply
	return nil
}

// weaverReply исполняет путь Ткача: собирает промпт из фактов сцены и инструкций
// движка без токенов-заменителей и доставляет сцену порциями — мгновенная
// подкладка, затем живой поток с порогом тишины (T-03-10, шаг 1). Возвращает
// ответ и признак деградации слота (молчание, отказ или незакрытый токен).
func (s *executeStage) weaverReply(ctx context.Context, st *TurnState) (string, bool) {
	clock := s.clock
	if clock == nil {
		clock = wallClock{}
	}
	instruction := prompts.ForRole(roleWeaver, "weaver_instruction", models.WeaverInstruction)
	// Намёки на тайны лиц (T-37-04, §24): в промпт идут только тайны с флагом
	// «намекать»; строка собирается после того, как st.Secrets прочитаны стадией
	// тайны и дополнены распоряжением Селектора.
	if hints := secretHintLines(st.Secrets, st.Roster); len(hints) > 0 {
		instruction += "\n" + strings.Join(hints, "\n")
	}
	// Инструменты героя — фактор сцены (T-37-04, §55): набор читается из рамки
	// сцены, обновлённой событиями мира на стадии tools.
	if tools := heroToolsFactor(st.Prepath.Frame); tools != "" {
		instruction += "\n" + tools
	}
	// Тело героя — фактор сцены (T-37-19, D-200): строка телесного состояния
	// из рамки сцены, собранной по статам, которые двигает bodyStatsStage.
	if body := bodyStateFactor(st.Prepath.Frame); body != "" {
		instruction += "\n" + body
	}
	if guide := compositionGuide(st.Composition); guide != "" {
		instruction += "\n" + guide
	}
	// Мягкая регенерация отклонённой сцены (W-04.3/4): новый промпт с причиной
	// отказа и требованием другого хода.
	if regen := st.Feedback.regenerationInstruction(); regen != "" {
		instruction += "\n" + regen
	}
	// Реестр ружей (LT-16.3, D-051): планирование элемента идёт при генерации —
	// сначала берётся незаряженное ружьё, лишь потом вводится новый элемент;
	// сцена получает его строкой плана. Сбой реестра — событие, ход не валится.
	if st.Troupe != nil && st.Troupe.db != nil {
		if g, err := st.Troupe.NextElement("", book.DayOfWorld(st.WorldMin)); err != nil {
			if s.logger != nil {
				_ = s.logger.Event("turn", journal.EventTurnStage,
					journal.Field{Key: "stage", Value: "execute"},
					journal.Field{Key: "step", Value: "next_element"},
					journal.Field{Key: "error", Value: err.Error()})
			}
		} else if line := elementInstruction(g, st.Roster); line != "" {
			instruction += "\n" + line
		}
	}
	prompt := models.BuildPrompt(st.Prepath.Prompt, instruction)
	if models.HasReplacementTokens(prompt) {
		return fallbackReply, true
	}
	// Промпт-гейт гео (T-05-13, D-084): расстояние и дни считает код, модель — нет;
	// промпт с просьбой «посчитай расстояние/дни» в слот не уходит.
	if err := geo.CheckPrompt(prompt); err != nil {
		return fallbackReply, true
	}
	started := time.Now()
	var underlay, reply string
	degraded := false
	for p := range streamScene(ctx, st, s.weaver, prompt, clock, s.onChunk) {
		switch p.Kind {
		case portionUnderlay:
			underlay += p.Text
		case portionWeaver:
			reply = p.Text
			degraded = p.Degraded
		}
	}
	s.recordCall(started, degraded)
	if degraded {
		return reply, true
	}
	reply = underlay + reply
	// Словарный гейт прямой речи (T-19-08, шаг 4): реплика лица с табу-основой
	// не доставляется игроку; если сцена состояла только из такой реплики —
	// ход идёт запаской.
	if st.Roster != nil {
		reply = speechWithoutTaboo(*st.Roster, reply)
		if strings.TrimSpace(reply) == "" {
			return fallbackReply, true
		}
	}
	return reply, false
}

// elementInstruction — строка плана сцены из реестра ружей (LT-16.3): показанное
// лицо возвращается в сцену по имени, показанный элемент — по метке, новый
// элемент вводится без имени. Пусто — плана нет.
func elementInstruction(g gun, roster *Roster) string {
	if name := rosterNPCName(roster, g.CharacterID); name != "" {
		return "Верни в сцену лицо: " + name + "."
	}
	if g.Label != "" && g.Label != gunLabelNew {
		return "Верни в сцену показанный элемент: " + g.Label + "."
	}
	return "Введи в сцену новый элемент."
}

// rosterNPCName — имя лица труппы по id; пусто — лица нет или оно без имени.
func rosterNPCName(r *Roster, id int64) string {
	if r == nil || id == 0 {
		return ""
	}
	for i := range r.NPCs {
		if r.NPCs[i].ID == id {
			return r.NPCs[i].Name
		}
	}
	return ""
}

// sceneTags — теги сцены для выбора записи банка (T-03-07, шаг 1): намерение и
// настроение реплики из предпути, слаг выбранной семьи композиции (T-10-11,
// шаг 4) и ключи категорий разбора по смыслам фразы (T-15-02) — словарь общий
// с записями book_chunk_tag. Каталог пакета — из конфигурации конвейера
// (D-057), а не от рабочего каталога. Пусто — банк выберет запись по умолчанию.
func sceneTags(st *TurnState) []string {
	return sceneTagsFrom(st.PackDir, st)
}

// deathStage — порог смерти (T-03-19, LT-16.7): при здоровье героя ≤ 2% сцена
// прощания гарантирована — ответ хода заменяется заготовкой прощания; до порога
// смерть не навязывается. Сцена прощания выдаётся один раз (T-19-10): дальше
// мир спрашивает выбор открытого финала.
type deathStage struct {
	db *db.Handle
}

func (*deathStage) Name() string { return "death" }

func (s *deathStage) Run(_ context.Context, st *TurnState) error {
	health, ok, err := readHeroHealth(s.db)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if deathThresholdHit(health) {
		// Слова героя на сцене прощания сохраняются завещанием (T-19-03): мир
		// держит их крючком следующей сцены.
		if err := saveWill(s.db, st.Input.PlayerText); err != nil {
			return err
		}
		// Сцена прощания выдаётся один раз (T-19-10): после неё мир спрашивает
		// выбор открытого финала, а не повторяет прощание.
		menu, err := readFinale(s.db)
		if err != nil {
			return err
		}
		if menu.Farewell {
			return nil
		}
		st.Farewell = true
		st.Reply = farewellReply
		if err := saveFinale(s.db, FinaleMenu{Farewell: true}); err != nil {
			return err
		}
	}
	return nil
}

// finaleLayer — имя слоя открытого финала в character_layers (писатель core):
// сцена прощания выдана и какой путь игрок выбрал.
const finaleLayer = "finale"

// finaleMenuReply — заготовка меню открытого финала (T-19-10, п.13): мир
// спрашивает однажды и ждёт.
const finaleMenuReply = "Герой завершил путь. Мир спрашивает однажды: принять финал — эпилог твоей книги; переиграть — мир, который помнит прошлого героя; новый мир — новая анкета."

// Константы следа переигровки (T-19-10, шаг 1; вид события T-02-12).
const (
	finalePastHeroKind   = "past_hero"
	finalePastHeroReason = "death"
	finaleSource         = "finale"
	finaleEpilogueTitle  = "Эпилог"
)

// FinalePath — выбор игрока в меню открытого финала (T-19-10, шаг 1).
type FinalePath string

const (
	// FinaleAccept — принять финал: эпилог книги по CB-13.
	FinaleAccept FinalePath = "accept"
	// FinaleReplay — переиграть: isekai-мир-который-помнит — прошлый герой
	// остаётся в истории мира.
	FinaleReplay FinalePath = "replay"
	// FinaleNewWorld — новый мир: новая анкета, путь этого героя закрыт.
	FinaleNewWorld FinalePath = "new_world"
)

// FinaleMenu — состояние открытого финала героя (T-19-10). Farewell пишет стадия
// смерти при выдаче сцены прощания; Open — мир спрашивает; Choice — путь выбран,
// больше не спрашивает; ChapterID — глава эпилога принятого финала.
type FinaleMenu struct {
	Farewell  bool       `json:"farewell"`
	Open      bool       `json:"open"`
	Choice    FinalePath `json:"choice,omitempty"`
	ChapterID int64      `json:"chapter_id,omitempty"`
}

// finaleStage — открытый финал (T-19-10, п.13, §45): после завершённой сцены
// прощания (смерть по порогу 2%) мир однажды предлагает меню: принять финал
// (эпилог по CB-13) / переиграть (isekai-мир-который-помнит) / новый мир (новая
// анкета). Равновесие сил — принцип Директора, не сценарный финал: в код не
// входит, мир не программирует катастрофу и не гарантирует победу.
type finaleStage struct {
	db *db.Handle
}

func (*finaleStage) Name() string { return "finale" }

func (s *finaleStage) Run(_ context.Context, st *TurnState) error {
	menu, err := readFinale(s.db)
	if err != nil {
		return err
	}
	if !menu.Farewell || menu.Choice != "" {
		return nil
	}
	// В этом ходе выдана сцена прощания — финал ждёт следующего хода.
	if st.Farewell {
		return nil
	}
	menu.Open = true
	st.Finale = menu
	st.Reply = finaleMenuReply
	return nil
}

// ChooseFinale инициирует выбранный в меню путь открытого финала (T-19-10,
// шаг 1) и закрывает меню. Принять финал — эпилог книги по CB-13 вместе с
// авторской разметкой пика (CB-13.2); переиграть — событие past_hero в истории
// мира (мир-который-помнит); новый мир — только выбор, анкету собирает рождение
// мира. now — время метки пика (RFC3339), пусто — время метки берётся текущее;
// peak пусто — пик не метится.
func ChooseFinale(h *db.Handle, path FinalePath, epilogue, peak, now string) (FinaleMenu, error) {
	if h == nil {
		return FinaleMenu{}, errors.New("turn: нет хэндла мира")
	}
	menu, err := readFinale(h)
	if err != nil {
		return FinaleMenu{}, err
	}
	if !menu.Farewell || menu.Choice != "" {
		return menu, errors.New("turn: открытый финал не ждёт выбора")
	}
	switch path {
	case FinaleAccept:
		ch, err := book.SaveEpilogue(h, finaleEpilogueTitle, strings.TrimSpace(epilogue))
		if err != nil {
			return menu, err
		}
		if peak != "" {
			if now == "" {
				now = time.Now().UTC().Format(time.RFC3339)
			}
			if _, err := book.MarkPeak(h, ch.ID, 0, book.PeakChapter, peak, now); err != nil {
				return menu, err
			}
		}
		menu.ChapterID = ch.ID
	case FinaleReplay:
		if err := recordPastHeroDeath(h); err != nil {
			return menu, err
		}
	case FinaleNewWorld:
		// Новая анкета — следующий шаг рождения мира: финал лишь закрывается.
	default:
		return menu, errors.New("turn: неизвестный путь открытого финала")
	}
	menu.Open = false
	menu.Choice = path
	if err := saveFinale(h, menu); err != nil {
		return menu, err
	}
	return menu, nil
}

// recordPastHeroDeath пишет событие past_hero причиной смерти героя: при
// переигровке мир помнит прошлого героя (T-19-10, шаг 1; T-02-12).
func recordPastHeroDeath(h *db.Handle) error {
	prevHero, err := readHeroBirth(h)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(struct {
		Reason       string `json:"reason"`
		PreviousHero string `json:"previous_hero"`
	}{Reason: finalePastHeroReason, PreviousHero: prevHero})
	if err != nil {
		return err
	}
	_, err = h.Exec("events",
		`INSERT INTO events (day, kind, payload_json, source) VALUES (?, ?, ?, ?)`,
		0, finalePastHeroKind, string(payload), finaleSource)
	return err
}

// readFinale читает состояние открытого финала; нулевое значение — сцена
// прощания ещё не выдана.
func readFinale(h *db.Handle) (FinaleMenu, error) {
	if h == nil {
		return FinaleMenu{}, nil
	}
	var raw string
	err := h.QueryRow(
		`SELECT payload_json FROM character_layers WHERE character_id = ? AND layer = ?`,
		heroCharacterID, finaleLayer).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return FinaleMenu{}, nil
	}
	if err != nil {
		return FinaleMenu{}, err
	}
	var menu FinaleMenu
	if err := json.Unmarshal([]byte(raw), &menu); err != nil {
		return FinaleMenu{}, err
	}
	return menu, nil
}

// saveFinale пишет состояние открытого финала слоем героя.
func saveFinale(h *db.Handle, menu FinaleMenu) error {
	if h == nil {
		return nil
	}
	raw, err := json.Marshal(menu)
	if err != nil {
		return err
	}
	if _, err := h.Exec("character_layers",
		`DELETE FROM character_layers WHERE character_id = ? AND layer = ?`,
		heroCharacterID, finaleLayer); err != nil {
		return err
	}
	_, err = h.Exec("character_layers",
		`INSERT INTO character_layers (character_id, layer, payload_json) VALUES (?, ?, ?)`,
		heroCharacterID, finaleLayer, string(raw))
	return err
}

// commitStage — коммит хода (T-03-05): после полной подтверждённой реплики пишет
// ход одной транзакцией (стоп-кран в stopcrane.go); неподтверждённая ветка
// записей в мир не оставляет.
type commitStage struct {
	db          *db.Handle
	logger      *journal.Logger     // журнал станка: сбой записей после коммита виден
	placesKnown MarkPlacesKnownFunc // известность мест хода в player_map (D-205); nil — не пишется.
	FailTable   string              // тестовый крючок отката (T-03-05, «Проверка»); пусто в проде.
}

func (*commitStage) Name() string { return "commit" }

func (s *commitStage) Run(ctx context.Context, st *TurnState) error {
	st.LatencyMS = time.Since(st.StartedAt).Milliseconds()
	committed := shouldCommit(st)
	if err := commitTurn(ctx, st, s.db, s.FailTable); err != nil {
		return err
	}
	if s.db == nil {
		return nil
	}
	// Явное закрытие главы (D-019) — после записи закрывающего хода: Chapter.Close
	// закрывает главу, сессию и ставит заказ редактуры. Порядок убирает гонку
	// воркера редактуры с ещё не записанной репликой.
	if committed && st.ChapterClosed {
		if err := closeChapterAfterCommit(s.db, st); err != nil {
			s.logAfterCommit("chapter_close", err)
		}
	}
	// После успешного хода выбранная семья композиции бумпит счётчики дрейфа
	// одной транзакцией core (T-10-11, шаг 6). Запись идёт после коммита: её
	// сбой виден в журнале, но ход не валит — строка хода уже записана.
	if err := commitCompositionUsage(s.db, st.Composition, time.Now().UTC().Format(time.RFC3339)); err != nil {
		s.logAfterCommit("composition_usage", err)
	}
	// После закрытия сцены невошедшие ветки уходят заказом sediment в очередь
	// мастерской (T-03-10, шаг 3); в игровые таблицы кандидат не пишется.
	if err := queueSedimentCandidates(s.db, st.Candidates); err != nil {
		s.logAfterCommit("sediment_queue", err)
	}
	// После коммита места хода становятся известными игроку (D-205): место
	// героя и места сцены пишутся в player_map; неподтверждённый ход не пишет
	// (стоп-кран), сбой виден в журнале и ход не валит.
	if committed {
		if err := markTurnPlacesKnown(s.db, st, s.placesKnown); err != nil {
			s.logAfterCommit("player_map", err)
		}
	}
	// После коммита триггеры колец Паганеля ставят кольцо в очередь, если герой
	// у края карты (T-26-01); сбой постановки виден в журнале, ход не валит.
	if err := queueRingTriggers(s.db, st.Prepath.Frame.HeroPlaceID); err != nil {
		s.logAfterCommit("ring_queue", err)
	}
	return nil
}

// logAfterCommit пишет сбой записи после коммита событием стадии: данные хода
// уже зафиксированы, отказ счётчиков или очереди — украшение, а не условие хода.
func (s *commitStage) logAfterCommit(step string, err error) {
	if s.logger == nil {
		return
	}
	_ = s.logger.Event("turn", journal.EventTurnStage,
		journal.Field{Key: "stage", Value: "commit"},
		journal.Field{Key: "step", Value: step},
		journal.Field{Key: "error", Value: err.Error()})
}

// closeChapterAfterCommit закрывает главу закрывающего хода (D-019): Chapter.Close
// переводит главу в closed, закрывает её сессию и ставит заказ редактуры. Ход
// уже записан, поэтому заказ не обгоняет закрывающую реплику.
func closeChapterAfterCommit(h *db.Handle, st *TurnState) error {
	ch, found, err := openChapterForSession(h, st.Input.SessionID)
	if err != nil || !found {
		return err
	}
	now := st.StartedAt
	if now.IsZero() {
		now = time.Now()
	}
	return ch.Close(h, now.UTC().Format(time.RFC3339))
}
