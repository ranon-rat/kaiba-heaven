package messagesC

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/filetypes"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
	"github.com/ranon-rat/kaiba-heaven/src/services/notifier"
)

func NewMessage(c fiber.Ctx) error {
	var newMessage messages.NewMessage
	if err := c.Bind().Body(&newMessage); err != nil {
		return globalsH.ParsingError(c, err)
	}

	currentUser, _ := globalsH.GetUser(c)
	newMessage.FromID = currentUser.ID
	id, err := mDB.NewMessage(&newMessage)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	/*
		NOTE FOR LATER
		ADD SOMETHING THAT RETURN THE FILE TYPES
		SO I CAN SAVE VIDEOS AND PDFS AND OTHER THINGS
		SENT ON DMS
	*/
	files, err := local.Save(c, newMessage.FilesUploads)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}

	filesToUpload := make([]messages.NewMessageFile, len(files))
	for i, file := range files {
		filesToUpload[i] = messages.NewMessageFile{
			MessageID: id,
			FileType:  filetypes.Image,
			FileURL:   file,
		}
	}
	filesIds, err := mDB.NewMessageFiles(id, filesToUpload)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	var filesIDsStr strings.Builder
	for _, ids := range filesIds {
		filesIDsStr.WriteString(strconv.Itoa(ids))
	}

	if err := ManageSendingMessage(currentUser, &messages.Message{
		ID:           id,
		FromID:       newMessage.FromID,
		TowardsID:    newMessage.TowardsID,
		ToChannel:    newMessage.ToChannel,
		Content:      newMessage.Content,
		FromUsername: &currentUser.Username,
		CreatedAt:    time.Now(),
		FilesURLs:    strings.Join(files, ", "),
		FilesIDs:     filesIDsStr.String(),
	}); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{
		"message": "done",
	})
}

func ManageSendingMessage(user *users.BasicUserInfo, msg *messages.Message) error {
	if msg.ToChannel != nil {
		if err := notifier.NotifyIfMention(msg.FromID, *msg.Content,
			fmt.Sprintf("/channels/index.html?channel-id=%d", *msg.ToChannel)); err != nil {
			return err
		}
		channelsStream.Publish(*msg)
		return nil
	}
	if msg.TowardsID == nil {
		return errors.New("something is wrong with you")
	}
	towardsID := *msg.TowardsID

	towardsStream, exists := dmsStream.Get(towardsID)
	if !exists {
		return nDB.NewNotification(&notifications.NewNotification{
			UserID:     towardsID,
			Content:    fmt.Sprintf("%s sent you a message", user.Username),
			RedirectTo: fmt.Sprintf("/dms/index.html?user-id=%d", user.ID),
		})
	}
	towardsStream.Publish(messages.DirectMessageEvent{
		NewMessage: *msg,
	})
	from, exist := dmsStream.Get(msg.FromID)
	if exist {
		from.Publish(messages.DirectMessageEvent{
			NewMessage: *msg,
		})
	}
	return nil
}
