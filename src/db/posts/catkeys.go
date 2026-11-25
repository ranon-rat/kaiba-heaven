package postsDB

import (
	"github.com/ranon-rat/kaiba-heaven/src/domain/posts"
	"golang.org/x/sync/errgroup"
)

// SaveCatKey implements [posts.RepoDB].
func (p *PostDB) SaveCatKey(catkey *posts.SetCatKey) error {
	query := `
	INSERT INTO posts_categories_keywords
		(post_id, category_or_keyword_id)
	VALUES
		(:post_id, :category_or_keyword_id)
	ON CONFLICT (post_id,category_or_keyword_id)
	DO NOTHING
	`
	_, err := p.db.NamedExec(query, catkey)
	return err
}

// SaveCatKeys implements [posts.RepoDB].
func (m *PostDB) SaveCatKeys(postID int, catkeysIDs []int) error {
	var g errgroup.Group
	for _, ckID := range catkeysIDs {
		g.Go(func() error {
			return m.SaveCatKey(&posts.SetCatKey{
				PostID:   postID,
				CatKeyID: ckID,
			})
		})
	}
	return g.Wait()
}

// DeleteCatKeysByPostID implements [posts.RepoDB].
func (p *PostDB) DeleteCatKeysByPostID(id int) error {
	query := `
	DELETE FROM posts_categories_keywords
	WHERE post_id=?1
	`
	_, err := p.db.Exec(query, id)
	return err
}
