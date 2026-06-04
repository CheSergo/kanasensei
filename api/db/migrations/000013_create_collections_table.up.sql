-- Collections: per-user named groups (folders) for organizing words from the global table.

CREATE TABLE collections (
  collection_id          bigserial PRIMARY KEY,
  user_id     bigint NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
  name        varchar(200) NOT NULL,
  description text NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),

  CONSTRAINT collections_name_not_blank CHECK (btrim(name) <> '')
);

CREATE INDEX idx_collections_user_created
  ON collections (user_id, created_at DESC);

COMMENT ON TABLE collections IS 'User-owned vocabulary folders; words are linked via collection_words.';


-- Which words appear in which collection (many-to-many: users.words <-> collections).

CREATE TABLE collection_words (
  collection_id bigint NOT NULL REFERENCES collections (collection_id) ON DELETE CASCADE,
  word_id       bigint NOT NULL REFERENCES words (id) ON DELETE CASCADE,
  added_at      timestamptz NOT NULL DEFAULT now(),

  PRIMARY KEY (collection_id, word_id)
);

CREATE INDEX idx_collection_words_word
  ON collection_words (word_id);

COMMENT ON TABLE collection_words IS 'Junction: word rows attached to a collection (typically also in user_words for that user).';
