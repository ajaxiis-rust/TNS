# Извлекает SQL-литералы из Go-файлов.
# Вход: Go-файлы (аргументами или списком в stdin).
# Выход: строки "файл<TAB>строка<TAB>SQL" (SQL — в одну строку, пробелы схлопнуты).
#
# Литералы Go двух видов: raw (`...`) может тянуться через строки,
# interpreted ("...") живёт в одной строке с экранированием.
BEGIN { inraw = 0; buf = ""; sline = 0 }

# Похоже ли на SQL, а не на имя теста вроде "INSERT narratives на read-only".
# Отсекаем прозу по обязательным частям оператора.
function sqlish(s,    q, t) {
  gsub(/^[ \t\r\n]+/, "", s)
  # Обрывок конкатенации: литерал кончается посреди выражения.
  if (s ~ /(\(|,|=)[ \t\r\n]*$/) return 0
  if (s ~ /[ \t\r\n](AND|OR|IN|WHERE|FROM|SET|VALUES|INTO|SELECT|UPDATE|JOIN|ON)[ \t\r\n]*$/) return 0
  # Незакрытая кавычка — осколок склейки вида `SELECT * FROM "` + имя + `"`.
  t = s
  gsub(/''/, "", t)
  q = gsub(/"/, "", t)
  if (q % 2 == 1) return 0
  q = gsub(/'/, "", t)
  if (q % 2 == 1) return 0
  if (s ~ /^SELECT[ \t\r\n]/)
    return s ~ /[ \t\r\n]FROM[ \t\r\n(]/ || s ~ /^SELECT[ \t\r\n]+(1|\?|EXISTS|last_insert_rowid)[ \t\r\n]*$/
  if (s ~ /^(INSERT|REPLACE)([ \t\r\n]+OR[ \t\r\n]+[A-Z]+)?[ \t\r\n]+INTO[ \t\r\n]/)
    return s ~ /[ \t\r\n](VALUES|SELECT|SET)[ \t\r\n(]/
  if (s ~ /^UPDATE[ \t\r\n]/)
    return s ~ /[ \t\r\n]SET[ \t\r\n]/
  if (s ~ /^DELETE[ \t\r\n]+FROM[ \t\r\n]/)
    return 1
  if (s ~ /^WITH[ \t\r\n]/)
    return s ~ /SELECT/
  return 0
}

function emit(s, file, line) {
  gsub(/[ \t\r\n]+/, " ", s)
  sub(/^ /, "", s); sub(/ $/, "", s)
  if (sqlish(s)) printf "%s\t%d\t%s\n", file, line, s
}

function close_raw(rest, file,    p) {
  p = index(rest, "`")
  if (p == 0) { buf = buf " " rest; return "" }
  buf = buf " " substr(rest, 1, p - 1)
  emit(buf, file, sline)
  inraw = 0; buf = ""
  return substr(rest, p + 1)
}

function scan(rest, file, ln,    b, q, after, p, i, c, out, esc) {
  while (length(rest) > 0) {
    b = index(rest, "`"); q = index(rest, "\"")
    if (b == 0 && q == 0) return
    if (b > 0 && (q == 0 || b < q)) {
      after = substr(rest, b + 1)
      p = index(after, "`")
      if (p == 0) { inraw = 1; buf = after; sline = ln; return }
      emit(substr(after, 1, p - 1), file, ln)
      rest = substr(after, p + 1)
      continue
    }
    after = substr(rest, q + 1)
    out = ""; esc = 0; p = 0
    for (i = 1; i <= length(after); i++) {
      c = substr(after, i, 1)
      if (esc) { out = out ((c == "n") ? " " : c); esc = 0; continue }
      if (c == "\\") { esc = 1; continue }
      if (c == "\"") { p = i; break }
      out = out c
    }
    if (p == 0) return
    emit(out, file, ln)
    rest = substr(after, p + 1)
  }
}

{
  file = FILENAME
  if (inraw) {
    rest = close_raw($0, file)
    if (inraw) next
    scan(rest, file, FNR)
    next
  }
  scan($0, file, FNR)
}
