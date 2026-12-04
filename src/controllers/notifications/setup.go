package notificationsC

import (
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
	"github.com/ranon-rat/kaiba-heaven/src/middlewares"
)

var nDB notifications.RepoDB

func Setup(app *fiber.App, repos *domain.Repositories) {
	nDB = repos.Notifications
	g := app.Group("/notifications")
	g.Use(middlewares.SignedUser())

	g.Get("/search", SearchNotifications)
	g.Put("/make-seen", MakeNotificationsSeen)
	g.Put("/seen", MakeSelectedNotificationsSeen)
	g.Delete("/delete-all", DeleteAllNotifications)
	g.Get("/not-seen", GetNotSeenNotifications)

}
