#!/usr/bin/env bash
set -uo pipefail

# digest-sources.sh — исходники для дистилляции страницы модуля: doc-комментарии
# кода (без тестов) и история коммитов пакета (слой A конвейера дистилляции:
# сырьё считает машина, страницу пишет автор). Комментарии идут дословно,
# включая внутренние термины — перевод на обычный язык делает автор страницы.
# Запуск: cd engine && bash scripts/digest-sources.sh internal/paganel
# Пишет <root>/digest/sources/<пакет-со-слэшами-на-черты>.md; --out <dir> —
# другой каталог вывода (для сверки идемпотентности в digest-check.sh).
# exit 0 — файл записан; 2 — ошибка запуска.
# Детерминизм: один коммит и одно дерево → побайтно одинаковый вывод.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)"
ENGINE="$(cd "$SCRIPT_DIR/.." && pwd)"
ROOT="$(cd "$ENGINE/.." && pwd)"
OUT="$ROOT/digest/sources"
PKG=""

usage() {
  echo "digest-sources: [--out <dir>] <пакет, напр. internal/paganel>" >&2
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
      echo "digest-sources: неизвестный флаг: $1" >&2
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

command -v git >/dev/null 2>&1 || { echo "digest-sources: нужен git" >&2; exit 2; }
command -v awk >/dev/null 2>&1 || { echo "digest-sources: нужен awk" >&2; exit 2; }

cd "$ENGINE"
[ -d "$PKG" ] || { echo "digest-sources: нет каталога пакета: $PKG" >&2; exit 2; }

name="$(printf '%s' "$PKG" | tr '/' '-')"
head_sha="$(git rev-parse --short HEAD 2>/dev/null)"
head_subj="$(git log -1 --pretty='%s' 2>/dev/null)"
git_count="$(git log --oneline -- "$PKG" 2>/dev/null | wc -l)"

# comment_blocks — блоки //-комментариев файла; за блоком строка «→ » с первой
# следующей строкой кода (якорь: что комментарий документирует). Директивы
# //go: и пустые комментарии пропускаются; блок обрывается на пустой строке.
comment_blocks() {
  awk '
    function flush() {
      if (buf != "") {
        printf "%s", buf
        if (ctx != "") printf "%s\n", ctx
        printf "\n"
      }
      buf = ""; ctx = ""
    }
    /^[[:space:]]*\/\// {
      if ($0 ~ /^[[:space:]]*\/\/go:/) next
      if ($0 ~ /^[[:space:]]*\/\/[[:space:]]*$/) next
      buf = buf $0 "\n"
      next
    }
    {
      if (buf != "") {
        if ($0 ~ /^[[:space:]]*$/) { flush(); next }
        ctx = "→ " $0
        flush()
      }
    }
    END { flush() }
  ' "$1"
}

mkdir -p "$OUT"
out="$OUT/$name.md"
tmp="$(mktemp)"
{
  echo "# Источники — $PKG"
  echo
  echo "Машинная выжимка сырья для страницы модуля: блоки //-комментариев"
  echo "файлов кода (тесты не входят) и заголовки коммитов пакета. Комментарии"
  echo "дословные, с внутренними терминами; перевод на обычный язык — задача"
  echo "автора страницы. Регенерация: bash scripts/digest-sources.sh $PKG."
  echo "Дерево: ${head_sha} ${head_subj}"
  echo
  echo "## Комментарии кода"
  echo
  while IFS= read -r f; do
    [ -z "$f" ] && continue
    blocks="$(comment_blocks "$f")"
    [ -n "$blocks" ] || continue
    echo "### $f"
    echo
    echo '```go'
    printf '%s\n' "$blocks"
    echo '```'
    echo
  done < <(find "$PKG" -name '*.go' ! -name '*_test.go' | LC_ALL=C sort)
  echo "## История коммитов (${git_count})"
  echo
  git log --pretty='- %s' -- "$PKG" 2>/dev/null
} >"$tmp" || { rm -f "$tmp"; exit 2; }
mv "$tmp" "$out"

echo "digest-sources: $out"
