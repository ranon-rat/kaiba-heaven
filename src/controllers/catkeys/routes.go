package catkeysC

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

// [DELETE] /

func DeleteCatkey(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		return globalsH.ParsingError(c, err)

	}

	if err := catkeyCache.Delete(id); err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(fiber.Map{
		"message": "done",
	})
}

// [GET] /
func GetCatkeys(c fiber.Ctx) error {
	catkeys, err := catkeyDB.GetAllCatkeys()
	if err != nil {
		return globalsH.ErrorDB(c, err)
	}
	return c.JSON(catkeys)
}
