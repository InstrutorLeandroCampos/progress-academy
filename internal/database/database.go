// Package database abre e valida a conexão com o MySQL usada por toda a
// aplicação, via sqlx.
package database

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	_ "github.com/go-sql-driver/mysql"

	"progress-academy/internal/config"
)

// Connect abre a conexão com o MySQL, ajusta o pool e confirma
// conectividade com um Ping.
func Connect(cfg config.DBConfig) (*sqlx.DB, error) {
	db, err := sqlx.Connect("mysql", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("database: falha ao conectar: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("database: falha no ping: %w", err)
	}

	return db, nil
}
