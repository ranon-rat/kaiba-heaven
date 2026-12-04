package messagesC

import (
	"log"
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
	if updateMessage.ID <= 0 {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "invalid message id", nil)
	}
	if err := validate.Struct(updateMessage); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	updateMessage.FromID = currentUser.ID
	if err := mDB.Updatemessage(&updateMessage); err != nil {
		return globalsH.ErrorDB(c, err)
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
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	badUser := func() error {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "the fuck are you trying to do?", nil)
	}

	// Direct messages can only be removed by their sender.
	if message.TowardsID != nil {
		if message.FromID != currentUser.ID {
			return badUser()
		}
		if err := mDB.DeleteMessage(message.ID); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		return c.JSON(fiber.Map{
			"message": "done",
		})
	}
	if message.ToChannel == nil {
		if err := mDB.DeleteMessage(message.ID); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		return c.JSON(fiber.Map{
			"message": "weird fucking message",
		})
	}

	userMessage, err := uCache.GetByID(message.FromID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}

	allowed := false
	switch currentUser.RoleID {
	case roles.RoleSuperAdmin:
		allowed = true
	case roles.RoleAdmin:
		allowed = message.FromID == currentUser.ID || userMessage.RoleID == roles.RoleNormal
	case roles.RoleNormal:
		allowed = message.FromID == currentUser.ID
	}
	if !allowed {
		return badUser()
	}

	if err := mDB.DeleteMessage(message.ID); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{
		"message": "done",
	})
}

func GetDirectMessages(c fiber.Ctx) error {
	var getDirectMessages messages.GetDirectMessages
	if err := c.Bind().Query(&getDirectMessages); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	// Never trust the from_id sent by the client: a user may only read their
	// own conversations.
	getDirectMessages.FromID = currentUser.ID
	if getDirectMessages.TowardsID <= 0 {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "invalid user id", nil)
	}
	getDirectMessages.Page = pageOrDefault(getDirectMessages.Page)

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
	if getChannel.ChannelID <= 0 {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "invalid channel id", nil)
	}
	getChannel.Page = pageOrDefault(getChannel.Page)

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
	file, err := mDB.GetMessageFile(currentUser.ID, id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if err := mDB.DeleteMessageFile(currentUser.ID, id); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if err := local.DeleteURLs([]string{file.FileURL}); err != nil {
		// The database row is already gone; do not turn a cleanup failure into
		// a failed request.
		log.Println("error deleting message file:", err)
	}
	return c.JSON(fiber.Map{
		"message": "done",
	})
}

func pageOrDefault(page int) int {
	if page < 1 {
		return 1
	}
	return page
}
