package channelsC

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/channels"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/middlewares"
	"github.com/ranon-rat/kaiba-heaven/src/services/localfiles"
)

var cDB channels.RepoDB
var validate = validator.New(validator.WithRequiredStructEnabled())
var local *localfiles.Service

func Setup(app *fiber.App, repos *domain.Repositories) {
	local = localfiles.New()
	cDB = repos.ChannelsDB
	g := app.Group("/channels")
	g.Use(middlewares.SignedUser())

	g.Post("/new", middlewares.Roles(roles.RoleSuperAdmin), NewChannel)
	g.Put("/update", middlewares.Roles(roles.RoleSuperAdmin), UpdateChannel)
	g.Delete("/delete", middlewares.Roles(roles.RoleSuperAdmin), DeleteChannel)
	g.Get("/get-all", GetAllChannels)
	g.Get("/full-info", GetFullInfo)
}
