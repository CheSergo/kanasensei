CREATE TABLE IF NOT EXISTS words (
    id BIGSERIAL PRIMARY key,
    japan text not null,
    reading text not null,
    kana text not null,
    russian text,
    english text,
    part_of_speach text,
    level text,
    tags text[],
    created_at TIMESTAMP(0) with time zone not null DEFAULT NOW(),
    updated_at TIMESTAMP(0) with time zone not null DEFAULT NOW()
);
