package swarm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"syscall"

	"tns65/internal/journal"
)

// maxTailBytes — сколько байт stderr задачи держим для текста ошибки: причина
// отказа ребёнка (netgate, провайдер, разбор) должна попасть в карточку MCP,
// а не остаться только в журнале станка.
const maxTailBytes = 2048

// tailBuffer — последние байты stderr задачи.
type tailBuffer struct {
	mu  sync.Mutex
	buf []byte
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = append(b.buf, p...)
	if len(b.buf) > maxTailBytes {
		b.buf = append([]byte(nil), b.buf[len(b.buf)-maxTailBytes:]...)
	}
	return len(p), nil
}

// lastLine — последняя непустая строка stderr; пусто, если ребёнок молчал.
func (b *tailBuffer) lastLine() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	lines := strings.Split(strings.TrimSpace(string(b.buf)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if s := strings.TrimSpace(lines[i]); s != "" {
			return s
		}
	}
	return ""
}

// Spec — описание однозадачного запуска роя: бинарник задачи, аргументы и
// дополнительные переменные окружения (EnvPackageVersion добавляет ядро).
type Spec struct {
	Name string
	Cmd  string
	Args []string
	Env  []string
	// Context отменяет задачу: по Done процесс получает SIGTERM, Launch
	// возвращает ошибку завершения. nil — задача неотменяема.
	Context context.Context
}

// Result — исход штатно завершившейся задачи: её pid и результат — stdout после
// строки рукопожатия.
type Result struct {
	PID    int
	Output []byte
}

// Launch запускает задачу роя. Ядро передаёт свою версию через EnvPackageVersion;
// задача первым действием печатает рукопожатие первой строкой stdout, ядро сверяет
// версию. При расхождении процесс гасится, в журнал пишется swarm.version_mismatch,
// работа не начинается и возвращается ErrVersionMismatch.
func Launch(logger *journal.Logger, spec Spec, coreVersion string) (Result, error) {
	cmd := exec.Command(spec.Cmd, spec.Args...)
	cmd.Env = append(os.Environ(), spec.Env...)
	cmd.Env = append(cmd.Env, EnvPackageVersion+"="+coreVersion)
	cmd.Stdin = nil

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, err
	}

	stderr, err := journal.Pipe(spec.Name, logger)
	if err != nil {
		return Result{}, err
	}
	tail := &tailBuffer{}
	cmd.Stderr = io.MultiWriter(stderr, tail)

	if err := cmd.Start(); err != nil {
		_ = closeWriter(stderr)
		return Result{}, err
	}
	if spec.Context != nil {
		done := make(chan struct{})
		defer close(done)
		go func() {
			select {
			case <-spec.Context.Done():
				_ = killProcess(cmd.Process)
			case <-done:
			}
		}()
	}

	br := bufio.NewReader(stdout)
	line, err := br.ReadBytes('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		_ = killProcess(cmd.Process)
		_ = cmd.Wait()
		_ = closeWriter(stderr)
		return Result{}, fmt.Errorf("swarm: task %s: read handshake: %w", spec.Name, err)
	}

	var hs Handshake
	if err := json.Unmarshal(bytes.TrimSpace(line), &hs); err != nil || hs.Version != coreVersion {
		got := hs.Version
		if got == "" {
			got = string(bytes.TrimSpace(line))
		}
		_ = killProcess(cmd.Process)
		_, _ = io.Copy(io.Discard, br)
		_ = cmd.Wait()
		_ = closeWriter(stderr)
		logMismatch(logger, spec.Name, coreVersion, got)
		return Result{}, ErrVersionMismatch
	}

	out, err := io.ReadAll(br)
	if err != nil {
		waitErr := cmd.Wait()
		_ = closeWriter(stderr)
		if waitErr != nil {
			return Result{}, launchError(spec.Name, waitErr, tail)
		}
		return Result{}, fmt.Errorf("swarm: task %s: read result: %w", spec.Name, err)
	}

	if err := cmd.Wait(); err != nil {
		_ = closeWriter(stderr)
		return Result{}, launchError(spec.Name, err, tail)
	}
	_ = closeWriter(stderr)

	return Result{PID: cmd.Process.Pid, Output: out}, nil
}

// launchError добавляет к отказу задачи последнюю строку её stderr — дословную
// причину (netgate.deny, отказ провайдера, ошибка разбора).
func launchError(name string, err error, tail *tailBuffer) error {
	if line := tail.lastLine(); line != "" {
		return fmt.Errorf("swarm: task %s: %w: %s", name, err, line)
	}
	return fmt.Errorf("swarm: task %s: %w", name, err)
}

// logMismatch пишет строку event=swarm.version_mismatch (шаг 2).
func logMismatch(logger *journal.Logger, name, expected, got string) {
	if logger == nil {
		return
	}
	_ = logger.Event("swarm", journal.EventSwarmVersionMismatch,
		journal.Field{Key: "task", Value: name},
		journal.Field{Key: "expected", Value: expected},
		journal.Field{Key: "got", Value: got})
}

// killProcess останавливает процесс задачи: SIGTERM на unix, Kill на Windows.
func killProcess(p *os.Process) error {
	if runtime.GOOS == "windows" {
		return p.Kill()
	}
	return p.Signal(syscall.SIGTERM)
}

// closeWriter сбрасывает хвост writer'а, если он его поддерживает (journal.Pipe).
func closeWriter(w io.Writer) error {
	if c, ok := w.(interface{ Close() error }); ok {
		return c.Close()
	}
	return nil
}
