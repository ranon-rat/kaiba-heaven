package messagesDB

import "github.com/ranon-rat/kaiba-heaven/src/domain/messages"

// NewCipherKey implements [messages.RepoDB].
func (m *MessagesDB) NewCipherKey(*messages.CipherKey) error {
	panic("unimplemented")
}

// GetAllCipherKeysByID implements [messages.RepoDB].
func (m *MessagesDB) GetAllCipherKeysByID(fromID int) ([]messages.CipherKey, error) {
	panic("unimplemented")
}

// UpdateVariousCipherKeys implements [messages.RepoDB].
func (m *MessagesDB) UpdateVariousCipherKeys([]messages.CipherKey) error {
	panic("unimplemented")
}
