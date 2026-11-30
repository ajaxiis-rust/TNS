#!/usr/bin/env bash
set -uo pipefail

# digest-check.sh — гейт дайджеста (digest/). Запуск: cd engine && bash scripts/digest-check.sh
# Проверки:
#   1. Структура дайджеста на месте.
#   2. modules/INDEX.md совпадает с регенерацией из go list ./... (идемпотентность).
#   3. Каждый digest/facts/*.json совпадает с повторной выжимкой digest-facts.sh.
#   3а. Каждый digest/sources/*.md совпадает с повторной выжимкой
#       digest-sources.sh (комментарии кода + коммиты).
#   4. Пути в обратных кавычках страниц существуют (корень репо или engine);
#       sources/ — дословное сырьё, пути в нём не проверяются.
#   5. Страница модуля — не больше 700 слов.
#   6. Росетка: множество терминов = множеству терминов dev/GLOSSARY-TERMS.tsv.
#   7. Реестр долга: записи D-NNN уникальны, у каждой есть Свидетельство
#      с существующим путём.
# Флаги: --regen-index — переписать modules/INDEX.md и выйти;
#   --digest-dir <dir> — другой каталог дайджеста (для самопроверки);
#   --self-test — проверка, что гейт ловит нарушения.
# exit 0 — чисто, 1 — есть расхождения, 2 — ошибка запуска.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)"
ENGINE="$(cd "$SCRIPT_DIR/.." && pwd)"
ROOT="$(cd "$ENGINE/.." && pwd)"
SELF="$(realpath "$0")"
DIGEST="$ROOT/digest"
TSV="$ROOT/dev/GLOSSARY-TERMS.tsv"
WORD_LIMIT=700
MODE=check
REGEN=0

usage() {
  echo "digest-check: [--regen-index] [--digest-dir <dir>] [--self-test]" >&2
  exit 2
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --regen-index) REGEN=1; shift ;;
    --digest-dir)
      [ "$#" -ge 2 ] || usage
      DIGEST="$2"; shift 2 ;;
    --self-test) MODE=self-test; shift ;;
    -h|--help) usage ;;
    *) echo "digest-check: неизвестный флаг: $1" >&2; usage ;;
  esac
done

command -v jq >/dev/null 2>&1 || { echo "digest-check: нужен jq" >&2; exit 2; }
command -v go >/dev/null 2>&1 || { echo "digest-check: нужен go" >&2; exit 2; }
[ -f "$TSV" ] || { echo "digest-check: нет $TSV" >&2; exit 2; }
[ -d "$ENGINE" ] || { echo "digest-check: нет engine" >&2; exit 2; }

DRIFT=0
drift() {
  echo "DRIFT: $*"
  DRIFT=$((DRIFT + 1))
}

# path_exists <токен> — путь без суффикса :строка существует в корне, engine,
# дайджесте или engine/scripts (для имён скриптов без каталога).
path_exists() {
  local p="${1%%:*}"
  p="${p%:[0-9]*}"
  [ -e "$ROOT/$p" ] && return 0
  [ -e "$ENGINE/$p" ] && return 0
  [ -e "$DIGEST/$p" ] && return 0
  case "$p" in
    *.sh) [ -e "$ENGINE/scripts/$p" ] && return 0 ;;
  esac
  return 1
}

