package cache

import (
	"log"
	"strconv"
	"time"

	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

type UserCache struct {
	uDB   users.RepoDB
	cache *LocalCache[*users.BasicUserInfo]
}

// Delete implements [users.UserCache].
func (u *UserCache) Delete(id int) {
	u.cache.Delete(strconv.Itoa(id))
}

// GetByID implements [users.UserCache].
func (u *UserCache) GetByID(id int) (*users.BasicUserInfo, error) {
	key := strconv.Itoa(id)
	user, exist := u.cache.Get(key)
	if exist {
		return user, nil
	}
	info, err := u.uDB.GetUserBasicInfo(id)
	if err != nil {
		log.Println("there was an error in userCache")
		return nil, err
	}
	u.cache.Set(key, info, consts.LastingSession)
	return info, nil
}

// Set implements [users.UserCache].
func (u *UserCache) Set(user *users.BasicUserInfo) {
	key := strconv.Itoa(user.ID)
	u.cache.Set(key, user, consts.LastingSession)
}

func NewUserCache(repos *domain.Repositories) users.UserCache {
	return &UserCache{
		uDB:   repos.UsersDB,
		cache: NewLocalCache[*users.BasicUserInfo](consts.LastingSession, time.Hour),
	}
}
