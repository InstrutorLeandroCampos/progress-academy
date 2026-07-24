CREATE TABLE modules (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    course_id  BIGINT UNSIGNED NOT NULL,
    title      VARCHAR(190) NOT NULL,
    `order`    INT NOT NULL DEFAULT 0,

    KEY idx_modules_course_id (course_id),
    CONSTRAINT fk_modules_course
        FOREIGN KEY (course_id) REFERENCES courses (id)
        ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
