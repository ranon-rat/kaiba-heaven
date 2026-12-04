package messagesC

import (
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

func UpdateCipherKeys(c fiber.Ctx) error {
	var updateCipher []messages.UpdateCipherKey
	if err := c.Bind().Body(&updateCipher); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	if err := mDB.UpdateVariousCipherKeys(currentUser.ID, updateCipher); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{
		"message": "done",
	})
}

func NewCipherKey(c fiber.Ctx) error {
	var newCipher messages.NewCipherKey
	if err := c.Bind().Body(&newCipher); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	newCipher.FromID = currentUser.ID
	id, err := mDB.NewCipherKey(&newCipher)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	outmsg := func() error {
		return c.JSON(messages.CipherKey{
			NewCipherKey: newCipher,
			ID:           id,
		})
	}
	towards, exists := dmsStream.Get(newCipher.TowardsID)
	if exists {
		towards.Publish(messages.DirectMessageEvent{
			NewCipherKey: messages.CipherKey{
				NewCipherKey: newCipher,
				ID:           id,
			},
		})
	}
	from, exists := dmsStream.Get(newCipher.FromID)
	if exists {
		from.Publish(messages.DirectMessageEvent{
			NewCipherKey: messages.CipherKey{
				NewCipherKey: newCipher,
				ID:           id,
			},
		})
	}

	return outmsg()
}

func GetAllCipherKeys(c fiber.Ctx) error {
	currentUser, _ := globalsH.GetUser(c)
	out, err := mDB.GetAllCipherKeysByID(currentUser.ID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(out)
}
