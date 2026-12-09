-- 画像本体を一覧のクエリで読まないよう、items とは別のテーブルに置く。
CREATE TABLE item_images (
    item_id      BIGINT UNSIGNED NOT NULL,
    content_type VARCHAR(32)     NOT NULL,
    data         MEDIUMBLOB      NOT NULL,
    PRIMARY KEY (item_id),
    CONSTRAINT fk_item_images_item FOREIGN KEY (item_id) REFERENCES items (id) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;
