package postsDB

import (
	"github.com/jmoiron/sqlx"
	"github.com/ranon-rat/kaiba-heaven/src/domain/posts"
)

type PostDB struct {
	db *sqlx.DB
}

func NewPostDB(db *sqlx.DB) posts.RepoDB {
	return &PostDB{
		db: db,
	}
}
