package passwordResetsC

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

// GET /password-resets
func GetPasswordResets(c fiber.Ctx) error {
	search := c.Query("search")
	passwordResets, err := prDB.SelectPasswordReset(search)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(passwordResets)
}

// GET /password-resets/validate?id=
func ValidatePasswordReset(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	passwordReset, err := prDB.GetPasswordResetByID(id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	userLocal, _ := globalsH.GetUser(c)
	if userLocal.ID == passwordReset.UserID {
		return globalsH.ManageErrors(c, fiber.StatusForbidden, "You are not authorized to validate this password reset", nil)
	}

	oldKeys, err := uDB.GetKeysInfo(passwordReset.UserID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	// The old key backup is tied to the old password, so the keypair is
	// removed together with the conversations nobody can decrypt anymore.
	err = uDB.ChangeHashedPassword(userLocal.ID, passwordReset.UserID, passwordReset.HashedPassword, nil)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if mDB != nil && oldKeys.PublicKey != nil && *oldKeys.PublicKey != "" {
		if err := mDB.DeleteCipherKeys(passwordReset.UserID); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		if err := mDB.DeleteDirectMessages(passwordReset.UserID); err != nil {
			return globalsH.ErrorDB(c, err)
		}
	}
	err = prDB.DeletePasswordReset(id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	uCache.Delete(passwordReset.UserID)
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Password reset successful",
	})
}

// DELETE /password-resets/delete?id=
func DeletePasswordReset(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := prDB.DeletePasswordReset(id); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Password reset deleted",
	})
}
