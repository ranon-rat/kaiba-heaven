package router

import (
	"path"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/static"
	catkeysC "github.com/ranon-rat/kaiba-heaven/src/controllers/catkeys"
	channelsC "github.com/ranon-rat/kaiba-heaven/src/controllers/channels"
	messagesC "github.com/ranon-rat/kaiba-heaven/src/controllers/messages"
	musicC "github.com/ranon-rat/kaiba-heaven/src/controllers/music"
	notificationsC "github.com/ranon-rat/kaiba-heaven/src/controllers/notifications"
	passwordResetsC "github.com/ranon-rat/kaiba-heaven/src/controllers/passwordResets"
	playlistsC "github.com/ranon-rat/kaiba-heaven/src/controllers/playlists"
	postsC "github.com/ranon-rat/kaiba-heaven/src/controllers/posts"
	proofC "github.com/ranon-rat/kaiba-heaven/src/controllers/proof"
	"github.com/ranon-rat/kaiba-heaven/src/controllers/public"
	usersC "github.com/ranon-rat/kaiba-heaven/src/controllers/users"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/middlewares"
	"github.com/ranon-rat/kaiba-heaven/src/services/download"
	"github.com/ranon-rat/kaiba-heaven/src/services/localfiles"
	"github.com/ranon-rat/kaiba-heaven/src/services/notifier"
)

func Setup(repos *domain.Repositories) error {
	return newApp(repos).Listen(":" + consts.Port)
}

func newApp(repos *domain.Repositories) *fiber.App {
	staticConfig := static.Config{
		Browse: false,
		MaxAge: 3600, // one hour
		FS:     nil,
	}
	uploadsConfig := static.Config{
		Browse:         false,
		MaxAge:         0,
		FS:             nil,
		ModifyResponse: uploadResponseHeaders,
	}
	app := fiber.New(fiber.Config{
		UnescapePath: true,
		// Allow all four 20 MiB attachments plus multipart fields and boundaries.
		BodyLimit: localfiles.MaxUploadBytes + (1 << 20),
	})
	middlewares.Setup(repos)
	notifier.Setup(repos)

	app.Get("/*", frontendFiles(consts.DirStatic))
	app.Use(limiter.New(limiter.Config{
		Max:          620, // global por IP
		Expiration:   time.Minute,
		KeyGenerator: func(c fiber.Ctx) string { return c.IP() },
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"message": "too many requests"})
		},
	}))
	app.Get(download.MusicUrlRoot+"*", middlewares.SignedUser(),
		static.New(
			path.Join(consts.DirRoot, download.MusicUrlRoot),
			staticConfig))

	app.Get(localfiles.UploadsURLRoot+"*", middlewares.SignedUser(),
		static.New(
			path.Join(consts.DirRoot, localfiles.UploadsURLRoot),
			uploadsConfig))
	app.Use(logger.New(logger.Config{
		Format: "${time} | ${status} | ${latency} | ${method} | ${path}?${queryParams}\n",
	}))

	passwordResetsC.Setup(app, repos)
	musicC.Setup(app, repos)
	catkeysC.Setup(app, repos)
	public.Setup(app, repos)
	usersC.Setup(app, repos)
	postsC.Setup(app, repos)
	playlistsC.Setup(app, repos)
	proofC.Setup(app, repos)
	notificationsC.Setup(app, repos)
	channelsC.Setup(app, repos)
	messagesC.Setup(app, repos)

	return app
}
