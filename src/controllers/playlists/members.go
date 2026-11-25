package playlistsC

import (
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/playlist"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

// [POST] /playlist/member/new
func PostNewMember(c fiber.Ctx) error {
	var newmember playlist.MusicPlaylist
	if err := c.Bind().Body(&newmember); err != nil {
		return globalsH.ParsingError(c, err)
	}
	playlist, err := plDB.GetPlaylistByID(newmember.PlaylistID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	if playlist.CreatedBy == nil || currentUser.ID != *playlist.CreatedBy {
		return globalsH.ManageErrors(c, fiber.StatusUnauthorized, "what the fuck are you doing?", err)
	}

	if err := plDB.NewMusicPlaylist(&newmember); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{
		"message": "done",
	})
}

// [DELETE] /playlist/member/del
func DeleteMember(c fiber.Ctx) error {
	var member playlist.MusicPlaylist
	if err := c.Bind().Body(&member); err != nil {
		return globalsH.ParsingError(c, err)
	}
	playlist, err := plDB.GetPlaylistByID(member.PlaylistID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	if playlist.CreatedBy == nil || currentUser.ID != *playlist.CreatedBy {
		return globalsH.ManageErrors(c, fiber.StatusUnauthorized, "what the fuck are you doing?", err)
	}

	if err := plDB.DeleteMusicPlaylist(&member); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{
		"message": "done",
	})

}
