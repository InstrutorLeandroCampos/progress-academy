ALTER TABLE enrollments
    ADD KEY idx_enrollments_payment_id (payment_id),
    ADD CONSTRAINT fk_enrollments_payment
        FOREIGN KEY (payment_id) REFERENCES payments (id)
        ON DELETE SET NULL;
