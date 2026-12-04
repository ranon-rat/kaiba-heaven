package notificationsC

import (
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

func SearchNotifications(c fiber.Ctx) error {
	var search notifications.Search
	if err := c.Bind().Query(&search); err != nil {
		return globalsH.ParsingError(c, err)
	}

	currentUser, _ := globalsH.GetUser(c)
	search.SearchedBy = currentUser.ID
	out, err := nDB.GetNotifications(&search)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(out)
}

func MakeNotificationsSeen(c fiber.Ctx) error {
	currentUser, _ := globalsH.GetUser(c)
	if err := nDB.MakeNotificationsSeen(currentUser.ID); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{
		"message": "done",
	})
}

func DeleteAllNotifications(c fiber.Ctx) error {
	currentUser, _ := globalsH.GetUser(c)
	if err := nDB.DeleteAllNotifications(currentUser.ID); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{
		"message": "done",
	})
}

func GetNotSeenNotifications(c fiber.Ctx) error {
	currentUser, _ := globalsH.GetUser(c)
	count, err := nDB.GetCountNotSeenNotifications(currentUser.ID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{
		"count": count,
	})

}

func MakeSelectedNotificationsSeen(c fiber.Ctx) error {
	var body struct {
		IDs []int `json:"ids"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if len(body.IDs) == 0 || len(body.IDs) > 100 {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "provide between 1 and 100 notification IDs", nil)
	}
	for _, id := range body.IDs {
		if id <= 0 {
			return globalsH.ManageErrors(c, fiber.StatusBadRequest, "invalid notification ID", nil)
		}
	}
	currentUser, _ := globalsH.GetUser(c)
	if err := nDB.MakeSelectedNotificationsSeen(currentUser.ID, body.IDs); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{"message": "done"})
}
