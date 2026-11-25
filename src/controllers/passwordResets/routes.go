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
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	userLocal, _ := globalsH.GetUser(c)
	if userLocal.ID == passwordReset.UserID {
		return globalsH.ManageErrors(c, fiber.StatusForbidden, "You are not authorized to validate this password reset", nil)
	}

	err = uDB.ChangeHashedPassword(userLocal.ID, passwordReset.UserID, passwordReset.HashedPassword)
	if err != nil {
		return globalsH.ErrorDB(c, err)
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
