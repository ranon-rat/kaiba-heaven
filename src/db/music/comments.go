package musicDB

import (
	"github.com/ranon-rat/kaiba-heaven/src/domain/music"
)

// NewComment implements [music.RepoDB].
func (m *MusicDB) NewComment(comment *music.NewComment) error {
	query := `
	INSERT INTO music_comments
		(music_id,user_id,content)
	VALUES 
		(:music_id,:user_id,:content)
	`
	_, err := m.db.NamedExec(query, comment)
	return err
}

// DeleteComment implements [music.RepoDB].
func (m *MusicDB) DeleteComment(commentID int) error {
	query := `
	DELETE FROM music_comments
	WHERE id=?1
	`
	_, err := m.db.Exec(query, commentID)
	return err
}

var BaseCommentSelector = `SELECT 
		mc.id,
		mc.user_id,
		mc.music_id,
		mc.content,
		mc.created_at,
		u.username
	FROM music_comments mc
	LEFT JOIN users u ON u.id=mc.user_id`

func (m *MusicDB) GetCommentByID(id int) (*music.Comment, error) {
	query := BaseCommentSelector + `
	WHERE mc.id=?1
	`
	out := new(music.Comment)

	if err := m.db.Get(out, query, id); err != nil {
		return nil, err
	}
	return out, nil
}

// GetCommentsByMusicID implements [music.RepoDB].
func (m *MusicDB) GetCommentsByMusicID(id int) ([]music.Comment, error) {
	query := BaseCommentSelector + `
	WHERE mc.music_id=?1
	`
	var out []music.Comment
	if err := m.db.Select(&out, query, id); err != nil {
		return nil, err
	}
	return out, nil
}
