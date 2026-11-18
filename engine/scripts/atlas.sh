#!/usr/bin/env bash
# atlas.sh — общая картина связей между атомами станка.
#
# Собирает индекс gograph (AST + type-checked), проверяет архитектурные
# правила go-arch-lint и печатает матрицу связей.
#
#   scripts/atlas.sh            — пересобрать индекс и отчёт
#   scripts/atlas.sh --no-build — только отчёт по текущему индексу
#   scripts/atlas.sh --impact F — blast radius символа F (gograph impact)
#
# Анализатор — .atlas/atlas.py: каталог скрытый и в git не попадает
# (исключён через .git/info/exclude), потому что это личный инструмент,
# а не часть поставки.
set -euo pipefail

cd "$(dirname "$0")/.."
export PATH="$HOME/go/bin:$PATH"

atlas=".atlas/atlas.py"

build=1
impact=""
while [ $# -gt 0 ]; do
  case "$1" in
    --no-build) build=0; shift ;;
    --impact) impact="${2:?символ не задан}"; shift 2 ;;
    -h|--help) sed -n '2,12p' "$0"; exit 0 ;;
    *) echo "неизвестный аргумент: $1" >&2; exit 2 ;;
  esac
done

for tool in gograph go-arch-lint goimportmaps; do
  command -v "$tool" >/dev/null || { echo "нет $tool в PATH; go install ..." >&2; exit 1; }
done

if [ "$build" = 1 ]; then
  echo "== gograph: сборка индекса =="
  gograph build . --precise --memory-mode=low >/dev/null
fi

echo
echo "== go-arch-lint: направление импортов =="
go-arch-lint check || true

echo
echo "== atlas: связи атомов =="
if [ -f "$atlas" ]; then
  python3 "$atlas"
else
  echo "нет $atlas — анализатор живёт вне git; положи файл на место" >&2
fi

echo
echo "== goimportmaps: метрики связанности =="
goimportmaps ./... --metrics 2>/dev/null | sed -n '/Coupling Metrics/,$p' | grep -E 'internal/|Package ' | head -40

echo
echo "== sqlcheck: сверка SQL со схемой =="
bash scripts/sqlcheck.sh || true

if [ -n "$impact" ]; then
  echo
  echo "== gograph impact: $impact =="
  gograph impact "$impact"
fi

