package vision

import (
	"context"
	"sync"

	"github.com/wyw14/cry-154/internal/model"
)

type Receiver struct {
	client *Client
	mu     sync.Mutex
	subs   map[uint64]chan model.VisionFrame
	next   uint64
}

func NewReceiver(client *Client) *Receiver {
	return &Receiver{client: client, subs: make(map[uint64]chan model.VisionFrame)}
}

func (receiver *Receiver) Accept(ctx context.Context, frame model.VisionFrame) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !receiver.client.Receive() {
		return context.Canceled
	}
	frame = model.CloneFrame(frame)
	receiver.mu.Lock()
	for _, channel := range receiver.subs {
		select {
		case channel <- frame:
		default:
		}
	}
	receiver.mu.Unlock()
	return nil
}

func (receiver *Receiver) Subscribe() (<-chan model.VisionFrame, func()) {
	receiver.mu.Lock()
	receiver.next++
	id := receiver.next
	channel := make(chan model.VisionFrame, 16)
	receiver.subs[id] = channel
	receiver.mu.Unlock()
	return channel, func() {
		receiver.mu.Lock()
		if current, ok := receiver.subs[id]; ok {
			delete(receiver.subs, id)
			close(current)
		}
		receiver.mu.Unlock()
	}
}
