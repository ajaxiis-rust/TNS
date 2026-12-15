package webapi

import (
	"encoding/json"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tns65/internal/enginepath"
	"tns65/internal/journal"
	"tns65/internal/models"
	"tns65/internal/providercfg"
)

// Мониторинг (T-08-11, UI-09, F-09): раздел «Настройки», только чтение
// пост-фактум. Снимок станка собирается из журнала станка и станочного конфига;
// управляющих маршрутов (POST/PUT/DELETE) в этом разделе нет.

const monitorPath = "/api/monitor"

// monitorTailLines — число последних строк журнала на первом экране.
const monitorTailLines = 20

// monitorTopic — WS-топик экрана мониторинга; клиент подписывается на него в app.js.
const monitorTopic = "monitor"

// broadcastMonitor рассылает событие мониторинга подписчикам топика monitor.
func (sv *Service) broadcastMonitor(eventType string) {
	if sv.Hub == nil {
		return
	}
	sv.Hub.Broadcast(WSMessage{
		Topic:     monitorTopic,
		EventType: eventType,
		Payload:   json.RawMessage("{}"),
	})
}

// broadcastNews рассылает весть станка подписчикам топика station.news: бот
// пересылает её в Telegram-чат владельца.
func (sv *Service) broadcastNews(event string) {
	if sv.Hub == nil {
		return
	}
	payload, _ := json.Marshal(map[string]string{
		"event": event,
		"text":  stationNewsText(event),
	})
	sv.Hub.Broadcast(WSMessage{Topic: newsTopic, EventType: event, Payload: payload})
}

// stationNewsText — текст вести станка по имени события журнала. «Вести»
// мира (GLOSSARY.md) — другая механика, сюда не относятся.
func stationNewsText(event string) string {
	switch event {
	case eventTunnelConnect:
		return "Станок: туннель подключён (" + event + ")"
	case eventTelegramConnect:
		return "Станок: Telegram подключён (" + event + ")"
	case eventModelChildStarted:
		return "Станок: дочерняя модель поднята (" + event + ")"
	case eventModelChildRolledBack:
		return "Станок: откат дочерней модели (" + event + ")"
	case eventModelChildFail:
		return "Станок: дочерняя модель упала (" + event + ")"
	case journal.EventTurnDegraded:
		return "Станок: деградация хода (" + event + ")"
	default:
		return "Станок: " + event
	}
}

// isStationNews сообщает, идёт ли событие журнала в вести станка: подъём,
// откат и падение дочерних моделей, подключение туннеля и Telegram,
// деградации хода.
func isStationNews(event string) bool {
	switch event {
	case eventTunnelConnect, eventTelegramConnect,
		eventModelChildStarted, eventModelChildFail, eventModelChildRolledBack,
		journal.EventTurnDegraded:
		return true
	}
	return false
}

// bindMonitorJournal подключает наблюдателя журнала станка к WS-хабу: события
// деградации хода (напр. turn.degraded) рассылаются подписчикам мониторинга,
// а события жизненного цикла — ещё и в вести станка (station.news). Журнал
// только читается экраном, сам экран управляющих маршрутов не имеет.
func (sv *Service) bindMonitorJournal(logger *journal.Logger) {
	if logger == nil {
		return
	}
	logger.OnEvent(func(event string) {
		if event == journal.EventTurnDegraded {
			sv.broadcastMonitor(event)
		}
		if isStationNews(event) {
			sv.broadcastNews(event)
		}
	})
}

// monitorSlot — карточка слота/провайдера первого блока (UI-09.2).
type monitorSlot struct {
	Name           string `json:"name"`
	Kind           string `json:"kind"`
	Online         bool   `json:"online"`
	KeyValid       bool   `json:"key_valid"`
	LimitRemaining string `json:"limit_remaining,omitempty"`
	Addr           string `json:"addr,omitempty"`
}

