// Package portgate — порт-гейт при старте — слушающие сокеты ядра сверяются с белым списком портов (T-01-12).
package portgate

import (
	"errors"
	"fmt"
	"net/netip"
	"strings"

	"tns65/internal/configyaml"
	"tns65/internal/journal"
)

// ExitDeny — код возврата ядра при отказе старта из-за чужого слушающего сокета (T-01-12, шаг 2).
const ExitDeny = 3

// ErrDenied — слушающий сокет не на loopback или порт вне белого списка.
var ErrDenied = errors.New("portgate: denied listening socket")

// Whitelist — белый список портов ядра. Сокет допускается, если адрес loopback
// (127.0.0.0/8 или ::1) и порт есть в списке.
type Whitelist struct {
	ports map[uint16]struct{}
}

// ParseWhitelist собирает белый список из записей "host:port" секции
// ports.whitelist. Хост обязан быть loopback: не-loopback запись в список не
// попадает — чужой адрес никогда не разрешается.
func ParseWhitelist(entries []string) Whitelist {
	w := Whitelist{ports: make(map[uint16]struct{})}
	for _, e := range entries {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		ap, err := netip.ParseAddrPort(e)
		if err != nil || !ap.Addr().IsLoopback() {
			continue
		}
		w.ports[ap.Port()] = struct{}{}
	}
	return w
}

// Allows сообщает, допустим ли адрес: loopback и порт в белом списке.
func (w Whitelist) Allows(addr netip.AddrPort) bool {
	if !addr.Addr().IsLoopback() {
		return false
	}
	_, ok := w.ports[addr.Port()]
	return ok
}

// Socket — слушающий сокет процесса ядра или его ребёнка; Foreign — слушатель
// чужого процесса (D-211).
type Socket struct {
	Addr    netip.AddrPort
	Foreign bool
}

// Result — решение гейта.
type Result struct {
	Code   int      // 0 — старт разрешён, ExitDeny — отказ.
	Denied []Socket // сокеты-нарушители.
}

// Evaluate сверяет сокеты с белым списком без доступа к /proc — чистая функция,
// на ней построены тесты на фикстурах.
func Evaluate(wl Whitelist, sockets []Socket) Result {
	res := Result{}
	for _, s := range sockets {
		if s.Foreign {
			// D-211: чужой слушатель на порту белого списка займёт порт ядра —
			// отказ старта кодом 3; чужие сокеты вне списка гейту безразличны.
			if _, ok := wl.ports[s.Addr.Port()]; ok {
				res.Denied = append(res.Denied, s)
			}
			continue
		}
		if !wl.Allows(s.Addr) {
			res.Denied = append(res.Denied, s)
		}
	}
	if len(res.Denied) > 0 {
		res.Code = ExitDeny
	}
	return res
}

// platformCollect — сборщик слушающих сокетов текущей платформы. Подменяется
// в portgate_linux.go и portgate_windows.go; на иных платформах старт запрещён
// (закрыт по отказу).
var platformCollect = func() ([]Socket, error) {
	return nil, ErrDenied
}

// Run собирает слушающие сокеты платформы, сверяет с белым списком, пишет
// отказы в журнал и возвращает код выхода (0 — старт, ExitDeny — отказ).
func Run(wl Whitelist, logger *journal.Logger) int {
	return run(wl, logger, platformCollect)
}

// run — проверка с инжектируемым сборщиком сокетов (тесты подают фикстуры).
func run(wl Whitelist, logger *journal.Logger, collectFn func() ([]Socket, error)) int {
	sockets, err := collectFn()
	if err != nil {
		// Гейт не смог прочитать сокеты — старт запрещён (закрыт по отказу).
		// Причина отказа пишется в журнал, а не остаётся только в коде возврата (D-137).
		if logger != nil {
			_ = logger.Event("portgate", journal.EventPortgateDeny,
				journal.Field{Key: "error", Value: err.Error()})
		}
		return ExitDeny
	}
	res := Evaluate(wl, sockets)
	for _, s := range res.Denied {
		if logger != nil {
			_ = logger.Event("portgate", journal.EventPortgateDeny,
				journal.Field{Key: "addr", Value: s.Addr.String()})
		}
	}
	return res.Code
}

// LoadWhitelist читает секцию ports.whitelist из файла конфигурации. Запись,
// которую нельзя разобрать или которая не является loopback, — ошибка, а не
// молча выпавший порт: иначе список короче написанного (D-138).
func LoadWhitelist(path string) (Whitelist, error) {
	sec, err := configyaml.Load(path, "ports")
	if err != nil {
		return Whitelist{}, err
	}
	entries := sec.List("whitelist")
	if err := validateWhitelist(entries); err != nil {
		return Whitelist{}, err
	}
	return ParseWhitelist(entries), nil
}

// validateWhitelist отвергает записи, которые ParseWhitelist пропустил бы
// молча: имя хоста вместо адреса, опечатку или чужой (не-loopback) адрес.
func validateWhitelist(entries []string) error {
	for _, e := range entries {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		ap, err := netip.ParseAddrPort(e)
		if err != nil {
			return fmt.Errorf("portgate: запись ports.whitelist %q: %w", e, err)
		}
		if !ap.Addr().IsLoopback() {
			return fmt.Errorf("portgate: запись ports.whitelist %q не loopback", e)
		}
	}
	return nil
}
