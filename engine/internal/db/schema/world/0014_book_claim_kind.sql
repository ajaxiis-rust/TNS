-- Категория банка двойной природы (механика №24, P4 шаг 4.2): заявка книги,
-- крючок или обещание. Колонка аддитивна: старые строки получают 'claim';
-- вектор смысла по-прежнему в vector_id (0 — не считан).
ALTER TABLE book_claim ADD COLUMN kind TEXT NOT NULL DEFAULT 'claim' CHECK (kind IN ('claim','hook','promise'));
