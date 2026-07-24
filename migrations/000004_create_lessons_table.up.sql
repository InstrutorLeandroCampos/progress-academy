CREATE TABLE lessons (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    module_id   BIGINT UNSIGNED NOT NULL,
    title       VARCHAR(190) NOT NULL,
    video_url   VARCHAR(255) NOT NULL,
    content_md  TEXT NOT NULL,
    `order`     INT NOT NULL DEFAULT 0,

    KEY idx_lessons_module_id (module_id),
    CONSTRAINT fk_lessons_module
        FOREIGN KEY (module_id) REFERENCES modules (id)
        ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