# path_like <токен> — похож на путь: есть / или известное расширение;
# глоб-паттерны, URL и строки с пробелами (команды) не проверяются.
path_like() {
  local t="$1"
  case "$t" in
    *'://'*|*'/'\**|*'*'*|*'<'*|'>'*|*'{'*|*'}'*) return 1 ;;
    *' '*) return 1 ;;
  esac
  case "$t" in
    */*) return 0 ;;
  esac
  case "$t" in
    *.go|*.md|*.json|*.jsonl|*.sql|*.toml|*.yaml|*.sh|*.tsv|*.txt) return 0 ;;
  esac
  return 1
}

# gen_index — индекс модулей из go list ./... в stdout (детерминирован).
gen_index() {
  local pkgs flat id i page status pkg max n
  pkgs="$(cd "$ENGINE" && go list ./... 2>/dev/null | sed 's|^tns65/||' | LC_ALL=C sort)"
  [ -n "$pkgs" ] || { echo "digest-check: go list пуст" >&2; return 2; }
  # ID стабильны: соответствие ID↔пакет наследуется из текущего INDEX,
  # новые пакеты получают следующие свободные номера, номера удалённых
  # пакетов выбывают и не переиспользуются (страницы и реестр ссылаются на ID).
  declare -A id_of=()
  max=0
  local seen_ids=""
  if [ -f "$DIGEST/modules/INDEX.md" ]; then
    while IFS= read -r line; do
      case "$line" in
        '| M-'*'|'*) ;;
        *) continue ;;
      esac
      id="$(printf '%s' "$line" | cut -d'|' -f2 | tr -d ' ')"
      pkg="$(printf '%s' "$line" | cut -d'|' -f3 | tr -d ' ')"
      case "$id" in
        M-[0-9][0-9]) id_of["$pkg"]="$id"; seen_ids="$seen_ids $id" ;;
      esac
    done < "$DIGEST/modules/INDEX.md"
    for id in $seen_ids; do
      n="${id#M-}"
      case "$n" in 0*) n="${n#0}" ;; esac
      [ "$n" -gt "$max" ] 2>/dev/null && max="$n"
    done
  fi
  echo "# INDEX модулей — генерируется скриптом, руками не править"
  echo "<!-- источник: go list ./... (engine); перегенерация: bash scripts/digest-check.sh --regen-index -->"
  echo ""
  echo "| ID | Пакет | Страница | Статус |"
  echo "|---|---|---|---|"
  while IFS= read -r pkg; do
    [ -z "$pkg" ] && continue
    id="${id_of[$pkg]-}"
    if [ -z "$id" ]; then
      max=$((max + 1))
      id="$(printf 'M-%02d' "$max")"
    fi
    flat="$(printf '%s' "$pkg" | tr '/' '-')"
    page="modules/${id}-${flat}.md"
    status="⏳ не дистиллирован"
    [ -f "$DIGEST/$page" ] && status="дистиллирован"
    if [ "$status" = "⏳ не дистиллирован" ] && [ -f "$DIGEST/modules/M-00-small-packages.md" ] \
      && grep -qE "^\| ${id} \|" "$DIGEST/modules/M-00-small-packages.md"; then
      status="в сборной M-00"
    fi
    printf '| %s | %s | %s | %s |\n' "$id" "$pkg" "$page" "$status"
  done <<<"$pkgs"
}

# check_pages — пути в обратных кавычках и бюджет слов.
check_pages() {
  local f t tokens
  while IFS= read -r f; do
    if [ "$f" = "$DIGEST/90-DEBT.md" ]; then
      # закрытая секция — история: пути-свидетельства могут указывать
      # на код, удалённый самим закрытием (D-069, D-083, D-089)
      tokens="$(awk '/^## Закрытые записи/{exit} {print}' "$f" | grep -ohE '`[^`]+`' 2>/dev/null)"
    elif [[ "$f" == "$DIGEST/sources/"* ]]; then
      # sources/ — дословная выжимка комментариев кода: бэктики в нём
      # цитируют код, а не утверждают существование путей
      continue
    else
      tokens="$(grep -ohE '`[^`]+`' "$f" 2>/dev/null)"
    fi
    while IFS= read -r t; do
      [ -z "$t" ] && continue
      t="${t#\`}"; t="${t%\`}"
      path_like "$t" || continue
      path_exists "$t" || drift "${f#"$DIGEST"/}: путь не найден: $t"
    done <<<"$tokens"
    if [[ "$f" == "$DIGEST/modules/M-"*".md" ]]; then
      local words
      words="$(wc -w <"$f")"
      [ "$words" -le "$WORD_LIMIT" ] || drift "${f#"$DIGEST"/}: $words слов (порог $WORD_LIMIT)"
    fi
  done < <(find "$DIGEST" -name '*.md' | LC_ALL=C sort)
}

# check_rosetta — множество терминов Росетки = множеству терминов глоссаря TSV.
check_rosetta() {
  local rosetta="$DIGEST/01-ROSETTA.md" tsv_terms page_terms
  [ -f "$rosetta" ] || { drift "нет $rosetta"; return; }
  tsv_terms="$(tail -n +2 "$TSV" | cut -f1 | sed 's/[[:space:]]*$//' | LC_ALL=C sort)"
  page_terms="$(grep -E '^\| ' "$rosetta" | grep -vE '^\|[-: ]+\|' | grep -vE '^\| Термин ' \
    | sed -E 's/^\| ([^|]+) \|.*/\1/' | sed 's/[[:space:]]*$//' | LC_ALL=C sort)"
  if [ "$(printf '%s' "$tsv_terms" | wc -l)" != "$(printf '%s' "$page_terms" | wc -l)" ] \
    || ! diff <(printf '%s\n' "$tsv_terms") <(printf '%s\n' "$page_terms") >/dev/null; then
    local only_tsv only_page
    only_tsv="$(comm -23 <(printf '%s\n' "$tsv_terms") <(printf '%s\n' "$page_terms") | tr '\n' ';' )"
    only_page="$(comm -13 <(printf '%s\n' "$tsv_terms") <(printf '%s\n' "$page_terms") | tr '\n' ';')"
    [ -n "${only_tsv//;/}" ] && drift "01-ROSETTA: терминов глоссаря нет в таблице: $only_tsv"
    [ -n "${only_page//;/}" ] && drift "01-ROSETTA: в таблице лишние термины: $only_page"
  fi
}

