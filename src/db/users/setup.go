package usersDB

import (
	"github.com/jmoiron/sqlx"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

type UserDB struct {
	DB *sqlx.DB
}

func NewUserDB(db *sqlx.DB) users.RepoDB {
	return &UserDB{
		DB: db,
	}
}
