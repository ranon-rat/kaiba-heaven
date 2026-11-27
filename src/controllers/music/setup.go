package musicC

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/catkey"
	"github.com/ranon-rat/kaiba-heaven/src/domain/music"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	"github.com/ranon-rat/kaiba-heaven/src/middlewares"
	"github.com/ranon-rat/kaiba-heaven/src/services/localfiles"
)

var mDB music.RepoDB
var uDB users.RepoDB
var nDB notifications.RepoDB
var catkeyCache catkey.CatKeyCache
var local *localfiles.Service

var validate = validator.New(validator.WithRequiredStructEnabled())

func Setup(app *fiber.App, repos *domain.Repositories) {
	mDB = repos.MusicDB
	uDB = repos.UsersDB
	nDB = repos.Notifications
	catkeyCache = repos.CatKeyCache
	local = localfiles.New()

	g := app.Group("/music/", middlewares.SignedUser())

	// posts
	g.Post("/new", PostNewMusic)
	g.Put("/update", PutMusic)
	g.Get("/individual", GetIndividualMusic)
	g.Delete("/individual", DeleteMusic)
	g.Get("/search", GetSearchMusic)
	g.Get("/playlist", GetMusicByPlaylistID)
	// comments
	g.Post("/comments/new", PostNewComment)
	g.Delete("/comments/delete", DeleteMusicComment)
	g.Get("/comments/get", GetComments)
}
