-- Canonical baseline schema for the Todo API.
-- Requires PostgreSQL 18 or later for the built-in uuidv7() function.
-- Copy this file into the implementation repository as the first migration,
-- then adapt only the migration wrapper or procedural syntax required by the
-- selected migration tool. Do not change tables, constraints, or indexes
-- without documenting the deviation in DECISIONS.md.
-- No extensions are required. UUIDv7 is time-ordered and index-friendly.

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE users (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  username TEXT NOT NULL UNIQUE,
  display_name TEXT NOT NULL CHECK (char_length(btrim(display_name)) > 0 AND char_length(display_name) <= 255),
  password_hash TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE lists (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  owner_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  name TEXT NOT NULL CHECK (char_length(btrim(name)) > 0 AND char_length(name) <= 255),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE tasks (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  list_id UUID NOT NULL REFERENCES lists (id) ON DELETE CASCADE,
  title TEXT NOT NULL CHECK (char_length(btrim(title)) > 0 AND char_length(title) <= 255),
  completed BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER users_set_updated_at
  BEFORE UPDATE ON users
  FOR EACH ROW
  EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER lists_set_updated_at
  BEFORE UPDATE ON lists
  FOR EACH ROW
  EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER tasks_set_updated_at
  BEFORE UPDATE ON tasks
  FOR EACH ROW
  EXECUTE FUNCTION set_updated_at();

CREATE INDEX lists_owner_updated_idx ON lists (owner_id, updated_at DESC, id DESC);
CREATE INDEX lists_owner_created_idx ON lists (owner_id, created_at DESC, id DESC);
CREATE INDEX lists_owner_name_idx ON lists (owner_id, name);
CREATE INDEX tasks_list_updated_idx ON tasks (list_id, updated_at DESC, id DESC);
CREATE INDEX tasks_list_created_idx ON tasks (list_id, created_at DESC, id DESC);
CREATE INDEX tasks_list_completed_idx ON tasks (list_id, completed);
