package middlewares

import (
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/proof"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

var uCache users.UserCache
var bannedSession users.BannedSessionsCache
var usedProofOfWorks proof.UsedProofOfWork

func Setup(repos *domain.Repositories) {
	// for now i will keep this empty
	// here i should be keeping things for th9ings like cache and stuff like that
	uCache = repos.UsersCache
	bannedSession = repos.BannedSessions
	usedProofOfWorks = repos.UsedProofOfWork
}
