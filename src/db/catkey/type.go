package catkeyDB

import (
	"github.com/jmoiron/sqlx"
	"github.com/ranon-rat/kaiba-heaven/src/domain/catkey"
)

type CatKeyDB struct {
	db *sqlx.DB
}

func NewCatKeyDB(db *sqlx.DB) catkey.RepoDB {
	return &CatKeyDB{
		db: db,
	}
}
