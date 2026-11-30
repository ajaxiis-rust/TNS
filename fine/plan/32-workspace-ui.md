# План P31 «Workspace UI» (T-32-01)

REG-T32, 30.11.2026. Решение владельца: игровой `engine/web/index.html`
заменяется минималистичным Obsidian-стиль workspace; LESS компилируется в
браузере локальным `less.min.js` (без CDN). Файлы в дереве — это
отредактированные главы книги (таблица `book_chapters`), редактор правит
текст главы как версию игрока. Макет и дополнение стилей — справочник
владельца в `work/workspace-design/` (только чтение; в `engine/web`
переносится адаптированная копия).

Исполнение: workflow `tns65-task` — кодер DeepSeek + ревьюер MiMo; закрытие
леджера — ревьюер. После — проверка UI владельцем через dev-сервер.

---

### T-32-01. Workspace: дерево глав книги, вкладки, редактор, палитра команд, выбор LLM

- **Атомы:** новый интерфейс workspace; файлы = главы книги (решение владельца 30.11, макет в `work/workspace-design/`).
- **Выдержки атомов:** макет `work/workspace-design/index.html` (источник разметки и клиентской логики) и дополнение `work/workspace-design/obsidian.less`; разметка рассчитана на точечные обновления `wex` (`data-wex-get`, `data-wex-post`, `data-wex-include`, `data-wex-slot`). Главы книги — таблицы `book_chapters`/`book_text` мира, API `internal/book`: `List` (содержание), `OpenChapterText` (текст главы), `ApplyPlayerEdits` (правки игрока с версиями).
- **Зависит от:** нет.
- **Читать:** `work/workspace-design/index.html`, `work/workspace-design/obsidian.less`, `engine/web/embed.go`, `engine/web/static/theme.css` (тёмная палитра), `engine/scripts/ui-lint.sh` (правила 1–5), `engine/internal/webapi/handlers_book.go` и `engine/internal/webapi/ROUTES.md` (существующие `/api/book/*` и резолв мира по `?world=`), `engine/internal/book/toc.go`, `engine/internal/book/edits.go`, `engine/internal/webapi/handlers_providers.go` (выбор/настройка провайдера).
- **Создаётся:** `engine/web/static/obsidian.less` (полный LESS: базовая тёмная палитра + переменные/миксины `@bg-primary`, `@bg-secondary`, `@hover-bg`, `@active-bg`, `@border-color`, `@accent`, `@text-normal`, `@text-muted`, `@font-mono`, `.panel-border(...)` + блоки из `work/workspace-design/obsidian.less`); `engine/web/static/less.min.js` (vendored локально, версия в комментарии, без внешних URL); `engine/web/static/wex.js` (микро-библиотека: `data-wex-get` фетчит URL и вставляет ответ в `data-wex-target` или в `data-wex-slot` своего региона; `data-wex-post` шлёт POST с содержимым `data-wex-include`; после обновления повторно связывает вложенные `data-wex-*`); `engine/web/static/workspace.js` (клиентская логика из inline-скрипта макета: ленты, ресайз панелей, палитра `Ctrl+P`, счётчик слов, localStorage — плюс обращение ко всем `id` новой разметки, чтобы правило 3 ui-lint было зелёным); Go-хендлеры workspace (новый файл `engine/internal/webapi/handlers_workspace.go` или в `handlers_book.go`) + тесты.
- **Правится:** `engine/web/index.html` — заменить макетом из `work/workspace-design/index.html`, убрав inline-`<script>` в `workspace.js` (ui-lint правило 2); жёсткие ссылки `/api/notes/*` из макета заменить на эндпоинты глав; кнопку «Новая заметка» можно убрать (главы создаются ковкой, не вручную); `engine/internal/webapi/` — зарегистрировать маршруты; `engine/internal/book/` — только если готовой функции сохранения полного текста нет: добавить экспортируемую функцию записи полного текста главы как версии игрока (по образцу `writePlayerEdits` в `edits.go`, `edited_by='player'`, версия = следующая); `engine/web/history.html` — удалить неиспользуемый `id="book-edits-submit"` (форма сабмитится событием `submit` в `app.js`, id не используется) — закрывает предсуществующее нарушение ui-lint правила 3.
- **Писатель:** текст главы — `book_text` (версия игрока, `edited_by='player'`, `published` по правилам существующего контура правок); `book_chapters` — только чтение (список глав).
- **Шаги:**
  1. Прочитать `work/workspace-design/index.html` и `work/workspace-design/obsidian.less` — источник истины разметки/стилей.
  2. Создать `engine/web/static/obsidian.less` (база + блоки справочника) и положить локальный `less.min.js`.
  3. Написать `wex.js` и `workspace.js`.
  4. Заменить `engine/web/index.html`: дерево файлов — главы книги (содержание `book.List`), вкладки/хлебные крошки — имя главы, редактор — текст главы, правая панель — оглавление и выбор бэкенда.
  5. Go-эндпоинты: `GET /api/book/toc?world=<slug>` (список глав: id, title, day, kind, status); `GET /api/book/chapter?world=<slug>&id=<N>` (текст через `book.OpenChapterText`); `POST /api/book/save` `{"world":"<slug>","chapter_id":N,"text":"…"}` (полный текст как версия игрока); `POST /api/llm/select` `{"provider":"<name>"}` (установить активного провайдера через существующий механизм). Резолв мира — как в существующих `/api/book/*`.
  6. Тесты хендлеров (toc/читать/сохранить во временном мире; выбор провайдера) + ui-lint.
- **Проверка:** `cd engine && go build ./... && go test ./internal/webapi/ ./internal/book/ -count=1 -timeout 15m && bash scripts/ui-check.sh release` → exit 0.
- **Документы:** `engine/internal/webapi/ROUTES.md` — добавить строки новых маршрутов (по образцу существующих).
- **Исполнитель:** код.
- **Не пересекайся:** `work/workspace-design/` только читается, не правится и не коммитится в `engine/web`; `fine/plan/99-LEDGER.md` не трогать (ревьюер закроет); прочие страницы `engine/web/*.html` (atlas/history/mcp/settings/wizard) и их JS не менять; существующие `/api/book/*` контракты не менять (только добавлять новые).

> ✅ закрыт 2026-11-30 — коммит 2be9921 (workspace: дерево глав, редактор, палитра, выбор LLM; ревью 1/3).
