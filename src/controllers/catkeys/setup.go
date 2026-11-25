package catkeysC

import (
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/catkey"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
	"github.com/ranon-rat/kaiba-heaven/src/middlewares"
)

var catkeyDB catkey.RepoDB
var catkeyCache catkey.CatKeyCache

func Setup(app *fiber.App, repos *domain.Repositories) {
	catkeyDB = repos.CatKeyDB
	catkeyCache = repos.CatKeyCache
	g := app.Group("/catkeys")
	// this will return all
	g.Get("/", func(c fiber.Ctx) error {
		catkeys, err := catkeyDB.GetAllCatkeys()
		if err != nil {
			return globalsH.ErrorDB(c, err)
		}
		return c.JSON(catkeys)
	})
	g.Delete("/", middlewares.Roles(roles.RoleSuperAdmin), DeleteCatkey)
}
