CREATE TABLE keys (
    id         VARCHAR(64)  NOT NULL,
    body       TEXT         NOT NULL,
    created_at timestamptz(3)  NOT NULL,
    deleted_at timestamptz(3)  NULL DEFAULT NULL,
    PRIMARY KEY (id)
);
CREATE INDEX idx_keys_created_at ON keys (created_at);
CREATE INDEX idx_keys_deleted_at ON keys (deleted_at);
