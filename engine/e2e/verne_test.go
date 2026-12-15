// TestVerne — симуляционный harness приёмки (T-19-11). Файл без тега e2e:
// проверка задачи гоняет `go test ./e2e/ -run TestVerne` без тега, а сценарии
// INT-* под тегом e2e собираются отдельно. Харнесс самодостаточен: бинарник
// ядра собирается с тегом e2e (хуки --fake-*), helpers здесь свои, с префиксом
// verne, чтобы не конфликтовать с harness_test.go при сборке под тегом.

package e2e

import (
	"bytes"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"tns65/internal/db"
	"tns65/internal/netgate"
	"tns65/internal/turn"
	"tns65/internal/workshop"
)

// Пороги метрик harness (шаг 2): прогон зелёный, пока метрики в допуске.
// Пороги — константы harness, а не настройка движка.
const (
	verneTurns               = 10   // N ходов прогона: по абзацу книжки
	verneRefuseEvery         = 3    // каждый третий вызов слота отвечает отказом
	verneMaxSlotRefusalShare = 0.5  // доля отказов слота в вызовах
	verneMinWeaverCalls      = 3    // слот прозы обязан участвовать в прогоне
	verneMinTonalityShare    = 0.3  // попадания детектора тональности
	verneMinSarcasmHits      = 1    // попадания детектора сарказма
	verneMinEroticaHits      = 1    // попадания детектора эротики
	verneMinMemoryShare      = 0.75 // связность по памяти NPC
	verneMinReinforce        = 2    // повторные встречи одного лица в памяти
)

// vernePortAttempts — сколько раз harness поднимает ядро на новом свободном
// порту: порт занят чужим процессом — старт повторяется (T-21-02). Фиксированного
// порта у harness нет: ядро слушает свободный порт прогона.
const vernePortAttempts = 3

// verneNarrator, verneCompanion — имена лиц мира, упоминаемых в книжке: труппа
// узнаёт имя в реплике и пишет встречу в память реакций (memory_topics).
const (
	verneNarrator  = "Жюль"
	verneCompanion = "Консель"
)

// verneSlotProse — штатная проза подставного слота: повествование без прямой
// речи, чтобы словарный гейт табу не отбрасывал ответ.
const verneSlotProse = "Ветер трогает паруса, и палуба отвечает тихим скрипом. Мир держит ответ, пока ты идёшь вперёд."

// verneForbiddenProse — ответ слота для проверки цензуры живого хода (T-37-02):
// слово «дебил» из stoplist_16.txt профиля 16+ (рейтинг мира в анкете). Знак
// после запретного слова не ставится, чтобы лемма совпала со словарём.
const verneForbiddenProse = "Он зовёт тебя дебилом и смеётся"

// verneBook — книжка-фикстура harness (шаг 1): десять абзацев связной прозы
// приключенческого романа. Ими подаётся вход игрока вместо живого ввода; в
// абзацах есть тональность, сарказм, эротика и повторные упоминания лиц.
// Каждый абзац называет движение формами словаря намерений пакета (идти, плыть,
// ехать, бежать): смысл реплики подтверждается двухголосием, и ход коммитится.
var verneBook = []string{
	"Мы вышли из порта на рассвете, и берег растворился в серой дымке. Я иду по палубе, и мне грустно покидать дом: нам ещё плыть на юг, а после — ехать и бежать по чужой земле.",
	"К полудню ветер усилился, и палуба ходила под ногами. Мне было страшно, и я бегу к мачте, чтобы не идти по мокрым доскам; капитан велел плыть дальше и не ехать берегом.",
	"Ну да, конечно, капитан знал эти воды лучше всех — как же, тридцать лет плаваний! Он мог идти, плыть, ехать и бежать в любую погоду, и ни одна ошибка его не пугала.",
	"В трюме мы нашли ящик с припасами и старую карту. Жюль развернул её на бочке и провёл пальцем по берегу: нам предстояло плыть до устья, идти вверх по реке, ехать через перевал и бежать от погони.",
	"Ночью я не мог уснуть: за бортом плескалось что-то тяжёлое, и тревога не отпускала меня до утра. К рассвету надо было идти на палубу, плыть на юг и ехать на восток, а потом бежать, если ветер переменится.",
	"К утру шторм стих. Солнце вышло из-за туч, и утро было отлично: паруса сохли. Нам оставалось плыть день, идти ночь и ехать до первой станции; бежать больше не было нужды.",
	"— Ты боишься, — сказал Консель и положил мне руку на плечо. — Это пройдёт, когда увидишь землю. Нам ещё идти и плыть, а там можно будет ехать или бежать, как велит дорога.",
	"Я обнимаю её на прощание, и в этом объятье — нежность и сдержанная страсть, о которой не говорят вслух. Потом пора идти к лодке, и я обещаю плыть, ехать и бежать, пока не вернусь.",
	"Перед нами открылся берег: скалы, пальмы и белый песок. Уф, как же здесь душно после моря. Идти до жилья далеко, плыть вдоль скал долго, а ехать не на чем; остаётся бежать по тропе.",
	"Жюль вёл нас вверх по склону и говорил о том, как много значит для него эта земля. «Отсюда легко идти, плыть и ехать, — повторял он, — а бежать отсюда никто не станет».",
}

// verneTurnRow — строка turns прогона: вход игрока, ответ мира, путь и признак
// отказа слота.
type verneTurnRow struct {
	PlayerText string
	ReplyText  string
	Path       string
	Degraded   int
}

