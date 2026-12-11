-- Drops only the index; the keys table and its rows are untouched.
DROP INDEX CONCURRENTLY IF EXISTS idx_keys_created_at;
