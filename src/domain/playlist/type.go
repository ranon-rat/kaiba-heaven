package playlist

import (
	"mime/multipart"
	"time"
)

type PlaylistUploads struct {
	BackgroundUploads []*multipart.FileHeader `json:"-" form:"background" db:"-" validate:"max=1"`
	ThumbnailUploads  []*multipart.FileHeader `json:"-" form:"thumbnail" db:"-" validate:"max=1"`
}
type NewPlaylist struct {
	PlaylistUploads
	Name          string   `json:"name" form:"name" db:"name"`
	Description   string   `json:"description" form:"description" db:"description"`
	ThumbnailURL  string   `json:"thumbnail_url" form:"-" db:"thumbnail_url"`
	BackgroundURL string   `json:"background_url" form:"-" db:"background_url"`
	CreatedBy     *int     `json:"created_by" form:"-" db:"created_by"`
	UpdatedBy     *int     `json:"updated_by" form:"-" db:"updated_by"`
	Categories    []string `json:"categories" db:"-" validate:"max=10"`
	Keywords      []string `json:"keywords" db:"-" validate:"max=20"`
}
type UpdatePlaylist struct {
	NewPlaylist
	ID int `json:"id" form:"id" db:"id"`
}

type Playlist struct {
	UpdatePlaylist
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
	UpdatedByUsername *string   `json:"updated_by_username" db:"updated_by_username"`
	CreatedByUsername *string   `json:"created_by_username" db:"created_by_username"`
	Keywords          *string   `json:"keywords" db:"keywords"`
	Categories        *string   `json:"categories" db:"categories"`
}

type MusicPlaylist struct {
	MusicID    int `json:"music_id" db:"music_id"`
	PlaylistID int `json:"playlist_id" db:"playlist_id"`
}

type SetCatKey struct {
	PlaylistID int `db:"playlist_id"`
	CatKeyID   int `db:"category_or_keyword_id"`
}
