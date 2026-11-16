-- Общий пул имён героев книг (МК-5, 16.11). Имена всех книг литературной базы
-- собираются в одну таблицу: строка на персонажа, одинаковые имена из разных
-- книг — разные строки (дедупликации по имени нет). Мир без книги-источника
-- берёт имена лиц из этого пула, предпочитая героев с полным описанием
-- (desc_rating) и культурой имени под страну мира. Персонаж удаляется вместе с
-- картой книги (повторная ковка, очистка) — строка пула уходит каскадом, иначе
-- FOREIGN KEY держал бы удаление book_character. Миграция аддитивная: миры до
-- 0007 этих таблиц не имеют, перенос записей не нужен (SCR-§4).
CREATE TABLE pool_names (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    character_id INTEGER NOT NULL REFERENCES book_character(id) ON DELETE CASCADE,
    book_id INTEGER NOT NULL,
    culture TEXT NOT NULL DEFAULT '',
    desc_rating INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    -- Одна строка на персонажа: сбор идемпотентен, повторный запуск обновляет
    -- строку по character_id, а не дублирует её.
    UNIQUE (character_id)
);

CREATE INDEX idx_pool_names_culture ON pool_names(culture);
CREATE INDEX idx_pool_names_desc_rating ON pool_names(desc_rating DESC);
