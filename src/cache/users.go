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
	uDB            users.RepoDB
	cache          *LocalCache[*users.BasicUserInfo]
	cacheUsernames *LocalCache[*users.BasicUserInfo]
}

// GetByUsername implements [users.UserCache].
func (u *UserCache) GetByUsername(username string) (*users.BasicUserInfo, error) {
	user, exist := u.cacheUsernames.Get(username)
	if exist {
		return user, nil
	}
	info, err := u.uDB.GetUserBasicInfoByUsername(username)
	if err != nil {
		log.Println("there was an error in userCache")
		return nil, err
	}
	u.cache.Set(strconv.Itoa(info.ID), info, consts.LastingSession)
	u.cacheUsernames.Set(info.Username, info, consts.LastingSession)
	return info, nil
}

// Delete implements [users.UserCache].
func (u *UserCache) Delete(id int) {
	key := strconv.Itoa(id)
	if user, exist := u.cache.Get(key); exist {
		u.cacheUsernames.Delete(user.Username)
	}
	u.cache.Delete(key)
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
	u.cacheUsernames.Set(info.Username, info, consts.LastingSession)
	return info, nil
}

// Set implements [users.UserCache].
func (u *UserCache) Set(user *users.BasicUserInfo) {
	key := strconv.Itoa(user.ID)
	u.cache.Set(key, user, consts.LastingSession)
	u.cacheUsernames.Set(user.Username, user, consts.LastingSession)
}

func NewUserCache(repos *domain.Repositories) users.UserCache {
	return &UserCache{
		uDB:            repos.UsersDB,
		cache:          NewLocalCache[*users.BasicUserInfo](consts.LastingSession, time.Hour),
		cacheUsernames: NewLocalCache[*users.BasicUserInfo](consts.LastingSession, time.Hour),
	}
}
