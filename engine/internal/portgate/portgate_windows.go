//go:build windows

package portgate

import (
	"context"
	"net/netip"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func init() {
	platformCollect = collectWindows
}

// netstatTimeout — предел ожидания netstat: зависший netstat не должен вешать
// старт станка (D-139).
const netstatTimeout = 15 * time.Second

// collectWindows собирает слушающие сокеты процессов ядра и его детей через
// `netstat -ano`. Состояние TCP не сверяется с локализованной строкой: слушающий
// сокет — тот, чей удалённый адрес нулевой; строки UDP берутся целиком (D-139,
// D-140).
func collectWindows() ([]Socket, error) {
	ours := ourPIDs()

	ctx, cancel := context.WithTimeout(context.Background(), netstatTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "netstat", "-ano").Output()
	if err != nil {
		return nil, err
	}

	var sockets []Socket
	for _, line := range strings.Split(string(out), "\r\n") {
		f := strings.Fields(line)
		if len(f) < 4 || !isZeroEndpoint(f[2]) {
			continue
		}
		// TCP <local> <remote> <state> <pid>; UDP <local> <remote> <pid>.
		var pidField string
		switch f[0] {
		case "TCP":
			if len(f) < 5 {
				continue
			}
			pidField = f[4]
		case "UDP":
			pidField = f[3]
		default:
			continue
		}
		pid, err := strconv.ParseUint(pidField, 10, 32)
		if err != nil {
			continue
		}
		if _, ok := ours[uint32(pid)]; !ok {
			continue
		}
		ap, err := netip.ParseAddrPort(f[1])
		if err != nil {
			continue
		}
		sockets = append(sockets, Socket{Addr: ap})
	}
	return sockets, nil
}

// isZeroEndpoint сообщает, что удалённый адрес нулевой (netstat печатает
// 0.0.0.0:0, [::]:0 или *:* в зависимости от семьи и версии).
func isZeroEndpoint(s string) bool {
	return s == "0.0.0.0:0" || s == "[::]:0" || s == "*:*"
}

// ourPIDs — множество PID ядра и его детей (по дереву процессов Toolhelp).
func ourPIDs() map[uint32]struct{} {
	root := uint32(os.Getpid())
	ours := map[uint32]struct{}{root: {}}

	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return ours
	}
	defer windows.CloseHandle(snapshot)

	parents := map[uint32]uint32{}
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err = windows.Process32First(snapshot, &pe); err != nil {
		return ours
	}
	for {
		parents[pe.ProcessID] = pe.ParentProcessID
		if err = windows.Process32Next(snapshot, &pe); err != nil {
			break
		}
	}

	for pid := range parents {
		if descendantOfWin(pid, root, parents) {
			ours[pid] = struct{}{}
		}
	}
	return ours
}

// descendantOfWin сообщает, является ли pid потомком root (по цепочке PPID).
func descendantOfWin(pid, root uint32, parents map[uint32]uint32) bool {
	for i := 0; i < 64; i++ {
		if pid == root {
			return true
		}
		ppid, ok := parents[pid]
		if !ok || ppid == 0 || ppid == pid {
			return false
		}
		pid = ppid
	}
	return false
}
