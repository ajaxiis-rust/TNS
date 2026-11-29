-- Уникальность имени места (T-24-01, D-005). До этой миграции её держала
-- проверка кода между SELECT и INSERT: гонка могла записать второй place с тем
-- же именем. Миграция сводит существующие дубли к строке с наименьшим id,
-- переводит ссылки на неё и ставит UNIQUE-индекс; код вставки обрабатывает
-- конфликт (ON CONFLICT) вместо проверки-перед-вставкой.

-- Пары «удаляемый дубль → оставленная строка» по каждому имени.
CREATE TEMP TABLE place_name_dupes AS
SELECT p.id AS dup_id, k.keep_id
FROM places p
JOIN (SELECT name, MIN(id) AS keep_id FROM places GROUP BY name) k ON k.name = p.name
WHERE p.id <> k.keep_id;

-- Ссылки на дубли переводятся на оставленную строку места. character_state,
-- scenes, collisions, corridors и player_map хранят place_id; paths — оба конца.
UPDATE character_state
SET place_id = (SELECT keep_id FROM place_name_dupes WHERE dup_id = character_state.place_id)
WHERE place_id IN (SELECT dup_id FROM place_name_dupes);

UPDATE scenes
SET place_id = (SELECT keep_id FROM place_name_dupes WHERE dup_id = scenes.place_id)
WHERE place_id IN (SELECT dup_id FROM place_name_dupes);

UPDATE collisions
SET place_id = (SELECT keep_id FROM place_name_dupes WHERE dup_id = collisions.place_id)
WHERE place_id IN (SELECT dup_id FROM place_name_dupes);

UPDATE paths
SET from_place_id = (SELECT keep_id FROM place_name_dupes WHERE dup_id = paths.from_place_id)
WHERE from_place_id IN (SELECT dup_id FROM place_name_dupes);

UPDATE paths
SET to_place_id = (SELECT keep_id FROM place_name_dupes WHERE dup_id = paths.to_place_id)
WHERE to_place_id IN (SELECT dup_id FROM place_name_dupes);

UPDATE corridors
SET from_place_id = (SELECT keep_id FROM place_name_dupes WHERE dup_id = corridors.from_place_id)
WHERE from_place_id IN (SELECT dup_id FROM place_name_dupes);

UPDATE corridors
SET to_place_id = (SELECT keep_id FROM place_name_dupes WHERE dup_id = corridors.to_place_id)
WHERE to_place_id IN (SELECT dup_id FROM place_name_dupes);

-- player_map: place_id — PRIMARY KEY. Известность дубля переносится на
-- оставленную строку, только если её там ещё нет; затем дубли удаляются.
INSERT OR IGNORE INTO player_map (place_id, known_at, drawn)
SELECT k.keep_id, pm.known_at, pm.drawn
FROM player_map pm
JOIN place_name_dupes k ON k.dup_id = pm.place_id;
DELETE FROM player_map WHERE place_id IN (SELECT dup_id FROM place_name_dupes);

-- Путь между двумя дублями одного имени после сведения стал петлёй.
DELETE FROM paths WHERE from_place_id = to_place_id;

DELETE FROM places WHERE id IN (SELECT dup_id FROM place_name_dupes);
DROP TABLE place_name_dupes;

CREATE UNIQUE INDEX places_name_unique_idx ON places (name);