# check_debt — записи D-NNN со свидетельствами.
check_debt() {
  local debt="$DIGEST/90-DEBT.md" ids id block evidence t
  [ -f "$debt" ] || { drift "нет $debt"; return; }
  # Закрытые записи (после «## Закрытые записи») — история: их свидетельства
  # могут указывать на код, удалённый самим закрытием (D-069, D-089).
  ids="$(awk '/^## Закрытые записи/{exit} /^### D-[0-9]{3}/{print}' "$debt" | sort)"
  [ -n "$ids" ] || return
  if [ "$(printf '%s\n' "$ids" | wc -l)" != "$(printf '%s\n' "$ids" | sort -u | wc -l)" ]; then
    drift "90-DEBT: ID записей повторяются"
  fi
  while IFS= read -r id; do
    [ -z "$id" ] && continue
    block="$(awk -v h="$id" 'index($0, h) == 1 {flag=1; next} /^#/ {flag=0} flag' "$debt")"
    evidence="$(printf '%s\n' "$block" | grep -m1 'Свидетельство:')" || true
    [ -n "$evidence" ] || { drift "90-DEBT: $id без строки Свидетельство"; continue; }
    while IFS= read -r t; do
      [ -z "$t" ] && continue
      t="${t#\`}"; t="${t%\`}"
      path_like "$t" || continue
      path_exists "$t" || drift "90-DEBT: $id свидетельство не найдено: $t"
    done < <(printf '%s\n' "$evidence" | grep -ohE '`[^`]+`')
  done <<<"$ids"
}

# check_facts — повторная выжимка фактов совпадает с закоммиченной.
check_facts() {
  local f pkg tmp rc
  tmp="$(mktemp -d)" || return
  while IFS= read -r f; do
    [ -z "$f" ] && continue
    pkg="$(jq -r '.package // empty' "$f")"
    [ -n "$pkg" ] || { drift "$(basename "$f"): нет поля package"; continue; }
    (cd "$ENGINE" && bash "$SCRIPT_DIR/digest-facts.sh" --out "$tmp" "$pkg" >/dev/null 2>&1)
    rc=$?
    [ "$rc" -eq 0 ] || { drift "$(basename "$f"): выжимка упала ($rc)"; continue; }
    local name
    name="$(printf '%s' "$pkg" | tr '/' '-')"
    if ! diff -q "$f" "$tmp/$name.json" >/dev/null 2>&1; then
      drift "$(basename "$f"): расходится с повторной выжимкой — перегенерируй digest-facts.sh"
    fi
  done < <(find "$DIGEST/facts" -name '*.json' 2>/dev/null | LC_ALL=C sort)
  rm -rf "$tmp"
}

