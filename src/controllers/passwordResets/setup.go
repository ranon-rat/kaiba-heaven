package passwordResetsC

import (
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	"github.com/ranon-rat/kaiba-heaven/src/domain/passwordReset"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	"github.com/ranon-rat/kaiba-heaven/src/middlewares"
)

var prDB passwordReset.RepoDB
var uDB users.RepoDB
var uCache users.UserCache
var mDB messages.RepoDB

func Setup(app *fiber.App, repos *domain.Repositories) {
	prDB = repos.PasswordResetDB
	uDB = repos.UsersDB
	uCache = repos.UsersCache
	mDB = repos.MessagesDB
	// for now i will just leave it like this
	// later will add something different
	group := app.Group("/password-resets",
		middlewares.SignedUser(), middlewares.Roles(roles.RoleSuperAdmin))
	group.Get("/", GetPasswordResets)
	group.Get("/validate", ValidatePasswordReset)
	group.Delete("/delete", DeletePasswordReset)
}
