package lemmarpc

import (
	"bufio"
	"errors"
	"io"
	"os/exec"
	"sync"
	"time"

	"tns65/internal/journal"
)

// ErrTimeout — ответ лемматизатора не пришёл за тайм-аут (T-01-09, шаг 2).
var ErrTimeout = errors.New("lemmarpc: timeout waiting for response")

// errSessionStopped — сессия лемматизатора остановлена до отправки запроса.
var errSessionStopped = errors.New("lemmarpc: session stopped")

// responseTimeout — тайм-аут ответа протокола на прогретом резиденте (шаг 2).
// 2 с, а не 200 мс: прогон 2026-11-13 под нагрузкой (загрузка 9B-модели занимала
// все ядра) показал lemma.fail timeout у прогретого резидента, после чего ход
// уходил в stop_crane/abort. Переменная, как и warmupTimeout, чтобы тесты
// укорачивали тайм-аут.
var responseTimeout = 2 * time.Second

// warmupTimeout — ожидание первого ответа после старта резидента. Словарь
// лемматизатора грузится при старте процесса и под нагрузкой (модели ещё
// грузятся) первый ответ приходит заметно позже 200 мс; переменная, чтобы
// тесты укорачивали прогрев.
var warmupTimeout = 10 * time.Second

// maxConsecutiveTimeouts — после стольких подряд тайм-аутов клиент перезапускает
// процесс лемматизатора (шаг 2).
const maxConsecutiveTimeouts = 3

// writeQueue — глубина очереди запросов к горутине записи. Заполнение
// притормаживает вызывающих, но не связывает их с блокирующим stdin.
const writeQueue = 64

// Client — клиент лемматизатора по протоколу stdio/JSON. Запускает резидент по
// пути из манифеста пакета и не зависит от реализации резидента (шаги 2–3).
type Client struct {
	binary string
	logger *journal.Logger

	mu       sync.Mutex
	cur      *session
	timeouts int
	nextID   int
}

// session — один запущенный процесс лемматизатора и его каналы.
type session struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	reader  *bufio.Reader
	warm    bool
	pending map[int]chan responseResult
	writeCh chan writeRequest
	done    chan struct{}
}

// writeRequest — запрос, поставленный горутине записи сессии.
type writeRequest struct {
	id   int
	text string
}

type responseResult struct {
	resp     *Response
	err      error
	writeErr bool
}

// NewClient создаёт клиент для бинарника binary. logger может быть nil.
func NewClient(binary string, logger *journal.Logger) *Client {
	return &Client{binary: binary, logger: logger}
}

// Lemmatize разбирает text и возвращает токены (лемма, часть речи, метки).
// Тайм-аут ответа — responseTimeout; после трёх подряд тайм-аутов процесс
// перезапускается; ошибки пишутся в журнал событием lemma.fail (шаг 2).
func (c *Client) Lemmatize(text string) ([]Token, error) {
	c.mu.Lock()
	if c.cur == nil {
		if err := c.startLocked(); err != nil {
			c.failLocked("start", err)
			c.mu.Unlock()
			return nil, err
		}
	}

	s := c.cur
	id := c.nextID
	c.nextID++
	ch := make(chan responseResult, 1)
	s.pending[id] = ch
	timeout := responseTimeout
	if s.warm {
		timeout = warmupTimeout
	}
	c.mu.Unlock()

	// Запрос уходит отдельной горутине записи, а не пишется под c.mu: резидент,
	// переставший читать stdin, больше не блокирует остальных вызывающих (D-088).
	select {
	case s.writeCh <- writeRequest{id: id, text: text}:
	case <-s.done:
		c.mu.Lock()
		delete(s.pending, id)
		c.mu.Unlock()
		return nil, errSessionStopped
	}

	select {
	case r := <-ch:
		c.mu.Lock()
		c.timeouts = 0
		s.warm = false
		c.mu.Unlock()
		if r.err != nil {
			if !r.writeErr {
				c.handleReadError(r.err)
			}
			return nil, r.err
		}
		return r.resp.Tokens, nil
	case <-time.After(timeout):
		c.mu.Lock()
		delete(s.pending, id)
		c.timeouts++
		restart := c.timeouts >= maxConsecutiveTimeouts
		c.failLocked("timeout", ErrTimeout)
		if restart {
			c.timeouts = 0
			c.stopLocked()
		}
		c.mu.Unlock()
		return nil, ErrTimeout
	}
}

// Close останавливает процесс лемматизатора.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopLocked()
	return nil
}

// startLocked запускает процесс, читатель ответов и писатель запросов.
// Вызывается под c.mu.
func (c *Client) startLocked() error {
	cmd := exec.Command(c.binary)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	s := &session{
		cmd:     cmd,
		stdin:   stdin,
		reader:  bufio.NewReader(stdout),
		warm:    true,
		pending: map[int]chan responseResult{},
		writeCh: make(chan writeRequest, writeQueue),
		done:    make(chan struct{}),
	}
	c.cur = s
	go c.pump(s)
	go c.writer(s)
	return nil
}

// stopLocked останавливает текущий процесс и забывает сессию. Вызывается под c.mu.
func (c *Client) stopLocked() {
	s := c.cur
	if s == nil {
		return
	}
	close(s.done)
	c.cur = nil
	if s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
		_ = s.cmd.Wait()
	}
}

// handleReadError пишет ошибку чтения в журнал и останавливает процесс.
func (c *Client) handleReadError(err error) {
	c.mu.Lock()
	c.failLocked("read", err)
	c.stopLocked()
	c.mu.Unlock()
}

// failLocked пишет событие lemma.fail. Вызывается под c.mu.
func (c *Client) failLocked(reason string, err error) {
	if c.logger == nil {
		return
	}
	_ = c.logger.Event("lemma", journal.EventLemmaFail,
		journal.Field{Key: "reason", Value: reason},
		journal.Field{Key: "error", Value: err.Error()})
}

// writer — единственный писатель stdin сессии: сериализует запросы и держит
// блокирующий ввод-вывод вне c.mu.
func (c *Client) writer(s *session) {
	for {
		select {
		case <-s.done:
			return
		case req := <-s.writeCh:
			if err := WriteRequest(s.stdin, req.id, req.text); err != nil {
				// Сессию остановили намеренно — ошибка записи ожидаема.
				select {
				case <-s.done:
					return
				default:
				}
				c.writeFailed(s, err)
				return
			}
		}
	}
}

// writeFailed сообщает ожидающим об ошибке записи, пишет событие и останавливает
// сессию. Если сессия уже заменена, ошибка относится к старой и молча теряется.
func (c *Client) writeFailed(s *session, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cur != s {
		return
	}
	c.failLocked("write", err)
	for id, ch := range s.pending {
		delete(s.pending, id)
		ch <- responseResult{err: err, writeErr: true}
	}
	c.stopLocked()
}

// pump — единственный читатель stdout сессии: читает ответы в порядке строк и
// раздаёт их ожидающим запросам по id, чтобы тайм-ауты не рассинхронизировали
// поток. Ответ без ожидающего запроса отбрасывается.
func (c *Client) pump(s *session) {
	for {
		resp, err := ReadResponse(s.reader)
		if err != nil {
			c.mu.Lock()
			for id, ch := range s.pending {
				delete(s.pending, id)
				ch <- responseResult{err: err}
			}
			c.mu.Unlock()
			return
		}

		c.mu.Lock()
		ch, ok := s.pending[resp.ID]
		if ok {
			delete(s.pending, resp.ID)
		}
		c.mu.Unlock()
		if ok {
			ch <- responseResult{resp: resp}
		}
	}
}
