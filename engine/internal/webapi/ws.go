package webapi

import (
	"bufio"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"sync"
)

// WSMessage — сообщение рассылки: топик экрана, тип события и payload
// (T-08-02, шаг 5). Формат зафиксирован в ROUTES.md.
type WSMessage struct {
	Topic     string          `json:"topic"`
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload"`
}

// wsSubscribe — клиентская подписка на топики экранов.
type wsSubscribe struct {
	Type   string   `json:"type"`
	Topics []string `json:"topics"`
}

// Hub — WS-хаб: подключения, подписки на топики экранов и рассылка.
type Hub struct {
	mu      sync.Mutex
	clients map[*client]struct{}
}

// client — одно WebSocket-подключение.
type client struct {
	hub    *Hub
	conn   net.Conn
	br     *bufio.Reader
	mu     sync.Mutex
	topics map[string]struct{}
}

// NewHub создаёт пустой WS-хаб.
func NewHub() *Hub {
	return &Hub{clients: map[*client]struct{}{}}
}

// Close закрывает все подключения хаба.
func (h *Hub) Close() {
	h.mu.Lock()
	clients := make([]*client, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.Unlock()
	for _, c := range clients {
		c.close()
	}
}

// Broadcast рассылает сообщение клиентам, подписавшимся на топик сообщения.
func (h *Hub) Broadcast(msg WSMessage) {
	h.mu.Lock()
	clients := make([]*client, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.Unlock()
	for _, c := range clients {
		c.send(msg)
	}
}

func (h *Hub) add(c *client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) remove(c *client) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
}

// serveHTTP — обработчик GET /ws: рукопожатие и чтение подписок.
func (h *Hub) serveHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := upgradeWS(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest, "websocket upgrade failed")
		return
	}
	c := &client{
		hub:    h,
		conn:   conn,
		br:     bufio.NewReader(conn),
		topics: map[string]struct{}{},
	}
	h.add(c)
	go c.readLoop()
}

// upgradeWS выполняет серверное рукопожатие WebSocket (RFC 6455) и возвращает
// hijack-нутое соединение.
func upgradeWS(w http.ResponseWriter, r *http.Request) (net.Conn, error) {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		return nil, ErrWSHandshake
	}
	if !headerHasToken(r.Header.Get("Connection"), "upgrade") {
		return nil, ErrWSHandshake
	}
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		return nil, ErrWSHandshake
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		return nil, ErrWSHandshake
	}
	conn, rw, err := hj.Hijack()
	if err != nil {
		return nil, err
	}
	resp := wsServerResponse(key)
	if _, err := rw.WriteString(resp); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := rw.Flush(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if sw, ok := w.(*statusWriter); ok {
		sw.status = http.StatusSwitchingProtocols
	}
	return conn, nil
}

// readLoop читает кадры клиента до закрытия; подписка приходит текстовым
// фреймом {"type":"subscribe","topics":[...]}.
func (c *client) readLoop() {
	defer func() {
		c.hub.remove(c)
		_ = c.conn.Close()
	}()
	for {
		op, data, err := c.readFrame()
		if err != nil {
			return
		}
		switch op {
		case opClose:
			_ = c.writeFrame(opClose, nil)
			return
		case opPing:
			_ = c.writeFrame(opPong, data)
		case opText:
			var sub wsSubscribe
			if err := json.Unmarshal(data, &sub); err == nil && sub.Type == "subscribe" {
				c.setTopics(sub.Topics)
			}
		case opBinary:
			// бинарные кадры интерфейсом не используются
		}
	}
}

func (c *client) setTopics(topics []string) {
	c.mu.Lock()
	c.topics = make(map[string]struct{}, len(topics))
	for _, t := range topics {
		c.topics[t] = struct{}{}
	}
	c.mu.Unlock()
}

// send шлёт сообщение, если клиент подписан на его топик.
func (c *client) send(msg WSMessage) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.topics[msg.Topic]; !ok {
		return
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	_ = c.writeFrameLocked(opText, data)
}

func (c *client) close() {
	_ = c.conn.Close()
}

// readFrame читает один кадр клиента (кадры клиента обязаны быть замаскированы).
func (c *client) readFrame() (byte, []byte, error) {
	return readWSFrame(c.br, true)
}

// writeFrame пишет один кадр сервера (сервер кадры не маскирует).
func (c *client) writeFrame(op byte, payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.writeFrameLocked(op, payload)
}

func (c *client) writeFrameLocked(op byte, payload []byte) error {
	return writeWSFrame(c.conn, op, payload, false)
}
