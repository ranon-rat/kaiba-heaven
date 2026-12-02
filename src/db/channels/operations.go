package channelsDB

import (
	"errors"

	"github.com/ranon-rat/kaiba-heaven/src/domain/channels"
)

const BasicSelectFullChannel = `
SELECT 
	c.id,
	c.channel_image_url,
	c.name,
	c.description,
	c.updated_by,
	c.created_by,
	c.updated_at,
	c.created_at,
	cby.username as created_by_username,
	uby.username as updated_by_username
FROM channels c
LEFT JOIN users cby ON cby.id=c.created_by
LEFT JOIN users uby ON uby.id=c.updated_by

`
const BasicSelectBasicChannel = `
SELECT 
	c.id,
	c.name
FROM channels c
`

// GetAllChannels implements [channels.RepoDB].
func (c *ChannelsDB) GetAllChannels() ([]channels.BasicChannelInfo, error) {
	query := BasicSelectBasicChannel
	var out []channels.BasicChannelInfo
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
