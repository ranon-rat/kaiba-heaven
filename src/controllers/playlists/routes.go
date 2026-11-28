package playlistsC

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/playlist"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

// [GET] /playlist/individual
func GetIndividual(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	play, err := plDB.GetPlaylistByID(id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(play)
}

// [GET] /playlist/search
func GetSearch(c fiber.Ctx) error {
	var search playlist.Search
	if err := c.Bind().Query(&search); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := validate.Struct(search); err != nil {
		return globalsH.ParsingError(c, err)
	}
	res, err := plDB.Search(&search)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(res)
}

// [GET] /playlist/by-member/
func GetByMember(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	out, err := plDB.GetPlaylistsByMusicID(id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(out)
}

// [POST] /playlist/new
func PostPlaylist(c fiber.Ctx) error {
	var newPlaylist playlist.NewPlaylist
	if err := c.Bind().Body(&newPlaylist); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := validate.Struct(newPlaylist); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	// These fields are managed by the server. Never accept them from the client.
	newPlaylist.CreatedBy = &currentUser.ID
	newPlaylist.UpdatedBy = nil
	newPlaylist.ThumbnailURL = ""
	newPlaylist.BackgroundURL = ""

	ownerID := currentUser.ID
	thumbnailURLs, err := local.SaveFor(c, ownerID, newPlaylist.ThumbnailUploads)
	if err != nil {
		return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "something weird with the local storage", err)
	}
	backgroundURLs, err := local.SaveFor(c, ownerID, newPlaylist.BackgroundUploads)
	if err != nil {
		_ = local.DeleteURLsFor(ownerID, thumbnailURLs)
		return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "something weird with the local storage", err)
	}
	if len(backgroundURLs) > 0 {
		newPlaylist.BackgroundURL = backgroundURLs[0]
	}
	if len(thumbnailURLs) > 0 {
		newPlaylist.ThumbnailURL = thumbnailURLs[0]
	}
	id, err := plDB.NewPlaylist(&newPlaylist)
	if err != nil {
		_ = local.DeleteURLsFor(ownerID, append(backgroundURLs, thumbnailURLs...))
		return globalsH.ErrorDB(c, err)
	}

	categories, err := catkeyCache.SetKeys(false, newPlaylist.Categories)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	keywords, err := catkeyCache.SetKeys(true, newPlaylist.Keywords)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if err := plDB.SaveCatKeys(id, append(categories, keywords...)); err != nil {
		return globalsH.ErrorDB(c, err)
	}

	return c.JSON(fiber.Map{
		"id": id,
	})
}

// [PUT] /playlist/put
func PutPlaylist(c fiber.Ctx) error {
	var updatePlaylist playlist.UpdatePlaylist
	if err := c.Bind().Body(&updatePlaylist); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := validate.Struct(updatePlaylist); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	currentPlaylist, err := plDB.GetPlaylistByID(updatePlaylist.ID)
	if err != nil {
		return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "something weird with the local storage", err)
	}
	ownerID := currentUser.ID
	if currentPlaylist.CreatedBy != nil {
		ownerID = *currentPlaylist.CreatedBy
	}
	var ownerPlaylist *users.BasicUserInfo
	if currentPlaylist.CreatedBy != nil {
		ownerPlaylist, err = uDB.GetUserBasicInfo(*currentPlaylist.CreatedBy)
		if err != nil {
			return globalsH.ErrorDB(c, err)
		}
	}
	updatePlaylist.UpdatedBy = &currentUser.ID
	badUser := func() error {
		return globalsH.ManageErrors(c, fiber.StatusUnauthorized, "NO, bad user *BONK*", nil)
	}
	switch currentUser.RoleID {
	case roles.RoleNormal:
		// only can update itself
		if ownerPlaylist == nil || currentUser.ID != ownerPlaylist.ID {
			return badUser()
		}
		fallthrough
	case roles.RoleAdmin:
		if ownerPlaylist != nil && currentUser.ID == ownerPlaylist.ID {
			goto allGood
		}
		if ownerPlaylist == nil || ownerPlaylist.RoleID == roles.RoleNormal {
			goto allGood
		}
		return badUser()
	allGood:
		fallthrough
	case roles.RoleSuperAdmin:

		thumbnailURLs, err := local.SaveFor(c, ownerID, updatePlaylist.ThumbnailUploads)
		if err != nil {
			return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "something weird with the local storage", err)
		}
		backgroundURLs, err := local.SaveFor(c, ownerID, updatePlaylist.BackgroundUploads)
		if err != nil {
			_ = local.DeleteURLsFor(ownerID, thumbnailURLs)
			return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "something weird with the local storage", err)
		}
		updatePlaylist.BackgroundURL = currentPlaylist.BackgroundURL
		if len(backgroundURLs) > 0 {
			updatePlaylist.BackgroundURL = backgroundURLs[0]
		}
		updatePlaylist.ThumbnailURL = currentPlaylist.ThumbnailURL
		if len(thumbnailURLs) > 0 {
			updatePlaylist.ThumbnailURL = thumbnailURLs[0]
		}
		if err := plDB.UpdatePlaylist(&updatePlaylist); err != nil {
			_ = local.DeleteURLsFor(ownerID, append(backgroundURLs, thumbnailURLs...))
			return globalsH.ErrorDB(c, err)
		}
		var oldURLs []string
		if len(backgroundURLs) > 0 {
			oldURLs = append(oldURLs, currentPlaylist.BackgroundURL)
		}
		if len(thumbnailURLs) > 0 {
			oldURLs = append(oldURLs, currentPlaylist.ThumbnailURL)
		}
		if err := local.DeleteURLsFor(ownerID, oldURLs); err != nil {
			return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "something weird occured", err)

		}
		if err := plDB.DeleteCatKeysByID(updatePlaylist.ID); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		categories, err := catkeyCache.SetKeys(false, updatePlaylist.Categories)
		if err != nil {
			return globalsH.ErrorDB(c, err)
		}
		keywords, err := catkeyCache.SetKeys(true, updatePlaylist.Keywords)
		if err != nil {
			return globalsH.ErrorDB(c, err)
		}
		if err := plDB.SaveCatKeys(updatePlaylist.ID, append(categories, keywords...)); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		return c.JSON(fiber.Map{
			"message": "done",
		})
	default:
		return globalsH.ManageErrors(c, fiber.StatusUnauthorized, "what the fuck HOW?", nil)

	}

}
