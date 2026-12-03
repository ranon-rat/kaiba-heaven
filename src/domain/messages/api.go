package messages

type GetDirectMessages struct {
	FromID    int `query:"from_id"`
	TowardsID int `query:"towards_id"`
	Page      int `query:"page"`
}
type GetChannelMessages struct {
	ChannelID int `query:"channel_id"`
	Page      int `query:"page"`
}