// TestVerne — T-19-11. Мир с фейковыми слотами, реплики игрока — абзацы книжки
// (шаг 1), метрики прогона (шаг 2): доля отказов слота, попадания словарных
// детекторов тональности/сарказма/эротики, связность по памяти NPC. Отчёт идёт
// в лог теста и в reports/verne.json (шаг 3); прогон зелёный при метриках в
// допуске.
func TestVerne(t *testing.T) {
	bin := verneBuild(t)
	dir := verneWorldDir(t)

	// Подставной слот прозы: каждый третий вызов отвечает отказом (HTTP 503),
	// прочие — штатной прозой. Счётчики — метрика отказов слота. forceForbidden
	// включает ответ с запретной леммой для проверки живого цензора (T-37-02).
	var slotCalls, slotRefusals int64
	var forceForbidden atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt64(&slotCalls, 1)%verneRefuseEvery == 0 {
			atomic.AddInt64(&slotRefusals, 1)
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		if forceForbidden.Load() {
			_, _ = w.Write([]byte(verneForbiddenProse))
			return
		}
		_, _ = w.Write([]byte(verneSlotProse))
	}))
	defer srv.Close()

	slug := "test-verna"
	verneBirth(t, dir, bin, slug)
	worldDB := filepath.Join(dir, "world_db", "worlds", slug, slug+".db")

	// Лица мира получают имена: после рождения characters.name пуст, а труппа
	// узнаёт в реплике только непустое имя.
	verneNameFaces(t, worldDB, verneNarrator, verneCompanion)

	c := verneStartCore(t, dir, bin, srv.URL)
	wdb := verneOpenDB(t, worldDB)
	defer wdb.Close()

	lex, err := turn.LoadLexicon(filepath.Join(verneEngineRoot(t), "packs", "ru"))
	if err != nil {
		t.Fatalf("лексикон пакета ru: %v", err)
	}
	sarcasmHits, eroticaHits := verneDetectorHits(lex)

	// Шаг 1: прогон N ходов абзацами книжки; настроение героя читается после
	// каждого хода — это исход детектора тональности предпути.
	moods := make([]string, 0, verneTurns)
	for i, paragraph := range verneBook {
		c.postTurn(t, slug, paragraph)
		mood := verneHeroMood(t, wdb)
		moods = append(moods, mood)
		t.Logf("verne ход %02d: настроение=%q вход=%q", i+1, mood, paragraph)
	}

	turns := verneTurnsFromDB(t, wdb)
	if len(turns) != verneTurns {
		t.Fatalf("ходов в turns = %d, want %d", len(turns), verneTurns)
	}

	slotCallCount := atomic.LoadInt64(&slotCalls)
	refusalCount := int(atomic.LoadInt64(&slotRefusals))
	slotRefusalShare := 0.0
	if slotCallCount > 0 {
		slotRefusalShare = float64(refusalCount) / float64(slotCallCount)
	}

	moodTurns, degradedTurns := 0, 0
	for i, tr := range turns {
		if strings.TrimSpace(moods[i]) != "" {
			moodTurns++
		}
		if tr.Degraded != 0 {
			degradedTurns++
		}
		t.Logf("verne чат %02d: путь=%s деградация=%d мир=%q", i+1, tr.Path, tr.Degraded, tr.ReplyText)
	}
	tonalityShare := float64(moodTurns) / float64(verneTurns)

	memory := verneMemory(t, wdb)
	memoryRows, memoryReinforce := 0, 0
	for _, n := range memory {
		memoryRows += n
		if n > memoryReinforce {
			memoryReinforce = n
		}
	}
	mentionTurns := verneMentionTurns(verneNarrator, verneCompanion)
	memoryShare := 0.0
	if mentionTurns > 0 {
		memoryShare = float64(memoryRows) / float64(mentionTurns)
	}

	report := map[string]any{
		"turns":              len(turns),
		"slot_calls":         slotCallCount,
		"slot_refusals":      refusalCount,
		"slot_refusal_share": slotRefusalShare,
		"degraded_turns":     degradedTurns,
		"tonality_share":     tonalityShare,
		"tonality_hits":      moodTurns,
		"sarcasm_hits":       sarcasmHits,
		"erotica_hits":       eroticaHits,
		"memory_share":       memoryShare,
		"memory_rows":        memoryRows,
		"memory_reinforce":   memoryReinforce,
		"thresholds": map[string]any{
			"slot_refusal_share": verneMaxSlotRefusalShare,
			"weaver_calls":       verneMinWeaverCalls,
			"tonality_share":     verneMinTonalityShare,
			"sarcasm_hits":       verneMinSarcasmHits,
			"erotica_hits":       verneMinEroticaHits,
			"memory_share":       verneMinMemoryShare,
			"memory_reinforce":   verneMinReinforce,
		},
	}
	verneWriteReport(t, report)
	t.Logf("verne отчёт: ходов=%d вызовов_слота=%d отказов=%d доля_отказов=%.2f деградаций=%d тональность=%.2f сарказм=%d эротика=%d память=%.2f повторов_памяти=%d",
		len(turns), slotCallCount, refusalCount, slotRefusalShare, degradedTurns,
		tonalityShare, sarcasmHits, eroticaHits, memoryShare, memoryReinforce)

	// Ход доставлен всегда: книга подана вместо игрока, ответ мира непуст, отказ
	// слота доставлен запаской.
	for i, tr := range turns {
		if tr.PlayerText != verneBook[i] {
			t.Fatalf("ход %d: вход %q, want абзац книжки %q", i+1, tr.PlayerText, verneBook[i])
		}
		if strings.TrimSpace(tr.ReplyText) == "" {
			t.Fatalf("ход %d: пустой ответ мира", i+1)
		}
		if tr.Degraded != 0 && tr.Path != "fallback" {
			t.Fatalf("ход %d: деградация с путём %q, want fallback", i+1, tr.Path)
		}
	}

	// D-189: страховка проводки --fake-embed. Ошибка эмбеддера пишет embed.fail
	// в журнал ядра; с подменённым эмбеддером таких событий быть не может.
	jlogPath := filepath.Join(dir, "state", "journal", "engine.log")
	jlog, err := os.ReadFile(jlogPath)
	if err != nil {
		t.Fatalf("журнал ядра %s: %v", jlogPath, err)
	}
	if bytes.Contains(jlog, []byte("embed.fail")) {
		t.Fatalf("в журнале ядра embed.fail: эмбеддер харнесса не подменён (D-189)")
	}

	if slotCallCount < verneMinWeaverCalls {
		t.Fatalf("вызовов слота = %d, want ≥ %d: метрики слотов не на чем считать", slotCallCount, verneMinWeaverCalls)
	}
	if refusalCount < 1 {
		t.Fatal("отказов слота 0: подставной слот не отказал ни разу")
	}
	if slotRefusalShare > verneMaxSlotRefusalShare {
		t.Fatalf("доля отказов слота = %.2f, want ≤ %.2f", slotRefusalShare, verneMaxSlotRefusalShare)
	}
	if degradedTurns < 1 {
		t.Fatalf("деградаций хода 0 при отказах слота %d: отказ не доставлен запаской", refusalCount)
	}
	if tonalityShare < verneMinTonalityShare {
		t.Fatalf("попадания тональности = %.2f, want ≥ %.2f", tonalityShare, verneMinTonalityShare)
	}
	if sarcasmHits < verneMinSarcasmHits {
		t.Fatalf("попадания сарказма = %d, want ≥ %d", sarcasmHits, verneMinSarcasmHits)
	}
	if eroticaHits < verneMinEroticaHits {
		t.Fatalf("попадания эротики = %d, want ≥ %d", eroticaHits, verneMinEroticaHits)
	}
	if memoryShare < verneMinMemoryShare {
		t.Fatalf("связность по памяти NPC = %.2f, want ≥ %.2f", memoryShare, verneMinMemoryShare)
	}
	if memoryReinforce < verneMinReinforce {
		t.Fatalf("повторных встреч в памяти = %d, want ≥ %d", memoryReinforce, verneMinReinforce)
	}

	// Цензор живого хода (T-37-02): ответ слота с запретной леммой профиля 16+
	// не доставляется игроку — брак уводит живой ход на путь fallback.
	// Удача мира (T-37-11, D-194): сдвиг часов даёт прогон отсутствия на
	// следующем ходе — срабатывает точка дожития NPC (журнал пополнен luck_roll).
	var clockResp struct {
		Status string `json:"status"`
	}
	c.postJSON(t, "/api/e2e/clock", map[string]int64{"advance_seconds": 60}, &clockResp)
	forceForbidden.Store(true)
	c.postTurn(t, slug, verneBook[0])
	after := verneTurnsFromDB(t, wdb)
	last := after[len(after)-1]
	if strings.Contains(strings.ToLower(last.ReplyText), "дебил") {
		t.Fatalf("цензор пропустил запретную лемму в ответ игроку: %q", last.ReplyText)
	}
	if last.Path != "fallback" {
		t.Fatalf("путь цензора = %q, want fallback (цензор не сработал на ответе хода)", last.Path)
	}
	if last.Degraded != 1 {
		t.Fatalf("деградация цензора = %d, want 1", last.Degraded)
	}

	// Удача мира (T-37-11, D-194): три точки входа сработали, журнал пополнен
	// событиями luck_roll.
	luckPoints := verneLuckPoints(t, wdb)
	for _, want := range []string{
		workshop.LuckPointEncounter,
		workshop.LuckPointSecret,
		workshop.LuckPointSurvival,
	} {
		if luckPoints[want] == 0 {
			t.Fatalf("точка удачи %q не сработала: %v", want, luckPoints)
		}
	}

	// D-205: карта игрока наполняется известными местами по ходам — место героя
	// записано в player_map, а не осталось «неизвестным».
	var knownPlaces int
	if err := wdb.QueryRow(`SELECT COUNT(*) FROM player_map`).Scan(&knownPlaces); err != nil {
		t.Fatalf("COUNT(player_map): %v", err)
	}
	if knownPlaces == 0 {
		t.Fatal("player_map пуст: карта игрока не наполняется известными местами (D-205)")
	}

	// D-204: движение героя к другому известному месту пишет коридор в corridors.
	forge, err := db.OpenWriterAs(worldDB, db.DBWorld, db.WriterForge, nil)
	if err != nil {
		t.Fatalf("открыть базу мира для места: %v", err)
	}
	if _, err := forge.Exec("places",
		`INSERT INTO places (name, kind, x, y) VALUES ('Соседний город', 'city', 0, 0.5)`); err != nil {
		_ = forge.Close()
		t.Fatalf("INSERT places: %v", err)
	}
	_ = forge.Close()
	c.postTurn(t, slug, verneBook[0])
	var corridors int
	if err := wdb.QueryRow(`SELECT COUNT(*) FROM corridors`).Scan(&corridors); err != nil {
		t.Fatalf("COUNT(corridors): %v", err)
	}
	if corridors == 0 {
		t.Fatal("коридоров в базе 0: движение героя не записало коридор (D-204)")
	}

	// Порт-гейт (T-37-16/D-211): чужой слушатель на белом порте — отказ старта
	// кодом 3 с событием portgate.deny, а не падение Listen с кодом 1.
	verneForeignListenerDenied(t, bin, srv.URL)

	// Заявка книги (T-37-13): предложение просматривается, утверждается и
	// правится; полоса дайджеста показывает зазор «заявка ↔ книга».
	verneSeedPublishedChapter(t, worldDB)
	verneClaimFlow(t, c, worldDB, slug)
}

