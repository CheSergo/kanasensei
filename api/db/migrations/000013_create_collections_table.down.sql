-- Dropping only `collections CASCADE` removes the FK on collection_words but leaves the junction table.
-- One statement lets PostgreSQL drop in valid FK order (see DROP TABLE … multiple tables).
DROP TABLE IF EXISTS collection_words, collections CASCADE;
