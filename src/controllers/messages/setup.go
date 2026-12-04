package messagesC

import (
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

func Setup(app *fiber.App, repos *domain.Repositories) {
	mDB = repos.MessagesDB
	nDB = repos.Notifications
	local = localfiles.New()
	uCache = repos.UsersCache
	g := app.Group("/messages", middlewares.SignedUser())
	// okay we have the direct messages ready fucking shit mamahuevo
	g.Post("/new-message", NewMessage)
	g.Put("/modify-message", UpdateMessage)
	g.Delete("/delete-message", DeleteMessage)
	g.Get("/dms", GetDirectMessages)
	g.Get("/channels", GetChannelMessages)
	g.Get("/talked-to", GetTalkedTo)
	// now its time for the cipher keys and for the fucking file uploads deletion
	g.Delete("/delete-file-upload", DeleteFileUpload)
	//
	g.Get("/cipherkeys/get-all", GetAllCipherKeys)
	g.Put("/cipherkeys/update", UpdateCipherKeys)
	g.Post("/cipherkey/new", NewCipherKey)
	// here go the messages channel
	// the dms connect when you get into it :D
	g.Get("/dms-ws", middlewares.ConnUpgradable(),
		websocket.New(DirectMessages))

	g.Get("/channels-ws",
		middlewares.ConnUpgradable(),
		websocket.New(ChannelsMessage))
}
