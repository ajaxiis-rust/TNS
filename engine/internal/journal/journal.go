package journal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LevelInfo — единственный уровень событий этой задачи.
const LevelInfo = "info"

// ErrClosed — журнал закрыт (все ссылки отпущены через Close).
var ErrClosed = errors.New("journal: logger closed")

// registry — открытые журналы по абсолютному пути. Один путь — один писатель:
// повторный New возвращает тот же Logger и увеличивает счётчик ссылок, поэтому
// ротация и мьютекс у всех потребителей общие.
var (
	registryMu sync.Mutex
	registry   = make(map[string]*Logger)
)

// Field — пара ключ-значение в массиве fields JSON-события.
type Field struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Logger — журнал станка: один писатель (мьютекс), O_APPEND, ротация по размеру.
type Logger struct {
	mu       sync.Mutex
	f        *os.File
	path     string
	maxBytes int64
	maxFiles int
	onEvent  []func(event string)
	refs     int
	closed   bool
}

// New создаёт каталоги пути (os.MkdirAll) и открывает файл на добавление.
// Журнал на тот же абсолютный путь, уже открытый в процессе, переиспользуется:
// возвращается общий Logger, счётчик ссылок растёт. Освобождать ссылку —
// Close; файл закрывается, когда отпущена последняя.
func New(path string) (*Logger, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	registryMu.Lock()
	defer registryMu.Unlock()

	if l := registry[abs]; l != nil {
		l.mu.Lock()
		l.refs++
		l.mu.Unlock()
		return l, nil
	}

	if dir := filepath.Dir(abs); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	f, err := os.OpenFile(abs, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	l := &Logger{
		f:        f,
		path:     abs,
		maxBytes: 50 << 20,
		maxFiles: 5,
		refs:     1,
	}
	registry[abs] = l
	return l, nil
}

// Close отпускает ссылку на журнал. Файл закрывается, когда ссылок не
// осталось; повторный Close без ссылок — no-op. После закрытия Event и Write
// возвращают ErrClosed.
func (l *Logger) Close() error {
	registryMu.Lock()
	defer registryMu.Unlock()

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.refs <= 0 {
		return nil
	}
	l.refs--
	if l.refs > 0 {
		return nil
	}

	l.closed = true
	l.onEvent = nil
	if registry[l.path] == l {
		delete(registry, l.path)
	}
	if l.f == nil {
		return nil
	}
	err := l.f.Close()
	l.f = nil
	return err
}

// eventRecord — структура одной JSON-строки события.
type eventRecord struct {
	TS     string  `json:"ts"`
	Level  string  `json:"level"`
	Source string  `json:"source"`
	Event  string  `json:"event"`
	Fields []Field `json:"fields"`
}

// Event пишет одно событие одной JSON-строкой, завершённой '\n'. После удачной
// записи вызывает наблюдателей, если они подписаны через OnEvent.
func (l *Logger) Event(source, event string, fields ...Field) error {
	l.mu.Lock()
	if err := l.ensureFileLocked(); err != nil {
		l.mu.Unlock()
		return err
	}

	rec := eventRecord{
		TS:     time.Now().Format(time.RFC3339),
		Level:  LevelInfo,
		Source: source,
		Event:  event,
		Fields: fields,
	}
	if rec.Fields == nil {
		rec.Fields = []Field{}
	}
	b, err := json.Marshal(rec)
	if err != nil {
		l.mu.Unlock()
		return err
	}
	b = append(b, '\n')

	var rotateErr error
	if info, err := l.f.Stat(); err == nil && info.Size()+int64(len(b)) > l.maxBytes {
		rotateErr = l.rotateLocked()
		if rotateErr != nil {
			// Сбой ротации не отменяет строку: дописываем её в исходный путь.
			if err := l.ensureFileLocked(); err != nil {
				l.mu.Unlock()
				return err
			}
		}
	}

	_, err = l.f.Write(b)
	observers := append([]func(string){}, l.onEvent...)
	l.mu.Unlock()
	if err == nil {
		for _, fn := range observers {
			fn(event)
		}
		return rotateErr
	}
	return err
}

// OnEvent добавляет наблюдателя, вызываемого после каждой удачной записи
// события. Наблюдатели не вызываются под мьютексом писателя; несколько
// подписчиков на один журнал сосуществуют.
func (l *Logger) OnEvent(fn func(event string)) {
	if fn == nil {
		return
	}
	l.mu.Lock()
	l.onEvent = append(l.onEvent, fn)
	l.mu.Unlock()
}

// rotateLocked закрывает текущий файл, сдвигает архивы и открывает новый.
// Вызывается под мьютексом.
func (l *Logger) rotateLocked() error {
	if l.f != nil {
		if err := l.f.Close(); err != nil {
			return err
		}
		l.f = nil
	}

	// Старейший архив удаляется.
	_ = os.Remove(fmt.Sprintf("%s.%d", l.path, l.maxFiles))

	// Сдвиг: <path>.4→.5, … , <path>.1→.2 (отсутствующие игнорируются).
	for i := l.maxFiles - 1; i >= 1; i-- {
		_ = os.Rename(fmt.Sprintf("%s.%d", l.path, i), fmt.Sprintf("%s.%d", l.path, i+1))
	}

	// Текущий становится архивом <path>.1. Сбой ротации не убивает журнал:
	// писатель возвращается на исходный путь, вызывающий получает ошибку,
	// а следующие строки дописываются как обычно.
	if err := os.Rename(l.path, fmt.Sprintf("%s.1", l.path)); err != nil {
		_ = l.ensureFileLocked()
		return err
	}

	// Новый текущий файл.
	f, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		_ = l.ensureFileLocked()
		return err
	}
	l.f = f
	return nil
}

// ensureFileLocked открывает файл журнала заново, если сбой ротации оставил
// l.f пустым. Закрытый через Close журнал не воскресает — ErrClosed.
// Вызывается под мьютексом.
func (l *Logger) ensureFileLocked() error {
	if l.closed {
		return ErrClosed
	}
	if l.f != nil {
		return nil
	}
	f, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	l.f = f
	return nil
}
