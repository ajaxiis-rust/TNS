package models

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"tns65/internal/configyaml"
	"tns65/internal/journal"
	"tns65/internal/netgate"
)

// Provider — имя провайдера генерации из заводского реестра (T-02-11, шаг 3).
type Provider string

const (
	ProviderLocal       Provider = "local"
	ProviderGeminiFlash Provider = "gemini-flash"
	ProviderGeminiPro   Provider = "gemini-pro"
)

// DefaultProvider — пресет по умолчанию: локальная запаска local.
const DefaultProvider = ProviderLocal

// PathFallback — путь, которым помечается ход при отказе провайдера (шаг 4).
const PathFallback = "fallback"

// ErrProviderRefused — отказ провайдера (не сеть): статус не 2xx.
var ErrProviderRefused = errors.New("models: отказ провайдера")

// ErrProviderOutOfCredit — у провайдера кончились средства (402 Payment
// Required): ключ верный, но запросы не оплачены. Состояние не меняется до
// пополнения, поэтому повтор и откат на другого провайдера маршрут делает без
// этого провайдера до перезапуска.
var ErrProviderOutOfCredit = errors.New("provider out of credit")

// ErrNetwork — отказ сети: соединение не установлено.
var ErrNetwork = errors.New("models: отказ сети")

// ProviderPresets — заводской реестр пресетов (шаг 3): local, gemini-flash,
// gemini-pro. Сброс всегда возвращает local (ResetProvider).
func ProviderPresets() []Provider {
	return []Provider{ProviderLocal, ProviderGeminiFlash, ProviderGeminiPro}
}

// ResetProvider — сброс пресета: возвращает локальный пресет (шаг 3).
func ResetProvider() Provider { return ProviderLocal }

// ProviderByName приводит имя к пресету: пустое — local, остальные имена
// сохраняются как есть (реестр провайдеров — внешний providers.toml, поэтому
// список имён в коде не фиксируется).
func ProviderByName(name string) Provider {
	name = strings.TrimSpace(name)
	if name == "" {
		return ProviderLocal
	}
	return Provider(name)
}

// DefaultGeminiModel — имя модели Gemini по умолчанию (B-4: flash по умолчанию).
// Заводское значение перекрывается providers.toml ([defaults]), а выбор
// владельца — settings.toml; эта константа — запасной путь, когда файлов нет.
const DefaultGeminiModel = "gemini-3.8-flash"

// DefaultGeminiProModel — модель пресета pro; см. DefaultGeminiModel.
const DefaultGeminiProModel = "gemini-3.1-pro-preview"

// ModelFor возвращает запасное имя модели Gemini для пресета (B-4: flash по
// умолчанию, pro опцией). Рабочие значения живут в providers.toml ([defaults]),
// пользовательский выбор — в settings.toml под ключом ModelSettingsKey.
func ModelFor(p Provider) string {
	if p == ProviderGeminiPro {
		return DefaultGeminiProModel
	}
	return DefaultGeminiModel
}

// ModelSettingsKey — ключ settings.toml с выбранной моделью провайдера.
func ModelSettingsKey(p Provider) string {
	return string(p) + "_model"
}

// SlotsConfig — настройки слотов генерации из config.yaml (секция slots).
type SlotsConfig struct {
	Default    Provider // slots.default: выбранный пресет.
	GeminiHost string   // slots.gemini_host: внешний хост в белом списке netgate.
}

// DefaultSlotsConfig возвращает значения, совпадающие с engine/config.yaml.
func DefaultSlotsConfig() SlotsConfig {
	return SlotsConfig{Default: ProviderLocal, GeminiHost: "generativelanguage.googleapis.com"}
}

// LoadSlotsConfig читает секцию slots из файла конфигурации: скалярные поля
// default и gemini_host.
func LoadSlotsConfig(path string) (SlotsConfig, error) {
	sec, err := configyaml.Load(path, "slots")
	if err != nil {
		return SlotsConfig{}, err
	}

	cfg := DefaultSlotsConfig()
	if v, ok := sec.Fields["default"]; ok {
		cfg.Default = ProviderByName(v)
	}
	if v, ok := sec.Fields["gemini_host"]; ok {
		cfg.GeminiHost = v
	}
	return cfg, nil
}

