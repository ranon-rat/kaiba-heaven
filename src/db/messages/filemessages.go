package messagesDB

import "github.com/ranon-rat/kaiba-heaven/src/domain/messages"

// DeleteMessageFile implements [messages.RepoDB].
func (m *MessagesDB) DeleteMessageFile(byID int, id int) error {
	panic("unimplemented")
}

// NewMessageFiles implements [messages.RepoDB].
func (m *MessagesDB) NewMessageFiles([]messages.NewMessageFile) error {
	panic("unimplemented")
}
