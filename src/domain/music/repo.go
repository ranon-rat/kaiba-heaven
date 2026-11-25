package music

type RepoDB interface {
	NewMusic(*NewMusic) (int, error)
	GetMusicByID(id int) (*Music, error)
	// now we start with the searching
	SearchMusic(*Search) ([]Music, error)
	//
	UpdateMusic(*UpdateMusic) error
	DeleteMusic(id int) error
	//
	SaveCatKeys(musicID int, catkeysIDs []int) error
	SaveCatKey(*SetCatKey) error
	DeleteCatKeysByMusicID(id int) error
	//
	NewComment(*NewComment) error
	GetCommentByID(id int) (*Comment, error)
	GetCommentsByMusicID(id int) ([]Comment, error)
	DeleteComment(commentID int) error
	// playlist things

	GetMusicByPlaylistID(playlistID int) ([]Music, error)
}
