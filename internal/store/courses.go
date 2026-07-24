package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"progress-academy/internal/models"
)

var ErrNotFound = errors.New("store: registro não encontrado")

// ListCourses retorna todos os cursos, ordenados por título.
func ListCourses(ctx context.Context, db *sqlx.DB) ([]models.Course, error) {
	var courses []models.Course
	const q = `SELECT id, slug, title, description, price, track,
		has_career_mentoring, has_english, duration_access_days
		FROM courses ORDER BY title`
	if err := db.SelectContext(ctx, &courses, q); err != nil {
		return nil, fmt.Errorf("store: listar cursos: %w", err)
	}
	return courses, nil
}

// CourseBySlug busca um curso pelo slug público.
func CourseBySlug(ctx context.Context, db *sqlx.DB, slug string) (models.Course, error) {
	var course models.Course
	const q = `SELECT id, slug, title, description, price, track,
		has_career_mentoring, has_english, duration_access_days
		FROM courses WHERE slug = ?`
	if err := db.GetContext(ctx, &course, q, slug); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Course{}, ErrNotFound
		}
		return models.Course{}, fmt.Errorf("store: buscar curso por slug: %w", err)
	}
	return course, nil
}
