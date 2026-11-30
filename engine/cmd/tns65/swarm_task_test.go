package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"tns65/internal/db"
	"tns65/internal/journal"
	"tns65/internal/supervisor"
	"tns65/internal/testkit"
	"tns65/internal/turn"
)

// TestAwaitCoreStop — D-103: неожиданная ошибка веб-сервера гасит контекст
// ядра и даёт ненулевой код, сигнал оставляет штатный нулевой код.
func TestAwaitCoreStop(t *testing.T) {
	t.Run("сигнал", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		sig := make(chan os.Signal, 1)
		sig <- syscall.SIGTERM
		code, err := awaitCoreStop(cancel, sig, make(chan error))
		if code != 0 || err != nil {
			t.Fatalf("awaitCoreStop(сигнал) = (%d, %v), want (0, nil)", code, err)
		}
		if ctx.Err() != nil {
			t.Fatal("сигнал отменил контекст ядра")
		}
	})
	t.Run("ошибка сервера", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		serveErr := make(chan error, 1)
		serveErr <- errors.New("serve failed")
		code, err := awaitCoreStop(cancel, make(chan os.Signal), serveErr)
		if code != 1 || err == nil {
			t.Fatalf("awaitCoreStop(ошибка) = (%d, %v), want (1, error)", code, err)
		}
		if ctx.Err() == nil {
			t.Fatal("падение сервера не отменило контекст ядра")
		}
	})
}

// TestWireRingHook — D-105: без собранной ковки хук колец не подключается,
// пропуск виден событием; со слотом хук ставится.
func TestWireRingHook(t *testing.T) {
	t.Cleanup(func() { turn.SetRingQueueHook(nil) })
	path := filepath.Join(t.TempDir(), "swarm.log")
	logger, err := journal.New(path)
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}
	if wireRingHook(logger, nil) {
		t.Fatal("wireRingHook(nil) = true, want false")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(журнал): %v", err)
	}
	if !strings.Contains(string(raw), "paganel.ring_unwired") {
		t.Fatalf("в журнале нет события paganel.ring_unwired: %s", raw)
	}
	if !wireRingHook(logger, testkit.NewFakeSlot()) {
		t.Fatal("wireRingHook(слот) = false, want true")
	}
}

// TestRingStepWithoutForge — D-105: пропущенный шаг кольца пишет событие один
// раз, а не каждый тик.
func TestRingStepWithoutForge(t *testing.T) {
	path := filepath.Join(t.TempDir(), "swarm.log")
	logger, err := journal.New(path)
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}
	w := &workshopWorker{logger: logger}
	if err := w.ringStep(); err != nil {
		t.Fatalf("ringStep: %v", err)
	}
	if err := w.ringStep(); err != nil {
		t.Fatalf("ringStep повтор: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(журнал): %v", err)
	}
	if n := strings.Count(string(raw), "workshop.ring_unwired"); n != 1 {
		t.Fatalf("событий workshop.ring_unwired: %d, want 1: %s", n, raw)
	}
}

// TestSwarmTaskTimeout — D-109: общий бюджет задачи берётся из настроек задачи
// (swarm.task_timeout); 0 — без дедлайна, отсутствие ключа — дефолт.
func TestSwarmTaskTimeout(t *testing.T) {
	t.Chdir(t.TempDir())

	if got := loadSwarmTaskTimeout("config.yaml"); got != defaultSwarmTaskTimeout {
		t.Fatalf("без config.yaml: %v, want %v", got, defaultSwarmTaskTimeout)
	}
	if err := os.WriteFile("config.yaml", []byte("swarm:\n  task_timeout: 2h\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(config.yaml): %v", err)
	}
	if got := loadSwarmTaskTimeout("config.yaml"); got != 2*time.Hour {
		t.Fatalf("task_timeout 2h: %v, want 2h", got)
	}
	ctx, cancel := swarmTaskContext(context.Background())
	defer cancel()
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) > 2*time.Hour+time.Minute {
		t.Fatalf("контекст задачи без дедлайна: ok=%v deadline=%v", ok, deadline)
	}

	if err := os.WriteFile("config.yaml", []byte("swarm:\n  task_timeout: 0\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(config.yaml): %v", err)
	}
	ctx, cancel = swarmTaskContext(context.Background())
	defer cancel()
	if _, ok := ctx.Deadline(); ok {
		t.Fatal("task_timeout 0 дал дедлайн")
	}

	if err := os.WriteFile("config.yaml", []byte("swarm:\n  task_timeout: некогда\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(config.yaml): %v", err)
	}
	if got := loadSwarmTaskTimeout("config.yaml"); got != defaultSwarmTaskTimeout {
		t.Fatalf("битый task_timeout: %v, want %v", got, defaultSwarmTaskTimeout)
	}
}

