package globalsH

import (
	"log"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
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
func GetAccountJWTWebsocket(conn *websocket.Conn) (*users.AccountJWT, bool) {
	user, exists := conn.Locals("user").(*users.AccountJWT)
	if user == nil {
		return nil, false
	}
	return user, exists
}
func GetUserWebsocket(conn *websocket.Conn) (*users.BasicUserInfo, bool) {
	acc, exists := GetAccountJWTWebsocket(conn)
	if !exists {
		return nil, false
	}
	return &acc.BasicUserInfo, true
}

// ManageErrors centralizes error responses. The internal error is always
// logged server-side, but it is only exposed in the response when the
// environment explicitly allows it (development/local/test).
func ManageErrors(c fiber.Ctx, status int, message string, err error) error {
	if err != nil {
		log.Printf("http error: status=%d method=%s path=%s message=%q err=%v",
			status, c.Method(), c.Path(), message, err)
	}

	body := fiber.Map{
		"message": message,
	}
	if err != nil && consts.ShowErrorDetails() {
		body["details"] = err.Error()
	}
	return c.Status(status).JSON(body)
}

// ParsingError returns a stable public message. Validation/internal details
// remain in the server log and, in development, in "details".
func ParsingError(c fiber.Ctx, err error) error {
	return ManageErrors(c, fiber.StatusBadRequest, "invalid request", err)
}

// ErrorDB hides database and driver details from the client.
func ErrorDB(c fiber.Ctx, err error) error {
	return ManageErrors(c, fiber.StatusInternalServerError, "internal server error", err)
}
