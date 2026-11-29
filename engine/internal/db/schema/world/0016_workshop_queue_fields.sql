-- Поля очереди мастерской (T-28-01, D-095/D-097). key — ключ дедупа заказа
-- (NULL у не-дедуп заказов), not_before — срок готовности строки в RFC3339 UTC.
-- Частичный UNIQUE держит уникальность ключа только среди живых строк: заказ с
-- тем же key в done/failed/cancelled не мешает новой постановке.
-- 0003 не правится (уже применена), колонки аддитивны.

ALTER TABLE workshop_queue ADD COLUMN key TEXT;
ALTER TABLE workshop_queue ADD COLUMN not_before TEXT NOT NULL DEFAULT '';

-- Старые строки получают срок готовности, равный моменту постановки: FIFO
-- по not_before совпадает с FIFO по created_at.
UPDATE workshop_queue SET not_before = created_at WHERE not_before = '';

CREATE UNIQUE INDEX workshop_queue_live_key_idx
    ON workshop_queue(key) WHERE status IN ('queued','running');
