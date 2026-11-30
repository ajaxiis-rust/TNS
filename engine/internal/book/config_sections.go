package book

import (
	"context"
	"sync"
	"time"

	"tns65/internal/llmparams"
)

// defaultSlotTimeout — тайм-аут слота, когда llm.gen_timeout не задан.
const defaultSlotTimeout = 30 * time.Second

// Действующие настройки пробуждения и разбора: дефолты, заменяемые секциями
// wakeup/deepread при старте ядра (wireBookSettings в cmd).
var (
	configMu   sync.RWMutex
	activeWake = baseWakeConfig()
	activeDeep = baseDeepReadConfig()
)

// SetWakeConfig задаёт действующие настройки пробуждения из config.yaml.
func SetWakeConfig(cfg WakeConfig) {
	configMu.Lock()
	activeWake = cfg
	configMu.Unlock()
}

// SetDeepReadConfig задаёт действующие настройки разбора из config.yaml.
func SetDeepReadConfig(cfg DeepReadConfig) {
	configMu.Lock()
	activeDeep = cfg
	configMu.Unlock()
}

// ActiveWakeConfig возвращает действующие настройки пробуждения.
func ActiveWakeConfig() WakeConfig {
	configMu.RLock()
	defer configMu.RUnlock()
	return activeWake
}

// ActiveDeepReadConfig возвращает действующие настройки разбора.
func ActiveDeepReadConfig() DeepReadConfig {
	configMu.RLock()
	defer configMu.RUnlock()
	return activeDeep
}

// slotContext возвращает контекст слота с дедлайном llm.gen_timeout (D-028):
// зависший провайдер обрывает вызов, а не держит разбор или автозакрытие.
func slotContext(parent context.Context) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	d := llmparams.Timeout()
	if d <= 0 {
		d = defaultSlotTimeout
	}
	return context.WithTimeout(parent, d)
}
