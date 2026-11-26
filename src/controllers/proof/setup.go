package proofC

import (
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/proof"
)

var scRepo proof.SolvedChallengesRepo

func Setup(app *fiber.App, repos *domain.Repositories) {
	scRepo = repos.SolvedChallenges
	g := app.Group("/proof-of-work")
	g.Get("/", GetProofOfWork)
	g.Post("/", PostProofOfWork)

}
