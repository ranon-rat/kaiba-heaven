package messagesDB

import (
	"github.com/jmoiron/sqlx"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
)

type MessagesDB struct {
	db *sqlx.DB
}

func NewMessagesDB(db *sqlx.DB) messages.RepoDB {
	return &MessagesDB{
		db: db,
	}
}
