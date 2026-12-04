package usersC

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

// [GET] /users/me
// Returns complete information about self user
func GetMe(c fiber.Ctx) error {
	user, _ := globalsH.GetUser(c)
	userID := user.ID
	userInfo, err := uDB.GetUserByID(userID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(userInfo)
}

// [GET] /users/individual?id=1234
func GetUser(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	userInfo, err := uDB.GetUserByID(id)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(userInfo)
}

// [GET] /users/key-info
func GetKeyInfo(c fiber.Ctx) error {
	currentUser, _ := globalsH.GetUser(c)
	info, err := uDB.GetKeysInfo(currentUser.ID)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(info)
}

// [GET] /users/search
func GetSearchUsers(c fiber.Ctx) error {
	var searchQueries users.SearchUser
	if err := c.Bind().Query(&searchQueries); err != nil {
		return globalsH.ParsingError(c, err)
	}
	users, err := uDB.SearchUsers(&searchQueries)
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{
		"hasMore": len(users) == consts.LimitElements,
		"users":   users,
	})
}
