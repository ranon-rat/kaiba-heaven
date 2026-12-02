package musicC

import (
	"fmt"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/music"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
	"github.com/ranon-rat/kaiba-heaven/src/services/notifier"
)

// [POST] /music/comments/new
func PostNewComment(c fiber.Ctx) error {
	comment := new(music.NewComment)
	if err := c.Bind().Body(comment); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := validate.Struct(comment); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	comment.UserID = &currentUser.ID
	track, err := mDB.GetMusicByID(comment.MusicID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if err := mDB.NewComment(comment); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	redirectTo := fmt.Sprintf("/music/comments.html?id=%d#discussion", comment.MusicID)
	if track.CreatedBy != nil && *track.CreatedBy != currentUser.ID {
		if err := nDB.NewNotification(&notifications.NewNotification{
			UserID:     *track.CreatedBy,
			Content:    fmt.Sprintf("@%s commented on your track: %s", currentUser.Username, track.Title),
			RedirectTo: redirectTo,
		}); err != nil {

			log.Printf("failed to create music comment notification: %v", err)
		}
	}
	if err := notifier.NotifyIfMention(currentUser.ID,
		comment.Content,
		redirectTo); err != nil {
		log.Printf("failed to create music comment notification: %v", err)

	}
	return c.JSON(fiber.Map{
		"message": "done",
	})
}

// [DELETE] /music/comments/delete
func DeleteMusicComment(c fiber.Ctx) error {
	commentID, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	comment, err := mDB.GetCommentByID(commentID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	var commentor *users.BasicUserInfo
	if comment.UserID != nil {
		commentor, err = uDB.GetUserBasicInfo(*comment.UserID)
		if err != nil {
			return globalsH.ErrorDB(c, err)
		}
	}
	badUser := func() error {
		return globalsH.ManageErrors(c, fiber.StatusUnauthorized, "what the fuck are you doing?", nil)
	}
	switch currentUser.RoleID {
	case roles.RoleNormal:
		if comment.UserID == nil || currentUser.ID != *comment.UserID {
			return badUser()
		}
		fallthrough
	case roles.RoleAdmin:
		if comment.UserID != nil && currentUser.ID == *comment.UserID {
			goto allGood
		}
		if commentor == nil || commentor.RoleID == roles.RoleNormal {
			goto allGood
		}
		return badUser()
	allGood:
		fallthrough
	case roles.RoleSuperAdmin:
		if err := mDB.DeleteComment(commentID); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		return c.JSON(fiber.Map{
			"message": "done",
		})
	default:
		return globalsH.ManageErrors(c, fiber.StatusUnauthorized, "what the fuck??", nil)
	}

}

// [GET] /music/comments/get
func GetComments(c fiber.Ctx) error {
	musicID, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	comments, err := mDB.GetCommentsByMusicID(musicID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(comments)
}