// Фикстуры заявки книги (T-37-13): предложение модели, правленый текст и
// дайджест опубликованной главы, по векторам которой считается зазор.
const (
	verneProposalText  = "Герой ищет дорогу домой. Путь его лежит через кольцо гор."
	verneEditedClaim   = "Герой возвращается домой. Дорога ведёт через лес."
	verneChapterText   = "Текст первой главы."
	verneChapterDigest = "Первое предложение. Второе предложение. Третье предложение. Четвёртое предложение. Пятое предложение."
)

// verneClaimView — заявка книги в JSON маршрутов /api/book/claim*.
type verneClaimView struct {
	ID     int64  `json:"id"`
	Text   string `json:"text"`
	Status string `json:"status"`
}

// verneClaimResponse — ответ GET /api/book/claim и POST /api/book/claim/approve.
type verneClaimResponse struct {
	World      string          `json:"world"`
	Claim      *verneClaimView `json:"claim"`
	Proposal   *verneClaimView `json:"proposal"`
	ClaimDrift *float64        `json:"claim_drift"`
}

// verneDigestResponse — полоса дайджеста окна книги.
type verneDigestResponse struct {
	DigestState string   `json:"digest_state"`
	Digest      string   `json:"digest"`
	ClaimDrift  *float64 `json:"claim_drift"`
}

