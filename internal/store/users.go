package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"progress-academy/internal/models"
)

// UserByEmail busca um usuário pelo e-mail (usado no login).
func UserByEmail(ctx context.Context, db *sqlx.DB, email string) (models.User, error) {
	var user models.User
	const q = `SELECT id, name, email, password_hash, role, created_at
		FROM users WHERE email = ?`
	if err := db.GetContext(ctx, &user, q, email); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, ErrNotFound
		}
		return models.User{}, fmt.Errorf("store: buscar usuário por e-mail: %w", err)
	}
	return user, nil
}

// CreateUser insere um novo usuário e retorna o ID gerado.
func CreateUser(ctx context.Context, db *sqlx.DB, name, email, passwordHash, role string) (int64, error) {
	const q = `INSERT INTO users (name, email, password_hash, role) VALUES (?, ?, ?, ?)`
	res, err := db.ExecContext(ctx, q, name, email, passwordHash, role)
	if err != nil {
		return 0, fmt.Errorf("store: criar usuário: %w", err)
	}
	return res.LastInsertId()
}
