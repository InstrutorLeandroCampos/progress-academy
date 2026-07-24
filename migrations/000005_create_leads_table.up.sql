CREATE TABLE leads (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name       VARCHAR(150) NOT NULL,
    email      VARCHAR(190) NOT NULL,
    whatsapp   VARCHAR(30) NOT NULL,
    course_id  BIGINT UNSIGNED NULL,
    status     ENUM('novo', 'contatado', 'matriculado', 'perdido') NOT NULL DEFAULT 'novo',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    KEY idx_leads_course_id (course_id),
    KEY idx_leads_status (status),
    CONSTRAINT fk_leads_course
        FOREIGN KEY (course_id) REFERENCES courses (id)
        ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
