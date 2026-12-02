package postsC

import (
	"fmt"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
	"github.com/ranon-rat/kaiba-heaven/src/domain/posts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
	"github.com/ranon-rat/kaiba-heaven/src/services/notifier"
)

// [POST] /posts/comments/new
func NewComment(c fiber.Ctx) error {
	var newComment posts.NewComment
	if err := c.Bind().Body(&newComment); err != nil {
		return globalsH.ParsingError(c, err)
	}

	if err := validate.Struct(newComment); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	newComment.UserID = &currentUser.ID
	post, err := pDB.GetPostByID(newComment.PostID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if err := pDB.NewComment(&newComment); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	redirectTo := fmt.Sprintf("/posts/individual.html?id=%d#discussion", newComment.PostID)
	if post.CreatedBy != nil && *post.CreatedBy != currentUser.ID {
		if err := nDB.NewNotification(&notifications.NewNotification{
			UserID:     *post.CreatedBy,
			Content:    fmt.Sprintf("@%s commented on your post: %s", currentUser.Username, post.Title),
			RedirectTo: redirectTo,
		}); err != nil {
			log.Printf("failed to create post comment notification: %v", err)
		}
	}
	if err := notifier.NotifyIfMention(currentUser.ID, newComment.Content, redirectTo); err != nil {
		log.Printf("failed to create post comment notification: %v", err)
	}
	return c.JSON(fiber.Map{
		"message": "done",
	})
}

// [GET] /posts/comments/by-post
func GetCommentsByPost(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	out, err := pDB.GetCommentsByPostID(id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(out)
}

// [DELETE] /posts/comments/delete
func DeleteComment(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}

	currentUser, _ := globalsH.GetUser(c)
	commentToChange, err := pDB.GetCommentByID(id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	var otherUser *users.BasicUserInfo
	if commentToChange.UserID != nil {
		otherUser, err = uDB.GetUserBasicInfo(*commentToChange.UserID)
		if err != nil {
			return globalsH.ErrorDB(c, err)

		}
	}
	badUser := func() error {
		return globalsH.ManageErrors(c, fiber.StatusForbidden, "what the fuck?", nil)
	}
	switch currentUser.RoleID {
	case roles.RoleNormal:
		if otherUser == nil {
			return badUser()
		}
		if currentUser.ID != otherUser.ID {
			return badUser()
		}

		fallthrough
	case roles.RoleAdmin:
		if otherUser == nil {
			goto allGood
		}
		if otherUser.RoleID == roles.RoleNormal {
			goto allGood
		}
		if currentUser.ID == otherUser.ID {
			goto allGood
		}
		return badUser()
	allGood:
		fallthrough
	case roles.RoleSuperAdmin:
		if err := pDB.DeleteComment(id); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		return c.JSON(fiber.Map{
			"message": "all good",
		})
	default:
		return badUser()
	}
}
