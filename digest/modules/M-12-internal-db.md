# M-12 · internal/db — три базы SQLite

Обычными словами: модуль открывает хранилища движка, ставит в них таблицы и
следит, кто вправе писать. Он же досоздаёт недостающие таблицы в уже живущих
мирах, когда выходит новая волна.

## Ответственность

- Открытие трёх баз SQLite: оперативная база мира (world db), общая книжная
  база (literary.db) и неизменяемая полка (base.db). Режим WAL, ожидание
  блокировки 5 с, внешние ключи на записи, только чтение на читающем хэндле,
  один коннект на писателя (`internal/db/open.go`).
- Схема и миграции: SQL-файлы зашиты в бинарник (`//go:embed schema`),
  применяются по возрастанию ведущего номера имени, учёт — в таблице
  `schema_migrations` с составным ключом (номер, имя) (`internal/db/migrate.go`).
- Карта писателей: у хэндла есть тег базы и тег писателя (`core`, `forge`,
  `sediment`, `bake`); запись в таблицу разрешена только её владельцу, иначе
  ошибка и событие журнала `db.foreign_writer` (`internal/db/writers.go`).
- Корни данных: `BaseRoot` = `base` (поставка баз языков, только чтение),
  `WorldsRoot` = `world_db` (миры и общая книжная база).

## Подсистемы

| Файл | Назначение |
|---|---|
| `internal/db/open.go` | `OpenWriter`/`OpenReader` дают сырой хэндл, `OpenWriterAs`/`OpenReaderAs` — хэндл с тегами; `Handle` добавляет чтение и проверяемую запись |
| `internal/db/writers.go` | карта «база+таблица → писатель» (58 доменных таблиц), проверка в `Exec` и `Tx` |
| `internal/db/migrate.go` | мигратор `Migrate`, `EnsureMigrated` для открытого хэндла, перестройка легаси-таблицы учёта |
| `internal/db/schema` | 30 SQL-файлов: world 16, literary 11, base 2, shared 1 |
| `internal/db/baseroot.go`, `internal/db/worldroot.go` | два корня каталогов, переменные для тестов |
| `internal/db/doc.go` | объявление пакета |

## Как ставится схема

Мигратор читает переданные каталоги схемы (`world`, `literary`, `shared`, в тестах `base`), сортирует
файлы по номеру и при равных номерах — в порядке перечисления каталогов. Уже
применённые пары (номер, имя) пропускаются, каждый новый файл идёт в одной
транзакции вместе со строкой учёта. В конце `user_version` базы выставляется
в максимальный применённый номер. Повторный запуск безопасен: так
`EnsureMigrated` доводит старый мир до текущей схемы без перерождения.

## Инварианты (что проверяет ревью)

1. Номер миграции без имени файла не идентичность: общая миграция
   `engine/internal/db/schema/shared/0002_vectors.sql` и
   `engine/internal/db/schema/literary/0002_sediment_idempotency.sql` делят
   номер 2.
2. Миграция и её запись учёта коммитятся вместе; при ошибке — откат.
3. Запись мимо карты невозможна: `Handle.Exec` и `Tx.Exec` сверяют таблицу,
   `Handle.Tx` отвергает чужой тег до начала транзакции.
4. Карта покрывает все доменные таблицы трёх баз ровно один раз; тест сверяет
   её с `schema/*/tables.txt` и с фактическим DDL.
5. `schema_migrations` карте не принадлежит — её пишет только мигратор.
6. `EnsureMigrated` идемпотентен: таблицы досоздаются, данные остаются.

## Подключение к живому контуру

Из пяти экспортированных функций продакшн зовёт все: `OpenWriterAs` — 40
вызовов, `OpenReader` — 15, `OpenReaderAs` — 12, `Migrate` — 1
(`internal/birth/birth.go:362`), `OpenWriter` — 1 (`internal/birth/birth.go:357`). Методы wiring не считает, а они в работе:
`EnsureMigrated` зовут `cmd/tns65/main.go` и
`internal/webapi/handlers_forge.go`, `Exec`/`Tx`/`Query` — весь движок.

Тёмная часть — поставка баз языков: `schemaDirs` не имеет ветки для `base`
(`engine/internal/db/migrate.go:119`), поэтому DDL каталога
`base` в живом контуре не применяется, а тег `bake` и база `DBBase` за
пределами пакета не встречаются (проверено grep'ом). Их покрывает только
`TestBaseSchema` и `TestWriterMapCoverage`; живые миры и книги целиком
идут через world и literary. Вторая тёмная зона — чтение через читающий
хэндл с тегом писателя: тег на чтении нигде не сверяется.

## Данные

- Мир: 35 доменных таблиц — `world_meta`, `characters`, `character_state`,
  `scenes`, `events`, `places`, `paths`, `rings`, `corridors`, `book_*`,
  `workshop_queue`, `saw_state`, `scene_*`, `deep_reads`, `world_lexicon`.
- Книжная: 18 — `book`, `book_*`, `bank_pool`, `pool_names`, `lit_template`,
  `horoscope_issue`, `forge_log`, `artifact`, `sediment_scene`, `dict_staging`.
- Полка языков: 5 — `narratives`, `verses`, `patterns`, `characters`, `vectors`.
- Общая миграция `engine/internal/db/schema/shared/0002_vectors.sql` кладёт
  `vectors` и в мир, и в книжную.
- Файлы: `<WorldsRoot>/worlds/<slug>/<slug>.db`, `<WorldsRoot>/literary.db`,
  `<BaseRoot>/base.<lang>.db`.

## Зависимости и потребители

Внутри — только `internal/journal` (событие о чужом писателе) и драйвер
SQLite modernc.org/sqlite. Потребителей 116 файлов продакшна: `cmd/tns65`,
`internal/webapi`, `internal/birth`, `internal/book`, `internal/workshop`,
`internal/paganel`, `internal/deepread` и прочие. Тестовых потребителей
больше полусотни, включая `e2e/`.

## Долг модуля

Найденное при дистилляции зарегистрировано записями D-116…D-119:
незадействованная схема полки, отсутствие тайм-аутов на запросах, глобальные
корни, миграционная ошибка без имени файла.

Факты (файлы, строки, вызовы, история): `digest/facts/internal-db.json`.
Реестр долга: `digest/90-DEBT.md`. История задач: от T-01-04…T-01-07 (пакет,
DDL, мигратор, карта писателей) до волн схемы T-12-10, T-14-03, T-17-04,
T-24-01, T-25-06, T-28-01 — 36 коммитов.
