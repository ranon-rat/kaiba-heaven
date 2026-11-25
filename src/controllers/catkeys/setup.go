package catkeysC

import (
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/catkey"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/middlewares"
)

var catkeyDB catkey.RepoDB
var catkeyCache catkey.CatKeyCache

func Setup(app *fiber.App, repos *domain.Repositories) {
	catkeyDB = repos.CatKeyDB
	catkeyCache = repos.CatKeyCache
	g := app.Group("/catkeys")
	g.Use(middlewares.SignedUser())
	// this will return all
	g.Get("/", GetCatkeys)
	g.Delete("/", middlewares.Roles(roles.RoleSuperAdmin), DeleteCatkey)
}
