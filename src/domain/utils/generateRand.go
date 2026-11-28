package utils

import (
	"crypto/rand"
	"errors"
	"math/big"
)

// GenerateRandStr returns a cryptographically random string from charset.
func GenerateRandStr(length int, charset string) (string, error) {
	if length < 0 || len(charset) == 0 {
		return "", errors.New("invalid random string parameters")
	}
	max := big.NewInt(int64(len(charset)))
	out := make([]byte, length)
	for i := range out {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = charset[n.Int64()]
	}
	return string(out), nil
}
