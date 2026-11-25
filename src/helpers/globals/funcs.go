package globalsH

import (
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

func GetAccountJWT(ctx fiber.Ctx) (*users.AccountJWT, bool) {
	user, exists := ctx.Locals("user").(*users.AccountJWT)
	if user == nil {
		return nil, false
	}
	return user, exists
}

func GetUser(ctx fiber.Ctx) (*users.BasicUserInfo, bool) {
	acc, exists := GetAccountJWT(ctx)
	if !exists {
		return nil, false
	}
	return &acc.BasicUserInfo, true
}
func ManageErrors(c fiber.Ctx, status int, message string, err error) error {
	// since i am sending this based on this format i could
	// probably add a grapper
	// so it can add more details
	// like in this case it should be like
	// status
	// it should have details
	// it should have a sanitized error message which would depend if "not found"
	// maybe i could adapt this for something else? for now its fine
	details := ""
	if err != nil {
		details = err.Error()
	}
	return c.Status(status).JSON(fiber.Map{
		"message": message,
		"details": details,
	})
}
func ParsingError(c fiber.Ctx, err error) error {
	return ManageErrors(c, fiber.StatusBadRequest, err.Error(), err)
}
func ErrorDB(c fiber.Ctx, err error) error {
	return ManageErrors(c, fiber.StatusInternalServerError, "db error", err)
}
