package musicC

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/music"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
	"github.com/ranon-rat/kaiba-heaven/src/services/download"
)

// [POST] /music/new
func PostNewMusic(c fiber.Ctx) error {
	var posts music.NewMusic
	if err := c.Bind().Body(&posts); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := validate.Struct(posts); err != nil {
		return globalsH.ParsingError(c, err)
	}
	user, _ := globalsH.GetUser(c)
	title, music, thumbnail, err := download.Download(posts.OriginalURL, posts.Title)
	if err != nil {
		return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "yt-dlp error", err)
	}
	posts.Title = title
	posts.MusicURL = music
	posts.ThumbnailURL = thumbnail
	posts.CreatedBy = &user.ID
	musicID, err := mDB.NewMusic(&posts)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}

	categories, err := catkeyCache.SetKeys(false, posts.Categories)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	keywords, err := catkeyCache.SetKeys(true, posts.Keywords)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if err := mDB.SaveCatKeys(musicID, append(categories, keywords...)); err != nil {
		return globalsH.ErrorDB(c, err)
	}

	return c.JSON(fiber.Map{
		"id": musicID,
	})
}

// [GET] /music/individual
func GetIndividualMusic(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	musicInfo, err := mDB.GetMusicByID(id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(musicInfo)
}

// [get] /music/search
func GetSearchMusic(c fiber.Ctx) error {
	var search music.Search
	if err := c.Bind().Query(&search); err != nil {
		return globalsH.ParsingError(c, err)
	}
	results, err := mDB.SearchMusic(&search)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(results)
}

// [get] /music/playlist
func GetMusicByPlaylistID(c fiber.Ctx) error {
	playlistID, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	out, err := mDB.GetMusicByPlaylistID(playlistID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(out)
}

// [PUT] /music/update
// if normal can only updat itself
// if adming it can only update normals or itself
// if superadmin who cares
func PutMusic(c fiber.Ctx) error {
	var changes music.UpdateMusic
	if err := c.Bind().Body(&changes); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := validate.Struct(changes); err != nil {
		return globalsH.ParsingError(c, err)
	}
	requestingUser, _ := globalsH.GetUser(c)
	changes.UpdatedBy = &requestingUser.ID
	originalSong, err := mDB.GetMusicByID(changes.ID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	createdByID := 0
	if originalSong.CreatedBy != nil {
		createdByID = *originalSong.CreatedBy
	}
	var createdByUser *users.User
	if originalSong.CreatedBy != nil {
		createdByUser, err = uDB.GetUserByID(createdByID)
		if err != nil {
			return globalsH.ErrorDB(c, err)
		}
	}

	badUser := func() error {
		return globalsH.ManageErrors(c, fiber.StatusUnauthorized, "what the fuck are you doing?", nil)
	}
	switch requestingUser.RoleID {
	case roles.RoleNormal:
		if requestingUser.ID != createdByID {
			return badUser()
		}
		fallthrough
	case roles.RoleAdmin:

		if requestingUser.ID == createdByID {
			goto allGood
		}
		if createdByUser == nil || createdByUser.RoleID == roles.RoleNormal {
			goto allGood
		}
		return badUser()

	allGood:
		fallthrough
	case roles.RoleSuperAdmin:
		if err := mDB.UpdateMusic(&changes); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		if err := mDB.DeleteCatKeysByMusicID(changes.ID); err != nil {
			return globalsH.ErrorDB(c, err)
		}

		categories, err := catkeyCache.SetKeys(false, changes.Categories)
		if err != nil {
			return globalsH.ErrorDB(c, err)
		}
		keywords, err := catkeyCache.SetKeys(true, changes.Keywords)
		if err != nil {
			return globalsH.ErrorDB(c, err)
		}
		if err := mDB.SaveCatKeys(changes.ID, append(categories, keywords...)); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		return c.JSON(fiber.Map{
			"message": "done",
		})
	default:
		return globalsH.ManageErrors(c, fiber.StatusUnauthorized, "how the fuck you got here", nil)
	}
}
