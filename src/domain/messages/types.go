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

// after I upload i will be doing all of this
type NewMessage struct {
	MessageUploads
	FromID    int     `json:"from_id" form:"from_id" db:"from_id"`
	TowardsID *int    `json:"towards_id" form:"from_id" db:"towards_id"`
	ToChannel *int    `json:"to_channel" form:"to_channel" db:"to_channel"`
	Content   *string `json:"content" form:"content" db:"content" validate:"max=10000"`
}

// obviously when updating i will not be managing the uploads
// the uploads can only be deleted
type UpdateMessage struct {
	NewMessage
	ID int `json:"id" db:"id"`
}

type Message struct {
	UpdateMessage
	FromUsername *string   `json:"from_username" db:"from_username"`
	CreatedAt    time.Time `json:"created_at" db:"file_url"`
	FilesURLs    string    `json:"files_urls" db:"file_urls"`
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