# check_sources — повторная выжимка источников совпадает с закоммиченной.
check_sources() {
  local f pkg tmp rc name
  [ -d "$DIGEST/sources" ] || return
  tmp="$(mktemp -d)" || return
  while IFS= read -r f; do
    [ -z "$f" ] && continue
    pkg="$(sed -n 's/^# Источники — \(.*\)$/\1/p' "$f" | head -1)"
    [ -n "$pkg" ] || { drift "$(basename "$f"): нет строки «# Источники — <пакет>»"; continue; }
    (cd "$ENGINE" && bash "$SCRIPT_DIR/digest-sources.sh" --out "$tmp" "$pkg" >/dev/null 2>&1)
    rc=$?
    [ "$rc" -eq 0 ] || { drift "$(basename "$f"): выжимка упала ($rc)"; continue; }
    name="$(printf '%s' "$pkg" | tr '/' '-')"
    if ! diff -q "$f" "$tmp/$name.md" >/dev/null 2>&1; then
      drift "$(basename "$f"): расходится с повторной выжимкой — перегенерируй digest-sources.sh"
    fi
  done < <(find "$DIGEST/sources" -name '*.md' 2>/dev/null | LC_ALL=C sort)
  rm -rf "$tmp"
}

run_checks() {
  local idx_tmp
  [ -f "$DIGEST/README.md" ] || drift "нет digest/README.md"
  [ -f "$DIGEST/00-SYSTEM.md" ] || drift "нет digest/00-SYSTEM.md"
  [ -f "$DIGEST/01-ROSETTA.md" ] || drift "нет digest/01-ROSETTA.md"
  [ -f "$DIGEST/90-DEBT.md" ] || drift "нет digest/90-DEBT.md"
  [ -d "$DIGEST/modules" ] || drift "нет digest/modules"
  [ -f "$DIGEST/modules/INDEX.md" ] || drift "нет digest/modules/INDEX.md"
  [ -d "$DIGEST/facts" ] || drift "нет digest/facts"
  [ "$DRIFT" -gt 0 ] && return

  idx_tmp="$(mktemp)"
  gen_index >"$idx_tmp" 2>/dev/null
  if ! diff -q "$idx_tmp" "$DIGEST/modules/INDEX.md" >/dev/null 2>&1; then
    drift "modules/INDEX.md расходится с go list — перегенерируй: --regen-index"
  fi
  rm -f "$idx_tmp"

  check_pages
  check_rosetta
  check_debt
  check_facts
  check_sources
}

if [ "$REGEN" -eq 1 ]; then
  mkdir -p "$DIGEST/modules"
  # во временный файл и mv: прямой редирект усекал бы INDEX до чтения
  # старого соответствия ID (gen_index читает его для стабильной нумерации)
  idx_new="$(mktemp)"
  gen_index >"$idx_new"
  mv "$idx_new" "$DIGEST/modules/INDEX.md"
  echo "digest-check: INDEX.md перегенерирован"
  exit 0
fi

if [ "$MODE" = "self-test" ]; then
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  cp -r "$DIGEST" "$tmp/digest"
  DIGEST="$tmp/digest"

  # 1. Дрейф индекса: переименовать пакет в строке таблицы.
  sed -i 's#| internal/paganel |#| internal/paganelX |#' "$DIGEST/modules/INDEX.md"
  # 2. Несуществующий путь в кавычках.
  printf '\nПуть: `engine/internal/no-such-file.go`.\n' >>"$DIGEST/00-SYSTEM.md"
  # 3. Пропавший термин Росетки.
  sed -i '/^| Якорь |/d' "$DIGEST/01-ROSETTA.md"
  # 4. Запись долга без свидетельства: инъекция в открытую секцию (реестр
  # может быть полностью закрыт — тогда открытых записей нет).
  sed -i 's|^## Закрытые записи|### D-999 — Тестовая запись\n- Серьёзность: низкая\n\n## Закрытые записи|' "$DIGEST/90-DEBT.md"
  # 5. Превышение бюджета слов.
  printf '\n%s\n' "$(printf 'слово %.0s' $(seq 1 800))" >>"$DIGEST/modules/M-24-internal-paganel.md"

  run_checks
  if [ "$DRIFT" -ge 5 ]; then
    echo "self-test: ok (нарушения обнаружены: $DRIFT)"
    exit 0
  fi
  echo "self-test: FAIL (найдено нарушений: $DRIFT, нужно >= 5)" >&2
  exit 1
fi

run_checks
if [ "$DRIFT" -gt 0 ]; then
  echo "digest-check: $DRIFT расхождений" >&2
  exit 1
fi
echo "digest-check: ok"
exit 0
