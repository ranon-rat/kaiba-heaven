package posts

import (
	"mime/multipart"
	"time"
)

// okay lets follow the same architecture as we have been doing it

type UploadsPost struct {
	ThumbnailUploads []*multipart.FileHeader `json:"-" form:"thumbnail" db:"-" validate:"max=1"`
}
type NewPost struct {
	UploadsPost
	Title        string   `json:"title" form:"title" db:"title" validate:"max=510"`
	ThumbnailURL *string  `json:"thumbnail_url" form:"-" db:"thumbnail_url"`
	Content      string   `json:"content" form:"content" db:"content" validate:"max=86016"`
	CreatedBy    *int     `json:"created_by" form:"-" db:"created_by"`
	Categories   []string `json:"categories" db:"-" validate:"max=10"`
	Keywords     []string `json:"keywords" db:"-" validate:"max=20"`
}
type UpdatePost struct {
	NewPost
	UpdatedBy *int `json:"updated_by" form:"-" db:"updated_by"`
	ID        int  `json:"id" form:"id" db:"id"`
}

type Post struct {
	UpdatePost
	CreatedByUsername *string    `json:"created_by_username" db:"created_by_username"`
	Keywords          *string    `json:"keywords" db:"keywords"`
	Categories        *string    `json:"categories" db:"categories"`
	CreatedAt         *time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         *time.Time `json:"updated" db:"updated_at"`
}

type SetCatKey struct {
	PostID   int `db:"post_id"`
	CatKeyID int `db:"category_or_keyword_id"`
}

// Later will add something for images, for now i dont want to over complicate things
type NewComment struct {
	PostID  int    `json:"post_id" db:"post_id"`
	UserID  *int   `json:"user_id" db:"user_id"`
	Content string `json:"content" db:"content" validate:"max=10752"`
}

type Comment struct {
	ID int `json:"id" db:"id"`
	NewComment
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	Username  *string   `json:"username" db:"username"`
}