// Chat — контракт провайдера генерации (шаг 1): чат со стримингом чанков и
// отменой по контексту. Реализации: ProviderClient (внешний провайдер), Weaver
// (локальная запаска :5001); тесты подменяют фейком.
type Chat interface {
	Stream(ctx context.Context, prompt string) (<-chan string, error)
}

// Usage — счётчики вызовов, токенов и денег слота (шаг 4). В базы не пишутся:
// счётчики уходят в engine/state/usage.jsonl (мониторинг и счётчики T-08-13).
type Usage struct {
	Calls  int64 `json:"calls"`
	Tokens int64 `json:"tokens"`
	Cost   int64 `json:"cost_millis"` // стоимость в миллях (долей цента).
}

// AddCall увеличивает счётчик вызовов.
func (u *Usage) AddCall(n int64) { u.Calls += n }

// AddTokens увеличивает счётчик токенов.
func (u *Usage) AddTokens(n int64) { u.Tokens += n }

// AddCost увеличивает счётчик денег (милли).
func (u *Usage) AddCost(n int64) { u.Cost += n }

// ProviderClient — клиент внешнего провайдера генерации. Весь трафик идёт только
// через сетевой гейт (netgate.Client): адрес провайдера в белом списке, иных
// адресов нет (F-05). Ключ провайдера вводится в UI (T-08-09) и хранится в
// settings.toml вне world_db/; живой контур settings.toml не читает (F-03.4) —
// ключ передаётся сюда владельцем настроек.
type ProviderClient struct {
	http  *http.Client
	url   string
	model string
	key   string
	name  string // имя провайдера для журнала вызовов (ProviderSlot).

	mu    sync.Mutex
	limit string // остаток лимита запросов из заголовков последнего ответа.
}

// NewProviderClient создаёт клиент внешнего провайдера. baseURL — https-адрес
// провайдера (host в белом списке netgate); model — имя модели Gemini; пусто —
// DefaultGeminiModel; apiKey — ключ из settings.toml.
func NewProviderClient(baseURL, model, apiKey string) (*ProviderClient, error) {
	return NewProviderClientTimeout(baseURL, model, apiKey, 0)
}

// NewProviderClientTimeout — клиент Gemini с тайм-аутом всего запроса
// (gen_timeout); ноль — без тайм-аута.
func NewProviderClientTimeout(baseURL, model, apiKey string, timeout time.Duration) (*ProviderClient, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("models: адрес провайдера: %w", err)
	}
	m := strings.TrimSpace(model)
	if m == "" {
		m = DefaultGeminiModel
	}
	return &ProviderClient{
		http:  netgate.ClientTimeout(u.Host, timeout),
		url:   strings.TrimRight(baseURL, "/"),
		model: m,
		key:   apiKey,
	}, nil
}

// SetProvider задаёт имя провайдера для журнала вызовов слота (FIX-4).
func (c *ProviderClient) SetProvider(name string) { c.name = name }

// ProviderName — имя провайдера для журнала вызовов; пусто — не задано.
func (c *ProviderClient) ProviderName() string { return c.name }

// LimitRemaining — остаток лимита запросов из заголовков ответа провайдера;
// пусто, если провайдер лимита не отдал.
func (c *ProviderClient) LimitRemaining() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.limit
}

func (c *ProviderClient) setLimit(v string) {
	c.mu.Lock()
	c.limit = v
	c.mu.Unlock()
}

// limitRemaining читает остаток лимита запросов из заголовков ответа
// провайдера. Пусто — провайдер лимит не отдал (значение не выдумывается).
func limitRemaining(h http.Header) string {
	for _, key := range []string{
		"X-Ratelimit-Remaining-Requests",
		"X-Ratelimit-Remaining",
		"X-Ratelimit-Remaining-Tokens",
	} {
		if v := strings.TrimSpace(h.Get(key)); v != "" {
			return v
		}
	}
	return ""
}

