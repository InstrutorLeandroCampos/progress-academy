package handlers

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"

	"progress-academy/internal/auth"
	"progress-academy/internal/store"
)

// LoginPage renderiza o formulário de login.
func (h *Handlers) LoginPage(c *fiber.Ctx) error {
	return c.Render("login", fiber.Map{
		"Title":     "Entrar — Progress Academy",
		"CSRFToken": csrfToken(c),
	}, "layout")
}

// Login autentica e-mail + senha e, em caso de sucesso, abre uma sessão
// via cookie. Alunos e admins usam o mesmo formulário; o redirecionamento
// pós-login depende do papel do usuário.
func (h *Handlers) Login(c *fiber.Ctx) error {
	email := strings.TrimSpace(c.FormValue("email"))
	password := c.FormValue("password")

	renderError := func(msg string) error {
		return c.Status(fiber.StatusUnauthorized).Render("login", fiber.Map{
			"Title":     "Entrar — Progress Academy",
			"CSRFToken": csrfToken(c),
			"Email":     email,
			"Error":     msg,
		}, "layout")
	}

	user, err := store.UserByEmail(c.Context(), h.db, email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return renderError("e-mail ou senha incorretos.")
		}
		return err
	}

	if !auth.CheckPassword(user.PasswordHash, password) {
		return renderError("e-mail ou senha incorretos.")
	}

	if err := auth.Login(h.session, c, user.ID, user.Role); err != nil {
		return err
	}

	if user.Role == "admin" {
		return c.Redirect("/admin/leads")
	}
	return c.Redirect("/")
}

// Logout encerra a sessão do usuário autenticado.
func (h *Handlers) Logout(c *fiber.Ctx) error {
	if err := auth.Logout(h.session, c); err != nil {
		return err
	}
	return c.Redirect("/login")
}
