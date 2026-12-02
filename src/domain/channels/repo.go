package channels

type RepoDB interface {
	NewChannel(*NewChannel) (int, error)
	UpdateChannel(*UpdateChannel) error
	GetChannelByID(id int) (*Channel, error)
	GetAllChannels() ([]BasicChannelInfo, error)
}
