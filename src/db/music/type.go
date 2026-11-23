package musicDB

import (
	"github.com/jmoiron/sqlx"
	"github.com/ranon-rat/kaiba-heaven/src/domain/music"
)

type MusicDB struct {
	db *sqlx.DB
}

func NewMusicDB(db *sqlx.DB) music.RepoDB {
	return &MusicDB{
		db: db,
	}
}
