package messagesC

import (
	"database/sql"
	"errors"
	"log"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

// messageError distinguishes missing messages from database failures.
func messageError(c fiber.Ctx, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return globalsH.ManageErrors(c, fiber.StatusNotFound, "message or attachment not found", nil)
	}
	return globalsH.ErrorDB(c, err)
}

func UpdateMessage(c fiber.Ctx) error {
	var update messages.UpdateMessage
	if err := c.Bind().Body(&update); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if update.ID <= 0 || update.Content == nil {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "provide a message ID and content", nil)
	}
	if err := validate.Struct(update); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	current, err := mDB.GetIndividualMessage(update.ID)
	if err != nil {
		return messageError(c, err)
	}
	if current.FromID != currentUser.ID {
		return globalsH.ManageErrors(c, fiber.StatusForbidden, "you can only edit your own messages", nil)
	}
	if strings.TrimSpace(*update.Content) == "" && current.FilesIDs == "" {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "a message needs content or at least one file", nil)
	}
	update.FromID = currentUser.ID
	if err := mDB.Updatemessage(&update); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	current.Content = update.Content
	current.Event = "updated"
	PublishMessageChange(current)
	return c.JSON(fiber.Map{"message": "done", "message_data": current})
}

func DeleteMessage(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil || id <= 0 {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "invalid message ID", nil)
	}
	currentUser, _ := globalsH.GetUser(c)
	message, err := mDB.GetIndividualMessage(id)
	if err != nil {
		return messageError(c, err)
	}
	allowed := message.FromID == currentUser.ID
	if !allowed && message.ToChannel != nil {
		switch currentUser.RoleID {
		case roles.RoleSuperAdmin:
			allowed = true
		case roles.RoleAdmin:
			author, err := uCache.GetByID(message.FromID)
			if err != nil {
				return globalsH.ErrorDB(c, err)
			}
			allowed = author.RoleID == roles.RoleNormal
		}
	}
	if !allowed {
		return globalsH.ManageErrors(c, fiber.StatusForbidden, "you cannot delete this message", nil)
	}
	if err := mDB.DeleteMessage(id); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if err := local.DeleteURLs(messageFileURLs(message)); err != nil {
		log.Println("error deleting message files:", err)
	}
	message.Event = "deleted"
	PublishMessageChange(message)
	return c.JSON(fiber.Map{"message": "done"})
}

func messageFileURLs(message *messages.Message) []string {
	var urls []string
	for _, value := range strings.Split(message.FilesURLs, ",") {
		if value = strings.TrimSpace(value); value != "" {
			urls = append(urls, value)
		}
	}
	return urls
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
	if err != nil || id <= 0 {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "invalid attachment ID", nil)
	}
	currentUser, _ := globalsH.GetUser(c)
	file, err := mDB.GetMessageFile(currentUser.ID, id)
	if err != nil {
		return messageError(c, err)
	}
	if err := mDB.DeleteMessageFile(currentUser.ID, id); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if err := local.DeleteURLs([]string{file.FileURL}); err != nil {
		log.Println("error deleting message file:", err)
	}
	message, err := mDB.GetIndividualMessage(file.MessageID)
	if err != nil {
		return messageError(c, err)
	}
	message.Event = "updated"
	if message.FilesIDs == "" && (message.Content == nil || strings.TrimSpace(*message.Content) == "") {
		if err := mDB.DeleteMessage(message.ID); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		message.Event = "deleted"
	}
	PublishMessageChange(message)
	return c.JSON(fiber.Map{"message": "done", "message_data": message})
}

func pageOrDefault(page int) int {
	if page < 1 {
		return 1
	}
	return page
}
