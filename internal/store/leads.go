package store

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"progress-academy/internal/models"
)

// NewLead representa os dados capturados no formulário de lead.
type NewLead struct {
	Name     string
	Email    string
	WhatsApp string
	CourseID *int64
}

// CreateLead insere um novo lead com status inicial "novo".
func CreateLead(ctx context.Context, db *sqlx.DB, lead NewLead) error {
	const q = `INSERT INTO leads (name, email, whatsapp, course_id, status)
		VALUES (?, ?, ?, ?, ?)`
	if _, err := db.ExecContext(ctx, q, lead.Name, lead.Email, lead.WhatsApp, lead.CourseID, models.LeadStatusNovo); err != nil {
		return fmt.Errorf("store: criar lead: %w", err)
	}
	return nil
}

// LeadWithCourse é um lead com o título do curso de interesse já
// resolvido, para exibição no painel admin.
type LeadWithCourse struct {
	models.Lead
	CourseTitle *string `db:"course_title"`
}

// ListLeads retorna os leads mais recentes primeiro, com o título do
// curso de interesse (quando houver).
func ListLeads(ctx context.Context, db *sqlx.DB) ([]LeadWithCourse, error) {
	var leads []LeadWithCourse
	const q = `SELECT l.id, l.name, l.email, l.whatsapp, l.course_id, l.status, l.created_at,
		c.title AS course_title
		FROM leads l
		LEFT JOIN courses c ON c.id = l.course_id
		ORDER BY l.created_at DESC`
	if err := db.SelectContext(ctx, &leads, q); err != nil {
		return nil, fmt.Errorf("store: listar leads: %w", err)
	}
	return leads, nil
}
