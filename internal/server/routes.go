package server

import (
	"github.com/gofiber/fiber/v2"

	"progress-academy/internal/handlers"
	"progress-academy/internal/models"
)

// registerRoutes concentra a árvore de rotas da aplicação. Conforme os
// módulos forem implementados (checkout, LMS), cada um ganha seu próprio
// grupo de rotas aqui.
func registerRoutes(app *fiber.App, deps Deps) {
	h := handlers.New(deps.DB, deps.Session)

	app.Get("/health", h.Health)

	// institucional
	app.Get("/", h.Home)
	app.Get("/cursos", h.CoursesIndex)
	app.Get("/cursos/:slug", h.CourseShow)
	app.Get("/metodologia", h.Methodology)

	// captura de leads
	app.Post("/leads", h.CreateLead)

	// autenticação
	app.Get("/login", h.LoginPage)
	app.Post("/login", h.Login)
	app.Post("/logout", h.Logout)

	// admin
	admin := app.Group("/admin", requireRole(deps.Session, models.RoleAdmin))
	admin.Get("/leads", h.AdminLeadsIndex)
}
