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

func canManageMusic(viewer *users.BasicUserInfo, track *music.Music) (bool, error) {
	isOwner := track.CreatedBy != nil && viewer.ID == *track.CreatedBy
	switch viewer.RoleID {
	case roles.RoleSuperAdmin:
		return true, nil
	case roles.RoleNormal:
		return isOwner, nil
	case roles.RoleAdmin:
		if isOwner || track.CreatedBy == nil {
			return true, nil
		}
		owner, err := uDB.GetUserBasicInfo(*track.CreatedBy)
		if err != nil {
			return false, err
		}
		return owner.RoleID == roles.RoleNormal, nil
	default:
		return false, nil
	}
}

func DeleteMusic(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil || id < 1 {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "invalid music id", err)
	}
	track, err := mDB.GetMusicByID(id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	viewer, _ := globalsH.GetUser(c)
	allowed, err := canManageMusic(viewer, track)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if !allowed {
		return globalsH.ManageErrors(c, fiber.StatusForbidden, "You cannot delete this track", nil)
	}
	if err := mDB.DeleteMusic(id); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if err := download.DeleteFiles(track.MusicURL, track.ThumbnailURL); err != nil {
		return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "Track deleted, but its files could not be removed", err)
	}
	return c.JSON(fiber.Map{"message": "done"})
}
