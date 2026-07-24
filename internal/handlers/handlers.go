// Package handlers contém os handlers HTTP da aplicação.
package handlers

import "github.com/jmoiron/sqlx"

// Handlers agrupa as dependências necessárias para os handlers HTTP.
type Handlers struct {
	db *sqlx.DB
}

// New cria um novo conjunto de handlers.
func New(db *sqlx.DB) *Handlers {
	return &Handlers{db: db}
}
