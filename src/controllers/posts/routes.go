package postsC

import (
	"fmt"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/posts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
	"github.com/ranon-rat/kaiba-heaven/src/services/notifier"
)

// [POST] /posts/new
func NewPost(c fiber.Ctx) error {
	var newPost posts.NewPost
	if err := c.Bind().Body(&newPost); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := validate.Struct(newPost); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	thumbnailURLs, err := local.Save(c, newPost.ThumbnailUploads)
	if err != nil {
		return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "there was something weird", err)
	}
	var thumbnailURL *string
	if len(thumbnailURLs) > 0 {
		thumbnailURL = &thumbnailURLs[0]
	}
	newPost.ThumbnailURL = thumbnailURL
	newPost.CreatedBy = &currentUser.ID

	id, err := pDB.NewPost(&newPost)
	if err != nil {
		if thumbnailURL != nil {
			_ = local.DeleteURLs([]string{*thumbnailURL})
		}
		return globalsH.ErrorDB(c, err)
	}

	categories, err := catkeyCache.SetKeys(false, newPost.Categories)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	keywords, err := catkeyCache.SetKeys(true, newPost.Keywords)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	if err := pDB.SaveCatKeys(id, append(categories, keywords...)); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	redirectTo := fmt.Sprintf("/posts/individual.html?id=%d#discussion", id)
	if err := notifier.NotifyIfMention(currentUser.ID, newPost.Content, redirectTo); err != nil {
		log.Printf("failed to create post comment notification: %v", err)
	}
	return c.JSON(fiber.Map{"id": id})
}

// [PUT] /posts/update
func UpdatePost(c fiber.Ctx) error {
	var updatePost posts.UpdatePost
	if err := c.Bind().Body(&updatePost); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := validate.Struct(updatePost); err != nil {
		return globalsH.ParsingError(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	originalPost, err := pDB.GetPostByID(updatePost.ID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	var otherUser *users.BasicUserInfo
	if originalPost.CreatedBy != nil {
		otherUser, err = uDB.GetUserBasicInfo(*originalPost.CreatedBy)
		if err != nil {
			return globalsH.ErrorDB(c, err)
		}

	}
	badUser := func() error {
		return globalsH.ManageErrors(c, fiber.StatusForbidden, "fuck you no", nil)
	}
	updatePost.UpdatedBy = &currentUser.ID
	switch currentUser.RoleID {
	case roles.RoleNormal:
		if otherUser == nil {
			return badUser()
		}
		if otherUser.ID != currentUser.ID {
			return badUser()

		}
		fallthrough
	case roles.RoleAdmin:
		if otherUser == nil {
			goto allGood
		}
		if otherUser.ID == currentUser.ID || otherUser.RoleID == roles.RoleNormal {
			goto allGood
		}
		return badUser()
	allGood:
		fallthrough
	case roles.RoleSuperAdmin:
		thumbnailURLs, err := local.Save(c, updatePost.ThumbnailUploads)
		if err != nil {
			return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "there was something weird", err)
		}
		var thumbnailURL *string
		if len(thumbnailURLs) > 0 {
			thumbnailURL = &thumbnailURLs[0]
		}
		updatePost.ThumbnailURL = originalPost.ThumbnailURL
		if thumbnailURL != nil {
			updatePost.ThumbnailURL = thumbnailURL
		}
		updatePost.CreatedBy = &currentUser.ID
		err = pDB.UpdatePost(&updatePost)
		if err != nil {
			if thumbnailURL != nil {
				_ = local.DeleteURLs([]string{*thumbnailURL})
			}
			return globalsH.ErrorDB(c, err)
		}
		if thumbnailURL != nil && originalPost.ThumbnailURL != nil {
			_ = local.DeleteURLs([]string{*originalPost.ThumbnailURL})
		}
		if err := pDB.DeleteCatKeysByPostID(updatePost.ID); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		categories, err := catkeyCache.SetKeys(false, updatePost.Categories)
		if err != nil {
			return globalsH.ErrorDB(c, err)
		}
		keywords, err := catkeyCache.SetKeys(true, updatePost.Keywords)
		if err != nil {
			return globalsH.ErrorDB(c, err)
		}
		if err := pDB.SaveCatKeys(updatePost.ID, append(categories, keywords...)); err != nil {
			return globalsH.ErrorDB(c, err)
		}

		return c.JSON(fiber.Map{
			"message": "done",
		})

	default:
		return badUser()
	}

}

// [DELETE /posts/individual
func DeletePost(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	currentUser, _ := globalsH.GetUser(c)
	originalPost, err := pDB.GetPostByID(id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	var otherUser *users.User
	if originalPost.CreatedBy != nil {
		otherUser, err = uDB.GetUserByID(*originalPost.CreatedBy)
		if err != nil {
			return globalsH.ErrorDB(c, err)
		}
	}
	badUser := func() error {
		return globalsH.ManageErrors(c, fiber.StatusForbidden, "fuck you no", nil)
	}
	switch currentUser.RoleID {
	case roles.RoleNormal:
		if otherUser == nil {
			return badUser()
		}
		if otherUser.ID != currentUser.ID {
			return badUser()

		}
		fallthrough
	case roles.RoleAdmin:
		if otherUser == nil {
			goto allGood
		}
		if otherUser.ID == currentUser.ID || otherUser.RoleID == roles.RoleNormal {
			goto allGood
		}
		return badUser()
	allGood:
		fallthrough
	case roles.RoleSuperAdmin:
		if err := pDB.DeletePost(id); err != nil {
			return globalsH.ErrorDB(c, err)
		}
		if originalPost.ThumbnailURL != nil {
			if err = local.DeleteURLs([]string{*originalPost.ThumbnailURL}); err != nil {
				return globalsH.ManageErrors(c, fiber.StatusUnauthorized, "internal server error?", err)
			}
		}
		return c.JSON(fiber.Map{
			"message": "all good",
		})
	default:

		return badUser()
	}
}

// [GET] /posts/individual
func GetPost(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	post, err := pDB.GetPostByID(id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(post)
}

// [GET] /posts/by-user
func GetByUser(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	out, err := pDB.GetPostsByUser(id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(out)
}

// [GET] /posts/search

func Search(c fiber.Ctx) error {
	var search posts.Search
	if err := c.Bind().Query(&search); err != nil {
		return globalsH.ParsingError(c, err)
	}
	if err := validate.Struct(search); err != nil {
		return globalsH.ParsingError(c, err)
	}
	out, err := pDB.Search(&search)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(out)

}
