-- 会話は「商品」と「問い合わせた人(buyer)」の組で1つ。相手は商品の出品者。
CREATE TABLE conversations (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    item_id    BIGINT UNSIGNED NOT NULL,
    buyer_id   BIGINT UNSIGNED NOT NULL,
    created_at DATETIME(6)     NOT NULL,
    updated_at DATETIME(6)     NOT NULL, -- 最後のメッセージの日時
    PRIMARY KEY (id),
    UNIQUE KEY uq_conversations_item_buyer (item_id, buyer_id),
    KEY idx_conversations_buyer (buyer_id, updated_at),
    CONSTRAINT fk_conversations_item FOREIGN KEY (item_id) REFERENCES items (id),
    CONSTRAINT fk_conversations_buyer FOREIGN KEY (buyer_id) REFERENCES users (id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;
