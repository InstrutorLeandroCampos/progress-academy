CREATE TABLE courses (
    id                    BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    slug                  VARCHAR(190) NOT NULL,
    title                 VARCHAR(190) NOT NULL,
    description           TEXT NOT NULL,
    price                 DECIMAL(10,2) NOT NULL,
    track                 ENUM('fullstack', 'backend', 'frontend', 'excel', 'data') NOT NULL,
    has_career_mentoring  BOOLEAN NOT NULL DEFAULT FALSE,
    has_english           BOOLEAN NOT NULL DEFAULT FALSE,
    duration_access_days  INT NOT NULL DEFAULT 365,

    UNIQUE KEY uq_courses_slug (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
