package messagesDB

import "github.com/ranon-rat/kaiba-heaven/src/domain/messages"

// NewMessage implements [messages.RepoDB].
func (m *MessagesDB) NewMessage(newMsg *messages.NewMessage) (int, error) {
	panic("unimplemented")
}

// DeleteDirectMessages implements [messages.RepoDB].
func (m *MessagesDB) DeleteDirectMessages(fromID int) error {
	panic("unimplemented")
}

// DeleteMessage implements [messages.RepoDB].
func (m *MessagesDB) DeleteMessage(messageID int) error {
	panic("unimplemented")
}

// GetIndividualMessage implements [messages.RepoDB].
func (m *MessagesDB) GetIndividualMessage(id int) (*messages.Message, error) {
	panic("unimplemented")
}

// GetMessagesFromChannel implements [messages.RepoDB].
func (m *MessagesDB) GetMessagesFromChannel(*messages.GetChannelMessages) ([]messages.Message, error) {
	panic("unimplemented")
}

// Updatemessage implements [messages.RepoDB].
func (m *MessagesDB) Updatemessage(updateMsg *messages.UpdateMessage) error {
	panic("unimplemented")
}

// GetMessagesFromDirectMessage implements [messages.RepoDB].
func (m *MessagesDB) GetMessagesFromDirectMessage(*messages.GetDirectMessages) ([]messages.Message, error) {
	panic("unimplemented")
}
