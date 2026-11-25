package musicDB

import (
	"github.com/ranon-rat/kaiba-heaven/src/domain/music"
	"golang.org/x/sync/errgroup"
)

// saveCatKey implements [music.RepoDB].
func (m *MusicDB) SaveCatKey(catkey *music.SetCatKey) error {
	query := `
	INSERT INTO music_categories_or_keywords
		(music_id, category_or_keyword_id)
	VALUES
		(:music_id, :category_or_keyword_id)
	ON CONFLICT (music_id,category_or_keyword_id)
	DO NOTHING
	`
	_, err := m.db.NamedExec(query, catkey)
	return err
}

// SaveCatKeys implements [music.RepoDB].
func (m *MusicDB) SaveCatKeys(musicID int, catkeysIDs []int) error {
	var g errgroup.Group
	for _, ckID := range catkeysIDs {
		g.Go(func() error {
			return m.SaveCatKey(&music.SetCatKey{
				MusicID:  musicID,
				CatKeyID: ckID,
			})
		})
	}
	return g.Wait()
}

// DeleteCatKeysByMusicID implements [music.RepoDB].
func (m *MusicDB) DeleteCatKeysByMusicID(id int) error {
	query := `
	DELETE FROM music_categories_or_keywords
	WHERE music_id=?1
	`
	_, err := m.db.Exec(query, id)
	return err
}
