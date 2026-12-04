package middlewares

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

func SignedUser() fiber.Handler {
	return signedUser(false)
}

// SignedUserWS is the same check as SignedUser, but it also accepts the token
// in the query string because browsers cannot set an Authorization header on
// a WebSocket handshake.
func SignedUserWS() fiber.Handler {
	return signedUser(true)
}

func signedUser(allowQueryToken bool) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		token := authorizationToken(ctx.Get("Authorization"))
		if token == "" && allowQueryToken {
			token = strings.TrimSpace(ctx.Query("token"))
		}
		if token == "" {
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "authentication required",
			})
		}

		info := new(users.AccountJWT)
		parsed, err := jwt.ParseWithClaims(token, info, hmacSigningKey)
		if err != nil || !parsed.Valid || bannedSession.IsBanned(info.SessionID.String()) {
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "token is not valid",
			})
		}

		user, err := uCache.GetByID(info.BasicUserInfo.ID)
		if err != nil {
			return globalsH.ErrorDB(ctx, err)

		}
		if user.ValidNumber != info.ValidNumber || user.DisableUser {
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "token is not valid",
			})
		}
		info.ProfilePictureURL = user.ProfilePictureURL
		info.RoleID = user.RoleID
		info.Username = user.Username
		info.DisableUser = user.DisableUser
		ctx.Locals("user", info)
		return ctx.Next()
	}
}

func NotSignedUser() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		token := authorizationToken(ctx.Get("Authorization"))
		if token == "" {
			return ctx.Next()
		}
		info := new(users.AccountJWT)

		parsed, err := jwt.ParseWithClaims(token, info, hmacSigningKey)
		if err != nil || !parsed.Valid {
			return ctx.Next()
		}
		if bannedSession.IsBanned(info.SessionID.String()) {
			return ctx.Next()
		}
		user, err := uCache.GetByID(info.BasicUserInfo.ID)
		if err != nil {
			return globalsH.ErrorDB(ctx, err)

		}
		if user.ValidNumber != info.ValidNumber || user.DisableUser {
			return ctx.Next()
		}
		return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"message": "you are already logged",
		})
	}
}

func hmacSigningKey(token *jwt.Token) (any, error) {
	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, errors.New("unexpected signing method")
	}
	return []byte(consts.Signature), nil
}

func authorizationToken(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(strings.ToLower(value), "bearer ") {
		return strings.TrimSpace(value[len("Bearer "):])
	}
	return value
}