// verneSeedPublishedChapter сеет опубликованную главу с вектором смысла:
// без векторов глав зазор «заявка ↔ книга» не вычислим.
func verneSeedPublishedChapter(t *testing.T, worldDB string) {
	t.Helper()
	h, err := db.OpenWriterAs(worldDB, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("открыть базу мира для главы: %v", err)
	}
	defer h.Close()
	res, err := h.Exec("book_chapters",
		`INSERT INTO book_chapters (day, title, status, kind, digest) VALUES (99, 'Глава 1', 'published', 'chapter', ?)`,
		verneChapterDigest)
	if err != nil {
		t.Fatalf("INSERT book_chapters: %v", err)
	}
	chapterID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId главы: %v", err)
	}
	if _, err := h.Exec("book_text",
		`INSERT INTO book_text (chapter_id, version, text, edited_by, published) VALUES (?, 1, ?, 'player', 1)`,
		chapterID, verneChapterText); err != nil {
		t.Fatalf("INSERT book_text: %v", err)
	}
	vec := make([]byte, 1024*4)
	binary.LittleEndian.PutUint32(vec[:4], math.Float32bits(1))
	if _, err := h.Exec("vectors",
		`INSERT INTO vectors (owner_table, owner_id, model, dim, lang, source_text, vec, created_at)
		 VALUES ('book_chapters', ?, 'bge-m3', 1024, 'ru', ?, ?, '2026-01-01T00:00:00Z')`,
		chapterID, verneChapterText, vec); err != nil {
		t.Fatalf("INSERT vectors главы: %v", err)
	}
}

// verneSeedClaimProposal сеет предложение заявки с вектором смысла так, как
// его пишет ночная постановка ProposeClaim, и возвращает её id.
func verneSeedClaimProposal(t *testing.T, worldDB, text string) int64 {
	t.Helper()
	h, err := db.OpenWriterAs(worldDB, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("открыть базу мира для заявки: %v", err)
	}
	defer h.Close()
	res, err := h.Exec("book_claim",
		`INSERT INTO book_claim (text, vector_id, status, created_at) VALUES (?, 0, 'proposed', '2026-01-01T00:00:00Z')`,
		text)
	if err != nil {
		t.Fatalf("INSERT book_claim: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId заявки: %v", err)
	}
	vec := make([]byte, 1024*4)
	binary.LittleEndian.PutUint32(vec[4:8], math.Float32bits(1))
	vres, err := h.Exec("vectors",
		`INSERT INTO vectors (owner_table, owner_id, model, dim, lang, source_text, vec, created_at)
		 VALUES ('book_claim', ?, 'bge-m3', 1024, 'ru', ?, ?, '2026-01-01T00:00:00Z')`,
		id, text, vec)
	if err != nil {
		t.Fatalf("INSERT vectors заявки: %v", err)
	}
	vectorID, err := vres.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId вектора заявки: %v", err)
	}
	if _, err := h.Exec("book_claim", `UPDATE book_claim SET vector_id = ? WHERE id = ?`, vectorID, id); err != nil {
		t.Fatalf("UPDATE vector_id заявки: %v", err)
	}
	return id
}

