package proofC

import (
	"context"
	"fmt"
	"strconv"
	"time"
	"uuid"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/proof"
	"github.com/ranon-rat/kaiba-heaven/src/domain/utils"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
	"golang.org/x/sync/semaphore"
)

var semGenerateProof = semaphore.NewWeighted(4)

// GET /proof-of-work/
func GetProofOfWork(c fiber.Ctx) error {
	if err := semGenerateProof.Acquire(context.TODO(), 1); err != nil {
		return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "failed aquiring semaphore", err)
	}
	defer semGenerateProof.Release(1)
	// semaphore
	// we need to get the intention
	intention, err := strconv.Atoi(c.Query("intention"))
	if err != nil {
		return globalsH.ParsingError(c, err)
	}
	// we get the minimum amount of zeros
	minZeros := 0
	switch intention {
	case proof.Login:
		minZeros = consts.ZerosLogin
	case proof.ChangePassword:
		minZeros = consts.ZerosPasswordChange
	case proof.PasswordChangeRequest:
		minZeros = consts.ZerosForgotPassword
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": fmt.Sprintf("%d does not exists", intention)})
	}
	// we generate a challenge
	// i should set the min length for the problem
	// this generates a JWT token which I can send
	challengeStr, err := utils.GenerateRandStr(64, consts.Charset)
	if err != nil {
		return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "could not generate challenge", err)
	}
	challenge := new(proof.Challenge)
	tokenstr, err := jwt.NewWithClaims(jwt.SigningMethodHS256, proof.ChallengeJWT{
		ExpiresAt:       jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		IssuedAt:        jwt.NewNumericDate(time.Now()),
		ID:              uuid.NewV7(),
		ChallengeString: challengeStr,
		MinZeros:        minZeros,
		Intention:       intention,
	}).SignedString([]byte(consts.Signature))
	if err != nil {
		return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "weird jwt error", err)
	}
	challenge.ChallengeString = challengeStr
	challenge.MinZeros = minZeros
	challenge.ChallengeJWT = tokenstr
	return c.Status(fiber.StatusOK).JSON(challenge)

}

var semVerifyProof = semaphore.NewWeighted(int64(4))

// POST /proof-of-work/
func PostProofOfWork(c fiber.Ctx) error {
	if err := semVerifyProof.Acquire(context.TODO(), 1); err != nil {
		return globalsH.ManageErrors(c, fiber.StatusInternalServerError, "failed aquiring semaphore", err)
	}
	defer semVerifyProof.Release(1)
	// I parse this stuff
	var solution proof.Solution
	if err := c.Bind().Body(&solution); err != nil {
		return globalsH.ParsingError(c, err)
	}

	// then I just need to verify that the challenge worked
	challengeJWT := new(proof.ChallengeJWT)
	_, err := jwt.ParseWithClaims(solution.ChallengeJWT, challengeJWT, func(t *jwt.Token) (any, error) {
		return []byte(consts.Signature), nil
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "something in the token looks bad",
		})
	}
	// Reserve the challenge atomically. This must happen before verifying the
	// nonce so two concurrent submissions cannot both mint a token. The entry
	// lives longer than the challenge JWT, so it cannot be solved again after
	// the cache entry expires.
	if !scRepo.Add(challengeJWT.ID.String()) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "problem has been solved previously",
		})
	}

	if !proof.VerifyNonce(challengeJWT.ChallengeString, solution.Nonce, challengeJWT.MinZeros) {
		return globalsH.ManageErrors(c, fiber.StatusBadRequest, "you want more zeros", err)
	}
	// here i should generate a jwt
	tokenstr, err := jwt.NewWithClaims(jwt.SigningMethodHS256, proof.Solved{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * time.Minute)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Intention: challengeJWT.Intention,
		ID:        challengeJWT.ID,
	}).SignedString([]byte(consts.Signature))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "something went wrong"})
	}

	// once a token its been used for a specific purpose like connecting to a server it should save it for 2 minutes
	// just use this
	return c.Status(fiber.StatusOK).SendString(tokenstr)
}