// geminiGenerateRequest — тело запроса Gemini generateContent (стриминг).
type geminiGenerateRequest struct {
	Contents         []geminiContent         `json:"contents"`
	GenerationConfig *geminiGenerationConfig `json:"generationConfig,omitempty"`
}

// geminiGenerationConfig — параметры генерации Gemini; nil-поле не отправляется.
type geminiGenerationConfig struct {
	Temperature     *float64              `json:"temperature,omitempty"`
	MaxOutputTokens *int                  `json:"maxOutputTokens,omitempty"`
	TopP            *float64              `json:"topP,omitempty"`
	TopK            *int                  `json:"topK,omitempty"`
	ThinkingConfig  *geminiThinkingConfig `json:"thinkingConfig,omitempty"`
}

// geminiThinkingConfig — бюджет рассуждений thinking-модели; ноль выключает
// рассуждения, nil — дефолт модели.
type geminiThinkingConfig struct {
	ThinkingBudget *int `json:"thinkingBudget,omitempty"`
}

// geminiConfig переводит параметры генерации в generationConfig; пустые params
// дают nil — поле в тело запроса не попадает.
func geminiConfig(params GenerateParams) *geminiGenerationConfig {
	if params.Temperature == nil && params.MaxTokens == nil && params.TopP == nil &&
		params.TopK == nil && params.Reasoning == nil {
		return nil
	}
	cfg := &geminiGenerationConfig{
		Temperature:     params.Temperature,
		MaxOutputTokens: params.MaxTokens,
		TopP:            params.TopP,
		TopK:            params.TopK,
	}
	if params.Reasoning != nil {
		cfg.ThinkingConfig = &geminiThinkingConfig{ThinkingBudget: params.Reasoning}
	}
	return cfg
}

