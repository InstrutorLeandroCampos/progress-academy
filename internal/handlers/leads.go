package handlers

import (
	"net/mail"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"progress-academy/internal/store"
)

type leadFormData struct {
	Name     string
	Email    string
	WhatsApp string
	CourseID string
	Error    string
	Sent     bool
}

// CreateLead recebe o formulário de captura de lead (nome, e-mail,
// WhatsApp e curso de interesse opcional) e grava um novo registro em
// "leads" com status inicial "novo".
func (h *Handlers) CreateLead(c *fiber.Ctx) error {
	form := leadFormData{
		Name:     strings.TrimSpace(c.FormValue("name")),
		Email:    strings.TrimSpace(c.FormValue("email")),
		WhatsApp: strings.TrimSpace(c.FormValue("whatsapp")),
		CourseID: strings.TrimSpace(c.FormValue("course_id")),
	}

	render := func(status int) error {
		return c.Status(status).Render("partials/lead-form", fiber.Map{
			"Form":      form,
			"CSRFToken": csrfToken(c),
		})
	}

	if form.Name == "" || form.Email == "" || form.WhatsApp == "" {
		form.Error = "preencha nome, e-mail e whatsapp para continuar."
		return render(fiber.StatusOK)
	}

	if _, err := mail.ParseAddress(form.Email); err != nil {
		form.Error = "esse e-mail não parece válido — confira e tente de novo."
		return render(fiber.StatusOK)
	}

	var courseID *int64
	if form.CourseID != "" {
		id, err := strconv.ParseInt(form.CourseID, 10, 64)
		if err != nil {
			form.Error = "curso de interesse inválido."
			return render(fiber.StatusOK)
		}
		courseID = &id
	}

	if err := store.CreateLead(c.Context(), h.db, store.NewLead{
		Name:     form.Name,
		Email:    form.Email,
		WhatsApp: form.WhatsApp,
		CourseID: courseID,
	}); err != nil {
		return err
	}

	form.Sent = true
	return render(fiber.StatusOK)
}
