package passwordResetDB

import (
	"github.com/jmoiron/sqlx"
	"github.com/ranon-rat/kaiba-heaven/src/domain/passwordReset"
)

type PasswordResetRepo struct {
	db *sqlx.DB
}

func NewPasswordResetRepo(db *sqlx.DB) *PasswordResetRepo {
	return &PasswordResetRepo{db: db}
}

var _ passwordReset.RepoDB = &PasswordResetRepo{}
