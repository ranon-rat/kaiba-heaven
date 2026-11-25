package postsDB

import "github.com/ranon-rat/kaiba-heaven/src/domain/posts"

// NewComment implements [posts.RepoDB].
func (p *PostDB) NewComment(comment *posts.NewComment) error {
	query := `
	INSERT INTO posts_comments
		(post_id,user_id,content)
	VALUES 
		(:post_id,:user_id,:content)
	`
	_, err := p.db.NamedExec(query, comment)
	return err
}

// DeleteComment implements [posts.RepoDB].
func (p *PostDB) DeleteComment(commentID int) error {
	query := `
	DELETE FROM posts_comments
	WHERE id=?1
	`
	_, err := p.db.Exec(query, commentID)
	return err

}

var BaseCommentSelector = `SELECT 
		pc.id AS id,
		pc.user_id,
		pc.post_id,
		pc.content,
		u.username
	FROM posts_comments pc
	LEFT JOIN users u ON u.id=pc.user_id`

// GetCommentByID implements [posts.RepoDB].
func (p *PostDB) GetCommentByID(id int) (*posts.Comment, error) {
	query := BaseCommentSelector + `
	WHERE pc.id=?1
	`
	out := new(posts.Comment)
	if err := p.db.Get(out, query, id); err != nil {
		return nil, err
	}
	return out, nil
}

// GetCommentsByPostID implements [posts.RepoDB].
func (p *PostDB) GetCommentsByPostID(id int) ([]posts.Comment, error) {
	query := BaseCommentSelector + `
	WHERE pc.post_id=?1
	`
	out := []posts.Comment{}
	if err := p.db.Select(&out, query, id); err != nil {
		return nil, err
	}
	return out, nil
}
