package eventbus

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
)

type InMemory struct {
	gochan *gochannel.GoChannel
}

func NewInMemory(gochan *gochannel.GoChannel) *InMemory {
	return &InMemory{gochan: gochan}
}

func (im *InMemory) Publish(ctx context.Context, topic string, id string, payload any) error {
	marshalledPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal the payload: %w", err)
	}

	watermillMsg := message.NewMessage(id, marshalledPayload)
	watermillMsg.SetContext(ctx)

	return im.gochan.Publish(topic, watermillMsg)
}

func (im *InMemory) Subscribe(ctx context.Context, topic string, handler func(ctx context.Context, id string, payload []byte) error) error {
	msgChan, err := im.gochan.Subscribe(ctx, topic)
	if err != nil {
		return fmt.Errorf("failed to subscribe to topic %s: %w", topic, err)
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				// Keluar dari loop jika context di-cancel (graceful shutdown)
				return

			case msg, ok := <-msgChan:
				if !ok {
					return
				}

				err := handler(msg.Context(), msg.UUID, msg.Payload)
				if err != nil {
					// Log error (disarankan menggunakan logger standar enterprise)
					// Pesan gagal diproses, minta broker mengirim ulang (retry)
					msg.Nack()
					continue
				}

				msg.Ack()
			}
		}
	}()

	return nil
}

func (im *InMemory) Close() error {
	return im.gochan.Close()
}
