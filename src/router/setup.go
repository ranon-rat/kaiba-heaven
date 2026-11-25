package router

import (
	"path"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
	catkeysC "github.com/ranon-rat/kaiba-heaven/src/controllers/catkeys"
	musicC "github.com/ranon-rat/kaiba-heaven/src/controllers/music"
	passwordResetsC "github.com/ranon-rat/kaiba-heaven/src/controllers/passwordResets"
	playlistsC "github.com/ranon-rat/kaiba-heaven/src/controllers/playlists"
	postsC "github.com/ranon-rat/kaiba-heaven/src/controllers/posts"
	"github.com/ranon-rat/kaiba-heaven/src/controllers/public"
	usersC "github.com/ranon-rat/kaiba-heaven/src/controllers/users"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/middlewares"
	"github.com/ranon-rat/kaiba-heaven/src/services/download"
	"github.com/ranon-rat/kaiba-heaven/src/services/localfiles"
)

func Setup(repos *domain.Repositories) error {
	return newApp(repos).Listen(":" + consts.Port)
}

func newApp(repos *domain.Repositories) *fiber.App {

	app := fiber.New()
	middlewares.Setup(repos)
	app.Get(download.MusicUrlRoot+"*", middlewares.SignedUser(),
		static.New(
			path.Join(consts.DirRoot, download.MusicUrlRoot),
			static.Config{
				Browse: false,
				MaxAge: 3600, // one hour
				FS:     nil,
			}))

	app.Get(localfiles.UploadsURLRoot+"*", middlewares.SignedUser(),
		static.New(
			path.Join(consts.DirRoot, localfiles.UploadsURLRoot),
			static.Config{
				Browse: false,
				MaxAge: 3600, // one hour
				FS:     nil,
			}))
	passwordResetsC.Setup(app, repos)
	musicC.Setup(app, repos)
	catkeysC.Setup(app, repos)
	public.Setup(app, repos)
	usersC.Setup(app, repos)
	postsC.Setup(app, repos)
	playlistsC.Setup(app, repos)

	return app
}
