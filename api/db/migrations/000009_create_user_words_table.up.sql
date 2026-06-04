CREATE TABLE IF NOT EXISTS user_words (
    user_id BIGSERIAL NOT NULL REFERENCES users ON DELETE CASCADE,
    word_id BIGSERIAL NOT NULL REFERENCES words(id) ON DELETE CASCADE,
    created_at TIMESTAMP(0) with time zone not null DEFAULT NOW(),
    PRIMARY KEY (user_id, word_id)
);
