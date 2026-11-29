#!/usr/bin/env bash
# sqlcheck.sh — сверка статических SQL-запросов со схемой баз.
#
# Собирает временные базы из миграций (base/literary/world + shared),
# вынимает SQL-литералы из Go-кода и готовит каждый запрос через EXPLAIN.
# Запрос считается живым, если готовится хотя бы в одной базе.
#
#   scripts/sqlcheck.sh           — production и тесты
#   scripts/sqlcheck.sh --prod    — только production-файлы
#
# Ловит расхождение «код ↔ схема»: удалённую таблицу, переименованную
# колонку, неверный набор полей в INSERT.
# Запросы, собранные через fmt.Sprintf, статически не проверяются — они
# считаются в строке «шаблоны».
# Схему собирает встроенный Python (модуль sqlite3): внешний sqlite3 не нужен.
set -uo pipefail

cd "$(dirname "$0")/.."

prod_only=0
case "${1:-}" in
  --prod) prod_only=1 ;;
  -h|--help) sed -n '2,15p' "$0"; exit 0 ;;
  "") ;;
  *) echo "неизвестный аргумент: $1" >&2; exit 2 ;;
esac

for tool in python3 awk sed; do
  command -v "$tool" >/dev/null || { echo "нет $tool в PATH" >&2; exit 1; }
done
python3 -c 'import sqlite3' 2>/dev/null || { echo "у python3 нет модуля sqlite3" >&2; exit 1; }

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# 1. SQL-литералы из Go-кода.
if [ "$prod_only" = 1 ]; then
  find . -name '*.go' -not -name '*_test.go' -not -path './.gograph/*' | sort > "$work/files"
else
  find . -name '*.go' -not -path './.gograph/*' | sort > "$work/files"
fi
xargs -a "$work/files" awk -f scripts/sqlcheck.awk > "$work/raw.tsv"

# Таблицы, которые тесты создают или переименовывают сами (фикстуры).
xargs -a "$work/files" grep -hoE '(CREATE[[:space:]]+TABLE([[:space:]]+IF[[:space:]]+NOT[[:space:]]+EXISTS)?|RENAME[[:space:]]+TO)[[:space:]]+[A-Za-z_][A-Za-z0-9_]*' 2>/dev/null \
  | awk '{ print $NF }' | sort -u > "$work/fixtures.txt" || true

# 2. Дедупликация. Шаблоны Sprintf и обрывки выражений не проверяем.
awk -F'\t' '
  $3 ~ /%[sdvq]/ { next }
  seen[$3]++ { next }
  { printf "%s\t%s\t%s\n", $1, $2, $3 }
' "$work/raw.tsv" > "$work/stmts.tsv"

total=$(wc -l < "$work/stmts.tsv")

# 3. Схема и EXPLAIN. Таблицу учёта миграций движок создаёт сам
# (internal/db/migrate.go); легаси-таблица существует только внутри
# ensureMigrationsTable — движок переименовывает её перед переносом строк.
python3 - "$work/stmts.tsv" "$work/fixtures.txt" "$work/errors.tsv" "$work/skipped" <<'PY' || exit 1
import pathlib
import re
import sqlite3
import sys

stmts_path, fixtures_path, errors_path, skipped_path = sys.argv[1:5]
stmts = []
with open(stmts_path, encoding="utf-8") as f:
    for line in f:
        line = line.rstrip("\n")
        if not line:
            continue
        parts = line.split("\t", 2)
        if len(parts) != 3:
            continue
        stmts.append(parts)

schema = pathlib.Path("internal/db/schema")
families = ("base", "literary", "world")
migrations = ("CREATE TABLE IF NOT EXISTS schema_migrations "
              "(version INTEGER NOT NULL, name TEXT NOT NULL, applied_at TEXT NOT NULL, "
              "PRIMARY KEY (version, name))")
legacy = ("CREATE TABLE IF NOT EXISTS schema_migrations_legacy "
          "(version INTEGER NOT NULL, name TEXT NOT NULL, applied_at TEXT NOT NULL)")

conns = {}
for family in families:
    con = sqlite3.connect(":memory:")
    con.executescript(migrations)
    con.executescript(legacy)
    for sub in (family, "shared"):
        for path in sorted((schema / sub).glob("*.sql")):
            con.executescript(path.read_text(encoding="utf-8"))
    conns[family] = con

def bind_count(sql):
    # Python готовит и связывает одним вызовом, поэтому числу ? нужны значения.
    # Литералы и комментарии вырезаются: ? в тексте — не параметр.
    clean = re.sub(r"'(?:[^']|'')*'", "''", sql)
    clean = re.sub(r"--[^\n]*", "", clean)
    # Счёт по правилу SQLite: ?NNN задаёт номер, простой ? получает следующий.
    count = 0
    for digits in re.findall(r"\?(\d*)", clean):
        count = max(count, int(digits)) if digits else count + 1
    return count


# Тесты строят фикстуры сами: переименовывают schema_migrations, создают
# временные таблицы вроде player_atlas_old. Запросы к таким таблицам — не
# расхождение со схемой, а часть сценария теста; они считаются в «фикстурах».
fixtures = set()
with open(fixtures_path, encoding="utf-8") as f:
    fixtures.update(line.strip() for line in f if line.strip())
schema_tables = set()
for con in conns.values():
    schema_tables.update(row[0] for row in con.execute(
        "SELECT name FROM sqlite_master WHERE type = 'table'"))
fixtures -= schema_tables

def binds_fixture(path, sql):
    if not path.endswith("_test.go"):
        return False
    return any(re.search(r"\b%s\b" % re.escape(name), sql) for name in fixtures)


dead = []
skipped = 0
for idx, (path, line, sql) in enumerate(stmts):
    if binds_fixture(path, sql):
        skipped += 1
        continue
    messages = {}
    binds = (None,) * bind_count(sql)
    for family in families:
        try:
            conns[family].execute("EXPLAIN " + sql, binds)
        except sqlite3.Error as exc:
            messages[family] = str(exc)
    if len(messages) < len(families):
        continue
    # «Нет такой таблицы» значит лишь, что запрос адресован другой базе;
    # содержательнее ошибка той базы, где таблица есть.
    useful = [m for m in messages.values() if "no such table" not in m]
    err = useful[0] if useful else next(iter(messages.values()))
    dead.append((path, line, sql, err))

with open(errors_path, "w", encoding="utf-8") as f:
    for path, line, sql, err in dead:
        f.write("%s\t%s\t%s\t%s\n" % (path, line, sql, err))
with open(skipped_path, "w", encoding="utf-8") as f:
    f.write("%d\n" % skipped)
PY

dead=$(wc -l < "$work/errors.tsv")
skipped=$(cat "$work/skipped")
echo "проверено запросов: $total"
echo "проблем: $dead"
echo "фикстуры тестов (таблицы теста, не схемы) не сверялись: $skipped"

if [ "$dead" -gt 0 ]; then
  while IFS=$'\t' read -r file line sql err; do
    printf '\n%s:%s\n  %s\n  %s\n' "$file" "$line" "$sql" "$err"
  done < "$work/errors.tsv"
  exit 1
fi

echo "Sprintf-шаблоны (internal/db/writers.go и подобные) статически не проверяются."
