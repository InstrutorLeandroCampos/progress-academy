CREATE TABLE payments (
    id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    enrollment_id  BIGINT UNSIGNED NOT NULL,
    mp_payment_id  VARCHAR(100) NOT NULL,
    amount         DECIMAL(10,2) NOT NULL,
    method         VARCHAR(30) NOT NULL,
    status         VARCHAR(30) NOT NULL,
    raw_payload    JSON NOT NULL,

    UNIQUE KEY uq_payments_mp_payment_id (mp_payment_id),
    KEY idx_payments_enrollment_id (enrollment_id),
    CONSTRAINT fk_payments_enrollment
        FOREIGN KEY (enrollment_id) REFERENCES enrollments (id)
        ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
