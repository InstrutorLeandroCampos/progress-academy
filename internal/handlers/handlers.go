// Package handlers contém os handlers HTTP da aplicação.
package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/jmoiron/sqlx"
)

// CSRFContextKey é a chave usada pelo middleware csrf (ver internal/server)
// para expor o token da requisição atual via c.Locals, e que os handlers
// repassam aos templates como CSRFToken.
const CSRFContextKey = "csrf"

// Handlers agrupa as dependências necessárias para os handlers HTTP.
type Handlers struct {
	db      *sqlx.DB
	session *session.Store
}

// New cria um novo conjunto de handlers.
func New(db *sqlx.DB, store *session.Store) *Handlers {
	return &Handlers{db: db, session: store}
}

// csrfToken lê o token CSRF gerado para a requisição atual.
func csrfToken(c *fiber.Ctx) string {
	token, _ := c.Locals(CSRFContextKey).(string)
	return token
}
