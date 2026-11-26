package playlistDB

import (
	"github.com/ranon-rat/kaiba-heaven/src/domain/playlist"
)

// DeleteCatKeysByID implements [playlist.RepoDB].
func (p *PlaylistDB) DeleteCatKeysByID(id int) error {
	query := `
	DELETE FROM playlist_categories_or_keywords
	WHERE playlist_id=?1
	`
	_, err := p.db.Exec(query, id)
	return err

}

// SaveCatKey implements [playlist.RepoDB].
func (p *PlaylistDB) SaveCatKey(catkey *playlist.SetCatKey) error {
	query := `
	INSERT INTO playlist_categories_or_keywords
		(playlist_id, category_or_keyword_id)
	VALUES
		(:playlist_id, :category_or_keyword_id)
	ON CONFLICT (playlist_id,category_or_keyword_id)
	DO NOTHING
	`
	_, err := p.db.NamedExec(query, catkey)
	return err
}

// SaveCatKeys implements [playlist.RepoDB].
func (p *PlaylistDB) SaveCatKeys(playlistID int, catkeysIDs []int) error {
	tx, err := p.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, id := range catkeysIDs {
		_, err := tx.Exec(`INSERT INTO playlist_categories_or_keywords
			(playlist_id, category_or_keyword_id) VALUES (?, ?)
			ON CONFLICT (playlist_id, category_or_keyword_id) DO NOTHING`, playlistID, id)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