// verneClaimFlow проверяет e2e-вход заявки: просмотр предложения, утверждение,
// правку текста и зазор в полосе дайджеста.
func verneClaimFlow(t *testing.T, c *verneCore, worldDB, slug string) {
	t.Helper()
	propID := verneSeedClaimProposal(t, worldDB, verneProposalText)

	var view verneClaimResponse
	c.getJSON(t, "/api/book/claim?world="+slug, &view)
	if view.Proposal == nil || view.Proposal.ID != propID || view.Proposal.Text != verneProposalText {
		t.Fatalf("предложение заявки = %+v, want id %d", view.Proposal, propID)
	}
	if view.Claim != nil {
		t.Fatalf("действующая заявка до утверждения = %+v, want nil", view.Claim)
	}

	var approved verneClaimResponse
	c.postJSON(t, "/api/book/claim/approve", map[string]any{
		"world":    slug,
		"claim_id": propID,
	}, &approved)
	if approved.Claim == nil || approved.Claim.ID != propID || approved.Claim.Text != verneProposalText || approved.Claim.Status != "approved" {
		t.Fatalf("утверждение заявки = %+v, want id %d approved", approved.Claim, propID)
	}
	if approved.Proposal != nil {
		t.Fatalf("предложение после утверждения = %+v, want nil", approved.Proposal)
	}
	if approved.ClaimDrift == nil || *approved.ClaimDrift < 0 {
		t.Fatalf("зазор после утверждения = %v, want >= 0", approved.ClaimDrift)
	}

	var edited verneClaimResponse
	c.postJSON(t, "/api/book/claim/approve", map[string]any{
		"world":    slug,
		"claim_id": propID,
		"text":     verneEditedClaim,
	}, &edited)
	if edited.Claim == nil || edited.Claim.Text != verneEditedClaim || edited.Claim.Status != "approved" {
		t.Fatalf("правка заявки = %+v, want approved %q", edited.Claim, verneEditedClaim)
	}
	if edited.Claim.ID == propID {
		t.Fatalf("правка заявки переписала строку %d, want новую утверждённую заявку", propID)
	}

	var afterEdit verneClaimResponse
	c.getJSON(t, "/api/book/claim?world="+slug, &afterEdit)
	if afterEdit.Claim == nil || afterEdit.Claim.Text != verneEditedClaim {
		t.Fatalf("действующая заявка после правки = %+v, want %q", afterEdit.Claim, verneEditedClaim)
	}
	if afterEdit.Proposal != nil {
		t.Fatalf("предложение после правки = %+v, want nil", afterEdit.Proposal)
	}

	var digest verneDigestResponse
	c.getJSON(t, "/api/book/digest?world="+slug, &digest)
	if digest.DigestState != "digest" || digest.Digest != verneChapterDigest {
		t.Fatalf("дайджест = (%q, %q), want (digest, %q)", digest.DigestState, digest.Digest, verneChapterDigest)
	}
	if digest.ClaimDrift == nil || *digest.ClaimDrift < 0 {
		t.Fatalf("зазор в дайджесте = %v, want >= 0", digest.ClaimDrift)
	}
}

// getJSON читает JSON-ответ ядра по GET.
func (c *verneCore) getJSON(t *testing.T, path string, out any) {
	t.Helper()
	resp, err := c.client.Get(c.url + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %d", path, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		t.Fatalf("GET %s: разбор JSON: %v", path, err)
	}
}

// postJSON отправляет JSON-тело POST и читает JSON-ответ ядра.
func (c *verneCore) postJSON(t *testing.T, path string, payload, out any) {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("POST %s: тело: %v", path, err)
	}
	resp, err := c.client.Post(c.url+path, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST %s: status %d", path, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		t.Fatalf("POST %s: разбор JSON: %v", path, err)
	}
}

// verneEngineRoot — корень движка: тест исполняется в каталоге engine/e2e.
func verneEngineRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("корень движка: %v", err)
	}
	return root
}

// verneBuild собирает ./cmd/tns65 с тегом e2e — только такая сборка принимает
// хуки --fake-clock/--fake-embed/--fake-slot.
func verneBuild(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "tns65")
	cmd := exec.Command("go", "build", "-tags", "e2e", "-o", out, "./cmd/tns65")
	cmd.Dir = verneEngineRoot(t)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if buf, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build -tags e2e: %v\n%s", err, buf)
	}
	return out
}

// verneWorldDir готовит рабочий каталог прогона: базы, газетир, пакет и конфиг
// видны по прежним путям (конфиг — копия, в него пишется порт прогона), world_db/
// рождается во временном каталоге.
func verneWorldDir(t *testing.T) string {
	t.Helper()
	root := verneEngineRoot(t)
	dir := t.TempDir()
	for _, name := range []string{"base", "seed", "packs"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Fatalf("%s отсутствует в %s: %v", name, root, err)
		}
		if err := os.Symlink(filepath.Join(root, name), filepath.Join(dir, name)); err != nil {
			t.Fatalf("symlink %s: %v", name, err)
		}
	}
	// config.yaml копируется, а не связывается: harness прописывает в секцию web
	// свободный порт прогона (T-21-02), правка симлинка изменила бы конфиг движка.
	raw, err := os.ReadFile(filepath.Join(root, "config.yaml"))
	if err != nil {
		t.Fatalf("config.yaml в %s: %v", root, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), raw, 0o644); err != nil {
		t.Fatalf("config.yaml прогона: %v", err)
	}
	return dir
}

