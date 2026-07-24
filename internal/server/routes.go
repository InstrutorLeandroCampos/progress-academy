package server

import (
	"github.com/gofiber/fiber/v2"

	"progress-academy/internal/handlers"
)

// registerRoutes concentra a árvore de rotas da aplicação. Conforme os
// módulos forem implementados (institucional, auth, checkout, LMS, admin),
// cada um ganha seu próprio grupo de rotas aqui.
func registerRoutes(app *fiber.App, deps Deps) {
	h := handlers.New(deps.DB)

	app.Get("/health", h.Health)

	app.Get("/", h.Home)

	// api := app.Group("/api")
	// admin := app.Group("/admin", authMiddleware(deps))
}
