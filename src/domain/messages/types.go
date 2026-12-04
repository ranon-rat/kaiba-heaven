package messages

import (
	"mime/multipart"
	"time"

	"github.com/ranon-rat/kaiba-heaven/src/domain/filetypes"
)

type MessageUploads struct {
	FilesUploads []*multipart.FileHeader `json:"-" form:"file" db:"-" validate:"max=4"`
}

type NewMessageFile struct {
	MessageID int                `db:"message_id"`
	FileType  filetypes.FileType `db:"file_type"`
	FileURL   string             `db:"file_url"`
}

type MessageFile struct {
	ID        int                `json:"id" db:"id"`
	MessageID int                `json:"message_id" db:"message_id"`
	FileType  filetypes.FileType `json:"file_type" db:"file_type"`
	FileURL   string             `json:"file_url" db:"file_url"`
}

// after I upload i will be doing all of this
type NewMessage struct {
	MessageUploads
	FromID    int     `json:"from_id" form:"from_id" db:"from_id"`
	TowardsID *int    `json:"towards_id" form:"towards_id" db:"towards_id" validate:"omitempty,gt=0"`
	ToChannel *int    `json:"to_channel" form:"to_channel" db:"to_channel" validate:"omitempty,gt=0"`
	Content   *string `json:"content" form:"content" db:"content" validate:"omitempty,max=10000"`
}

// obviously when updating i will not be managing the uploads
// the uploads can only be deleted
type UpdateMessage struct {
	NewMessage
	ID int `json:"id" db:"id"`
}

type Message struct {
	Event string `json:"event,omitempty" db:"-"`
	UpdateMessage
	FromUsername       *string `json:"from_username" db:"from_username"`
	FromName           *string `json:"from_name" db:"from_name"`
	FromProfilePicture *string `json:"from_profile_picture" db:"from_profile_picture"`

	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	FilesURLs  string    `json:"files_urls" db:"file_urls"`
	FilesIDs   string    `json:"files_ids" db:"file_ids"`
	FilesTypes string    `json:"files_types" db:"file_types"`
}

// when you want to start a new conversation with someone
// and its through dms you must generate a cipher key and a shared secret
// you upload this so the other person can get access to it and also encrypt it
type NewCipherKey struct {
	FromID                int    `json:"from_id" db:"from_id"`
	TowardsID             int    `json:"towards_id" db:"towards_id"`
	CipherKey             string `json:"cipher_key" db:"cipher_key"`
	EncryptedSharedSecret string `json:"encrypted_shared_secret" db:"encrypted_shared_secret"`
}
type CipherKey struct {
	NewCipherKey
	ID int `json:"id" db:"id"`
}
type UpdateCipherKey struct {
	ID                    int    `json:"id" db:"id"`
	FromID                int    `json:"from_id" db:"from_id"`
	EncryptedSharedSecret string `json:"encrypted_shared_secret" db:"encrypted_shared_secret"`
}

type WhoTalkedTo struct {
	LastMessageID  int       `json:"last_message_id" db:"last_message_id"`
	UserID         int       `json:"user_id" db:"user_id"`
	Username       string    `json:"username" db:"username"`
	Name           string    `json:"name" db:"name"`
	ProfilePicture string    `json:"profile_picture_url" db:"profile_picture_url"`
	LastMessage    string    `json:"last_message" db:"last_message"`
	CreatedAt      time.Time `json:"last_message_at" db:"last_message_at"`
	From           int       `json:"from_id" db:"from_id"`
	Towards        int       `json:"towards_id" db:"towards_id"`
}

type DirectMessageEvent struct {
	NewMessage   Message   `json:"incoming_message"`
	NewCipherKey CipherKey `json:"cipher_key"`
}
