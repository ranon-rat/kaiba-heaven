package musicDB

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/music"
)

// NewMusic implements [music.RepoDB].
func (m *MusicDB) NewMusic(newmusic *music.NewMusic) (int, error) {

	query := `
	INSERT INTO music(
		original_url,
		music_url,
		thumbnail_url,
		title,
		subtitle,
		description,
		created_by
	)
	VALUES (
		:original_url,
		:music_url,
		:thumbnail_url,
		:title,
		:subtitle,
		:description,
		:created_by
	)
	RETURNING ID
	`
	row, err := m.db.NamedQuery(query, newmusic)
	if err != nil {
		return 0, err
	}
	defer row.Close()
	if !row.Next() {
		return 0, errors.New("db didnt returned anything what?")
	}
	var id int
	if err := row.Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

// DeleteMusic implements [music.RepoDB].
func (m *MusicDB) DeleteMusic(id int) error {
	query := `
	DELETE FROM music
	WHERE id=?1
	`
	_, err := m.db.Exec(query, id)
	return err
}

// UpdateMusic implements [music.RepoDB].
func (m *MusicDB) UpdateMusic(update *music.UpdateMusic) error {
	query := `
	UPDATE music
	SET
		title=:title,
		subtitle=:subtitle,
		description=:description,
		updated_by=:updated_by,
		updated_at=CURRENT_TIMESTAMP
	WHERE
		id=:id

	`

	_, err := m.db.NamedExec(query, update)
	return err
}

const BaseMusicSelector = `
WITH music_categories AS (
    SELECT 
        mck.music_id,
        GROUP_CONCAT(cat.content, ', ') AS categories
    FROM music_categories_or_keywords mck
    JOIN categories_or_keyword cat ON cat.id = mck.category_or_keyword_id
    WHERE cat.is_keyword = FALSE
    GROUP BY mck.music_id
),
music_keywords AS (
    SELECT 
        mck.music_id,
        GROUP_CONCAT(key.content, ', ') AS keywords
    FROM music_categories_or_keywords mck
    JOIN categories_or_keyword key ON key.id = mck.category_or_keyword_id
    WHERE key.is_keyword = TRUE
    GROUP BY mck.music_id
)
SELECT 
    mu.id,
    mu.title AS title,
    mu.description AS description,
    mu.subtitle AS subtitle,
    mu.created_by,
    mu.updated_by,
    mu.created_at,
    mu.updated_at,
	mu.original_url as original_url,
	mu.music_url as music_url,
	mu.thumbnail_url as thumbnail_url,	
    cby.username AS created_by_username,
    uby.username AS updated_by_username,
    mc.categories,
    mk.keywords
FROM music mu
LEFT JOIN users cby ON cby.id = mu.created_by
LEFT JOIN users uby ON uby.id = mu.updated_by
LEFT JOIN music_categories mc ON mc.music_id = mu.id
LEFT JOIN music_keywords mk ON mk.music_id = mu.id
`

// GetMusicByID implements [music.RepoDB].
func (m *MusicDB) GetMusicByID(id int) (*music.Music, error) {
	query := BaseMusicSelector + " WHERE mu.id=?1"
	out := new(music.Music)
	if err := m.db.Get(out, query, id); err != nil {
		return nil, err
	}
	return out, nil
}

// SearchMusic implements [music.RepoDB].
func (m *MusicDB) SearchMusic(search *music.Search) ([]music.Music, error) {
	queryParts := []string{BaseMusicSelector}

	whereQueryArgs := []string{`WHERE 1=1`}
	args := []any{}
	if search.SearchTitle != "" {
		args = append(args, "%"+search.SearchTitle+"%")
		whereQueryArgs = append(whereQueryArgs, fmt.Sprintf("mu.title LIKE ?%d", len(args)))
	}
	if search.Author != "" {
		args = append(args, "%"+search.Author+"%")
		whereQueryArgs = append(whereQueryArgs, fmt.Sprintf("cby.username LIKE ?%d", len(args)))
	}
	for _, cat := range search.Categories {
		args = append(args, "%"+cat+"%")
		whereQueryArgs = append(whereQueryArgs, fmt.Sprintf("mc.categories LIKE ?%d", len(args)))
	}
	for _, key := range search.Keywords {
		args = append(args, "%"+key+"%")
		whereQueryArgs = append(whereQueryArgs, fmt.Sprintf("mk.keywords LIKE ?%d", len(args)))
	}

	wherePart := strings.Join(whereQueryArgs, " AND ")
	queryParts = append(queryParts, wherePart)

	queryParts = append(queryParts, "ORDER BY")
	switch search.OrderBy {
	case music.ByUpdatedAt:
		queryParts = append(queryParts, "mu.updated_at")
	case music.ByUsername:
		queryParts = append(queryParts, "cby.username")
	case music.ByTitle:
		queryParts = append(queryParts, "mu.title")
	default:
		queryParts = append(queryParts, "mu.created_at")
	}
	ascDesc := "DESC"
	if search.Asc {
		ascDesc = "ASC"
	}
	queryParts = append(queryParts, ascDesc)
	queryParts = append(queryParts, fmt.Sprintf(" LIMIT %d OFFSET %d",
		consts.LimitElements,
		(search.Page-1)*consts.LimitElements))
	out := make([]music.Music, 0, consts.LimitElements)
	if err := m.db.Select(&out, strings.Join(queryParts, " "), args...); err != nil {
		return nil, err
	}
	return out, nil
}

func (m *MusicDB) GetMusicByPlaylistID(playlistID int) ([]music.Music, error) {
	query := BaseMusicSelector + `
	JOIN playlist_music pm ON pm.music_id = mu.id
    WHERE pm.playlist_id = ?;
	`
	var out []music.Music
	if err := m.db.Select(&out, query, playlistID); err != nil {
		return nil, err
	}
	return out, nil
}
