package messagesDB

import (
	"errors"

	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
)

var errNoReturnedID = errors.New("message file insert did not return an id")

// GetMessageFile implements [messages.RepoDB].
func (m *MessagesDB) GetMessageFile(byID int, id int) (*messages.MessageFile, error) {
	query := `
	SELECT
		mf.id AS id,
		mf.message_id AS message_id,
		mf.file_type AS file_type,
		mf.file_url AS file_url
	FROM messages_files mf
	JOIN messages m ON m.id=mf.message_id
	WHERE mf.id=?2 AND m.from_id=?1
	`
	out := new(messages.MessageFile)
	if err := m.db.Get(out, query, byID, id); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteMessageFile implements [messages.RepoDB].
func (m *MessagesDB) DeleteMessageFile(byID int, id int) error {
	query := `
	DELETE FROM messages_files
	WHERE id=?2 AND message_id IN (
		SELECT id FROM messages WHERE from_id=?1
	)
	`
	// this kind of by id will ensure that there is not a fucking admin
	// trying to delete everyones messages xD
	// through automated attacks
	_, err := m.db.Exec(query, byID, id)
	return err
}

// NewMessageFiles implements [messages.RepoDB].
func (m *MessagesDB) NewMessageFiles(messageID int, files []messages.NewMessageFile) ([]int, error) {
	query := `
	INSERT INTO messages_files(
		file_url,
		file_type,
		message_id
	)
	VALUES (
		:file_url,
		:file_type,
		:message_id
	)
	RETURNING id
	`
	tx, err := m.db.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	ids := make([]int, 0, len(files))
	for _, file := range files {
		file.MessageID = messageID
		row, err := tx.NamedQuery(query, file)
		if err != nil {
			return nil, err
		}
		var id int
		if !row.Next() {
			row.Close()
			return nil, errNoReturnedID
		}
		if err := row.Scan(&id); err != nil {
			row.Close()
			return nil, err
		}
		row.Close()
		ids = append(ids, id)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return ids, nil
}
