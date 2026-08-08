CREATE TABLE IF NOT EXISTS `keys`
(
    `id`         VARCHAR(64)  NOT NULL,
    `body`       TEXT         NOT NULL,
    `created_at` DATETIME(3)  NOT NULL,
    `deleted_at` DATETIME(3)  NULL DEFAULT NULL,
    PRIMARY KEY (`id`),
    KEY `idx_keys_created_at` (`created_at`),
    KEY `idx_keys_deleted_at` (`deleted_at`)
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4;
