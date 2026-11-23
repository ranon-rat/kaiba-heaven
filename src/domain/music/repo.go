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
	SaveCatKeys([]SetCatKey) error
	SaveCatKey(*SetCatKey) error
	DeleteCatKeysByMusicID(id int) error
	//
	NewComment(*NewComment) error
	GetCommentsByMusicID(id int) ([]Comment, error)
	DeleteComment(commentID int) error
}
