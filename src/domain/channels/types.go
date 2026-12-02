package channels

import (
	"mime/multipart"
	"time"
)

type ChannelUploads struct {
	ChannelImageUpload []*multipart.FileHeader `json:"-" form:"channel_image_url" db:"-" validate:"max=1"`
}
type NewChannel struct {
	ChannelUploads
	CreatedBy       int     `json:"created_by" form:"-" db:"created_by"`
	ChannelImageURL *string `json:"channel_image_url" form:"-" db:"channel_image_url"`
	Name            string  `json:"name" form:"name" db:"name" validate:"min=1,max=255"`
	Description     string  `json:"description" form:"description" db:"description" validate:"max=1084"`
}
type UpdateChannel struct {
	ID        int `json:"id" db:"id" form:"id" validate:"required"`
	UpdatedBy int `json:"updated_by" db:"updated_by"`
	NewChannel
}

// channels can only be created by superadmins
type Channel struct {
	UpdateChannel
	CreatedByUsername string    `json:"created_by_username" db:"created_by_username"`
	UpdatedByUsername string    `json:"updated_by_username" db:"updated_by_username"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
}
type BasicChannelInfo struct {
	ID   int    `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}
