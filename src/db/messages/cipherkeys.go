package messagesDB

import (
	"errors"

	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
)

// NewCipherKey implements [messages.RepoDB].
func (m *MessagesDB) NewCipherKey(cipherkey *messages.NewCipherKey) (int, error) {
	// a new cipher key must be generated when you are trying to talk with someone
	query := `
	INSERT INTO dm_cipher_keys(
		from_id,
		towards_id,
		cipher_key,
		encrypted_shared_secret
	)
	VALUES(
		:from_id,
		:towards_id,
		:cipher_key,
		:encrypted_shared_secret
	)
	RETURNING ID
	`
	row, err := m.db.NamedQuery(query, cipherkey)
	if err != nil {
		return 0, err
	}
	if !row.Next() {
		return 0, errors.New("wtf?")
	}
	var id int
	if err := row.Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

// GetAllCipherKeysByID implements [messages.RepoDB].
func (m *MessagesDB) GetAllCipherKeysByID(fromID int) ([]messages.CipherKey, error) {
	query := `SELECT * FROM dm_cipher_keys where from_id=?1 OR towards_id=?1`
	out := []messages.CipherKey{}
	if err := m.db.Select(&out, query, fromID); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateVariousCipherKeys implements [messages.RepoDB].
func (m *MessagesDB) UpdateVariousCipherKeys(fromID int, cipherkeys []messages.UpdateCipherKey) error {
	query := `
	UPDATE dm_cipher_keys
	SET 
		encrypted_shared_secret=:encrypted_shared_secret
	WHERE
		from_id=:from_id AND id=:id
	`
	tx, err := m.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, cipherkey := range cipherkeys {
		cipherkey.FromID = fromID
		_, err := tx.NamedExec(query, cipherkey)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
