package music

import "time"

type NewMusicBasic struct {
	// if the title is not defined it will get it from the original url
	//  the rest would be defined by the user

	Title       string `json:"title" db:"title" validate:"max=510"`
	Subtitle    string `json:"subtitle" db:"subtitle" validate:"max=510"`
	Description string `json:"description" db:"description" validate:"max=86016"`
	// this is set by the server
	CreatedBy *int `json:"created_by" db:"created_by"`
	UpdatedBy *int `json:"updated_by" db:"updated_by"`
	// we will use this to set the keywords and categories inside of the
	// catkey cache, if it already exists it just adds it and select it,
	// remember that this also works with the music category
	Categories []string `json:"categories" db:"-" validate:"max=10"`
	Keywords   []string `json:"keywords" db:"-" validate:"max=20"`
}

// connected with music_categories_or_keywords
// and music
type NewMusic struct {
	NewMusicBasic
	// this is from where it was originally extracted
	OriginalURL string `json:"original_url" db:"original_url" validate:"required"`
	// this is just to set where we would be storing that
	// information inside of the server
	//
	MusicURL     string `json:"music_url" db:"music_url"`
	ThumbnailURL string `json:"thumbnail_url" db:"thumbnail_url"`
}
type UpdateMusic struct {
	NewMusicBasic
	ID int `json:"id" db:"id"`
}

type SetCatKey struct {
	MusicID  int `db:"music_id"`
	CatKeyID int `db:"category_or_keyword_id"`
}

// connected with user
type Music struct {
	UpdateMusic
	CreatedByUsername *string   `json:"created_by_username" db:"created_by_username"`
	UpdatedByUsername *string   `json:"updated_by_username" db:"updated_by_username"`
	Keywords          *string   `json:"keywords" db:"keywords"`
	Categories        *string   `json:"categories" db:"categories"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
}

// Later will add something for images, for now i dont want to over complicate things
type NewComment struct {
	MusicID int    `json:"music_id" db:"music_id"`
	UserID  *int   `json:"user_id" db:"user_id"`
	Content string `json:"content" db:"content" validate:"max=10752"`
}

type Comment struct {
	ID int `json:"id" db:"id"`
	NewComment
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	Username  *string   `json:"username" db:"username"`
}

// it makes a request once I start to play it
// if i finish it it just updates it and it sets the finished to true
type NewAlreadyListened struct {
	MusicID  int   `json:"music_id" db:"music_id"`
	Finished bool  `json:"finished" db:"finished"`
	Liked    *bool `json:"liked" db:"liked"`
	UserID   int   `json:"-" db:"user_id"`
}