// monitorRole — метрики роли из журнала вызовов (UI-09.2).
type monitorRole struct {
	Name          string  `json:"name"`
	Calls         int64   `json:"calls"`
	Errors        int64   `json:"errors"`
	ErrorPercent  float64 `json:"error_percent"`
	AvgResponseMS float64 `json:"avg_response_ms"`
	LastCallAt    string  `json:"last_call_at,omitempty"`
}

// monitorNoData — честная пометка неизмеряемого поля: значение не выдумывается.
const monitorNoData = "нет данных"

// monitorMachine — карточка локальной машины :5001/:5002 (UI-09.2).
type monitorMachine struct {
	Addr  string `json:"addr"`
	Alive bool   `json:"alive"`
	Queue string `json:"queue"`
}

// monitorResponse — пять блоков первого экрана в заданном порядке (UI-09.2).
type monitorResponse struct {
	Slots        []monitorSlot    `json:"slots"`
	Roles        []monitorRole    `json:"roles"`
	Machines     []monitorMachine `json:"machines"`
	Degradations int64            `json:"degradations"`
	JournalTail  []string         `json:"journal_tail"`
}

// handleMonitor — GET /api/monitor: снимок станка, только чтение.
func (sv *Service) handleMonitor(w http.ResponseWriter, _ *http.Request) {
	degradations, tail := sv.readMonitorJournal()
	writeJSON(w, http.StatusOK, monitorResponse{
		Slots:        sv.monitorSlots(),
		Roles:        sv.monitorRoles(),
		Machines:     sv.monitorMachines(),
		Degradations: degradations,
		JournalTail:  tail,
	})
}

// monitorSlots — слоты генерации/эмбеддинга и внешние провайдеры. Ключи и адреса
// берутся из конфига; наружу ключи не уходят — только признак валидности.
func (sv *Service) monitorSlots() []monitorSlot {
	keys := readSettingsKeys(sv.SettingsTOMLPath)
	llm := readLLMSettings(sv.SettingsConfigPath, keys)
	limits := sv.latestLimits()
	slots := []monitorSlot{
		{
			Name:           "generation",
			Kind:           "slot",
			Online:         machineAlive(llm.Gen.Addr),
			KeyValid:       llm.Gen.KeySet,
			LimitRemaining: limits[generationProvider()],
			Addr:           llm.Gen.Addr,
		},
		{
			Name:     "embedding",
			Kind:     "slot",
			Online:   machineAlive(llm.Embed.Addr),
			KeyValid: llm.Embed.KeySet,
			Addr:     llm.Embed.Addr,
		},
	}
	for _, def := range readProviderCatalog(sv.ProvidersTOMLPath).Providers() {
		if def.Protocol == providercfg.ProtocolLocal || def.Name == "local" {
			continue
		}
		slots = append(slots, monitorSlot{
			Name:           def.Name,
			Kind:           "provider",
			KeyValid:       keys[def.Name] != "",
			LimitRemaining: limits[def.Name],
		})
	}
	return slots
}

// generationProvider — имя провайдера слота генерации из секции slots
// config.yaml; пусто — конфигурация не прочитана.
func generationProvider() string {
	root, _ := enginepath.Root()
	cfg, err := models.LoadSlotsConfig(filepath.Join(root, "config.yaml"))
	if err != nil {
		return ""
	}
	return string(cfg.Default)
}

// latestLimits — остаток лимита по провайдеру из последней записи журнала
// вызовов (поле limit_remaining ответа провайдера, FIX-4). Провайдер без
// остатка в журнале в карту не попадает.
func (sv *Service) latestLimits() map[string]string {
	out := map[string]string{}
	for _, rec := range models.ReadCalls(sv.ProviderUsagePath) {
		if rec.LimitRemaining == "" {
			continue
		}
		if rec.Provider != "" {
			out[rec.Provider] = rec.LimitRemaining
		}
		out[rec.Role] = rec.LimitRemaining
	}
	return out
}

