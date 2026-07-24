ALTER TABLE enrollments
    DROP FOREIGN KEY fk_enrollments_payment,
    DROP KEY idx_enrollments_payment_id;
