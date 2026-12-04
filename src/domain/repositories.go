package domain

import (
	"github.com/ranon-rat/kaiba-heaven/src/domain/catkey"
	"github.com/ranon-rat/kaiba-heaven/src/domain/channels"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	"github.com/ranon-rat/kaiba-heaven/src/domain/music"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
	"github.com/ranon-rat/kaiba-heaven/src/domain/passwordReset"
	"github.com/ranon-rat/kaiba-heaven/src/domain/playlist"
	"github.com/ranon-rat/kaiba-heaven/src/domain/posts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/proof"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

type Repositories struct {
	UsersDB          users.RepoDB
	UsersCache       users.UserCache
	BannedSessions   users.BannedSessionsCache
	PasswordResetDB  passwordReset.RepoDB
	CatKeyDB         catkey.RepoDB
	CatKeyCache      catkey.CatKeyCache
	MusicDB          music.RepoDB
	PlaylistDB       playlist.RepoDB
	PostsDB          posts.RepoDB
	SolvedChallenges proof.SolvedChallengesRepo
	UsedProofOfWork  proof.UsedProofOfWork
	Notifications    notifications.RepoDB
	ChannelsDB       channels.RepoDB
	MessagesDB       messages.RepoDB
}
