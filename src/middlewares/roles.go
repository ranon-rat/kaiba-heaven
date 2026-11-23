package middlewares

import (
	"slices"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

func Roles(rol ...roles.Role) fiber.Handler {
	return func(c fiber.Ctx) error {
		userInfo, ok := globalsH.GetUser(c)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "Unauthorized",
			})
		}
		if userInfo.RoleID == roles.RoleSuperAdmin {
			return c.Next()
		}
		if !slices.Contains(rol, userInfo.RoleID) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"message": "You are not authorized to access this resource",
			})
		}
		return c.Next()
	}
}
