#!/usr/bin/env bash
set -uo pipefail

# digest-facts.sh — детерминированная выжимка фактов пакета для дайджеста
# (слой A конвейера дистилляции: факты считает машина, нарратив пишет автор).
# Запуск: cd engine && bash scripts/digest-facts.sh internal/paganel
# Пишет <root>/digest/facts/<пакет-со-слэшами-на-черты>.json; --out <dir> —
# другой каталог вывода (для сверки идемпотентности в digest-check.sh).
# exit 0 — факты записаны; 2 — ошибка запуска.
# Детерминизм: один коммит и одно дерево → побайтно одинаковый JSON.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)"
ENGINE="$(cd "$SCRIPT_DIR/.." && pwd)"
ROOT="$(cd "$ENGINE/.." && pwd)"
OUT="$ROOT/digest/facts"
PKG=""

usage() {
  echo "digest-facts: [--out <dir>] <пакет, напр. internal/paganel>" >&2
  exit 2
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --out)
      [ "$#" -ge 2 ] || usage
      OUT="$2"
      shift 2
      ;;
    -h|--help) usage ;;
    -*)
      echo "digest-facts: неизвестный флаг: $1" >&2
      usage
      ;;
    *)
      [ -n "$PKG" ] && usage
      PKG="$1"
      shift
      ;;
  esac
done
[ -n "$PKG" ] || usage

command -v jq >/dev/null 2>&1 || { echo "digest-facts: нужен jq" >&2; exit 2; }
command -v go >/dev/null 2>&1 || { echo "digest-facts: нужен go" >&2; exit 2; }

cd "$ENGINE"
[ -d "$PKG" ] || { echo "digest-facts: нет каталога пакета: $PKG" >&2; exit 2; }

importpath="$(go list -f '{{.ImportPath}}' "./$PKG" 2>/dev/null)"
[ -n "$importpath" ] || { echo "digest-ffacts: go list не собрал пакет: $PKG" >&2; exit 2; }

# is_main: main-пакеты (cmd/*, e2e) — wiring-факт к ним неприменим (вызовы
# pkg.Func квалифицированными не бывают), страницы помечают это явно.
is_main=0
[ "$(go list -f '{{.Name}}' "./$PKG" 2>/dev/null)" = "main" ] && is_main=1

name="$(printf '%s' "$PKG" | tr '/' '-')"
pkgname="$(basename "$PKG")"

# 1. Файлы и строки.
files_json='[]'
while IFS= read -r f; do
  loc="$(wc -l <"$f")"
  is_test=0
  case "$f" in *_test.go) is_test=1 ;; esac
  files_json="$(jq -c --arg f "$f" --argjson l "$loc" --argjson t "$is_test" \
    '. + [{file: $f, loc: $l, test: $t}]' <<<"$files_json")"
done < <(find "$PKG" -name '*.go' | LC_ALL=C sort)

# 2. Экспортированные функции и их внешние (вне пакета, без тестов) вызовы.
funcs_json='[]'
wiring_json='{}'
while IFS= read -r fn; do
  [ -z "$fn" ] && continue
  calls="$(grep -rn "${pkgname}\.${fn}\b" --include='*.go' internal cmd e2e web 2>/dev/null \
    | grep -v "^$PKG/" | grep -v '_test\.go:' | wc -l)"
  funcs_json="$(jq -c --arg f "$fn" '. + [$f]' <<<"$funcs_json")"
  wiring_json="$(jq -c --arg f "$fn" --argjson c "$calls" '. + {($f): $c}' <<<"$wiring_json")"
done < <(go doc -all "./$PKG" 2>/dev/null | grep -oE '^func [A-Z][A-Za-z0-9_]*' | awk '{print $2}' | LC_ALL=C sort -u)

# 3. Внутренние импорты пакета.
imports_json="$(go list -json "./$PKG" 2>/dev/null \
  | jq -c '[.Imports[]? | select(startswith("tns65/"))] | sort')"

# 4. Потребители пакета вне его (продакшн и тесты — раздельно).
importers_json="$(grep -rl "\"$importpath\"" --include='*.go' internal cmd e2e web 2>/dev/null \
  | grep -v "^$PKG/" | grep -v '_test\.go$' | LC_ALL=C sort \
  | jq -Rsc 'split("\n") | map(select(length > 0))')"
importers_test_json="$(grep -rl "\"$importpath\"" --include='*.go' internal cmd e2e web 2>/dev/null \
  | grep -v "^$PKG/" | grep '_test\.go$' | LC_ALL=C sort \
  | jq -Rsc 'split("\n") | map(select(length > 0))')"

# 5. Маркеры TODO/FIXME/XXX с координатами.
markers_json='[]'
while IFS=: read -r f n rest; do
  [ -z "$f" ] && continue
  markers_json="$(jq -c --arg f "$f" --argjson n "$n" --arg t "$(printf '%s' "$rest" | sed 's/^ *//')" \
    '. + [{file: $f, line: $n, text: $t}]' <<<"$markers_json")"
done < <(grep -rnE '\b(TODO|FIXME|XXX)\b' --include='*.go' "$PKG" 2>/dev/null || true)

# 6. История задач пакета (счётчик коммитов и последние заголовки).
git_total="$(git log --oneline -- "$PKG" 2>/dev/null | wc -l)"
git_recent_json="$(git log --pretty='%s' -n 15 -- "$PKG" 2>/dev/null | jq -Rsc 'split("\n") | map(select(length > 0))')"

mkdir -p "$OUT"
jq -n \
  --arg pkg "$PKG" \
  --arg ip "$importpath" \
  --argjson is_main "$is_main" \
  --argjson files "$files_json" \
  --argjson funcs "$funcs_json" \
  --argjson wiring "$wiring_json" \
  --argjson imports "$imports_json" \
  --argjson importers "$importers_json" \
  --argjson importers_test "$importers_test_json" \
  --argjson markers "$markers_json" \
  --argjson git_total "$git_total" \
  --argjson git_recent "$git_recent_json" \
  '{
    package: $pkg,
    import_path: $ip,
    is_main: $is_main == 1,
    loc: {
      code: ([$files[] | select(.test == 0) | .loc] | add // 0),
      test: ([$files[] | select(.test == 1) | .loc] | add // 0)
    },
    files: $files,
    exported_functions: $funcs,
    wiring_external_callers: $wiring,
    internal_imports: $imports,
    importers: $importers,
    importers_test: $importers_test,
    markers: $markers,
    git: {commits: $git_total, recent_subjects: $git_recent}
  }' >"$OUT/$name.json" || exit 2

echo "digest-facts: $OUT/$name.json"
