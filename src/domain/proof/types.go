package proof

import (
	"uuid"

	"github.com/golang-jwt/jwt/v5"
)

// This is some specific proof of work stuff
type Challenge struct {
	ChallengeJWT    string `json:"jwt_challenge"`
	ChallengeString string `json:"challenge_string"`
	MinZeros        int    `json:"min_zeros"`
}

// i will obviously use uuid v7
type ChallengeJWT struct {
	// this should avoid any kind of a JWT reutilization
	jwt.RegisteredClaims
	ID              uuid.UUID
	ChallengeString string // its a randomized string
	MinZeros        int
	Intention       Intention
}
type Solution struct {
	ChallengeJWT string `json:"jwt_challenge"`
	// parse the JWT challenge and then it verifies how many zeros it generates from the left to the right
	Nonce string `json:"Nonce"`
}

type Solved struct {
	jwt.RegisteredClaims
	ID        uuid.UUID
	Intention Intention
}
