package public

import (
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/passwordReset"
	"github.com/ranon-rat/kaiba-heaven/src/domain/proof"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	"github.com/ranon-rat/kaiba-heaven/src/middlewares"
)

var uDB users.RepoDB
var bannedSessionsCache users.BannedSessionsCache
var uCache users.UserCache
var prDB passwordReset.RepoDB

func Setup(app *fiber.App, repos *domain.Repositories) {
	uDB = repos.UsersDB
	bannedSessionsCache = repos.BannedSessions
	uCache = repos.UsersCache
	prDB = repos.PasswordResetDB
	g := app.Group("/public/")
	g.Post("/login", middlewares.ProofOfWork(proof.Login), middlewares.NotSignedUser(), PostLogin)
	g.Post("/password-reset", middlewares.ProofOfWork(proof.PasswordChangeRequest), middlewares.NotSignedUser(), PostPasswordReset)
	g.Delete("/unlog", middlewares.SignedUser(), DeleteUnlog)
	g.Get("/me", middlewares.SignedUser(), GetMe)
}
