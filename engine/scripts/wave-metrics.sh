#!/usr/bin/env bash
set -uo pipefail

# Метрики выхода волны T-14-23…T-14-28 (T-14-30). Запуск:
#   bash scripts/wave-metrics.sh <literary.db> [alias-acceptance.json]
# База открывается только на чтение, фикстура по умолчанию —
# internal/deepread/testdata/alias-acceptance.json. Печатает: карточки-отчества,
# карточки-нарицательные (стоп-лист построек T-14-26), удержание имён
# «Надежда/Вера/Роза», проход по фикстуре (merge-пары слиты, reject-пары
# раздельны, ложных слияний 0) и время пересборки книг по forge_log kind='cast'.
# Слияние видно по алиасу на старшей карточке или статусу merged у младшей.
# Отчества и нарицательные — замер: их цель задаёт пересборка карт, а не гейт.
# Код возврата: 0 — приёмка алиасов пройдена, 1 — провалена (merge-пара не
# слита или reject-пара слита), 2 — ошибка запуска.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)"
DB="${1:-}"
FIXTURE="${2:-$SCRIPT_DIR/../internal/deepread/testdata/alias-acceptance.json}"

if [ -z "$DB" ]; then
    echo "usage: $0 <literary.db> [alias-acceptance.json]" >&2
    exit 2
fi
[ -f "$DB" ] || { echo "wave-metrics: нет базы: $DB" >&2; exit 2; }
[ -f "$FIXTURE" ] || { echo "wave-metrics: нет фикстуры: $FIXTURE" >&2; exit 2; }
for tool in sqlite3 jq; do
    command -v "$tool" >/dev/null 2>&1 || { echo "wave-metrics: нужен $tool" >&2; exit 2; }
done

sql() { sqlite3 -readonly -noheader -separator '|' "$DB" "$1"; }

# fmt_dur <секунды> — длительность в минутах и секундах.
fmt_dur() {
    local s="$1"
    if [ "$s" -lt 60 ]; then
        printf '%d с' "$s"
    else
        printf '%d мин %d с' $((s / 60)) $((s % 60))
    fi
}

if ! head="$(sql "SELECT count(*) FROM book_character;")"; then
    echo "wave-metrics: база не читается как literary.db: $DB" >&2
    exit 2
fi

echo "== метрики волны T-14-23…T-14-28 (T-14-30) =="
echo "база: $DB"
echo "фикстура: $FIXTURE"
echo "книг: $(sql "SELECT count(*) FROM book;"), карточек героев: $head"
echo

# 1. Отчества: отдельные карточки на -ович/-евич/-ич.
pat_rows="$(sql "SELECT book_id, name, mentions, status FROM book_character
                 WHERE instr(name, ' ') = 0
                   AND (name LIKE '%ович' OR name LIKE '%евич' OR name LIKE '%ич')
                 ORDER BY book_id, mentions DESC;")"
pat_n=0
if [ -n "$pat_rows" ]; then
    pat_n="$(printf '%s\n' "$pat_rows" | wc -l)"
fi
echo "карточки-отчества (отдельные карточки на -ович/-евич/-ич): $pat_n"
if [ -n "$pat_rows" ]; then
    printf '%s\n' "$pat_rows" | while IFS='|' read -r b n m s; do
        echo "   кн.$b: $n — $m упом., статус $s"
    done
fi

# 2. Нарицательные: стоп-лист построек T-14-26 в падежных вариантах имени.
STOP=(Собор собор Богоматерь богоматерь Богоматери богоматери Церковь церковь
      Монастырь монастырь Дворец дворец Замок замок)
in_list=""
for w in "${STOP[@]}"; do
    in_list="${in_list:+$in_list,}'$w'"
done
noun_rows="$(sql "SELECT book_id, name, mentions FROM book_character
                  WHERE status <> 'merged' AND name IN ($in_list)
                  ORDER BY book_id, mentions DESC;")"
noun_n=0
if [ -n "$noun_rows" ]; then
    noun_n="$(printf '%s\n' "$noun_rows" | wc -l)"
fi
echo "карточки-нарицательные (стоп-лист построек): $noun_n"
if [ -n "$noun_rows" ]; then
    printf '%s\n' "$noun_rows" | while IFS='|' read -r b n m; do
        echo "   кн.$b: $n — $m упом."
    done
fi

# 3. Удержание имён: карточка жива и не ушла в чужую (merged).
ret_rows="$(sql "SELECT name, sum(status <> 'merged'), sum(status = 'merged')
                 FROM book_character
                 WHERE name IN ('Надежда', 'Вера', 'Роза')
                 GROUP BY name;")"
echo "удержание имён (карточек / из них слитых):"
for n in Надежда Вера Роза; do
    line="$(printf '%s\n' "$ret_rows" | awk -F'|' -v n="$n" '$1 == n {print $2 "|" $3}')"
    if [ -z "$line" ]; then
        echo "   $n: 0 / 0"
    else
        echo "   $n: ${line%%|*} / ${line##*|}"
    fi
done
echo "   (ноль — карточки такого имени в базе нет; удержание сравнивается с прошлым замером)"

# 4. Приёмка алиасов по фикстуре: merge-пара слита, reject-пара раздельна.
jq_prog="$(cat <<'JQ'
def sq: "'" + (gsub("'"; "''")) + "'";
.pairs[] | "(\(.book),\(.senior|sq),\(.junior|sq),\(.verdict|sq))"
JQ
)"
values="$(jq -r "$jq_prog" "$FIXTURE" | paste -sd, -)"
if [ -z "$values" ]; then
    echo "wave-metrics: фикстура без пар: $FIXTURE" >&2
    exit 2
