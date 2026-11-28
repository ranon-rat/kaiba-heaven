package cache

import (
	"testing"
	"time"

	"github.com/ranon-rat/kaiba-heaven/src/domain/proof"
)

func TestProofCachesReserveAtomically(t *testing.T) {
	solved := NewSolvedChallengeCache()
	if !solved.Add("challenge-1") {
		t.Fatal("first challenge reservation should succeed")
	}
	if solved.Add("challenge-1") {
		t.Fatal("second challenge reservation should fail")
	}

	used := NewUsedProofOfWork()
	if !used.Add("token-1", proof.Login) {
		t.Fatal("first token reservation should succeed")
	}
	if used.Add("token-1", proof.Login) {
		t.Fatal("second token reservation should fail")
	}
}

func TestProofCacheTTLsOutliveTheirTokens(t *testing.T) {
	if solvedChallengeTTL < 15*time.Minute {
		t.Fatalf("solved challenge TTL %s is shorter than the challenge JWT", solvedChallengeTTL)
	}
	if usedProofOfWorkTTL < 7*time.Minute {
		t.Fatalf("used token TTL %s is shorter than the solved JWT", usedProofOfWorkTTL)
	}
}
