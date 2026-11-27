package notifications

import "time"

type NewNotification struct {
	UserID     int    `json:"user_id" db:"user_id"`
	Content    string `json:"content" db:"content"`
	RedirectTo string `json:"redirect_to" db:"redirect_to"`
}

type Notification struct {
	NewNotification
	ID        int       `json:"id" db:"id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	Seen      bool      `json:"seen"`
}
