package channelsDB

import (
	"errors"

	"github.com/ranon-rat/kaiba-heaven/src/domain/channels"
)

const BasicSelectFullChannel = `
SELECT 
	c.id AS id,
	c.channel_image_url AS channel_image_url,
	c.name AS name,
	c.description AS description,
	COALESCE(c.updated_by, 0) AS updated_by,
	COALESCE(c.created_by, 0) AS created_by,
	c.updated_at AS updated_at,
	c.created_at AS created_at,
	COALESCE(cby.username, '') AS created_by_username,
	COALESCE(uby.username, '') AS updated_by_username
FROM channels c
LEFT JOIN users cby ON cby.id=c.created_by
LEFT JOIN users uby ON uby.id=c.updated_by

`
const BasicSelectBasicChannel = `
SELECT 
	c.id AS id,
	c.name AS name
FROM channels c
`

// GetAllChannels implements [channels.RepoDB].
func (c *ChannelsDB) GetAllChannels() ([]channels.BasicChannelInfo, error) {
	query := BasicSelectBasicChannel
	out := []channels.BasicChannelInfo{}
	if err := c.db.Select(&out, query); err != nil {
		return nil, err
	}
	return out, nil

}

// GetChannelByID implements [channels.RepoDB].
func (c *ChannelsDB) GetChannelByID(id int) (*channels.Channel, error) {
	query := BasicSelectFullChannel + `
	WHERE c.id=?1
	`
	out := new(channels.Channel)
	if err := c.db.Get(out, query, id); err != nil {
		return nil, err
	}
	return out, nil
}

// NewChannel implements [channels.RepoDB].
func (c *ChannelsDB) NewChannel(newchannel *channels.NewChannel) (int, error) {
	query := `
	INSERT INTO channels(
		created_by,
		name,
		description,
		channel_image_url
	)
	VALUES (
		:created_by,
		:name,
		:description,
		:channel_image_url
	)
	
	RETURNING ID
	`
	rows, err := c.db.NamedQuery(query, newchannel)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	if !rows.Next() {
		return 0, errors.New("weird db error")
	}
	var id int
	if err := rows.Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

// UpdateChannel implements [channels.RepoDB].
func (c *ChannelsDB) UpdateChannel(update *channels.UpdateChannel) error {
	query := `
	UPDATE channels
	SET	
		name=:name,
		description=:description,
		channel_image_url=:channel_image_url,
		updated_by=:updated_by,
		updated_at= CURRENT_TIMESTAMP
	WHERE 
		id=:id
	`
	_, err := c.db.NamedExec(query, update)
	return err
}

// DeleteChannel collects uploads before the channel and its messages cascade.
func (c *ChannelsDB) DeleteChannel(id int) ([]string, error) {
	tx, err := c.db.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var existing int
	if err := tx.Get(&existing, `SELECT id FROM channels WHERE id=?`, id); err != nil {
		return nil, err
	}
	var urls []string
	if err := tx.Select(&urls, `SELECT mf.file_url FROM messages_files mf JOIN messages m ON m.id=mf.message_id WHERE m.to_channel=?
		UNION SELECT channel_image_url FROM channels WHERE id=? AND channel_image_url IS NOT NULL`, id, id); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`DELETE FROM channels WHERE id=?`, id); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return urls, nil
}
