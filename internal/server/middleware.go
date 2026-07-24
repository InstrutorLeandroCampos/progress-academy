package server

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"

	"progress-academy/internal/auth"
)

// requireRole bloqueia o acesso a quem não estiver logado com o papel
// informado, redirecionando para o login.
func requireRole(store *session.Store, role string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		_, userRole, ok, err := auth.CurrentUser(store, c)
		if err != nil {
			return err
		}
		if !ok || userRole != role {
			return c.Redirect("/login")
		}
		return c.Next()
	}
}
