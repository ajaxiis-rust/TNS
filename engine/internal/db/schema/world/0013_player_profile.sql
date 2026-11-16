-- Профиль психотипа игрока и банк заявок/крючков/обещаний (P4, шаг 4.2):
-- разбор world_meta.analysis пишется сюда без LLM. Профиль один на мир
-- (id = 1): оси и 14 метрик — объекты JSON имя → число, type_code — код
-- психотипа из 16, voice_json — голос, язык и повествование.
CREATE TABLE player_profile (
    id INTEGER PRIMARY KEY,
    axes_json TEXT NOT NULL,
    metrics_json TEXT NOT NULL,
    type_code TEXT NOT NULL,
    voice_json TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

-- Заявки/крючки/обещания — строки банка двойной природы (механика №24):
-- категория в kind, текст в text. book_claim получает третью категорию
-- (заявка книги — 'claim'); vector_id = 0 — вектор смысла не считан.
ALTER TABLE book_claim ADD COLUMN kind TEXT NOT NULL DEFAULT 'claim' CHECK (kind IN ('claim','hook','promise'));
