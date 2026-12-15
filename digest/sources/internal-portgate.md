# Источники — internal/portgate

Машинная выжимка сырья для страницы модуля: блоки //-комментариев
файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии
дословные, с внутренними терминами; перевод на обычный язык — задача
автора страницы. Регенерация: bash scripts/digest-sources.sh internal/portgate.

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

// Socket — слушающий сокет процесса ядра или его ребёнка; Foreign — слушатель
// чужого процесса (D-211).
→ type Socket struct {

// Result — решение гейта.
→ type Result struct {

// Evaluate сверяет сокеты с белым списком без доступа к /proc — чистая функция,
// на ней построены тесты на фикстурах.
→ func Evaluate(wl Whitelist, sockets []Socket) Result {

			// D-211: чужой слушатель на порту белого списка займёт порт ядра —
			// отказ старта кодом 3; чужие сокеты вне списка гейту безразличны.
→ 			if _, ok := wl.ports[s.Addr.Port()]; ok {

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
		// Причина отказа пишется в журнал, а не остаётся только в коде возврата (D-137).
→ 		if logger != nil {

// LoadWhitelist читает секцию ports.whitelist из файла конфигурации. Запись,
// которую нельзя разобрать или которая не является loopback, — ошибка, а не
// молча выпавший порт: иначе список короче написанного (D-138).
→ func LoadWhitelist(path string) (Whitelist, error) {

// validateWhitelist отвергает записи, которые ParseWhitelist пропустил бы
// молча: имя хоста вместо адреса, опечатку или чужой (не-loopback) адрес.
→ func validateWhitelist(entries []string) error {
```

### internal/portgate/portgate_linux.go

```go
// collectLinux собирает слушающие сокеты процессов ядра и его детей, а также
// чужих TCP-слушателей на портах белого списка (D-211): читает /proc/net/tcp,
// tcp6, udp и udp6, оставляет записи со state LISTEN (0A) для TCP и
// привязанные, но не подключённые сокеты для UDP; inode каждого сокета
// привязывается к ядру или его детям через /proc/<pid>/fd (D-140).
→ func collectLinux() ([]Socket, error) {

// collectFromProc собирает сокеты из содержимого файлов /proc: свои — по
// списку inode ours, чужие TCP-слушатели — с флагом Foreign (D-211).
→ func collectFromProc(tcp, tcp6, udp, udp6 string, ours map[uint64]struct{}) []Socket {

// matchSockets объединяет записи /proc/net/tcp, tcp6, udp и udp6, оставляя
// сокеты, чей inode в ours.
→ func matchSockets(tcp, tcp6, udp, udp6 string, ours map[uint64]struct{}) []Socket {

// parseProcNet разбирает содержимое /proc/net/tcp или /proc/net/udp: для
// сокетов с inode из ours возвращает локальный адрес. Для TCP (listenOnly)
// берутся только строки со state LISTEN (0A); для UDP — только не подключённые
// сокеты (нулевой rem_address).
→ func parseProcNet(data string, ours map[uint64]struct{}, listenOnly bool) []netip.AddrPort {

// parseProcNetForeign разбирает содержимое /proc/net/tcp или tcp6: возвращает
// слушающие сокеты чужих процессов (inode вне ours) — по ним гейт узнаёт
// занятый порт белого списка (D-211).
→ func parseProcNetForeign(data string, ours map[uint64]struct{}) []netip.AddrPort {

// parseProcNetFilter разбирает /proc/net/tcp или /proc/net/udp, оставляя
// сокеты, для которых keep(inode) истинно.
→ func parseProcNetFilter(data string, listenOnly bool, keep func(uint64) bool) []netip.AddrPort {

		// f[0]=слот, f[1]=local_address, f[2]=rem_address, f[3]=state, f[9]=inode.
→ 		if len(f) < 10 {

// isZeroAddrPort сообщает, что адрес нулевой: у UDP нет состояния LISTEN,
// поэтому слушающим считается привязанный и не подключённый сокет.
→ func isZeroAddrPort(field string) bool {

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
// netstatTimeout — предел ожидания netstat: зависший netstat не должен вешать
// старт станка (D-139).
→ const netstatTimeout = 15 * time.Second

// collectWindows собирает слушающие сокеты процессов ядра и его детей через
// `netstat -ano`. Состояние TCP не сверяется с локализованной строкой: слушающий
// сокет — тот, чей удалённый адрес нулевой; строки UDP берутся целиком (D-139,
// D-140).
→ func collectWindows() ([]Socket, error) {

		// TCP <local> <remote> <state> <pid>; UDP <local> <remote> <pid>.
→ 		var pidField string

// isZeroEndpoint сообщает, что удалённый адрес нулевой (netstat печатает
// 0.0.0.0:0, [::]:0 или *:* в зависимости от семьи и версии).
→ func isZeroEndpoint(s string) bool {

// ourPIDs — множество PID ядра и его детей (по дереву процессов Toolhelp).
→ func ourPIDs() map[uint32]struct{} {

// descendantOfWin сообщает, является ли pid потомком root (по цепочке PPID).
→ func descendantOfWin(pid, root uint32, parents map[uint32]uint32) bool {
```

## История коммитов (5)

- T-37-16 Портовый гейт: чужие слушатели (D-211)
- T-31-02 Порт-гейт: повторная проверка, причины отказа, белый список, Windows, UDP
- T-30-01 Семь секций config.yaml — на configyaml
- T-01-12 Порт-гейт при старте
- T-01-02: package layout, import direction, ARCHITECTURE.md contracts (F-12.1, F-12.6)
