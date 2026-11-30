-- Список использованных заполнителей осевшей записи (D-154): JSON-массив
-- слот-токенов; у записей до миграции — пустой список.
ALTER TABLE sediment_scene ADD COLUMN slots TEXT NOT NULL DEFAULT '[]';
