package handlers

import (
	"github.com/gofiber/fiber/v2"

	"progress-academy/internal/store"
)

// Home renderiza a página institucional inicial.
func (h *Handlers) Home(c *fiber.Ctx) error {
	courses, err := store.ListCourses(c.Context(), h.db)
	if err != nil {
		return err
	}

	return c.Render("home", fiber.Map{
		"Title":     "Progress Academy",
		"Courses":   courses,
		"CSRFToken": csrfToken(c),
		"Form":      leadFormData{},
	}, "layout")
}
