package messagesC

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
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
	if err := validate.Struct(newMessage); err != nil {
		return globalsH.ParsingError(c, err)
	}

	currentUser, _ := globalsH.GetUser(c)
	newMessage.FromID = currentUser.ID

	// A message must target exactly one destination: a user or a channel.
	if (newMessage.TowardsID == nil) == (newMessage.ToChannel == nil) {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest,
			"a message must target either a user or a channel", nil)
	}
	if newMessage.TowardsID != nil && *newMessage.TowardsID <= 0 {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "invalid recipient", nil)
	}
	if newMessage.ToChannel != nil && *newMessage.ToChannel <= 0 {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "invalid channel", nil)
	}
	if newMessage.TowardsID != nil && *newMessage.TowardsID == currentUser.ID {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest,
			"you cannot send a direct message to yourself", nil)
	}
	hasContent := newMessage.Content != nil && strings.TrimSpace(*newMessage.Content) != ""
	if !hasContent && len(newMessage.FilesUploads) == 0 {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest,
			"a message needs content or at least one file", nil)
	}

	// Save the files first so a failed insert does not leave a message row
	// pointing at files that were never stored.
	files, err := local.SaveAttachments(c, newMessage.FilesUploads)
	if err != nil {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "invalid upload", err)
	}
	fileURLs := make([]string, 0, len(files))
	for _, file := range files {
		fileURLs = append(fileURLs, file.URL)
	}

	id, err := mDB.NewMessage(&newMessage)
	if err != nil {
		_ = local.DeleteURLs(fileURLs)
		return globalsH.ErrorDB(c, err)
	}

	filesToUpload := make([]messages.NewMessageFile, 0, len(files))
	for _, file := range files {
		filesToUpload = append(filesToUpload, messages.NewMessageFile{
			MessageID: id,
			FileType:  file.Type,
			FileURL:   file.URL,
		})
	}
	filesIDs, err := mDB.NewMessageFiles(id, filesToUpload)
	if err != nil {
		_ = local.DeleteURLs(fileURLs)
		_ = mDB.DeleteMessage(id)
		return globalsH.ErrorDB(c, err)
	}

	filesIDsStr := make([]string, 0, len(filesIDs))
	for _, fileID := range filesIDs {
		filesIDsStr = append(filesIDsStr, strconv.Itoa(fileID))
	}
	fileTypesStr := make([]string, 0, len(files))
	for _, file := range files {
		fileTypesStr = append(fileTypesStr, strconv.Itoa(int(file.Type)))
	}

	if err := ManageSendingMessage(currentUser, &messages.Message{
		ID:           id,
		FromID:       newMessage.FromID,
		TowardsID:    newMessage.TowardsID,
		ToChannel:    newMessage.ToChannel,
		Content:      newMessage.Content,
		FromUsername: &currentUser.Username,
		CreatedAt:    time.Now(),
		FilesURLs:    strings.Join(fileURLs, ", "),
		FilesIDs:     strings.Join(filesIDsStr, ", "),
		FilesTypes:   strings.Join(fileTypesStr, ", "),
	}); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{
		"message": "done",
		"id":      id,
	})
}

func ManageSendingMessage(user *users.BasicUserInfo, msg *messages.Message) error {
	if msg.ToChannel != nil {
		if msg.Content != nil {
			if err := notifier.NotifyIfMention(msg.FromID, *msg.Content,
				fmt.Sprintf("/channels/index.html?channel-id=%d", *msg.ToChannel)); err != nil {
				// A notification failure must not hide a message that was saved.
				log.Println("error notifying mentions:", err)
			}
		}
		channelsStream.Publish(*msg)
		return nil
	}
	if msg.TowardsID == nil {
		return errors.New("something is wrong with you")
	}
	towardsID := *msg.TowardsID

	towardsStream, exists := dmsStream.Get(towardsID)
	if exists {
		towardsStream.Publish(messages.DirectMessageEvent{
			NewMessage: *msg,
		})
	} else if err := nDB.NewNotification(&notifications.NewNotification{
		UserID:     towardsID,
		Content:    fmt.Sprintf("%s sent you a message", user.Username),
		RedirectTo: fmt.Sprintf("/dms/index.html?user-id=%d", user.ID),
	}); err != nil {
		// The message is already stored; do not fail the request because the
		// recipient could not be notified.
		log.Println("error creating direct message notification:", err)
	}
	from, exist := dmsStream.Get(msg.FromID)
	if exist {
		from.Publish(messages.DirectMessageEvent{
			NewMessage: *msg,
		})
	}
	return nil
}