fi

pair_sql="$(cat <<SQL
WITH pairs(book, senior, junior, verdict) AS (VALUES $values)
SELECT p.book, p.senior, p.junior, p.verdict,
       (SELECT count(*) FROM book_character s
         WHERE s.book_id = p.book AND s.name = p.senior),
       (SELECT count(*) FROM book_character j
         WHERE j.book_id = p.book AND j.name = p.junior),
       (SELECT count(*) FROM book_character s, book_character j
         WHERE s.book_id = p.book AND j.book_id = p.book
           AND s.name = p.senior AND j.name = p.junior
           AND (j.status = 'merged'
                OR instr(s.aliases, '"' || p.junior || '"') > 0
                OR instr(j.aliases, '"' || p.senior || '"') > 0))
FROM pairs p
ORDER BY p.verdict, p.book, p.senior, p.junior;
SQL
)"
pair_rows="$(sql "$pair_sql")" || { echo "wave-metrics: проход по фикстуре не выполнился" >&2; exit 2; }

merge_total=0
merge_ok=0
reject_total=0
reject_ok=0
false_n=0
absent_n=0
detail=""
if [ -n "$pair_rows" ]; then
    while IFS='|' read -r book senior junior verdict seniors juniors merged; do
        [ -n "${verdict:-}" ] || continue
        case "$verdict" in
            merge)
                merge_total=$((merge_total + 1))
                if [ "$merged" -ge 1 ]; then
                    merge_ok=$((merge_ok + 1))
                elif [ "$seniors" -eq 0 ] || [ "$juniors" -eq 0 ]; then
                    detail+="   FAIL merge кн.$book: $senior + $junior — нет карточки в базе"$'\n'
                else
                    detail+="   FAIL merge кн.$book: $senior + $junior не слиты"$'\n'
                fi
                ;;
            reject)
                reject_total=$((reject_total + 1))
                if [ "$merged" -ge 1 ]; then
                    false_n=$((false_n + 1))
                    detail+="   FAIL reject кн.$book: $senior + $junior слиты — ложное слияние"$'\n'
                else
                    reject_ok=$((reject_ok + 1))
                    if [ "$seniors" -eq 0 ] || [ "$juniors" -eq 0 ]; then
                        absent_n=$((absent_n + 1))
                        detail+="   нет карточки в базе: кн.$book $senior + $junior"$'\n'
                    fi
                fi
                ;;
            *)
                false_n=$((false_n + 1))
                detail+="   FAIL кн.$book: $senior + $junior — неизвестный вердикт «$verdict»"$'\n'
                ;;
        esac
    done <<< "$pair_rows"
fi
echo "приёмка алиасов: merge $merge_ok/$merge_total, reject $reject_ok/$reject_total, ложных слияний $false_n, пар без карточек $absent_n"
if [ -n "$detail" ]; then
    printf '%s' "$detail"
fi

# 5. Время пересборки книг: последний пакет forge_log kind='cast' по книге;
# длительность книги — разница с предыдущей строкой пакета (строка пишется по
# завершении, собственное время первой книги журнал не хранит).
batch="$(sql "SELECT json_extract(task, '\$.dict_version'), package_version
              FROM forge_log
              WHERE kind = 'cast' AND status = 'done'
              GROUP BY 1, 2
              ORDER BY max(id) DESC LIMIT 1;")"
if [ -n "$batch" ]; then
    dv="${batch%%|*}"
    pv="${batch##*|}"
    cast_rows="$(sql "WITH ranked AS (
                        SELECT id, json_extract(task, '\$.book_id') AS book,
                               ROW_NUMBER() OVER (PARTITION BY json_extract(task, '\$.book_id') ORDER BY id DESC) AS rn
                        FROM forge_log
                        WHERE kind = 'cast' AND status = 'done'
                          AND json_extract(task, '\$.dict_version') = '$dv'
                          AND package_version = '$pv'
                      )
                      SELECT r.book, f.finished_at, strftime('%s', f.finished_at)
                      FROM ranked r JOIN forge_log f ON f.id = r.id
                      WHERE r.rn = 1
                      ORDER BY 3, 1;")"
    cast_n=0
    if [ -n "$cast_rows" ]; then
        cast_n="$(printf '%s\n' "$cast_rows" | wc -l)"
    fi
    echo "время пересборки книг (forge_log kind='cast', словарь ${dv:-?}, пакет ${pv:-?}): книг $cast_n"
    prev_ts=""
    first_ts=""
    last_ts=""
    while IFS='|' read -r book fin ts; do
        [ -n "${book:-}" ] || continue
        if [ -z "$first_ts" ]; then
            first_ts="$ts"
            echo "   книга $book: $fin — начало пакета"
        else
            echo "   книга $book: $fin — +$(fmt_dur $((ts - prev_ts)))"
        fi
        prev_ts="$ts"
        last_ts="$ts"
    done <<< "$cast_rows"
    if [ -n "$first_ts" ] && [ "$cast_n" -gt 1 ]; then
        span=$((last_ts - first_ts))
        echo "   от первой до последней строки: $(fmt_dur "$span"), в среднем $(fmt_dur $((span / (cast_n - 1)))) на книгу"
    fi
else
    echo "время пересборки книг: строк forge_log kind='cast' нет"
fi
echo

if [ "$false_n" -gt 0 ] || [ "$merge_ok" -lt "$merge_total" ] || [ "$merge_total" -eq 0 ]; then
    echo "-- ИТОГ: приёмка алиасов провалена"
    exit 1
fi
echo "-- ИТОГ: приёмка алиасов пройдена"
exit 0
