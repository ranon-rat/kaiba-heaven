package middlewares

import (
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/proof"
)

// here i have to save when it has been used
func ProofOfWork(intention proof.Intention) fiber.Handler {
	return func(c fiber.Ctx) error {
		token := authorizationToken(c.Get(consts.HeaderPoW))
		if token == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "authentication required",
			})
		}
		info := new(proof.Solved)
		parsed, err := jwt.ParseWithClaims(token, info, hmacSigningKey)
		if err != nil || !parsed.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "token is not valid",
			})
		}
		if intention != info.Intention {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "token is not valid",
			})
		}
		// Reserve the token atomically. A plain Get followed by Add would let
		// two concurrent requests use the same token.
		if !usedProofOfWorks.Add(info.ID.String(), info.Intention) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "token is not valid",
			})
		}
		return c.Next()
	}
}
