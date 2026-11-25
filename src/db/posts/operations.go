package postsDB

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/posts"
)

// NewPost implements [posts.RepoDB].
func (p *PostDB) NewPost(newpost *posts.NewPost) (int, error) {
	query := `
	INSERT INTO posts(
		title,
		thumbnail_url,
		content,
		created_by
	)
	VALUES (
		:title,
		:thumbnail_url,
		:content,
		:created_by
	)
	RETURNING ID
	`
	row, err := p.db.Query(query, newpost)
	if err != nil {
		return 0, err
	}
	defer row.Close()
	if !row.Next() {
		return 0, errors.New("Weird error in the db")
	}
	var out int
	if err := row.Scan(&out); err != nil {
		return 0, err
	}

	return out, nil
}

// UpdatePost implements [posts.RepoDB].
func (p *PostDB) UpdatePost(updatepost *posts.UpdatePost) error {
	query := `
	UPDATE POSTS SET
	 title=:title,
	 thumbnail_url=:thumbnail_url,
	 content=:content,
	 updated_by=:updated_by,
	 updated_at= CURRENT_TIMESTAMP
	WHERE id=:id
	`
	_, err := p.db.Exec(query, updatepost)
	return err
}

// DeletePost implements [posts.RepoDB].
func (p *PostDB) DeletePost(id int) error {
	query := `
	DELETE FROM posts
	WHERE id=?1
	`
	_, err := p.db.Exec(query, id)
	return err

}

const BasePostSelector = `
WITH post_categories AS (
    SELECT 
        pck.post_id,
        GROUP_CONCAT(cat.content, ', ') AS categories
    FROM posts_categories_keywords pck
    JOIN categories_or_keyword cat ON cat.id = pck.category_or_keyword_id
    WHERE cat.is_keyword = FALSE
    GROUP BY pck.post_id
),
post_keywords AS (
    SELECT 
        pck.post_id,
        GROUP_CONCAT(key.content, ', ') AS keywords
    FROM posts_categories_keywords pck
    JOIN categories_or_keyword key ON key.id = pck.category_or_keyword_id
    WHERE key.is_keyword = TRUE
    GROUP BY pck.post_id
)
SELECT 
	p.id,
	p.title,
	p.thumbnail_url,
	p.content,
	p.created_by,
	p.updated_by,
	p.created_at,
	p.updated_at
	cby.username as created_by_username,
	pby.username as updated_by_username,
	pk.keywords,
	pc.categories
FROM posts p
LEFT JOIN users cby ON cby.id=p.created_by
LEFT JOIN users pby ON pby.id=p.updated_by
LEFT JOIN post_keywords pk ON pk.post_id=p.id
LEFT JOIN post_categories pc ON pc.post_id=p.id 
`

// GetPostByID implements [posts.RepoDB].
func (p *PostDB) GetPostByID(id int) (*posts.Post, error) {
	query := BasePostSelector + `
	WHERE p.id=?1
	`
	out := new(posts.Post)
	if err := p.db.Get(out, query, id); err != nil {
		return nil, err
	}
	return out, nil
}

// GetPostsByUser implements [posts.RepoDB].
func (p *PostDB) GetPostsByUser(userID int) ([]posts.Post, error) {
	query := BasePostSelector + `
	WHERE 
		p.created_by=?1
	`
	out := []posts.Post{}
	if err := p.db.Select(out, query, userID); err != nil {
		return nil, err
	}
	return out, nil
}

// Search implements [posts.RepoDB].
func (p *PostDB) Search(search *posts.Search) ([]posts.Post, error) {
	queryParts := []string{BasePostSelector}

	whereQueryArgs := []string{`WHERE 1=1`}
	args := []any{}
	if search.SearchTitle != "" {
		args = append(args, "%"+search.SearchTitle+"%")
		whereQueryArgs = append(whereQueryArgs, fmt.Sprintf("p.title ILIKE ?%d", len(args)))
	}
	if search.Author != "" {
		args = append(args, "%"+search.Author+"%")
		whereQueryArgs = append(whereQueryArgs, fmt.Sprintf("cby.username ILIKE ?%d", len(args)))
	}
	for _, cat := range search.Categories {
		args = append(args, "%"+cat+"%")
		whereQueryArgs = append(whereQueryArgs, fmt.Sprintf("pc.categories ILIKE ?%d", len(args)))
	}
	for _, key := range search.Keywords {
		args = append(args, "%"+key+"%")
		whereQueryArgs = append(whereQueryArgs, fmt.Sprintf("pk.keywords ILIKE ?%d", len(args)))
	}

	wherePart := strings.Join(whereQueryArgs, " AND")
	queryParts = append(queryParts, wherePart)

	queryParts = append(queryParts, "ORDER BY")
	switch search.OrderBy {
	case posts.ByUpdatedAt:
		queryParts = append(queryParts, "p.updated_at")
	case posts.ByUsername:
		queryParts = append(queryParts, "cby.username")
	case posts.ByTitle:
		queryParts = append(queryParts, "p.title")
	default:
		queryParts = append(queryParts, "p.created_at")
	}
	ascDesc := "DESC"
	if search.Asc {
		ascDesc = "ASC"
	}
	queryParts = append(queryParts, ascDesc)
	queryParts = append(queryParts, fmt.Sprintf(" LIMIT %d OFFSET %d",
		consts.LimitElements,
		(search.Page-1)*consts.LimitElements))
	out := make([]posts.Post, 0, consts.LimitElements)
	if err := p.db.Select(out, strings.Join(queryParts, " "), args...); err != nil {
		return nil, err
	}
	return out, nil
}
