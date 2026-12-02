package public

import (
	"context"
	"time"
	"uuid"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/passwordReset"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/sync/semaphore"
)

// the semaphore just makes it so there is only a limited
// amount of calls in multiple threads
var semLogin = semaphore.NewWeighted(4)

func PostLogin(c fiber.Ctx) error {
	if err := semLogin.Acquire(context.TODO(), 1); err != nil {
		return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "failed aquiring semaphore", err)
	}
	defer semLogin.Release(1)
	var login users.Login

	if err := c.Bind().Body(&login); err != nil {
		return globalsH.ParsingError(c, err)
	}

	h, err := uDB.GetHashedPasswordByUsername(login.Username)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if h.DisableUser {
		return globalsH.ManageErrors(c,
			fiber.StatusUnauthorized, "disabled user", nil)
	}
	if bcrypt.CompareHashAndPassword([]byte(h.HashedPassword), []byte(login.Password)) != nil {
		return globalsH.ManageErrors(c,
			fiber.StatusBadRequest, "password is not valid", nil)
	}
	tokenstr, err := jwt.NewWithClaims(jwt.SigningMethodHS256, users.AccountJWT{
		ExpiresAt:     jwt.NewNumericDate(time.Now().Add(time.Hour * 24 * 30)),
		IssuedAt:      jwt.NewNumericDate(time.Now()),
		SessionID:     uuid.NewV7(),
		BasicUserInfo: h.BasicUserInfo,
	}).SignedString([]byte(consts.Signature))

	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if err := uDB.UpdateLastLogin(h.ID); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	keyInfo, err := uDB.GetKeysInfo(h.ID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	// you are the one thats supposed to unencrypt the answer in the frontend
	// you are supposed to unencrypt the public key yourself
	return c.Status(fiber.StatusOK).JSON(users.LoginAnswer{
		KeyInfo: keyInfo,
		Token:   tokenstr,
	})
}

func DeleteUnlog(c fiber.Ctx) error {

	user, _ := globalsH.GetAccountJWT(c)
	if err := uDB.BanSession(user.SessionID.String()); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	bannedSessionsCache.Set(user.SessionID.String())
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "done",
	})
}

func PostPasswordReset(c fiber.Ctx) error {
	var passReset passwordReset.InsertPasswordReset
	if err := c.Bind().Body(&passReset); err != nil {
		return globalsH.ParsingError(c, err)
	}

	if err := prDB.InsertPasswordReset(&passReset); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "ok",
	})

}

func GetMe(c fiber.Ctx) error {
	user, _ := globalsH.GetUser(c)
	return c.Status(fiber.StatusOK).JSON(user)
}
