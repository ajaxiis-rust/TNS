package paganel

import "errors"

// ErrScoutTimeout — тайм-аут вызова разведки (W-10.3): пропуск не блокирует ход.
var ErrScoutTimeout = errors.New("paganel: тайм-аут разведки")
