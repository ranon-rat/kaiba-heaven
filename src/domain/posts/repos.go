package posts

type RepoDB interface {
	NewPost(*NewPost) (int, error)
	GetPostByID(id int) (*Post, error)
	GetPostsByUser(userID int) ([]Post, error)
	// now we start with the searching
	Search(*Search) ([]Post, error)
	//
	UpdatePost(*UpdatePost) error
	DeletePost(id int) error
	//
	SaveCatKeys(postID int, catkeysIDs []int) error
	SaveCatKey(*SetCatKey) error
	DeleteCatKeysByPostID(id int) error
	//
	NewComment(*NewComment) error
	GetCommentByID(id int) (*Comment, error)
	GetCommentsByPostID(id int) ([]Comment, error)
	DeleteComment(commentID int) error
	// playlist things
	// might add it later
}
