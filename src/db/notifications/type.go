package notificationsDB

import (
	"github.com/jmoiron/sqlx"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
)

type NotificationsDB struct {
	db *sqlx.DB
}

func NewNotificationsDB(db *sqlx.DB) notifications.RepoDB {
	return &NotificationsDB{
		db: db,
	}
}
