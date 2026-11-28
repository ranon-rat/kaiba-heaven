package cache

import (
	"time"

	"github.com/ranon-rat/kaiba-heaven/src/domain/proof"
)

const (
	// A solved challenge must be remembered at least as long as the challenge
	// JWT itself (15 minutes), otherwise the same challenge can be solved again.
	solvedChallengeTTL = 20 * time.Minute
	// A used proof token must be remembered at least as long as the token it
	// consumes (7 minutes), otherwise it could be replayed after the cache entry
	// expires but before the JWT does.
	usedProofOfWorkTTL = 15 * time.Minute
)

/*
This is just to save information, it works to centralize specific behaviour.
*/
type SolvedChallengesCache struct {
	cache *LocalCache[bool]
}

// Add reserves a challenge atomically. It returns false when the challenge was
// already solved.
func (s *SolvedChallengesCache) Add(ID string) bool {
	return s.cache.SetIfAbsent(ID, true, solvedChallengeTTL)
}

// Delete implements [workD.SolvedChallengesRepo].
func (s *SolvedChallengesCache) Delete(ID string) {
	s.cache.Delete(ID)
}

// Exists implements [workD.SolvedChallengesRepo].
func (s *SolvedChallengesCache) Exists(ID string) bool {
	_, exists := s.cache.Get(ID)
	return exists
}

func NewSolvedChallengeCache() proof.SolvedChallengesRepo {
	return &SolvedChallengesCache{
		cache: NewLocalCache[bool](solvedChallengeTTL, time.Minute),
	}
}

type UsedProofOfWork struct {
	cache *LocalCache[proof.Intention]
}

// Add reserves a proof token atomically. It returns false when the token was
// already used.
func (p *UsedProofOfWork) Add(ID string, intention proof.Intention) bool {
	return p.cache.SetIfAbsent(ID, intention, usedProofOfWorkTTL)
}

// Get implements [workD.UsedIDsRepo].
func (p *UsedProofOfWork) Get(ID string) (proof.Intention, bool) {
	return p.cache.Get(ID)
}

func NewUsedProofOfWork() proof.UsedProofOfWork {
	return &UsedProofOfWork{
		cache: NewLocalCache[proof.Intention](usedProofOfWorkTTL, time.Minute),
	}
}
