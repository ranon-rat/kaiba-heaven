package proof

import (
	"crypto/sha256"
	"encoding/hex"
)

// Do i need to explain this code?
func CountZeros(hash string) int {
	zeros := 0
	for hash[zeros] == '0' {
		zeros++
	}
	return zeros
}

func GenerateHash(input string) string {
	hash := sha256.New()
	hash.Write([]byte(input))
	output := hash.Sum(nil)
	return hex.EncodeToString(output)
}

// true if the solution is good
func VerifyNonce(challenge string, nonce string, zeros int) bool {
	output := GenerateHash(challenge + nonce)
	return CountZeros(output) >= zeros
}
