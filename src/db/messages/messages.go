package messagesDB

import (
	"errors"
	"fmt"

	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
)

// NewMessage implements [messages.RepoDB].
func (m *MessagesDB) NewMessage(newMsg *messages.NewMessage) (int, error) {
	query := `
	INSERT INTO messages(
		from_id,
		towards_id,
		to_channel,
		content
	)
	VALUES(
		:from_id,
		:towards_id,
		:to_channel,
		:content
	)
	RETURNING ID
	`
	row, err := m.db.NamedQuery(query, newMsg)
	if err != nil {
		return 0, err
	}
	defer row.Close()
	if !row.Next() {
		return 0, errors.New("weird stuff ")
	}
	var id int
	if err := row.Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

// Updatemessage implements [messages.RepoDB].
func (m *MessagesDB) Updatemessage(updateMsg *messages.UpdateMessage) error {
	query := `
	UPDATE messages
	SET 
		content=:content
	WHERE 
		id=:id AND from_id=:from_id
	`
	_, err := m.db.NamedExec(query, updateMsg)
	return err
}

// DeleteDirectMessages implements [messages.RepoDB].
func (m *MessagesDB) DeleteDirectMessages(fromID int) error {
	query := `
	DELETE FROM messages 
	WHERE (from_id=?1 AND towards_id IS NOT NULL) OR (towards_id=?1)
	`
	_, err := m.db.Exec(query, fromID)
	return err
}

// DeleteMessage implements [messages.RepoDB].
func (m *MessagesDB) DeleteMessage(messageID int) error {
	query := `
	DELETE FROM messages
	WHERE id=?1
	`
	_, err := m.db.Exec(query, messageID)
	return err
}

const BaseMessageSelector = `
WITH files AS(
	SELECT 
		fm.message_id,
		GROUP_CONCAT(fm.file_url, ', ') as file_urls,
		GROUP_CONCAT(fm.id, ', ') as file_ids,
		GROUP_CONCAT(fm.file_type, ', ') as file_types
	FROM messages_files fm 
	GROUP BY fm.message_id
)
SELECT
	m.id,
	m.from_id,
	m.towards_id,
	m.to_channel,
	m.content,
	m.created_at,
	COALESCE(f.file_urls, '') as file_urls,
	COALESCE(f.file_ids, '') as file_ids,
	COALESCE(f.file_types, '') as file_types,
	u.username as from_username,
	u.name as from_name,
	u.profile_picture_url AS from_profile_picture
FROM messages m
LEFT JOIN users u ON u.id=m.from_id
LEFT JOIN files f ON f.message_id=m.id
`

// GetIndividualMessage implements [messages.RepoDB].
func (m *MessagesDB) GetIndividualMessage(id int) (*messages.Message, error) {
	query := BaseMessageSelector + `
	WHERE m.id=?1
	`
	out := new(messages.Message)
	if err := m.db.Get(out, query, id); err != nil {
		return nil, err
	}
	return out, nil
}

// GetMessagesFromChannel implements [messages.RepoDB].
func (m *MessagesDB) GetMessagesFromChannel(get *messages.GetChannelMessages) ([]messages.Message, error) {
	query := BaseMessageSelector + `
	WHERE m.to_channel=?1
	ORDER BY m.created_at DESC, m.id DESC
	` + fmt.Sprintf(" LIMIT %d OFFSET %d",
		consts.LimitElements,
		(get.Page-1)*consts.LimitElements)
	out := []messages.Message{}
	if err := m.db.Select(&out, query, get.ChannelID); err != nil {
		return nil, err
	}

	return out, nil
}

// GetMessagesFromDirectMessage implements [messages.RepoDB].
func (m *MessagesDB) GetMessagesFromDirectMessage(get *messages.GetDirectMessages) ([]messages.Message, error) {
	query := BaseMessageSelector + `
	WHERE 
		(m.from_id=?1 AND m.towards_id=?2) OR (m.from_id=?2 AND m.towards_id=?1)
	ORDER BY m.created_at DESC, m.id DESC
	` + fmt.Sprintf(" LIMIT %d OFFSET %d",
		consts.LimitElements,
		(get.Page-1)*consts.LimitElements)
	out := []messages.Message{}
	if err := m.db.Select(&out, query, get.FromID, get.TowardsID); err != nil {
		return nil, err
	}
	return out, nil

}

// GetTalkedTo implements [messages.RepoDB].
func (m *MessagesDB) GetTalkedTo(fromID int) ([]messages.WhoTalkedTo, error) {
	const query = `
    WITH ranked AS (
	    SELECT
	        m.created_at,
	        m.content,
	        m.from_id,
	        m.towards_id,
	        m.id,
	        CASE WHEN m.from_id = ?1 THEN m.towards_id ELSE m.from_id END AS other_user_id,
	        ROW_NUMBER() OVER (
	            PARTITION BY CASE WHEN m.from_id = ?1 THEN m.towards_id ELSE m.from_id END
	            ORDER BY m.created_at DESC, m.id DESC
	        ) AS rn
	    FROM messages m
	    WHERE (m.from_id = ?1 OR m.towards_id = ?1)
	      AND m.to_channel IS NULL
	)
	SELECT
	    r.id AS last_message_id,
	    r.created_at AS last_message_at,
	    u.id AS user_id,
	    u.username,
	    u.name,
	    COALESCE(u.profile_picture_url, '') AS profile_picture_url,
	    COALESCE(r.content, '') AS last_message,
	    r.from_id,
	    r.towards_id
	FROM ranked r
	JOIN users u ON u.id = r.other_user_id
	WHERE r.rn = 1
	ORDER BY r.created_at DESC, r.id DESC;
    `
	out := []messages.WhoTalkedTo{}
	if err := m.db.Select(&out, query, fromID); err != nil {
		return nil, fmt.Errorf("GetTalkedTo(%d): %w", fromID, err)
	}
	return out, nil
}
