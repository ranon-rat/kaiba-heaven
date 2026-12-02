package musicC

import (
	"errors"
	"fmt"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/music"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
	"github.com/ranon-rat/kaiba-heaven/src/services/download"
	"github.com/ranon-rat/kaiba-heaven/src/services/notifier"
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
		if errors.Is(err, download.ErrInvalidSource) {
			return globalsH.ManageErrors(c, fiber.StatusBadRequest, "invalid source url", nil)
		}
		return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "yt-dlp error", err)
	}
	posts.Title = title
	posts.MusicURL = music
	posts.ThumbnailURL = thumbnail
	posts.CreatedBy = &user.ID
	musicID, err := mDB.NewMusic(&posts)
	if err != nil {
		// Do not leave downloaded files behind when the database insert fails.
		_ = download.DeleteFiles(posts.MusicURL, posts.ThumbnailURL)
		return globalsH.ErrorDB(c, err)
	}
	redirectTo := fmt.Sprintf("/music/comments.html?id=%d#discussion", musicID)
	if err := notifier.NotifyIfMention(user.ID,
		posts.Description,
		redirectTo); err != nil {
		log.Printf("failed to create music comment notification: %v", err)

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
	if err := validate.Struct(search); err != nil {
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
	allowed, err := canManageMusic(requestingUser, originalSong)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if !allowed {
		return globalsH.ManageErrors(c, fiber.StatusUnauthorized, "You cannot update this track", nil)
	}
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
	return c.JSON(fiber.Map{"message": "done"})
}
