package users

import "github.com/ranon-rat/kaiba-heaven/src/domain/roles"

type OrderBy = int

const (
	ByCreatedAt = iota
	ByUpdatedAt
	ByUsername
)

type SearchUser struct {
	Search  string  `query:"search"`
	Page    int     `query:"page"`
	OrderBy OrderBy `query:"order-by"`
	Asc     bool    `query:"desc"`
	// this is just to check if they are disable;
	Disable *bool       `query:"disable"`
	Role    *roles.Role `query:"role"`
}

type Login struct {
	Password string `json:"password"`
	Username string `json:"username"`
}

type LoginAnswer struct {
	Token   string   `json:"token"`
	KeyInfo *KeyInfo `json:"key_info"`
}

type PasswordChange struct {
	UserID      int    `json:"user_id"`
	NewPassword string `json:"new_password"`
}
