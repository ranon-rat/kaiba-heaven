package messagesC

import (
	"github.com/gofiber/fiber/v3"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

func ResetPassword(c fiber.Ctx) error {
	var body struct {
		Confirmation string `json:"confirmation"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if body.Confirmation != "DELETE MY DMS" {
		return globalsH.ManageErrors(c, 400, "confirm deletion of all your direct messages", nil)
	}
	user, _ := globalsH.GetUser(c)
	if err := mDB.DeleteDirectMessages(user.ID); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if err := mDB.DeleteCipherKeys(user.ID); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{"message": "done"})
}
