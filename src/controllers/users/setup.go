package usersC

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	"github.com/ranon-rat/kaiba-heaven/src/domain/proof"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	"github.com/ranon-rat/kaiba-heaven/src/middlewares"
	"github.com/ranon-rat/kaiba-heaven/src/services/localfiles"
)

var uDB users.RepoDB
var uCache users.UserCache
var mDB messages.RepoDB
var local *localfiles.Service
var validate = validator.New(validator.WithRequiredStructEnabled())

func Setup(app *fiber.App, repos *domain.Repositories) {

	uDB = repos.UsersDB
	uCache = repos.UsersCache
	mDB = repos.MessagesDB
	local = localfiles.New()
	g := app.Group("/users/", middlewares.SignedUser())
	// this returns more information about yourself :)
	g.Get("/me", GetMe)
	// superadmin can create anything, admin can create normal, normal cannot enter
	g.Post("/new-user", middlewares.Roles(roles.RoleSuperAdmin, roles.RoleAdmin), PostUser)
	g.Post("/disable", middlewares.Roles(roles.RoleSuperAdmin, roles.RoleAdmin), PostDisableUser)
	// superadmin cannot change self role(it can do everything), admin cannot change role, normal can only self
	g.Put("/individual", PutUpdateUser)
	// superadmin to everyone, admin to normal, normal to himself
	g.Put("/password-change", middlewares.ProofOfWork(proof.ChangePassword), PostPasswordChange)
	// the client encrypts its private key with the password and uploads both keys
	g.Get("/key-info", GetKeyInfo)
	g.Put("/key-info", PutKeyInfo)
	// basic searching functions
	g.Get("/search", GetSearchUsers)
	g.Get("/individual", GetUser)

}
