package catkeyDB

import (
	"errors"

	"github.com/ranon-rat/kaiba-heaven/src/domain/catkey"
)

var columns = `id, is_keyword,content`
var BaseSelect = `
SELECT
` + columns + `
FROM categories_or_keyword
`

// DeleteCatKey implements [catkey.RepoDB].
func (c *CatKeyDB) DeleteCatKey(ID int) error {
	query := `
	DELETE FROM categories_or_keyword
	WHERE id=?1
	`
	_, err := c.db.Exec(query, ID)
	return err
}

// GetAllCatkeys implements [catkey.RepoDB].
func (c *CatKeyDB) GetAllCatkeys() ([]catkey.CatKeys, error) {
	query := BaseSelect
	out := []catkey.CatKeys{}
	if err := c.db.Select(&out, query); err != nil {
		return nil, err
	}
	return out, nil
}

// GetByID implements [catkey.RepoDB].
func (c *CatKeyDB) GetByID(ID int) (*catkey.CatKeys, error) {
	out := new(catkey.CatKeys)
	query := BaseSelect + " WHERE id=?1"
	if err := c.db.Get(out, query, ID); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *CatKeyDB) GetByContentAndType(content string, isKey bool) (*catkey.CatKeys, error) {
	out := new(catkey.CatKeys)
	query := BaseSelect + " WHERE content=?1 AND is_keyword=?2"
	if err := c.db.Get(out, query, content, isKey); err != nil {
		return nil, err
	}
	return out, nil
}

// InsertCatKey implements [catkey.RepoDB].
func (c *CatKeyDB) InsertCatKey(newcatkey *catkey.NewCatKey) (int, error) {
	query := `
	INSERT INTO 
		categories_or_keyword(is_keyword,content)
	VALUES
		(:is_keyword,:content)
	RETURNING id
	`
	rows, err := c.db.NamedQuery(query, newcatkey)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	if !rows.Next() {
		return 0, errors.New("no results came out?")
	}
	var id int
	if err := rows.Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}
