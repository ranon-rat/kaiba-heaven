package proof

// basic cache stuff, the implementation is in the cache package

// should I be saving the intention too?
type SolvedChallengesRepo interface {
	// Add reserves the challenge and reports whether it was not already
	// reserved. Implementations must make this check-and-set atomic.
	Add(ID string) bool
	Exists(ID string) bool
	Delete(ID string)
}

type UsedProofOfWork interface {
	// Add reserves the token and reports whether it was not already used.
	// Implementations must make this check-and-set atomic.
	Add(ID string, intention Intention) bool
	Get(ID string) (Intention, bool)
	// we obviously dont need to be able to delete the ID
}
