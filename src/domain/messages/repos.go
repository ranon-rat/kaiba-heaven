package messages

type RepoDB interface {
	NewMessage(newMsg *NewMessage) (int, error)
	Updatemessage(updateMsg *UpdateMessage) error
	DeleteMessage(messageID int) error

	// we can delete all the messages from direct message
	// thats mainly because there might be the case in which they have to update their password
	// and that might cause it to delete everything
	// maybe i should just try to use it in a different way
	// but for now thats what we are going to be using
	DeleteDirectMessages(fromID int) error
	//
	GetIndividualMessage(id int) (*Message, error)
	GetMessagesFromChannel(*GetChannelMessages) ([]Message, error)
	//
	GetMessagesFromDirectMessage(*GetDirectMessages) ([]Message, error)
	// after we have that done lets add new stuff
	NewMessageFiles([]NewMessageFile) error
	DeleteMessageFile(byID int, id int) error
	// now the cipherKey stuff
	// maybe the new cipher key should update this?
	// that might be ideal specially if i am keeping the password
	// this should be updating the cipher key
	NewCipherKey(*NewCipherKey) error
	GetAllCipherKeysByID(fromID int) ([]CipherKey, error)
	UpdateVariousCipherKeys(fromID int, cipherkeys []CipherKey) error
}
