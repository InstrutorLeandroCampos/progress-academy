package handlers

import "github.com/gofiber/fiber/v2"

// Home renderiza a página institucional inicial.
func (h *Handlers) Home(c *fiber.Ctx) error {
	return c.Render("home", fiber.Map{
		"Title": "Progress Academy",
	}, "layout")
}
