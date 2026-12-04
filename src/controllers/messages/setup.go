package messagesC

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
	"github.com/ranon-rat/kaiba-heaven/src/domain/safe"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	"github.com/ranon-rat/kaiba-heaven/src/middlewares"
	"github.com/ranon-rat/kaiba-heaven/src/services/localfiles"
)

var dmsCounter = safe.NewMap[int, *safe.Counter]()
var dmsStream = safe.NewMap[int, *safe.Stream[messages.DirectMessageEvent]]()
var channelsStream = safe.NewStream[messages.Message]()
var mDB messages.RepoDB
var nDB notifications.RepoDB
var local *localfiles.Service
var uCache users.UserCache
var validate = validator.New(validator.WithRequiredStructEnabled())

func Setup(app *fiber.App, repos *domain.Repositories) {
	mDB = repos.MessagesDB
	nDB = repos.Notifications
	local = localfiles.New()
	uCache = repos.UsersCache
	g := app.Group("/messages")
	auth := middlewares.SignedUser()
	g.Post("/new-message", auth, NewMessage)
	g.Post("/password/reset", auth, ResetPassword)
	g.Put("/modify-message", auth, UpdateMessage)
	g.Delete("/delete-message", auth, DeleteMessage)
	g.Get("/dms", auth, GetDirectMessages)
	g.Get("/channels", auth, GetChannelMessages)
	g.Get("/talked-to", auth, GetTalkedTo)
	g.Delete("/delete-file-upload", auth, DeleteFileUpload)
	g.Get("/cipherkeys/get-all", auth, GetAllCipherKeys)
	g.Put("/cipherkeys/update", auth, UpdateCipherKeys)
	g.Post("/cipherkey/new", auth, NewCipherKey)
	// Browsers cannot set an Authorization header on a WebSocket handshake,
	// so these routes accept the token in the query string.
	g.Get("/dms-ws", middlewares.SignedUserWS(), middlewares.ConnUpgradable(),
		websocket.New(DirectMessages))
	g.Get("/channels-ws", middlewares.SignedUserWS(),
		middlewares.ConnUpgradable(),
		websocket.New(ChannelsMessage))
}
