package messagesDB

import "github.com/ranon-rat/kaiba-heaven/src/domain/messages"

// DeleteMessageFile implements [messages.RepoDB].
func (m *MessagesDB) DeleteMessageFile(byID int, id int) error {
	query := `
	DELETE FROM message_files mf
	JOIN messages m ON  m.id=mf.message_id
	WHERE m.from_id=? AND mf.id=?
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
	`
	tx, err := m.db.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	for _, file := range files {
		_, err := tx.NamedExec(query, file)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	out := []int{}
	if err := m.db.Select(&out, `
	SELECT id FROM messages_files WHERE id=?
	`, messageID); err != nil {
		return nil, err
	}
	return out, nil
}