// TestChildTaskJournal — D-104: ребёнок ковки пишет в журнал роя swarm.log, а
// не в журнал ядра engine.log.
func TestChildTaskJournal(t *testing.T) {
	oldRoot := db.WorldsRoot
	db.WorldsRoot = filepath.Join(t.TempDir(), "world_db")
	t.Cleanup(func() { db.WorldsRoot = oldRoot })
	t.Chdir(t.TempDir())

	worldDir := filepath.Join(db.WorldsRoot, "worlds", "alpha")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	payload := `{"world_slug": "alpha", "input_path": "` + filepath.Join(worldDir, "net-takogo.fb2") + `"}`
	if code := runForgeBookTask(payload); code == 0 {
		t.Fatalf("forge-book без сырья: код %d, want отказ", code)
	}
	if _, err := os.Stat(swarmLogPath); err != nil {
		t.Fatalf("журнал роя не создан: %v", err)
	}
	if _, err := os.Stat("state/journal/engine.log"); !os.IsNotExist(err) {
		t.Fatalf("ребёнок открыл журнал ядра: %v", err)
	}
}

// TestSwarmOperatorTasks — D-107: forge-card и deepread остаются операторским
// инструментом: ветки достижимы из CLI, формат payload проверяется.
func TestSwarmOperatorTasks(t *testing.T) {
	t.Chdir(t.TempDir())
	if code := runSwarmTask(nil); code != 2 {
		t.Fatalf("runSwarmTask(без аргументов) = %d, want 2", code)
	}
	if code := runSwarmTask([]string{"forge-card", filepath.Join(t.TempDir(), "lit.db"), "{битый"}); code != 1 {
		t.Fatalf("runSwarmTask(forge-card, битый payload) = %d, want 1", code)
	}
	if code := runSwarmTask([]string{"deepread", filepath.Join(t.TempDir(), "lit.db"), "{}"}); code != 1 {
		t.Fatalf("runSwarmTask(deepread, без мира) = %d, want 1", code)
	}
}

// TestSwitchModelSingleSupervisor — D-108: одновременные переключения на новое
// имя не поднимают второго надзирателя на одну роль.
func TestSwitchModelSingleSupervisor(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sleep недоступен")
	}
	logger, err := journal.New(filepath.Join(t.TempDir(), "swarm.log"))
	if err != nil {
		t.Fatalf("journal.New: %v", err)
	}
	main := supervisor.New(logger, nil)
	r := &childRunner{logger: logger, main: main}
	t.Cleanup(func() {
		r.stop()
		main.Stop()
	})

	spec := supervisor.Config{Name: "llama-test", Cmd: "/bin/sleep", Args: []string{"30"}}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := r.switchModel(spec); err != nil {
				t.Errorf("switchModel: %v", err)
			}
		}()
	}
	wg.Wait()

	r.mu.Lock()
	n := len(r.extra)
	r.mu.Unlock()
	if n != 1 {
		t.Fatalf("одиночных надзирателей на роль: %d, want 1", n)
	}
}
