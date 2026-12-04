package users

import (
	"regexp"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
)

type AccountJWT struct {
	jwt.RegisteredClaims
	BasicUserInfo
	SessionID uuid.UUID `json:"session_id" `
}

// use this for banned_sessions
type BannedSession struct {
	Session   string    `json:"session" db:"session"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type GetHashedPasswordResponse struct {
	BasicUserInfo
	HashedPassword string `db:"hashed_password"`
}

var AllowedUsernameRegexStr = `[A-Za-z0-9_.-]+`
var AllowedUsernameRegex = regexp.MustCompile(`^` + AllowedUsernameRegexStr + `$`)

func AllowedUsername(username string) bool {
	if username == "everyone" {
		return false
	}
	return AllowedUsernameRegex.MatchString(username)
}
