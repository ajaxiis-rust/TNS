# Диаграммы модулей

Раздел вики: один модуль M-NN — одна страница с диаграммой. ID и состав
модулей берутся из `digest/modules/INDEX.md` (генерируется из
`go list ./...`); здесь та же нумерация, та же разбивка.

## Конвенция страницы

- Имя файла: `M-NN-<пакет>.md`, например `M-24-internal-paganel.md`.
- На странице одна диаграмма mermaid, слои сверху вниз:
  1. потребители — пакеты, которые зовут модуль;
  2. сам модуль — кластеры по файлам с ключевыми символами;
  3. импортируемые модули — то, что модуль тянет наружу.
- `✱` у символа — живой вызов из продакшн-кода другого пакета (проверено
  grep по `cmd/` и `internal/`, тесты исключены); путь и строка — в
  таблице фактов под диаграммой.
- Пунктирная стрелка — тестовая связь.
- Рёбра от кластеров вниз — файловые импорты: кластер тянет пакет, если
  хоть один его файл импортирует.
- Внутренние стрелки — вызовы между файлами пакета (ссылки на символы
  другого файла, порог значимости указан на странице).
- Под диаграммой — проверенные факты со срезом-датой: пути и строки живых
  вызовов, счёт файлов, источники.

## Данные и проверка

- Состав и рёбра: `go list -f '{{.ImportPath}} {{.Imports}}' ./...`,
  MCP-сервер gograph (`gograph_deps`, `gograph_dependents`, `gograph_focus`).
- Живые вызовы: grep по `cmd/`, `internal/` без `*_test.go`.
- Раздел ведётся руками от свежих данных gograph; `gograph_wiki` этот
  каталог не перегенерирует и не трогает.

## Просмотр

GitHub рендерит mermaid в markdown нативно. Локально: превью в IDE
(Mermaid Preview) или вставка исходника в mermaid.live.

## Статус — 42 модуля

| ID | Пакет | Страница | Статус |
|---|---|---|---|
| M-00 | 22 малых пакета одной сборной | — | ожидает |
| M-01 | cmd/tns65 | — | ожидает |
| M-03 | cmd/tns65-lemmaru | — | ожидает |
| M-04 | e2e | — | ожидает |
| M-06 | internal/bank | — | ожидает |
| M-07 | internal/birth | — | ожидает |
| M-08 | internal/book | — | ожидает |
| M-09 | internal/cast | — | ожидает |
| M-10 | internal/censor | — | ожидает |
| M-11 | internal/core | — | ожидает |
| M-12 | internal/db | — | ожидает |
| M-13 | internal/deepread | — | ожидает |
| M-14 | internal/embedserver | — | ожидает |
| M-15 | internal/geo | — | ожидает |
| M-16 | internal/journal | — | ожидает |
| M-17 | internal/langpack | — | ожидает |
| M-18 | internal/lemmarpc | — | ожидает |
| M-19 | internal/library | — | ожидает |
| M-20 | internal/llmparams | — | ожидает |
| M-21 | internal/models | — | ожидает |
| M-22 | internal/namepool | — | ожидает |
| M-23 | internal/netgate | — | ожидает |
| M-24 | internal/paganel | [M-24-internal-paganel.md](M-24-internal-paganel.md) | готово |
| M-25 | internal/portgate | — | ожидает |
| M-26 | internal/prompts | — | ожидает |
| M-27 | internal/providercfg | — | ожидает |
| M-28 | internal/providerroute | — | ожидает |
| M-29 | internal/psychotype | — | ожидает |
| M-30 | internal/sediment | — | ожидает |
| M-31 | internal/selector | — | ожидает |
| M-32 | internal/senses | — | ожидает |
| M-33 | internal/structural | — | ожидает |
| M-34 | internal/supervisor | — | ожидает |
| M-35 | internal/swarm | — | ожидает |
| M-36 | internal/testkit | — | ожидает |
| M-37 | internal/textlimit | — | ожидает |
| M-38 | internal/turn | — | ожидает |
| M-39 | internal/version | — | ожидает |
| M-40 | internal/webapi | — | ожидает |
| M-41 | internal/workshop | — | ожидает |
| M-42 | web | — | ожидает |
| M-43 | internal/configyaml | — | ожидает |
| M-44 | internal/enginepath | — | ожидает |