// monitorRoles — метрики ролей из журнала вызовов (UI-09.6, FIX-4): вызовы,
// ошибки, их доля, среднее время ответа и момент последнего вызова. Роль без
// записей в журнале в блок не попадает.
func (sv *Service) monitorRoles() []monitorRole {
	type roleAgg struct {
		calls       int64
		errors      int64
		durationSum int64
		durationN   int64
		last        time.Time
	}
	order := []string{}
	aggs := map[string]*roleAgg{}
	for _, rec := range models.ReadCalls(sv.ProviderUsagePath) {
		a, ok := aggs[rec.Role]
		if !ok {
			a = &roleAgg{}
			aggs[rec.Role] = a
			order = append(order, rec.Role)
		}
		if rec.Calls > 0 {
			a.calls += rec.Calls
		} else {
			a.calls++
		}
		if rec.Error != "" {
			a.errors++
		}
		if rec.DurationMS > 0 {
			a.durationSum += rec.DurationMS
			a.durationN++
		}
		if ts, err := time.Parse(time.RFC3339, rec.TS); err == nil && ts.After(a.last) {
			a.last = ts
		}
	}
	out := make([]monitorRole, 0, len(order))
	for _, name := range order {
		a := aggs[name]
		role := monitorRole{
			Name:   name,
			Calls:  a.calls,
			Errors: a.errors,
		}
		if a.calls > 0 {
			role.ErrorPercent = math.Round(float64(a.errors)*1000/float64(a.calls)) / 10
		}
		if a.durationN > 0 {
			role.AvgResponseMS = math.Round(float64(a.durationSum)*10/float64(a.durationN)) / 10
		}
		if !a.last.IsZero() {
			role.LastCallAt = a.last.UTC().Format(time.RFC3339)
		}
		out = append(out, role)
	}
	return out
}

// monitorMachines — локальные машины генерации и эмбеддингов: жива/мертва по
// TCP-доступу; длина очереди не измеряется — поле помечено «нет данных»
// (живой счётчик очереди — предмет D-074).
func (sv *Service) monitorMachines() []monitorMachine {
	keys := readSettingsKeys(sv.SettingsTOMLPath)
	llm := readLLMSettings(sv.SettingsConfigPath, keys)
	return []monitorMachine{
		{Addr: llm.Gen.Addr, Alive: machineAlive(llm.Gen.Addr), Queue: monitorNoData},
		{Addr: llm.Embed.Addr, Alive: machineAlive(llm.Embed.Addr), Queue: monitorNoData},
	}
}

// machineAlive — доступен ли TCP-адрес локальной машины.
func machineAlive(addr string) bool {
	addr = normalizeAddr(addr)
	if addr == "" {
		return false
	}
	conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// normalizeAddr приводит ":port" к "127.0.0.1:port".
func normalizeAddr(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return ""
	}
	if host == "" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}

// journalRecord — одна JSON-строка журнала станка (подмножество journal.Logger).
type journalRecord struct {
	TS     string          `json:"ts"`
	Level  string          `json:"level"`
	Source string          `json:"source"`
	Event  string          `json:"event"`
	Fields []journal.Field `json:"fields"`
}

// readMonitorJournal читает журнал станка и возвращает счётчик деградаций хода
// (события turn.degraded, F-09.1) и хвост последних строк.
func (sv *Service) readMonitorJournal() (int64, []string) {
	data, err := os.ReadFile(sv.MonitorJournalPath)
	if err != nil {
		return 0, []string{}
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	var degradations int64
	for _, line := range lines {
		if line == "" {
			continue
		}
		var rec journalRecord
		if json.Unmarshal([]byte(line), &rec) != nil {
			continue
		}
		if rec.Event == journal.EventTurnDegraded {
			degradations++
		}
	}
	if len(lines) > monitorTailLines {
		lines = lines[len(lines)-monitorTailLines:]
	}
	tail := make([]string, 0, len(lines))
	for _, line := range lines {
		if line != "" {
			tail = append(tail, line)
		}
	}
	return degradations, tail
}
