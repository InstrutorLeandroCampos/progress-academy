package handlers

import (
	"github.com/gofiber/fiber/v2"

	"progress-academy/internal/store"
)

// AdminLeadsIndex lista os leads capturados, mais recentes primeiro.
// Protegido por requireRole(admin) em internal/server.
func (h *Handlers) AdminLeadsIndex(c *fiber.Ctx) error {
	leads, err := store.ListLeads(c.Context(), h.db)
	if err != nil {
		return err
	}

	return c.Render("admin/leads", fiber.Map{
		"Title":     "Leads — admin",
		"Leads":     leads,
		"CSRFToken": csrfToken(c),
	}, "layout")
}
