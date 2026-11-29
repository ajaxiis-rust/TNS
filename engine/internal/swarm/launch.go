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
	"syscall"
	"time"

	"tns65/internal/journal"
)

// killDelay — срок между SIGTERM и SIGKILL при отмене контекста запуска.
const killDelay = 5 * time.Second

// Spec — описание однозадачного запуска роя: бинарник задачи, аргументы и
// дополнительные переменные окружения (EnvPackageVersion добавляет ядро).
type Spec struct {
	Name string
	Cmd  string
	Args []string
	Env  []string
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
	return LaunchContext(context.Background(), logger, spec, coreVersion)
}

// LaunchContext — Launch с отменой (T-23-03): по отмене ctx задача получает
// SIGTERM, через killDelay — SIGKILL, если не вышла; возвращается ошибка,
// оборачивающая ctx.Err(). Отмена до рукопожатия не считается расхождением
// версий: работа просто не начинается.
func LaunchContext(ctx context.Context, logger *journal.Logger, spec Spec, coreVersion string) (Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	cmd := exec.CommandContext(ctx, spec.Cmd, spec.Args...)
	cmd.Cancel = func() error { return killProcess(cmd.Process) }
	cmd.WaitDelay = killDelay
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
	cmd.Stderr = stderr

	if err := cmd.Start(); err != nil {
		_ = closeWriter(stderr)
		return Result{}, err
	}

	br := bufio.NewReader(stdout)
	// canceledErr — ошибка отмены для путей после уборки процесса.
	canceledErr := func() error {
		if cerr := ctx.Err(); cerr != nil {
			return fmt.Errorf("swarm: task %s: %w", spec.Name, cerr)
		}
		return nil
	}
	line, err := br.ReadBytes('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		_ = killProcess(cmd.Process)
		_ = cmd.Wait()
		_ = closeWriter(stderr)
		if cerr := canceledErr(); cerr != nil {
			return Result{}, cerr
		}
		return Result{}, fmt.Errorf("swarm: task %s: read handshake: %w", spec.Name, err)
	}

	var hs Handshake
	if err := json.Unmarshal(bytes.TrimSpace(line), &hs); err != nil || hs.Version != coreVersion {
		_ = killProcess(cmd.Process)
		_, _ = io.Copy(io.Discard, br)
		_ = cmd.Wait()
		_ = closeWriter(stderr)
		if cerr := canceledErr(); cerr != nil {
			return Result{}, cerr
		}
		got := hs.Version
		if got == "" {
			got = string(bytes.TrimSpace(line))
		}
		logMismatch(logger, spec.Name, coreVersion, got)
		return Result{}, ErrVersionMismatch
	}

	out, err := io.ReadAll(br)
	if err != nil {
		waitErr := cmd.Wait()
		_ = closeWriter(stderr)
		if cerr := canceledErr(); cerr != nil {
			return Result{}, cerr
		}
		if waitErr != nil {
			return Result{}, fmt.Errorf("swarm: task %s: %w", spec.Name, waitErr)
		}
		return Result{}, fmt.Errorf("swarm: task %s: read result: %w", spec.Name, err)
	}

	if err := cmd.Wait(); err != nil {
		_ = closeWriter(stderr)
		if cerr := canceledErr(); cerr != nil {
			return Result{}, cerr
		}
		return Result{}, fmt.Errorf("swarm: task %s: %w", spec.Name, err)
	}
	_ = closeWriter(stderr)

	return Result{PID: cmd.Process.Pid, Output: out}, nil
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
