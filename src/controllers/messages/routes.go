package messagesC

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

func UpdateMessage(c fiber.Ctx) error {
	var updateMessage messages.UpdateMessage
	if err := c.Bind().Body(&updateMessage); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	updateMessage.FromID = currentUser.ID
	if err := mDB.Updatemessage(&updateMessage); err != nil {
		return globalsH.ParsingError(c, err)
	}
	return c.JSON(fiber.Map{
		"message": "done",
	})
}

func DeleteMessage(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	message, err := mDB.GetIndividualMessage(id)
	if message.TowardsID != nil {
		if message.FromID != currentUser.ID {
			return globalsH.ManageErrors(c, 400, "the fuck are you trying to do?", nil)
		}
		if err := mDB.DeleteMessage(message.ID); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		return c.JSON(fiber.Map{
			"message": "done",
		})
	}
	if message.ToChannel == nil {
		_ = mDB.DeleteMessage(message.ID)
		return c.JSON(fiber.Map{
			"message": "weird fucking message",
		})
	}

	userMessage, err := uCache.GetByID(message.FromID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	badUser := func() error {
		return globalsH.ManageErrors(c, 400, "the fuck are you trying to do?", nil)
	}

	switch currentUser.RoleID {
	case roles.RoleNormal:
		if message.FromID != currentUser.ID {
			return badUser()
		}
		fallthrough
	case roles.RoleAdmin:
		if message.FromID == currentUser.ID {
			goto allGood
		}
		if userMessage.RoleID == roles.RoleNormal {
			goto allGood
		}
		return badUser()
	allGood:

		fallthrough
	case roles.RoleSuperAdmin:
		if err := mDB.DeleteMessage(message.ID); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		return c.JSON(fiber.Map{
			"message": "done",
		})
	default:
		return badUser()
	}

}

func GetDirectMessages(c fiber.Ctx) error {
	var getDirectMessages messages.GetDirectMessages
	if err := c.Bind().Query(&getDirectMessages); err != nil {
		return globalsH.ParsingError(c, err)
	}
	out, err := mDB.GetMessagesFromDirectMessage(&getDirectMessages)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(out)
}

func GetChannelMessages(c fiber.Ctx) error {
	var getChannel messages.GetChannelMessages
	if err := c.Bind().Query(&getChannel); err != nil {
		return globalsH.ParsingError(c, err)
	}
	out, err := mDB.GetMessagesFromChannel(&getChannel)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(out)
}

func GetTalkedTo(c fiber.Ctx) error {
	currentUser, _ := globalsH.GetUser(c)
	out, err := mDB.GetTalkedTo(currentUser.ID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(out)
}

func DeleteFileUpload(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	if err := mDB.DeleteMessageFile(currentUser.ID, id); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{
		"message": "done",
	})
}