// verneRun запускает бинарник в каталоге dir и возвращает stdout, stderr и код.
func verneRun(t *testing.T, dir, bin string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run %v: %v", append([]string{bin}, args...), err)
		}
		code = ee.ExitCode()
	}
	return stdout.String(), stderr.String(), code
}

// verneBirth рождает мир по анкете из 14 полей с фейковыми эмбеддером и слотом.
func verneBirth(t *testing.T, dir, bin, slug string) {
	t.Helper()
	ancketa := map[string]any{
		"slug":         slug,
		"title":        "Тёмный мир",
		"description":  "Мир, где свет угас навсегда.",
		"synopsis":     "Герой приходит в мир без света. Он ищет источник тьмы. Финал решает всё.",
		"prologue":     "Всё началось с тишины.",
		"lang":         "ru",
		"travel_mode":  "вымышленная",
		"genres":       []string{"фэнтези", "хоррор"},
		"world_rules":  []string{"магия: редкая и опасная"},
		"social_order": "феодализм",
		"economy_mods": []string{"бартер"},
		"magic":        "редкая",
		"hero_birth":   "простолюдин",
		"censorship":   "16+",
	}
	raw, err := json.MarshalIndent(ancketa, "", "  ")
	if err != nil {
		t.Fatalf("анкета: %v", err)
	}
	path := filepath.Join(t.TempDir(), slug+".json")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatalf("анкета: %v", err)
	}
	stdout, stderr, code := verneRun(t, dir, bin, "world", "birth", "--ancketa", path, "--fake-embed", "--fake-slot")
	if code != 0 {
		t.Fatalf("world birth exit=%d, want 0\nstdout=%s\nstderr=%s", code, stdout, stderr)
	}
}

// verneCore — запущенный процесс ядра.
type verneCore struct {
	cmd     *exec.Cmd
	log     *os.File
	url     string
	client  *http.Client
	exited  chan struct{} // закрыт после cmd.Wait: процесс ядра завершился
	waitErr error         // итог cmd.Wait; читается после закрытия exited
	logPath string
}

// verneStartCore поднимает ядро в dir с фейковыми часами и адресом подставного
// слота и ждёт /api/health. Порт — свободный порт прогона (T-21-02): фиксированный
// 8720 занимал чужой процесс, и harness принимал его ответы за ядро прогона.
func verneStartCore(t *testing.T, dir, bin, slotURL string) *verneCore {
	t.Helper()
	var lastErr error
	for attempt := 1; attempt <= vernePortAttempts; attempt++ {
		port := verneFreePort(t)
		verneSetWebPort(t, dir, port)
		c, err := verneLaunchCore(t, dir, bin, slotURL, port)
		if err == nil {
			t.Cleanup(c.stop)
			return c
		}
		lastErr = err
		t.Logf("verne: старт ядра на порту %d (%d/%d): %v", port, attempt, vernePortAttempts, err)
	}
	t.Fatalf("ядро не поднялось ни на одном свободном порту за %d попыток: %v", vernePortAttempts, lastErr)
	return nil
}

