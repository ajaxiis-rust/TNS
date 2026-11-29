-- Удаление priority/step очереди мастерской (T-28-04, D-095/D-099). Порядок
-- очереди задаёт not_before, а ступень паузы — вид заказа (min_idle). SQLite
-- поддерживает DROP COLUMN с версии 3.35; обе колонки не входят в индексы.

ALTER TABLE workshop_queue DROP COLUMN priority;
ALTER TABLE workshop_queue DROP COLUMN step;
