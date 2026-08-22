-- Postgres baseline for key-management-service.
--
-- Generated from the production schema dumped out of PlanetScale, not from
-- this repository's MySQL migrations. The migrations describe what was
-- intended; the dump describes what is actually there, and on anime-api those
-- two disagreed -- a table its migrations create had been dropped from
-- production years ago and nothing noticed.
--
-- Worth knowing while reading this: every service shares one MySQL database
-- today. These tables sit alongside anime-api's, with a separate
-- __migrations_* tracker per service. Whether that stays true in Postgres is
-- an open decision; this file only covers the tables this service owns.

-- "keys" is not reserved in Postgres, so it needs no quoting -- unlike MySQL,
-- where it was backticked because KEY is.
CREATE TABLE keys (
  id varchar(64) NOT NULL,
  body text NOT NULL,
  created_at timestamptz(3) NOT NULL,
  deleted_at timestamptz(3),
  PRIMARY KEY (id)
);

CREATE INDEX idx_keys_created_at ON keys (created_at);
CREATE INDEX idx_keys_deleted_at ON keys (deleted_at);
