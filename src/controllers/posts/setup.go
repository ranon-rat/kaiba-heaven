package postsC

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/catkey"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
	"github.com/ranon-rat/kaiba-heaven/src/domain/posts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	"github.com/ranon-rat/kaiba-heaven/src/middlewares"
	"github.com/ranon-rat/kaiba-heaven/src/services/localfiles"
)

var pDB posts.RepoDB
var uDB users.RepoDB
var nDB notifications.RepoDB
var validate = validator.New(validator.WithRequiredStructEnabled())
var catkeyCache catkey.CatKeyCache
var local *localfiles.Service

func Setup(app *fiber.App, repos *domain.Repositories) {
	local = localfiles.New()
	pDB = repos.PostsDB
	uDB = repos.UsersDB
	nDB = repos.Notifications
	catkeyCache = repos.CatKeyCache
	g := app.Group("/posts")
	g.Use(middlewares.SignedUser())
	g.Post("/new", NewPost)
	g.Put("/update", UpdatePost)
	g.Delete("/individual", DeletePost)
	g.Get("/individual", GetPost)
	g.Get("/by-user", GetByUser)
	g.Get("/search", Search)

	g.Post("/comments/new", NewComment)
	g.Get("/comments/by-post", GetCommentsByPost)
	g.Delete("/comments/delete", DeleteComment)
}
