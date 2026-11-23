package cache

import (
	"log"
	"time"

	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

type BannedSessionsCache struct {
	cache *LocalCache[bool]
}

// IsBanned implements [users.BannedSessionsCache].
func (b *BannedSessionsCache) IsBanned(id string) bool {
	out, _ := b.cache.Get(id)
	return out
}

// Set implements [users.BannedSessionsCache].
func (b *BannedSessionsCache) Set(id string) {
	b.cache.Set(id, true, consts.LastingSession)
}

func NewBannedSession(repos *domain.Repositories) users.BannedSessionsCache {
	out := &BannedSessionsCache{
		cache: NewLocalCache[bool](consts.LastingSession, time.Hour),
	}
	banned, err := repos.UsersDB.GetAllBannedSessions()
	if err != nil {
		log.Panic(err.Error())
	}
	for _, b := range banned {
		// we assume that we unlog the first day so we can setup the duration here :)
		duration := consts.LastingSession - time.Since(b.CreatedAt)
		out.cache.Set(b.Session, true, duration)
	}
	return out
}
