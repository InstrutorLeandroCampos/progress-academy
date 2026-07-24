package auth

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
)

const (
	sessionKeyUserID = "user_id"
	sessionKeyRole   = "role"
)

// Login abre (ou recupera) a sessão da requisição, regenera o ID para
// evitar fixação de sessão e grava o usuário autenticado.
func Login(store *session.Store, c *fiber.Ctx, userID int64, role string) error {
	sess, err := store.Get(c)
	if err != nil {
		return err
	}
	if err := sess.Regenerate(); err != nil {
		return err
	}
	sess.Set(sessionKeyUserID, userID)
	sess.Set(sessionKeyRole, role)
	return sess.Save()
}

// Logout destrói a sessão atual.
func Logout(store *session.Store, c *fiber.Ctx) error {
	sess, err := store.Get(c)
	if err != nil {
		return err
	}
	return sess.Destroy()
}

// CurrentUser lê o usuário autenticado na sessão da requisição, se houver.
func CurrentUser(store *session.Store, c *fiber.Ctx) (userID int64, role string, ok bool, err error) {
	sess, err := store.Get(c)
	if err != nil {
		return 0, "", false, err
	}

	rawID := sess.Get(sessionKeyUserID)
	rawRole := sess.Get(sessionKeyRole)
	if rawID == nil || rawRole == nil {
		return 0, "", false, nil
	}

	id, idOK := rawID.(int64)
	r, roleOK := rawRole.(string)
	if !idOK || !roleOK {
		return 0, "", false, errors.New("auth: dados de sessão em formato inesperado")
	}

	return id, r, true, nil
}
