package playlistDB

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/playlist"
)

// NewPlaylist implements [playlist.RepoDB].
func (p *PlaylistDB) NewPlaylist(newp *playlist.NewPlaylist) (int, error) {
	query := `
	INSERT INTO playlist(
		name,
		description,
		thumbnail_url,
		background_url,
		created_by
	)
	VALUES(
		:name,
		:description,
		:thumbnail_url,
		:background_url,
		:created_by
	)
	RETURNING id
	`
	row, err := p.db.NamedQuery(query, newp)
	if err != nil {
		return 0, err
	}
	defer row.Close()
	if !row.Next() {
		return 0, errors.New("something weird just happened when retrieving id")
	}
	var id int
	if err := row.Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}
func (p *PlaylistDB) updatePlaylistUpdated(id int) error {
	query := `
	UPDATE playlist
	SET
	    updated_at=CURRENT_TIMESTAMP
	WHERE id=?1
	`
	_, err := p.db.Exec(query, id)
	return err

}

// DeleteMusicPlaylist implements [playlist.RepoDB].
func (p *PlaylistDB) DeleteMusicPlaylist(del *playlist.MusicPlaylist) error {
	query := `
	DELETE FROM playlist_music
	WHERE music_id=:music_id AND playlist_id=:playlist_id
	`
	_, err := p.db.NamedExec(query, del)
	if err != nil {
		return err
	}

	return p.updatePlaylistUpdated(del.PlaylistID)
}

// NewMusicPlaylist implements [playlist.RepoDB].
func (p *PlaylistDB) NewMusicPlaylist(newmu *playlist.MusicPlaylist) error {

	query := `
	INSERT INTO playlist_music
	(music_id,playlist_id)
	VALUES (:music_id,:playlist_id)
	`
	_, err := p.db.NamedExec(query, newmu)
	if err != nil {
		return err
	}

	return p.updatePlaylistUpdated(newmu.PlaylistID)
}

// DeletePlaylist implements [playlist.RepoDB].
func (p *PlaylistDB) DeletePlaylist(id int) error {
	query := `
	DELETE FROM playlist
	WHERE id=?1
	`
	_, err := p.db.Exec(query, id)
	if err != nil {
		return err
	}
	return err
}

// UpdatePlaylist implements [playlist.RepoDB].
func (p *PlaylistDB) UpdatePlaylist(update *playlist.UpdatePlaylist) error {
	query := `
	UPDATE playlist 
	SET
		name=:name,
		description=:description,
		thumbnail_url=:thumbnail_url,
		background_url=:background_url,
		updated_by=:updated_by,
		updated_at=CURRENT_TIMESTAMP
	WHERE id=:id
	`
	_, err := p.db.NamedExec(query, update)
	return err
}

const BasePlaylistSelector = `
SELECT 
	pl.id AS id,
	pl.name,
	pl.description,
	pl.thumbnail_url,
	pl.background_url,
	pl.created_by,
	pl.updated_by,
	pl.created_at,
	pl.updated_at,
	cat.username as created_by_username, 
	pat.username as updated_by_username
FROM playlist pl
LEFT JOIN users cat ON cat.id=pl.created_by
LEFT JOIN users pat ON pat.id=pl.updated_by
`

// GetPlaylistByID implements [playlist.RepoDB].
func (p *PlaylistDB) GetPlaylistByID(id int) (*playlist.Playlist, error) {

	query := BasePlaylistSelector + `
	WHERE pl.id=?1
	`
	out := new(playlist.Playlist)
	if err := p.db.Get(out, query, id); err != nil {
		return nil, err
	}
	return out, nil
}

// GetPlaylistsByMusicID implements [playlist.RepoDB].
func (p *PlaylistDB) GetPlaylistsByMusicID(id int) ([]playlist.Playlist, error) {
	query := BasePlaylistSelector + `
	JOIN playlist_music pm ON pm.playlist_id=pl.id
	WHERE
	pm.music_id=?1
	`
	out := []playlist.Playlist{}

	if err := p.db.Select(&out, query, id); err != nil {
		return nil, err
	}
	return out, nil
}

// Search implements [playlist.RepoDB].
func (p *PlaylistDB) Search(search *playlist.Search) ([]playlist.Playlist, error) {
	queryParts := []string{BasePlaylistSelector}
	whereArgs := []string{"WHERE 1=1"}
	args := []any{}
	if search.Search != "" {
		args = append(args, "%"+search.Search+"%")
		whereArgs = append(whereArgs, fmt.Sprintf("pl.name LIKE ?%d", len(args)))
	}
	queryParts = append(queryParts, strings.Join(whereArgs, " AND "))
	queryParts = append(queryParts, "ORDER BY")
	switch search.OrderBy {
	case playlist.ByCreatedAt:
		queryParts = append(queryParts, "pl.created_at")
	case playlist.ByUpdatedAt:
		queryParts = append(queryParts, "pl.updated_at")
	default:
		return nil, errors.New("invalid order by argument")
		//queryParts = append(queryParts, "pl.updated_at")
	}
	ascDesc := "DESC"
	if search.Asc {
		ascDesc = "ASC"
	}
	queryParts = append(queryParts, ascDesc)
	queryParts = append(queryParts, fmt.Sprintf(" LIMIT %d OFFSET %d",
		consts.LimitElements,
		(search.Page-1)*consts.LimitElements))
	out := make([]playlist.Playlist, 0, consts.LimitElements)
	if err := p.db.Select(&out, strings.Join(queryParts, " "), args...); err != nil {
		return nil, err
	}
	return out, nil
}
