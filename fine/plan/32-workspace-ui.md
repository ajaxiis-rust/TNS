# План P31 «Workspace UI» (T-32-01)

REG-T32, 30.11.2026. Решение владельца: игровой `engine/web/index.html`
заменяется Obsidian-стиль workspace; LESS компилируется в браузере локальным
`less.min.js` (без CDN); заметки хранятся в папке мира рядом с базой. Макет и
дополнение стилей — справочник владельца в `work/workspace-design/`
(только чтение, в `engine/web` переносится адаптированная копия).

Исполнение: workflow `tns65-task` — кодер DeepSeek + ревьюер MiMo; закрытие
леджера — ревьюер. После — проверка UI владельцем через dev-сервер.

---

### T-32-01. Workspace: файловое дерево, вкладки, редактор, палитра команд, заметки мира, выбор LLM

- **Атомы:** новый интерфейс workspace (решение владельца 30.11, макет в `work/workspace-design/`).
- **Выдержки атомов:** макет `work/workspace-design/index.html` (дословный источник разметки и клиентской логики) и дополнение `work/workspace-design/obsidian.less`; разметка построена под точечные обновления `wex` через атрибуты `data-wex-get`, `data-wex-post`, `data-wex-include`, `data-wex-slot`.
- **Зависит от:** нет.
- **Читать:** `work/workspace-design/index.html`, `work/workspace-design/obsidian.less`, `engine/web/embed.go` (встраивание статики), `engine/web/static/theme.css` (тёмная палитра для переменных LESS), `engine/scripts/ui-lint.sh` (правила 1–5), роутер webapi и `engine/internal/webapi/handlers_atlas.go` (резолв активного мира), существующий выбор/настройку провайдеров (`engine/internal/providerroute`, `providers.toml`, `handlers_providers.go`).
- **Создаётся:** `engine/web/static/obsidian.less` (полный LESS: базовая тёмная палитра и переменные/миксины `@bg-primary`, `@bg-secondary`, `@hover-bg`, `@active-bg`, `@border-color`, `@accent`, `@text-normal`, `@text-muted`, `@font-mono`, `.panel-border(...)` + блоки из `work/workspace-design/obsidian.less`); `engine/web/static/less.min.js` (vendored локально, версия зафиксирована в комментарии, без внешних URL); `engine/web/static/wex.js` (микро-библиотека: элементы с `data-wex-get` фетчат URL и вставляют ответ в `data-wex-target` или в `data-wex-slot` своего региона; `data-wex-post` шлёт POST с содержимым `data-wex-include`; после обновления повторно связывает вложенные `data-wex-*`); `engine/web/static/workspace.js` (клиентская логика из inline-скрипта макета: ленты, ресайз панелей, палитра `Ctrl+P`, счётчик слов, localStorage — плюс обращение ко всем `id` новой разметки, чтобы правило 3 ui-lint было зелёным); Go-хендлеры заметок и выбора LLM (новый файл в `engine/internal/webapi/`, например `handlers_notes.go`) + их тесты.
- **Правится:** `engine/web/index.html` — заменить на макет из `work/workspace-design/index.html`, убрав inline-`<script>` (перенести в `workspace.js`, подключить `<script src="/static/workspace.js" defer>` — ui-lint правило 2); `<script src="/static/less.min.js"></script>` и `<script src="/static/wex.js" defer></script>` оставить; `engine/internal/webapi/` — зарегистрировать маршруты и хендлеры `/api/notes/*` и `/api/llm/select`.
- **Писатель:** заметки — файлы `.md` в папке активного мира рядом с базой: `<worldsRoot>/worlds/<slug>/notes/` (`worldsRoot` — как в существующем резолве миров; slug активного мира — как в `/api/atlas/worlds/active`); выбор LLM — активный провайдер в существующем конфиге провайдеров (или минимальный выбор, сохраняемый в конфиг, если готового нет).
- **Шаги:**
  1. Прочитать `work/workspace-design/index.html` и `work/workspace-design/obsidian.less` — это источник истины разметки/стилей.
  2. Создать `engine/web/static/obsidian.less`: базовые переменные/миксины (тёмная палитра по `theme.css`) + блоки из справочника.
  3. Положить локальный `engine/web/static/less.min.js` (без внешних ссылок; версия в комментарии).
  4. Написать `engine/web/static/wex.js` и `engine/web/static/workspace.js`.
  5. Заменить `engine/web/index.html` макетом, перенеся inline-скрипт в `workspace.js`.
  6. Реализовать Go-эндпоинты: `GET /api/notes/tree` (список `.md` активного мира), `GET /api/notes/{name}` (прочитать заметку), `GET /api/notes/new` (создать пустую заметку), `POST /api/notes/save` (сохранить тело заметки), `POST /api/llm/select` (установить активный провайдер); зарегистрировать маршруты.
  7. Тесты на хендлеры (создание/чтение/сохранение во временной папке мира; выбор провайдера) и ui-lint.
- **Проверка:** `cd engine && go build ./... && go test ./internal/webapi/ -count=1 -timeout 15m && bash scripts/ui-check.sh release` → exit 0.
- **Документы:** нет.
- **Исполнитель:** код.
- **Не пересекайся:** `work/workspace-design/` только читается, не правится и не коммитится в `engine/web`; `fine/plan/99-LEDGER.md` не трогать (ревьюер закроет); прочие страницы `engine/web/*.html` (atlas/history/mcp/settings/wizard) и их JS не менять; контракты существующих `/api/...` не менять.
