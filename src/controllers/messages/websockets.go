package messagesC

import (
	"context"
	"fmt"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	"github.com/ranon-rat/kaiba-heaven/src/domain/safe"
	globalsH "github.com/ranon-rat/kaiba-heaven/src/helpers/globals"
)

func DirectMessages(conn *websocket.Conn) {
	user, _ := globalsH.GetUserWebsocket(conn)

	stream, exists := dmsStream.Get(user.ID)
	if !exists {
		stream = safe.NewStream[messages.DirectMessageEvent]()
		dmsStream.Set(user.ID, stream)
		dmsCounter.Set(user.ID, safe.NewCounter())
	}
	counter, _ := dmsCounter.Get(user.ID)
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
	user, _ := globalsH.GetUserWebsocket(conn)
	fmt.Println(user)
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
