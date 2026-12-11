-- Baseline: the keys table exactly as the .NET service's EF Core migration
-- 20220810145700_InitialCreate created it (Npgsql provider, snake_case naming):
-- text id with primary key "pk_keys", text body, timestamptz created_at and
-- nullable timestamptz deleted_at.
--
-- In production the table already exists with live keys, so this must be a
-- no-op there: IF NOT EXISTS, never DROP. It intentionally does not touch EF
-- Core's own history table (__migrations_key_management); golang-migrate
-- keeps its history in a separate table (see db/migration.go), so rolling
-- back to the .NET image finds EF's history exactly as it left it.
CREATE TABLE IF NOT EXISTS keys
(
    id         text                     NOT NULL,
    body       text                     NOT NULL,
    created_at timestamp with time zone NOT NULL,
    deleted_at timestamp with time zone NULL,
    CONSTRAINT pk_keys PRIMARY KEY (id)
);
