// Package models contém as entidades de domínio mapeadas para as tabelas
// do MySQL (ver specs/project-spec.md, seção 4).
package models

import "time"

type User struct {
	ID           int64     `db:"id"`
	Name         string    `db:"name"`
	Email        string    `db:"email"`
	PasswordHash string    `db:"password_hash"`
	Role         string    `db:"role"`
	CreatedAt    time.Time `db:"created_at"`
}

const (
	RoleAluno     = "aluno"
	RoleAdmin     = "admin"
	RoleInstrutor = "instrutor"
)

type Course struct {
	ID                 int64   `db:"id"`
	Slug               string  `db:"slug"`
	Title              string  `db:"title"`
	Description        string  `db:"description"`
	Price              float64 `db:"price"`
	Track              string  `db:"track"`
	HasCareerMentoring bool    `db:"has_career_mentoring"`
	HasEnglish         bool    `db:"has_english"`
	DurationAccessDays int     `db:"duration_access_days"`
}

type Lead struct {
	ID        int64     `db:"id"`
	Name      string    `db:"name"`
	Email     string    `db:"email"`
	WhatsApp  string    `db:"whatsapp"`
	CourseID  *int64    `db:"course_id"`
	Status    string    `db:"status"`
	CreatedAt time.Time `db:"created_at"`
}

const (
	LeadStatusNovo        = "novo"
	LeadStatusContatado   = "contatado"
	LeadStatusMatriculado = "matriculado"
	LeadStatusPerdido     = "perdido"
)
