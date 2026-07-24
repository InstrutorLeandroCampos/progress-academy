package handlers

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"

	"progress-academy/internal/store"
)

// CoursesIndex lista todos os cursos disponíveis.
func (h *Handlers) CoursesIndex(c *fiber.Ctx) error {
	courses, err := store.ListCourses(c.Context(), h.db)
	if err != nil {
		return err
	}

	return c.Render("courses/index", fiber.Map{
		"Title":   "Cursos — Progress Academy",
		"Courses": courses,
	}, "layout")
}

// CourseShow exibe os detalhes de um curso específico.
func (h *Handlers) CourseShow(c *fiber.Ctx) error {
	course, err := store.CourseBySlug(c.Context(), h.db, c.Params("slug"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fiber.ErrNotFound
		}
		return err
	}

	return c.Render("courses/show", fiber.Map{
		"Title":     course.Title + " — Progress Academy",
		"Course":    course,
		"CSRFToken": csrfToken(c),
		"Form":      leadFormData{CourseID: strconv.FormatInt(course.ID, 10)},
	}, "layout")
}
