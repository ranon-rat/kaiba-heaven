package messagesC

import (
	"context"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	"github.com/ranon-rat/kaiba-heaven/src/domain/safe"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

func DirectMessages(conn *websocket.Conn) {
	user, ok := globalsH.GetUserWebsocket(conn)
	if !ok || user == nil {
		_ = conn.Close()
		return
	}

	stream, exists := dmsStream.Get(user.ID)
	if !exists {
		stream = safe.NewStream[messages.DirectMessageEvent]()
		dmsStream.Set(user.ID, stream)
	}
	counter, exists := dmsCounter.Get(user.ID)
	if !exists {
		counter = safe.NewCounter()
		dmsCounter.Set(user.ID, counter)
	}
	counter.Add()
	messagesChan, close := stream.Subscribe()
	ctx, cancel := context.WithCancel(context.TODO())
	defer close()
	go func() {
		<-ctx.Done()
		_ = conn.Close()
		counter.Del()
		if counter.Get() == 0 {
			dmsStream.Delete(user.ID)
			dmsCounter.Delete(user.ID)
		}
	}()

	go SendMessages(ctx, cancel, messagesChan, close, conn)

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			cancel()
			return
		}
	}
}

func ChannelsMessage(conn *websocket.Conn) {
	if _, ok := globalsH.GetUserWebsocket(conn); !ok {
		_ = conn.Close()
		return
	}
	messageChannel, close := channelsStream.Subscribe()
	ctx, cancel := context.WithCancel(context.TODO())
	defer close()
	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()
	go SendMessages(ctx, cancel, messageChannel, close, conn)
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			cancel()
			return
		}
	}
}

func SendMessages[T any](ctx context.Context, cancel context.CancelFunc, messageChan <-chan T, close func(), conn *websocket.Conn) {
	for {
		select {
		case message, ok := <-messageChan:
			if !ok {
				cancel()
				return
			}
			if err := conn.WriteJSON(message); err != nil {
				cancel()
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

// PublishMessageChange updates connected viewers without creating notifications.
func PublishMessageChange(message *messages.Message) {
	if message.ToChannel != nil {
		channelsStream.Publish(*message)
		return
	}
	if message.TowardsID == nil {
		return
	}
	for _, userID := range []int{message.FromID, *message.TowardsID} {
		if stream, exists := dmsStream.Get(userID); exists {
			stream.Publish(messages.DirectMessageEvent{NewMessage: *message})
		}
	}
}

func PublishChannelDeleted(id int) {
	channelsStream.Publish(messages.Message{Event: "channel-deleted", UpdateMessage: messages.UpdateMessage{NewMessage: messages.NewMessage{ToChannel: &id}}})
}
