# Источники — internal/portgate

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/portgate.
Дерево: ebc65ae digest/ledger: P26 закрыта — реестр обнулён (D-092…D-094/D-098/D-100/D-101), гейт пустой открытой секции

## Комментарии кода

### internal/portgate/doc.go

```go
// Package portgate — порт-гейт при старте — слушающие сокеты ядра сверяются с белым списком портов (T-01-12).
→ package portgate
```

### internal/portgate/portgate.go

```go
// Package portgate — порт-гейт при старте — слушающие сокеты ядра сверяются с белым списком портов (T-01-12).
→ package portgate

// ExitDeny — код возврата ядра при отказе старта из-за чужого слушающего сокета (T-01-12, шаг 2).
→ const ExitDeny = 3

// ErrDenied — слушающий сокет не на loopback или порт вне белого списка.
→ var ErrDenied = errors.New("portgate: denied listening socket")

// Whitelist — белый список портов ядра. Сокет допускается, если адрес loopback
// (127.0.0.0/8 или ::1) и порт есть в списке.
→ type Whitelist struct {

// ParseWhitelist собирает белый список из записей "host:port" секции
// ports.whitelist. Хост обязан быть loopback: не-loopback запись в список не
// попадает — чужой адрес никогда не разрешается.
→ func ParseWhitelist(entries []string) Whitelist {

// Allows сообщает, допустим ли адрес: loopback и порт в белом списке.
→ func (w Whitelist) Allows(addr netip.AddrPort) bool {

// Socket — слушающий сокет процесса ядра или его ребёнка.
→ type Socket struct {

// Result — решение гейта.
→ type Result struct {

// Evaluate сверяет сокеты с белым списком без доступа к /proc — чистая функция,
// на ней построены тесты на фикстурах.
→ func Evaluate(wl Whitelist, sockets []Socket) Result {

// platformCollect — сборщик слушающих сокетов текущей платформы. Подменяется
// в portgate_linux.go и portgate_windows.go; на иных платформах старт запрещён
// (закрыт по отказу).
→ var platformCollect = func() ([]Socket, error) {

// Run собирает слушающие сокеты платформы, сверяет с белым списком, пишет
// отказы в журнал и возвращает код выхода (0 — старт, ExitDeny — отказ).
→ func Run(wl Whitelist, logger *journal.Logger) int {

// run — проверка с инжектируемым сборщиком сокетов (тесты подают фикстуры).
→ func run(wl Whitelist, logger *journal.Logger, collectFn func() ([]Socket, error)) int {

		// Гейт не смог прочитать сокеты — старт запрещён (закрыт по отказу).
→ 		return ExitDeny

// LoadWhitelist читает секцию ports.whitelist из файла конфигурации.
→ func LoadWhitelist(path string) (Whitelist, error) {

// readWhitelist разбирает топ-ключ `ports:`, внутри — список `whitelist:`.
→ func readWhitelist(path string) ([]string, error) {
```

### internal/portgate/portgate_linux.go

```go
// collectLinux собирает слушающие сокеты процессов ядра и его детей: читает
// /proc/net/tcp и /proc/net/tcp6, оставляет записи со state LISTEN (0A), чей
// inode принадлежит ядру или его детям (привязка через /proc/<pid>/fd).
→ func collectLinux() ([]Socket, error) {

// matchSockets объединяет записи /proc/net/tcp и /proc/net/tcp6, оставляя
// слушающие сокеты, чей inode в ours.
→ func matchSockets(tcp, tcp6 string, ours map[uint64]struct{}) []Socket {

// parseProcNet разбирает содержимое /proc/net/tcp или /proc/net/tcp6: для строк
// со state LISTEN (0A), чей inode есть в ours, возвращает локальный адрес.
→ func parseProcNet(data string, ours map[uint64]struct{}) []netip.AddrPort {

		// f[0]=слот, f[1]=local_address, f[2]=rem_address, f[3]=state, f[9]=inode.
→ 		if len(f) < 10 || f[3] != "0A" {

// parseLocalAddr разбирает "local_address" из /proc/net/tcp: HEXIP:HEXPORT.
→ func parseLocalAddr(field string) (netip.AddrPort, error) {

// decodeHexIP переводит hex-строку IP из /proc/net/tcp в байты в сетевом порядке.
// IPv4: 8 hex-цифр, байты в обратном порядке (хост little-endian). IPv6: 32
// hex-цифры, четыре 32-битных слова, каждое в обратном порядке байтов.
→ func decodeHexIP(s string) ([]byte, error) {

// ourInodes — множество inode сокетов, принадлежащих ядру и его детям.
→ func ourInodes() map[uint64]struct{} {

// descendantOf сообщает, является ли pid потомком root (по цепочке PPID).
→ func descendantOf(pid, root int) bool {

// parentOf читает PPID из /proc/<pid>/stat (поле после закрывающей скобки).
→ func parentOf(pid int) int {

// collectFDInodes читает симлинки /proc/<pid>/fd/* → socket:[inode].
→ func collectFDInodes(pid int, ours map[uint64]struct{}) {
```

### internal/portgate/portgate_windows.go

```go
// collectWindows собирает слушающие сокеты процессов ядра и его детей через `netstat -ano`.
→ func collectWindows() ([]Socket, error) {

		// TCP <local> <remote> <state> <pid>.
→ 		if len(f) < 5 || f[0] != "TCP" || f[3] != "LISTENING" {

// ourPIDs — множество PID ядра и его детей (по дереву процессов Toolhelp).
→ func ourPIDs() map[uint32]struct{} {

// descendantOfWin сообщает, является ли pid потомком root (по цепочке PPID).
→ func descendantOfWin(pid, root uint32, parents map[uint32]uint32) bool {
```

## История коммитов (2)

- T-01-12 Порт-гейт при старте
- T-01-02: package layout, import direction, ARCHITECTURE.md contracts (F-12.1, F-12.6)
