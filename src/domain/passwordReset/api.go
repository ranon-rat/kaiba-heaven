package passwordReset

import "time"

type InsertPasswordReset struct {
	Username       string `json:"username" db:"-"`
	UserID         int    `json:"-" db:"user_id"`
	NewPassword    string `json:"new_password" db:"-"`
	HashedPassword string `json:"-" db:"hashed_password"`
}

type PasswordReset struct {
	ID             int       `json:"id" db:"id"`
	Username       string    `json:"username" db:"username"`
	UserID         int       `json:"user_id" db:"user_id"`
	HashedPassword string    `json:"hashed_password" db:"hashed_password"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	ExpiresAt      time.Time `json:"expires_at" db:"expires_at"`
}
