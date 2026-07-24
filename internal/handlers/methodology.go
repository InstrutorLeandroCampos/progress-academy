package handlers

import "github.com/gofiber/fiber/v2"

// Methodology renderiza a página institucional de metodologia.
func (h *Handlers) Methodology(c *fiber.Ctx) error {
	return c.Render("methodology", fiber.Map{
		"Title": "Metodologia — Progress Academy",
	}, "layout")
}