// verneLaunchCore запускает ядро на порту port и ждёт /api/health. Выход процесса
// до готовности — ошибка с журналом ядра: порт перехвачен или конфиг не прочитан.
func verneLaunchCore(t *testing.T, dir, bin, slotURL string, port int) (*verneCore, error) {
	t.Helper()
	logPath := filepath.Join(t.TempDir(), "core.log")
	logFile, err := os.Create(logPath)
	if err != nil {
		return nil, fmt.Errorf("лог ядра: %w", err)
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	cmd := exec.Command(bin, "--fake-clock", "--fake-embed", "--fake-slot", slotURL)
	cmd.Dir = dir
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return nil, fmt.Errorf("start core: %w", err)
	}
	c := &verneCore{
		cmd:     cmd,
		log:     logFile,
		url:     "http://" + addr,
		client:  netgate.Local(addr),
		exited:  make(chan struct{}),
		logPath: logPath,
	}
	go func() {
		c.waitErr = c.cmd.Wait()
		close(c.exited)
	}()
	deadline := time.Now().Add(30 * time.Second)
	for {
		select {
		case <-c.exited:
			c.closeLog()
			return nil, fmt.Errorf("ядро на %s завершилось (код %v) до готовности\n%s", addr, c.waitErr, verneLogTail(logPath))
		default:
		}
		resp, err := c.client.Get(c.url + "/api/health")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				// Чужой процесс на этом порту отвечает сразу: свой обязан быть жив
				// и после короткой выдержки — иначе старт повторяется на новом порту.
				time.Sleep(100 * time.Millisecond)
				select {
				case <-c.exited:
					c.closeLog()
					return nil, fmt.Errorf("ядро на %s завершилось после /api/health: порт занят чужим процессом", addr)
				default:
				}
				return c, nil
			}
		}
		if time.Now().After(deadline) {
			_ = c.cmd.Process.Kill()
			<-c.exited
			c.closeLog()
			return nil, fmt.Errorf("ядро не поднялось на %s\n%s", addr, verneLogTail(logPath))
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// verneForeignListenerDenied — T-37-16/D-211: чужой слушатель на порту белого
// списка — отказ старта кодом 3 и событие portgate.deny. Слушатель открыт в
// процессе теста: для ядра-потомка он чужой (не ядро и не его потомок).
func verneForeignListenerDenied(t *testing.T, bin, slotURL string) {
	t.Helper()
	dir := t.TempDir()
	raw, err := os.ReadFile(filepath.Join(verneEngineRoot(t), "config.yaml"))
	if err != nil {
		t.Fatalf("config.yaml: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), raw, 0o644); err != nil {
		t.Fatalf("config.yaml прогона: %v", err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("чужой слушатель: %v", err)
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	verneSetWebPort(t, dir, port)

	_, stderr, code := verneRun(t, dir, bin, "--fake-clock", "--fake-embed", "--fake-slot", slotURL)
	if code != 3 {
		t.Fatalf("старт с чужим слушателем на порту %d: код %d, want 3 (ExitDeny)\nstderr=%s", port, code, stderr)
	}
	jpath := filepath.Join(dir, "state", "journal", "engine.log")
	jraw, err := os.ReadFile(jpath)
	if err != nil {
		t.Fatalf("журнал ядра %s: %v", jpath, err)
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	if !strings.Contains(string(jraw), "portgate.deny") || !strings.Contains(string(jraw), addr) {
		t.Fatalf("в журнале нет portgate.deny для чужого слушателя %s:\n%s", addr, jraw)
	}
}

// verneFreePort берёт свободный порт loopback: пробный слушатель на :0 сразу
// закрывается, ядро биндится на занятый им порт.
func verneFreePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("свободный порт ядра: %v", err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	if err := l.Close(); err != nil {
		t.Fatalf("закрыть пробный слушатель: %v", err)
	}
	return port
}

// verneSetWebPort прописывает порт в секцию web копии config.yaml рабочего
// каталога и добавляет его в ports.whitelist: ядро читает конфиг из своего cwd,
// а порт-гейт после старта сверяет слушателей с белым списком (D-135) — порт
// свободный, но без записи в списке ядро гасит свой же веб-сервер.
func verneSetWebPort(t *testing.T, dir string, port int) {
	t.Helper()
	path := filepath.Join(dir, "config.yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("config.yaml прогона: %v", err)
	}
	lines := strings.Split(string(raw), "\n")
	inWeb, done := false, false
	inPorts, listed := false, false
	out := make([]string, 0, len(lines)+1)
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			out = append(out, line)
			continue
		}
		if line == trimmed {
			inWeb = trimmed == "web:"
			inPorts = trimmed == "ports:"
			out = append(out, line)
			continue
		}
		if inWeb && strings.HasPrefix(trimmed, "port:") {
			out = append(out, "  port: "+strconv.Itoa(port))
			done = true
			continue
		}
		if inPorts && !listed && trimmed == "whitelist:" {
			out = append(out, line, "    - 127.0.0.1:"+strconv.Itoa(port))
			listed = true
			continue
		}
		out = append(out, line)
	}
	if !done {
		t.Fatalf("config.yaml: секция web без поля port")
	}
	if !listed {
		t.Fatalf("config.yaml: секция ports без whitelist")
	}
	if err := os.WriteFile(path, []byte(strings.Join(out, "\n")), 0o644); err != nil {
		t.Fatalf("config.yaml прогона: %v", err)
	}
}

// verneLogTail возвращает хвост журнала ядра для сообщения об отказе старта.
func verneLogTail(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	const limit = 4000
	if len(raw) > limit {
		raw = raw[len(raw)-limit:]
	}
	return strings.TrimSpace(string(raw))
}

// postTurn подаёт реплику игрока в ядро.
func (c *verneCore) postTurn(t *testing.T, world, text string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"world": world, "text": text})
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.client.Post(c.url+"/api/turn", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("post turn: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("post turn status %d", resp.StatusCode)
	}
}

// stop гасит ядро по SIGTERM и ждёт завершения процесса.
func (c *verneCore) stop() {
	if c.cmd == nil || c.cmd.Process == nil {
		return
	}
	_ = c.cmd.Process.Signal(syscall.SIGTERM)
	<-c.exited
	c.closeLog()
}

// closeLog закрывает журнал ядра ровно один раз.
func (c *verneCore) closeLog() {
	if c.log != nil {
		_ = c.log.Close()
		c.log = nil
	}
}

// verneOpenDB открывает оперативную базу мира на чтение.
func verneOpenDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	conn, err := db.OpenReader(path)
	if err != nil {
		t.Fatalf("открыть базу мира %s: %v", path, err)
	}
	return conn
}

// verneNameFaces даёт лицам мира имена: пустое имя труппа в реплике не узнаёт,
// и память реакций остаётся пустой.
func verneNameFaces(t *testing.T, worldDB string, names ...string) {
	t.Helper()
	h, err := db.OpenWriterAs(worldDB, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("открыть базу мира для имён: %v", err)
	}
	defer h.Close()
	for i, name := range names {
		var id int64
		if err := h.QueryRow(`SELECT id FROM characters ORDER BY id LIMIT 1 OFFSET ?`, i).Scan(&id); err != nil {
			t.Fatalf("лицо %d: %v", i, err)
		}
		if _, err := h.Exec("characters", `UPDATE characters SET name = ? WHERE id = ?`, name, id); err != nil {
			t.Fatalf("имя %q: %v", name, err)
		}
	}
}

// verneHeroMood — настроение героя из character_state: предпуть пишет его строкой
// героя (character_id = 0) на каждом ходе; пусто — реплика нейтральна.
func verneHeroMood(t *testing.T, wdb *sql.DB) string {
	t.Helper()
	var mood sql.NullString
	err := wdb.QueryRow(`SELECT mood FROM character_state WHERE character_id = 0`).Scan(&mood)
	if err == sql.ErrNoRows {
		return ""
	}
	if err != nil {
		t.Fatalf("настроение героя: %v", err)
	}
	return mood.String
}

// verneTurnsFromDB возвращает строки ходов прогона в хронологическом порядке.
func verneTurnsFromDB(t *testing.T, wdb *sql.DB) []verneTurnRow {
	t.Helper()
	rows, err := wdb.Query(`SELECT player_text, reply_text, path, degraded FROM turns ORDER BY id`)
	if err != nil {
		t.Fatalf("ходы прогона: %v", err)
	}
	defer rows.Close()
	var out []verneTurnRow
	for rows.Next() {
		var tr verneTurnRow
		if err := rows.Scan(&tr.PlayerText, &tr.ReplyText, &tr.Path, &tr.Degraded); err != nil {
			t.Fatalf("строка хода: %v", err)
		}
		out = append(out, tr)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("ходы прогона: %v", err)
	}
	return out
}

// verneMemory — память реакций по лицам: сколько встреч помнит каждое лицо.
func verneMemory(t *testing.T, wdb *sql.DB) map[int64]int {
	t.Helper()
	rows, err := wdb.Query(`SELECT character_id, COUNT(*) FROM memory_topics GROUP BY character_id`)
	if err != nil {
		t.Fatalf("память NPC: %v", err)
	}
	defer rows.Close()
	out := map[int64]int{}
	for rows.Next() {
		var id int64
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			t.Fatalf("строка памяти: %v", err)
		}
		out[id] = n
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("память NPC: %v", err)
	}
	return out
}

