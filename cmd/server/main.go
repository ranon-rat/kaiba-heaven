package main

import (
	"log"

	"github.com/ranon-rat/kaiba-heaven/src/cache"
	"github.com/ranon-rat/kaiba-heaven/src/db"
	catkeyDB "github.com/ranon-rat/kaiba-heaven/src/db/catkey"
	channelsDB "github.com/ranon-rat/kaiba-heaven/src/db/channels"
	messagesDB "github.com/ranon-rat/kaiba-heaven/src/db/messages"
	musicDB "github.com/ranon-rat/kaiba-heaven/src/db/music"
	notificationsDB "github.com/ranon-rat/kaiba-heaven/src/db/notifications"
	passwordResetDB "github.com/ranon-rat/kaiba-heaven/src/db/passwordReset"
	playlistDB "github.com/ranon-rat/kaiba-heaven/src/db/playlist"
	postsDB "github.com/ranon-rat/kaiba-heaven/src/db/posts"
	usersDB "github.com/ranon-rat/kaiba-heaven/src/db/users"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/router"
	"github.com/ranon-rat/kaiba-heaven/src/services/download"
	"github.com/ranon-rat/kaiba-heaven/src/services/notifier"
)

func main() {
	var repos domain.Repositories
	db.Setup()
	download.Setup()
	var err error
	repos.UsersDB = usersDB.NewUserDB(db.DB)
	repos.PasswordResetDB = passwordResetDB.NewPasswordResetRepo(db.DB)
	repos.UsersCache = cache.NewUserCache(&repos)
	repos.BannedSessions = cache.NewBannedSession(&repos)
	repos.CatKeyDB = catkeyDB.NewCatKeyDB(db.DB)
	repos.CatKeyCache, err = cache.NewCatKeyCache(&repos)
	if err != nil {
		log.Panic(err)
	}
	repos.SolvedChallenges = cache.NewSolvedChallengeCache()
	repos.UsedProofOfWork = cache.NewUsedProofOfWork()
	repos.MusicDB = musicDB.NewMusicDB(db.DB)
	repos.PlaylistDB = playlistDB.NewPlaylistDB(db.DB)
	repos.PostsDB = postsDB.NewPostDB(db.DB)
	repos.Notifications = notificationsDB.NewNotificationsDB(db.DB)
	repos.ChannelsDB = channelsDB.NewChannelDB(db.DB)
	repos.MessagesDB = messagesDB.NewMessagesDB(db.DB)
	notifier.Setup(&repos)

	log.Println(router.Setup(&repos))
}
