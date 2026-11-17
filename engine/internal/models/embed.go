package models

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"strings"

	"tns65/internal/journal"
	"tns65/internal/netgate"
)

// EmbedDim — размерность вектора смысла (MD-03.2, D-16.2).
const EmbedDim = 1024

// DefaultEmbedModel — имя эмбеддинг-модели llama-server по умолчанию
// (bge-m3, 1024 измерения — TUN-3); берётся, когда llm.embed_model пуст.
const DefaultEmbedModel = "bge-m3"

// defaultEmbedAddr — адрес слота эмбеддингов по умолчанию (config.yaml llm.embed_addr).
const defaultEmbedAddr = ":5002"

// EmbedConfig — адрес и модель слота эмбеддингов из секции llm config.yaml.
type EmbedConfig struct {
	Addr  string
	Model string
}

// DefaultEmbedConfig возвращает значения, совпадающие с engine/config.yaml.
func DefaultEmbedConfig() EmbedConfig {
	return EmbedConfig{Addr: defaultEmbedAddr, Model: DefaultEmbedModel}
}

// LoadEmbedConfig читает llm.embed_addr и llm.embed_model из файла конфигурации.
func LoadEmbedConfig(path string) (EmbedConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return EmbedConfig{}, err
	}
	return parseEmbedSection(string(data))
}

// parseEmbedSection разбирает топ-ключ llm: скалярные embed_addr и embed_model;
// прочие ключи секции не читаются.
func parseEmbedSection(data string) (EmbedConfig, error) {
	cfg := DefaultEmbedConfig()

	inLLM := false
	sc := bufio.NewScanner(strings.NewReader(data))
	for sc.Scan() {
		raw := sc.Text()
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
		if indent == 0 {
			inLLM = trimmed == "llm:"
			continue
		}
		if !inLLM {
			continue
		}
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(strings.SplitN(value, "#", 2)[0])
		switch strings.TrimSpace(key) {
		case "embed_addr":
			cfg.Addr = value
		case "embed_model":
			cfg.Model = value
		}
	}
	if err := sc.Err(); err != nil {
		return EmbedConfig{}, err
	}
	return cfg, nil
}

// URL приводит адрес слота к виду http://host:port; «:5002» — loopback.
func (c EmbedConfig) URL() string {
	addr := strings.TrimSpace(c.Addr)
	if addr == "" {
		addr = defaultEmbedAddr
	}
	if strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://") {
		return addr
	}
	if strings.HasPrefix(addr, ":") {
		return "http://127.0.0.1" + addr
	}
	return "http://" + addr
}

// Embedder — клиент эмбеддингов: текст → вектор смысла.
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}

// Client — HTTP-клиент эмбеддингов :5002 напрямую к llama-server с контрактом
// OpenAI /v1/embeddings (TUN-3): POST {"input":[текст],"model":"bge-m3"}, ответ
// {"data":[{"embedding":[1024 чисел]}]}. Вектор L2-нормализуется; ошибки — embed.fail.
type Client struct {
	http   *http.Client
	url    string
	model  string
	logger *journal.Logger
}

// NewClient создаёт клиент эмбеддингов по адресу embedURL (loopback, netgate.Local).
// model — имя эмбеддинг-модели (llm.embed_model из config.yaml); пусто/без аргумента
// — DefaultEmbedModel (bge-m3, 1024 измерения, TUN-3).
func NewClient(embedURL string, logger *journal.Logger, model ...string) (*Client, error) {
	u, err := url.Parse(embedURL)
	if err != nil {
		return nil, fmt.Errorf("models: адрес эмбеддера: %w", err)
	}
	m := DefaultEmbedModel
	if len(model) > 0 && strings.TrimSpace(model[0]) != "" {
		m = strings.TrimSpace(model[0])
	}
	return &Client{http: netgate.Local(u.Host), url: strings.TrimRight(embedURL, "/"), model: m, logger: logger}, nil
}

type embedRequest struct {
	Input []string `json:"input"`
	Model string   `json:"model"`
}

type embedResponse struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
	} `json:"data"`
}

// Embed возвращает L2-нормированный вектор смысла текста размерности EmbedDim.
func (c *Client) Embed(ctx context.Context, text string) ([]float32, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	body, err := json.Marshal(embedRequest{Input: []string{text}, Model: c.model})
	if err != nil {
		return nil, c.fail(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url+"/v1/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, c.fail(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, c.fail(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, c.fail(fmt.Errorf("embedder status %d", resp.StatusCode))
	}
	var out embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, c.fail(err)
	}
	if len(out.Data) == 0 || len(out.Data[0].Embedding) != EmbedDim {
		dim := 0
		if len(out.Data) > 0 {
			dim = len(out.Data[0].Embedding)
		}
		return nil, c.fail(fmt.Errorf("embedder returned dim %d, want %d", dim, EmbedDim))
	}
	return l2Normalize(out.Data[0].Embedding), nil
}

// fail пишет ошибку в журнал event=embed.fail и возвращает её.
func (c *Client) fail(err error) error {
	if c.logger != nil {
		_ = c.logger.Event("models", journal.EventEmbedFail,
			journal.Field{Key: "err", Value: err.Error()})
	}
	return err
}

// l2Normalize приводит вектор к единичной L2-норме; нулевой вектор — ось x.
func l2Normalize(v []float64) []float32 {
	out := make([]float32, len(v))
	var sumSq float64
	for _, x := range v {
		sumSq += x * x
	}
	norm := math.Sqrt(sumSq)
	if norm == 0 {
		out[0] = 1
		return out
	}
	for i, x := range v {
		out[i] = float32(x / norm)
	}
	return out
}
