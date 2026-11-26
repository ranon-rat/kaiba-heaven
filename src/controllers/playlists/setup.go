package playlistsC

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/catkey"
	"github.com/ranon-rat/kaiba-heaven/src/domain/playlist"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	"github.com/ranon-rat/kaiba-heaven/src/middlewares"
	"github.com/ranon-rat/kaiba-heaven/src/services/localfiles"
)

var plDB playlist.RepoDB
var local *localfiles.Service
var uDB users.RepoDB
var catkeyCache catkey.CatKeyCache
var validate = validator.New(validator.WithRequiredStructEnabled())

func Setup(app *fiber.App, repos *domain.Repositories) {
	plDB = repos.PlaylistDB
	catkeyCache = repos.CatKeyCache
	uDB = repos.UsersDB
	local = localfiles.New()
	g := app.Group("/playlist", middlewares.SignedUser())
	g.Get("/individual", GetIndividual)
	g.Get("/search", GetSearch)
	g.Get("/by-member", GetByMember)
	g.Post("/new", PostPlaylist)
	g.Put("/put", PutPlaylist)
	g.Post("/members/new", PostNewMember)
	g.Delete("/members/del", DeleteMember)

}
