-- enrollments.payment_id e payments.enrollment_id se referenciam
-- mutuamente. A FK de enrollments -> payments é adicionada depois que a
-- tabela payments existir (ver migration 000008).
CREATE TABLE enrollments (
    id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id       BIGINT UNSIGNED NOT NULL,
    course_id     BIGINT UNSIGNED NOT NULL,
    purchased_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at    TIMESTAMP NOT NULL,
    payment_id    BIGINT UNSIGNED NULL,
    status        ENUM('ativo', 'expirado', 'cancelado') NOT NULL DEFAULT 'ativo',

    KEY idx_enrollments_user_id (user_id),
    KEY idx_enrollments_course_id (course_id),
    CONSTRAINT fk_enrollments_user
        FOREIGN KEY (user_id) REFERENCES users (id)
        ON DELETE CASCADE,
    CONSTRAINT fk_enrollments_course
        FOREIGN KEY (course_id) REFERENCES courses (id)
        ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
