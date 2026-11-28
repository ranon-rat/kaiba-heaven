package router

import (
	"testing"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/proof"
)

// testProofToken creates a valid one-use proof token without going through the
// challenge endpoint. Tests need a fresh ID for every protected request.
func testProofToken(t *testing.T, intention proof.Intention) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, proof.Solved{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
		ID:        uuid.NewV7(),
		Intention: intention,
	}).SignedString([]byte(consts.Signature))
	if err != nil {
		t.Fatal(err)
	}
	return token
}
