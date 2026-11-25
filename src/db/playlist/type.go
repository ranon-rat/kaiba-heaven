package playlistDB

import (
	"github.com/jmoiron/sqlx"
	"github.com/ranon-rat/kaiba-heaven/src/domain/playlist"
)

type PlaylistDB struct {
	db *sqlx.DB
}

func NewPlaylistDB(db *sqlx.DB) playlist.RepoDB {

	return &PlaylistDB{
		db: db,
	}
}