type geminiContent struct {
	Role  string       `json:"role"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiGenerateResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

// ProviderStatusError — отказ провайдера с HTTP-статусом ответа и сроком
// Retry-After (D-142, D-143): ошибка оборачивает вид отказа, поэтому
// errors.Is(err, ErrProviderRefused) работает как раньше, а маршрут берёт
// статус и окно повтора из полей, а не из текста сообщения.
type ProviderStatusError struct {
	Kind       error         // вид отказа: ErrProviderRefused, ErrProviderKeyRejected, ErrProviderOutOfCredit.
	Op         string        // операция клиента; пусто — генерация (StreamParams).
	Status     int           // HTTP-статус ответа.
	RetryAfter time.Duration // срок из заголовка Retry-After; 0 — заголовка нет.
}

// Error сохраняет прежний текст отказа: `вид: статус` или `вид: операция: статус`.
func (e *ProviderStatusError) Error() string {
	if e.Op != "" {
		return fmt.Sprintf("%s: %s: status %d", e.Kind, e.Op, e.Status)
	}
	return fmt.Sprintf("%s: status %d", e.Kind, e.Status)
}

// Unwrap отдаёт вид отказа: errors.Is и errors.As видят прежние ошибки.
func (e *ProviderStatusError) Unwrap() error { return e.Kind }

// providerStatusError собирает типизированный отказ по ответу провайдера:
// статус и Retry-After читаются из заголовков сразу, пока ответ под рукой.
func providerStatusError(resp *http.Response, kind error) error {
	return &ProviderStatusError{
		Kind:       kind,
		Status:     resp.StatusCode,
		RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After")),
	}
}

// parseRetryAfter разбирает Retry-After: секунды или HTTP-дата. Неразобранное
// значение — 0: остаётся заводское окно карантина.
func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs <= 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	if at, err := http.ParseTime(v); err == nil {
		if d := time.Until(at); d > 0 {
			return d
		}
	}
	return 0
}

// Stream отправляет промпт без параметров генерации (обратная совместимость):
// пустые params — дефолт модели.
func (c *ProviderClient) Stream(ctx context.Context, prompt string) (<-chan string, error) {
	return c.StreamParams(ctx, prompt, GenerateParams{})
}

// StreamParams отправляет промпт и параметры генерации провайдеру и возвращает
// канал чанков текста. Отмена ctx немедленно гасит чтение. Ошибки разделены
// (шаг 1): ErrProviderRefused (статус не 2xx), ErrProviderOutOfCredit (402,
// средства кончились), ErrNetwork (сеть), netgate.ErrDeniedHost (хост вне
// списка).
func (c *ProviderClient) StreamParams(ctx context.Context, prompt string, params GenerateParams) (<-chan string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	body, err := json.Marshal(geminiGenerateRequest{
		Contents:         []geminiContent{{Role: "user", Parts: []geminiPart{{Text: prompt}}}},
		GenerationConfig: geminiConfig(params),
	})
	if err != nil {
		return nil, err
	}
	endpoint := c.url + "/v1beta/models/" + c.model + ":streamGenerateContent"
	if c.key != "" {
		endpoint += "?key=" + url.QueryEscape(c.key)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req) //nolint:bodyclose // тело закрывает горутина-читатель через defer resp.Body.Close().
	if err != nil {
		return nil, classifyDoErr(err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		switch resp.StatusCode {
		case http.StatusPaymentRequired:
			return nil, providerStatusError(resp, ErrProviderOutOfCredit)
		case http.StatusUnauthorized, http.StatusForbidden:
			// Неверный ключ Gemini выводит провайдера из маршрута до перезапуска
			// так же, как у OpenAI-совместимого входа (D-130).
			return nil, providerStatusError(resp, ErrProviderKeyRejected)
		}
		return nil, providerStatusError(resp, ErrProviderRefused)
	}
	c.setLimit(limitRemaining(resp.Header))
	ch := make(chan string)
	go func() {
		defer close(ch)
		defer resp.Body.Close()
		br := bufio.NewReader(resp.Body)
		jsonStream := geminiStreamIsJSON(br)
		src := &geminiDataReader{r: br}
		if jsonStream {
			emitGeminiJSON(ctx, src, ch)
			return
		}
		emitRawLines(ctx, src, ch)
	}()
	return ch, nil
}

// classifyDoErr разделяет ошибку соединения и отказ сети (шаг 1): хост вне
// белого списка возвращается как есть (netgate.ErrDeniedHost), остальное —
// ErrNetwork.
func classifyDoErr(err error) error {
	if errors.Is(err, netgate.ErrDeniedHost) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrNetwork, err)
}

// geminiDataReader убирает SSE-префикс "data:" в начале строк потока: декодер
// видит чистый JSON.
type geminiDataReader struct {
	r       *bufio.Reader
	pending []byte
	err     error
}

func (g *geminiDataReader) Read(p []byte) (int, error) {
	for len(g.pending) == 0 {
		if g.err != nil {
			return 0, g.err
		}
		line, err := g.r.ReadBytes('\n')
		g.err = err
		if t := bytes.TrimLeft(line, " \t"); bytes.HasPrefix(t, []byte("data:")) {
			line = t[len("data:"):]
		}
		g.pending = line
	}
	n := copy(p, g.pending)
	g.pending = g.pending[n:]
	return n, nil
}

// geminiStreamIsJSON определяет формат потока по первому значимому байту:
// streamGenerateContent отдаёт JSON, подставной провайдер в тестах — текст.
// Поток с префиксом "data:" тоже считается JSON.
func geminiStreamIsJSON(br *bufio.Reader) bool {
	for {
		b, err := br.Peek(1)
		if err != nil {
			return false
		}
		switch b[0] {
		case ' ', '\t', '\r', '\n':
			_, _ = br.Discard(1)
		case 'd':
			if p, err := br.Peek(len("data:")); err == nil && string(p) == "data:" {
				_, _ = br.Discard(len("data:"))
				continue
			}
			return false
		case '{', '[':
			return true
		default:
			return false
		}
	}
}

// emitGeminiJSON разбирает поток Gemini до конца: каждый верхнеуровневый
// JSON-массив/объект декодируется целиком (декодер сам съедает переносы
// строк), текстовые части уходят в канал по порядку.
func emitGeminiJSON(ctx context.Context, r io.Reader, ch chan<- string) {
	dec := json.NewDecoder(r)
	for {
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return
		}
		for _, text := range geminiStreamTexts(raw) {
			select {
			case ch <- text:
			case <-ctx.Done():
				return
			}
		}
	}
}

// emitRawLines отдаёт строки не-JSON потока в канал по одной.
func emitRawLines(ctx context.Context, r io.Reader, ch chan<- string) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		select {
		case ch <- line:
		case <-ctx.Done():
			return
		}
	}
}

// geminiStreamTexts разбирает один верхнеуровневый фрагмент потока Gemini
// (массив ответов или одиночный объект) и возвращает тексты в порядке
// следования candidates[].content.parts[].text.
func geminiStreamTexts(raw json.RawMessage) []string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil
	}
	if raw[0] == '[' {
		var list []geminiGenerateResponse
		if err := json.Unmarshal(raw, &list); err != nil {
			return nil
		}
		var texts []string
		for _, resp := range list {
			texts = append(texts, resp.texts()...)
		}
		return texts
	}
	var resp geminiGenerateResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil
	}
	return resp.texts()
}

// texts — все текстовые части ответа Gemini в порядке следования.
func (r geminiGenerateResponse) texts() []string {
	var texts []string
	for _, cand := range r.Candidates {
		for _, part := range cand.Content.Parts {
			if part.Text != "" {
				texts = append(texts, part.Text)
			}
		}
	}
	return texts
}

// DefaultWeaverURL — адрес локальной запаски :5001 (MD-07): при отказе внешнего
// провайдера ответ генерируется на этом станке.
const DefaultWeaverURL = "http://127.0.0.1:5001"

// DefaultCallJournalPath — заводской журнал вызовов станка
// (engine/state/usage.jsonl) относительно рабочей папки ядра.
const DefaultCallJournalPath = "state/usage.jsonl"

// ProviderConfig — настройки провайдеров генерации, общие для слотов: журнал
// вызовов и фабрика локальной запаски (MD-07). Нулевые поля означают заводские
// значения; экземпляр передаётся зависимостью, поэтому две конфигурации в
// одном процессе не делят состояние.
type ProviderConfig struct {
	CallJournalPath string               // журнал вызовов; пусто — DefaultCallJournalPath.
	FallbackChat    func() (Chat, error) // локальная запаска; nil — NewWeaver(DefaultWeaverURL).
}

// DefaultProviderConfig — заводские настройки провайдеров: журнал
// state/usage.jsonl и локальная запаска на DefaultWeaverURL.
func DefaultProviderConfig() ProviderConfig {
	return ProviderConfig{
		CallJournalPath: DefaultCallJournalPath,
		FallbackChat: func() (Chat, error) {
			return NewWeaver(DefaultWeaverURL)
		},
	}
}

// CallJournal — путь журнала вызовов: пустое поле — заводской путь.
func (c ProviderConfig) CallJournal() string {
	if c.CallJournalPath == "" {
		return DefaultCallJournalPath
	}
	return c.CallJournalPath
}

// fallback — фабрика локальной запаски: nil — заводская :5001.
func (c ProviderConfig) fallback() func() (Chat, error) {
	if c.FallbackChat != nil {
		return c.FallbackChat
	}
	return DefaultProviderConfig().FallbackChat
}

// CallRecord — одна JSON-строка журнала вызовов слота (FIX-4, шаг 4): роль и
// провайдер слота, время вызова, длительность, ошибка и остаток лимита из
// ответа провайдера. Calls/Tokens/Cost — счётчики слота (T-03-18).
type CallRecord struct {
	TS             string `json:"ts,omitempty"`
	Role           string `json:"role"`
	Provider       string `json:"provider,omitempty"`
	Calls          int64  `json:"calls"`
	Tokens         int64  `json:"tokens"`
	Cost           int64  `json:"cost_millis"`
	DurationMS     int64  `json:"duration_ms,omitempty"`
	Error          string `json:"error,omitempty"`
	LimitRemaining string `json:"limit_remaining,omitempty"`
	Endpoint       string `json:"endpoint,omitempty"`     // адрес провайдера вызова.
	PromptBytes    int64  `json:"prompt_bytes,omitempty"` // размер промпта в байтах.
	Result         string `json:"result,omitempty"`       // краткая сводка ответа.
}

// AppendUsage дописывает счётчики слота role одной JSON-строкой в журнал вызовов
// path (engine/state/usage.jsonl). Каталог создаётся; пустой path — запись
// пропускается.
func AppendUsage(path, role string, u Usage) error {
	return AppendCall(path, CallRecord{Role: role, Calls: u.Calls, Tokens: u.Tokens, Cost: u.Cost})
}

// AppendCall дописывает строку вызова слота в журнал вызовов path. Каталог
// создаётся; пустой path — запись пропускается.
func AppendCall(path string, rec CallRecord) error {
	if path == "" {
		return nil
	}
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(b, '\n'))
	return err
}

// ReadCalls читает журнал вызовов path. Нет файла — пустой срез; битые строки и
// строки без роли пропускаются: журнал — снимок, не источник истины.
func ReadCalls(path string) []CallRecord {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var out []CallRecord
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		var rec CallRecord
		if json.Unmarshal([]byte(line), &rec) != nil || rec.Role == "" {
			continue
		}
		out = append(out, rec)
	}
	return out
}

// CompleteChat — один чат-вызов провайдера с деградацией на локальную запаску
// (шаг 4, MD-07): при отказе провайдера, отказе сети или пустом ответе ответ
// генерируется на локальной запаске :5001 (models.NewWeaver) и доставляется с
// путём PathFallback — ход не прерван. Деградация пишется событием slot.degraded;
// вызов учитывается в usage и дописывается в журнал вызовов usagePath (роль path).
// Пустые logger/usagePath — событие и запись пропускаются.
func (c ProviderConfig) CompleteChat(ctx context.Context, chat Chat, prompt, path string, usage *Usage, logger *journal.Logger, usagePath string) (text string, outPath string) {
	if usage != nil {
		usage.AddCall(1)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if usagePath != "" && usage != nil {
		defer func() { _ = AppendUsage(usagePath, path, *usage) }()
	}

	if chat != nil {
		text, empty, err := collectStream(ctx, chat, prompt)
		if err == nil && !empty {
			return text, path
		}
	}
	return c.degradeChat(ctx, prompt, path, logger, usagePath)
}

// collectStream собирает весь текст стрима слота. empty — стрим закрылся без
// чанков (пустой ответ); nil-канал тоже считается пустым ответом.
func collectStream(ctx context.Context, chat Chat, prompt string) (text string, empty bool, err error) {
	ch, err := chat.Stream(ctx, prompt)
	if err != nil {
		return "", false, err
	}
	if ch == nil {
		return "", true, nil
	}
	var b strings.Builder
	for chunk := range ch {
		b.WriteString(chunk)
	}
	if b.Len() == 0 {
		return "", true, nil
	}
	return b.String(), false, nil
}

// degradeChat — деградация на локальную запаску :5001 (MD-07): событие
// slot.degraded в журнал, затем генерация ответа запаской. Запасной вызов слота
// local тоже дописывается в журнал вызовов.
func (c ProviderConfig) degradeChat(ctx context.Context, prompt, role string, logger *journal.Logger, usagePath string) (string, string) {
	if logger != nil {
		_ = logger.Event("models", journal.EventSlotDegraded,
			journal.Field{Key: "role", Value: role})
	}
	fb, err := c.fallback()()
	if err != nil {
		return "", PathFallback
	}
	text, empty, err := collectStream(ctx, fb, prompt)
	if err != nil || empty {
		return "", PathFallback
	}
	if usagePath != "" {
		_ = AppendUsage(usagePath, string(ProviderLocal), Usage{Calls: 1})
	}
	return text, PathFallback
}
