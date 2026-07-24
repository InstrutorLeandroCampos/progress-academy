package handlers

import "github.com/gofiber/fiber/v2"

// Health confirma que a aplicação e a conexão com o banco estão de pé.
// Útil para health checks da plataforma de hospedagem.
func (h *Handlers) Health(c *fiber.Ctx) error {
	if err := h.db.Ping(); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status": "unavailable",
			"error":  err.Error(),
		})
	}
	return c.JSON(fiber.Map{"status": "ok"})
}
