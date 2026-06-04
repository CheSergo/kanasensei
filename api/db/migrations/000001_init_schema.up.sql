-- Таблица символов хираганы
CREATE TABLE IF NOT EXISTS hiragana (
    hiragana_id BIGSERIAL PRIMARY KEY,
    symbol VARCHAR(10) NOT NULL UNIQUE,
    romaji VARCHAR(20) NOT NULL,
    stroke_order text[] NOT NULL,
    example text,
    example_translate text,
    audio text,
    image text,
    order_num smallint NOT NULL,
    created_at TIMESTAMP(0) with time zone not null DEFAULT NOW()
);

-- Таблица символов катаканы
CREATE TABLE IF NOT EXISTS katakana (
    katakana_id BIGSERIAL PRIMARY KEY,
    symbol VARCHAR(10) NOT NULL UNIQUE,
    romaji VARCHAR(20) NOT NULL,
    stroke_order text[] NOT NULL,
    example text,
    example_translate text,
    audio text,
    image text,
    order_num smallint NOT NULL,
    created_at TIMESTAMP(0) with time zone not null DEFAULT NOW()
);

-- Таблица иероглифов кандзи
CREATE TABLE IF NOT EXISTS kanji (
    kanji_id BIGSERIAL PRIMARY KEY,
    character VARCHAR(10) NOT NULL UNIQUE,
    stroke_count INTEGER,
    stroke_order text[] NOT NULL,
    example text,
    example_translate text,
    audio text,
    image text,
    grade INTEGER CHECK (grade BETWEEN 1 AND 6),
    jlpt_level INTEGER CHECK (jlpt_level BETWEEN 1 AND 5),
    created_at TIMESTAMP(0) with time zone not null DEFAULT NOW()
);

-- Таблица словаря
CREATE TABLE IF NOT EXISTS dictionary (
    dictionary_id BIGSERIAL PRIMARY KEY,
    word text NOT NULL,
    reading text,
    meaning text,
    created_at TIMESTAMP(0) with time zone not null DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS dictionary_kanji (
    dictionary_id BIGINT references dictionary(dictionary_id),
    kanji_id BIGINT references kanji(kanji_id),
    PRIMARY KEY (dictionary_id, kanji_id)
);

CREATE TABLE IF NOT EXISTS dictionary_hiragana (
    dictionary_id BIGINT references dictionary(dictionary_id),
    hiragana_id BIGINT references hiragana(hiragana_id),
    symbols text[] NOT NULL
);

CREATE TABLE IF NOT EXISTS dictionary_katakana (
    dictionary_id BIGINT references dictionary(dictionary_id),
    katakana_id BIGINT references katakana(katakana_id),
    symbols text[] NOT NULL
);
