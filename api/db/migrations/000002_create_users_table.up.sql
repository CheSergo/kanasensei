-- Таблица пользователей
CREATE TABLE IF NOT EXISTS users (
    user_id BIGSERIAL PRIMARY KEY,
    username text NOT NULL UNIQUE,
    email citext NOT NULL UNIQUE,
    password_hash bytea NOT NULL,
    activated bool NOT NULL,
    is_admin bool NOT NULL DEFAULT false,
    version integer NOT NULL DEFAULT 1,
    created_at TIMESTAMP(0) with time zone not null DEFAULT NOW()
);

-- Пользовательские списки слов
-- CREATE TABLE IF NOT EXISTS user_word_lists (
--     id BIGSERIAL PRIMARY KEY,
--     user_id INTEGER NOT NULL references users(user_id),
--     word_id INTEGER NOT NULL references dictionary(dictionary_id),
--     added_date TIMESTAMP(0) with time zone not null DEFAULT NOW(),
--     last_reviewed_date TIMESTAMP,
--     review_count INTEGER DEFAULT 0,
--     next_review_date TIMESTAMP,
--     UNIQUE(user_id, word_id)
-- );
