package proof

// basic cache stuff, the implementation is in the cache package

// should I be saving the intention too?
type SolvedChallengesRepo interface {
	Add(ID string)
	Exists(ID string) bool
	Delete(ID string)
}

type UsedProofOfWork interface {
	Add(ID string, intention Intention)
	Get(ID string) (Intention, bool)
	// we obviously dont need to be able to delete the ID
}
