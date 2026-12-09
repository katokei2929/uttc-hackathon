CREATE TABLE purchases (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    item_id    BIGINT UNSIGNED NOT NULL,
    buyer_id   BIGINT UNSIGNED NOT NULL,
    price      INT UNSIGNED    NOT NULL, -- 購入時点の価格
    created_at DATETIME(6)     NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_purchases_item (item_id), -- 1つの商品は1回しか買えない
    KEY idx_purchases_buyer (buyer_id, created_at),
    CONSTRAINT fk_purchases_item FOREIGN KEY (item_id) REFERENCES items (id),
    CONSTRAINT fk_purchases_buyer FOREIGN KEY (buyer_id) REFERENCES users (id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;
