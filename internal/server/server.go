// Package server monta a aplicação Fiber: engine de views, middlewares
// globais e o registro das rotas.
package server

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/csrf"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/gofiber/template/html/v2"
	"github.com/jmoiron/sqlx"

	"progress-academy/internal/config"
	"progress-academy/internal/handlers"
)

// Deps concentra as dependências compartilhadas pelos handlers.
type Deps struct {
	Config  config.Config
	DB      *sqlx.DB
	Session *session.Store
}

// New constrói e configura a aplicação Fiber.
func New(cfg config.Config, db *sqlx.DB) *fiber.App {
	engine := html.New("./web/templates", ".html")
	engine.Reload(!cfg.IsProduction())

	app := fiber.New(fiber.Config{
		Views:                 engine,
		ErrorHandler:          errorHandler,
		DisableStartupMessage: cfg.IsProduction(),
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Static("/static", "./web/static")

	store := session.New(session.Config{
		Expiration:     cfg.SessionMaxAge,
		KeyLookup:      "cookie:session_id",
		CookieHTTPOnly: true,
		CookieSecure:   cfg.IsProduction(),
		CookieSameSite: "Lax",
	})

	app.Use(csrf.New(csrf.Config{
		Session:        store,
		KeyLookup:      "form:_csrf",
		ContextKey:     handlers.CSRFContextKey,
		CookieSecure:   cfg.IsProduction(),
		CookieSameSite: "Lax",
	}))

	deps := Deps{Config: cfg, DB: db, Session: store}
	registerRoutes(app, deps)

	return app
}

func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if fe, ok := err.(*fiber.Error); ok {
		code = fe.Code
	}

	log.Printf("http error: %v", err)

	if code == fiber.StatusNotFound {
		return c.Status(code).Render("errors/404", fiber.Map{})
	}
	return c.Status(code).Render("errors/500", fiber.Map{})
}
