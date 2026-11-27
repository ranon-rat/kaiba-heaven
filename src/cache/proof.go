package cache

import (
	"time"

	"github.com/ranon-rat/kaiba-heaven/src/domain/proof"
)

/*
This is just to save information, it works to centralize specific behaviour.
*/
type SolvedChallengesCache struct {
	cache *LocalCache[bool]
}

// Add implements [workD.SolvedChallengesRepo].
func (s *SolvedChallengesCache) Add(ID string) {

	s.cache.Set(ID, true, time.Minute*5)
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
		cache: NewLocalCache[bool](time.Minute*6, time.Minute),
	}

}

type UsedProofOfWork struct {
	cache *LocalCache[proof.Intention]
}

// Add implements [workD.UsedIDsRepo].
func (p *UsedProofOfWork) Add(ID string, intention proof.Intention) {
	p.cache.Set(ID, intention, time.Minute*10)
}

// Get implements [workD.UsedIDsRepo].
func (p *UsedProofOfWork) Get(ID string) (proof.Intention, bool) {
	return p.cache.Get(ID)
}

func NewUsedProofOfWork() proof.UsedProofOfWork {
	return &UsedProofOfWork{
		cache: NewLocalCache[proof.Intention](time.Minute*10, time.Minute),
	}
}
