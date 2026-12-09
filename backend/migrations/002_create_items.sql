CREATE TABLE items (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    seller_id   BIGINT UNSIGNED NOT NULL,
    title       VARCHAR(100)    NOT NULL,
    description TEXT            NOT NULL,
    price       INT UNSIGNED    NOT NULL,
    status      VARCHAR(16)     NOT NULL DEFAULT 'on_sale', -- on_sale | sold
    created_at  DATETIME(6)     NOT NULL,
    PRIMARY KEY (id),
    KEY idx_items_created_at (created_at),
    KEY idx_items_seller (seller_id, created_at),
    CONSTRAINT fk_items_seller FOREIGN KEY (seller_id) REFERENCES users (id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;