// verneLuckPoints — сработавшие точки входа удачи (T-37-11, D-194) из событий
// luck_roll: имя точки → число бросков. Заодно проверяет продолжаемый поток ГСЧ:
// последовательные r различны, снапшот вырос на число бросков, ReplayRolls
// воспроизводит весь журнал от сохранённого семени.
func verneLuckPoints(t *testing.T, wdb *sql.DB) map[string]int {
	t.Helper()
	rows, err := wdb.Query(`SELECT payload_json FROM events WHERE kind = 'luck_roll' ORDER BY id`)
	if err != nil {
		t.Fatalf("броски удачи: %v", err)
	}
	defer rows.Close()
	out := map[string]int{}
	var events []workshop.RollEvent
	rs := map[float64]bool{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			t.Fatalf("строка luck_roll: %v", err)
		}
		var ev workshop.RollEvent
		if err := json.Unmarshal([]byte(raw), &ev); err != nil {
			t.Fatalf("payload luck_roll: %v", err)
		}
		out[ev.Point]++
		events = append(events, ev)
		rs[ev.R] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("броски удачи: %v", err)
	}
	if len(events) == 0 {
		t.Fatal("cобытий luck_roll нет")
	}
	if len(rs) != len(events) {
		t.Fatalf("поток ГСЧ заморожен: событий %d, различных r %d", len(events), len(rs))
	}

	var rawSnap string
	if err := wdb.QueryRow(`SELECT value FROM world_meta WHERE "key" = 'prng'`).Scan(&rawSnap); err != nil {
		t.Fatalf("снапшот ГСЧ мира: %v", err)
	}
	var snap workshop.Checkpoint
	if err := json.Unmarshal([]byte(rawSnap), &snap); err != nil {
		t.Fatalf("снапшот ГСЧ мира: %v", err)
	}
	if snap.Draws != uint64(len(events)) {
		t.Fatalf("снапшот ГСЧ Draws=%d, событий luck_roll=%d", snap.Draws, len(events))
	}
	if matched := workshop.ReplayRolls(workshop.Checkpoint{Seed: snap.Seed}, events); matched != len(events) {
		t.Fatalf("ReplayRolls совпало %d бросков из %d", matched, len(events))
	}
	return out
}

// verneMentionTurns считает абзацы книжки, где названо хотя бы одно лицо: по
// одному упоминанию на ход пишется одна запись памяти.
func verneMentionTurns(names ...string) int {
	n := 0
	for _, paragraph := range verneBook {
		lower := strings.ToLower(paragraph)
		for _, name := range names {
			if strings.Contains(lower, strings.ToLower(name)) {
				n++
				break
			}
		}
	}
	return n
}

// verneDetectorHits считает попадания словарных детекторов пакета по репликам
// книжки: сарказм и эротика (тональность читается из ходов, см. verneHeroMood).
func verneDetectorHits(lex *turn.Lexicon) (sarcasm, erotica int) {
	for _, paragraph := range verneBook {
		if lex.DetectSarcasm(paragraph).Sarcastic {
			sarcasm++
		}
		if lex.DetectFlirt(paragraph).Erotica {
			erotica++
		}
	}
	return sarcasm, erotica
}

// verneWriteReport пишет отчёт прогона в engine/e2e/reports/verne.json.
func verneWriteReport(t *testing.T, fields map[string]any) {
	t.Helper()
	dir := filepath.Join(verneEngineRoot(t), "e2e", "reports")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir reports: %v", err)
	}
	raw, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		t.Fatalf("отчёт: %v", err)
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(filepath.Join(dir, "verne.json"), raw, 0o644); err != nil {
		t.Fatalf("отчёт: %v", err)
	}
}
