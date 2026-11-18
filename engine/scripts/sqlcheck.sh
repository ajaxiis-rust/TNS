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
set -euo pipefail

cd "$(dirname "$0")/.."

prod_only=0
case "${1:-}" in
  --prod) prod_only=1 ;;
  -h|--help) sed -n '2,14p' "$0"; exit 0 ;;
  "") ;;
  *) echo "неизвестный аргумент: $1" >&2; exit 2 ;;
esac

for tool in sqlite3 awk sed; do
  command -v "$tool" >/dev/null || { echo "нет $tool в PATH" >&2; exit 1; }
done

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# 1. Схема: три базы, к каждой подключена shared — как в рантайме.
# Таблицу учёта миграций движок создаёт сам (internal/db/migrate.go).
migrations_ddl="CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER NOT NULL, name TEXT NOT NULL, applied_at TEXT NOT NULL, PRIMARY KEY (version, name))"
# Легаси-таблица существует только внутри ensureMigrationsTable: движок
# переименовывает schema_migrations перед переносом строк.
legacy_ddl="CREATE TABLE IF NOT EXISTS schema_migrations_legacy (version INTEGER NOT NULL, name TEXT NOT NULL, applied_at TEXT NOT NULL)"
for family in base literary world; do
  db="$work/$family.db"
  sqlite3 "$db" "$migrations_ddl"
  sqlite3 "$db" "$legacy_ddl"
  for f in internal/db/schema/"$family"/*.sql; do sqlite3 "$db" < "$f"; done
  for f in internal/db/schema/shared/*.sql; do sqlite3 "$db" < "$f"; done
done

# 2. SQL-литералы из Go-кода.
if [ "$prod_only" = 1 ]; then
  find . -name '*.go' -not -name '*_test.go' -not -path './.gograph/*' | sort > "$work/files"
else
  find . -name '*.go' -not -path './.gograph/*' | sort > "$work/files"
fi
xargs -a "$work/files" awk -f scripts/sqlcheck.awk > "$work/raw.tsv"

# 3. Дедупликация. Шаблоны Sprintf и обрывки выражений не проверяем.
awk -F'\t' '
  $3 ~ /%[sdvq]/ { next }
  seen[$3]++ { next }
  { printf "%s\t%s\t%s\n", $1, $2, $3 }
' "$work/raw.tsv" > "$work/stmts.tsv"

total=$(wc -l < "$work/stmts.tsv")

# 4. EXPLAIN в каждой базе: один процесс на базу, ошибки приходят с номером строки.
awk -F'\t' '{ print "EXPLAIN " $3 ";" }' "$work/stmts.tsv" > "$work/check.sql"
: > "$work/errors"
for family in base literary world; do
  sqlite3 "$work/$family.db" < "$work/check.sql" >/dev/null 2> "$work/$family.err" || true
  sed -n "s/^Error: near line \([0-9]\+\).*/\1/p" "$work/$family.err" \
    | sort -u | sed "s/$/\t$family/" >> "$work/errors"
done

# 5. Живой запрос — тот, что готовится хотя бы в одной базе.
cut -f1 "$work/errors" | sort -n | uniq -c | awk '$1 >= 3 { print $2 }' > "$work/dead"

dead=$(wc -l < "$work/dead")
echo "проверено запросов: $total"
echo "проблем: $dead"

if [ "$dead" -gt 0 ]; then
  while read -r n; do
    [ -z "$n" ] && continue
    IFS=$'\t' read -r file line sql < <(sed -n "${n}p" "$work/stmts.tsv")
    # Сообщение «нет такой таблицы» значит лишь, что запрос адресован другой
    # базе; содержательнее ошибка той базы, где таблица есть.
    msgs=$(grep -h "near line $n:" "$work"/base.err "$work"/literary.err "$work"/world.err 2>/dev/null \
           | sed 's/.*in prepare, //; s/ ([0-9]*)$//' | sort -u)
    err=$(printf '%s\n' "$msgs" | grep -v 'no such table' | head -1)
    [ -z "$err" ] && err=$(printf '%s\n' "$msgs" | head -1)
    printf '\n%s:%s\n  %s\n  %s\n' "$file" "$line" "$sql" "$err"
  done < "$work/dead"
  exit 1
fi

echo "Sprintf-шаблоны (internal/db/writers.go и подобные) статически не проверяются."
