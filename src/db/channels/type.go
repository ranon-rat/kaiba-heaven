package channelsDB

import (
	"github.com/jmoiron/sqlx"
	"github.com/ranon-rat/kaiba-heaven/src/domain/channels"
)

type ChannelsDB struct {
	db *sqlx.DB
}

func NewChannelDB(db *sqlx.DB) channels.RepoDB {
	return &ChannelsDB{
		db: db,
	}
}
