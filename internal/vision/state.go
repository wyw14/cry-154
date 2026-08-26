package vision

import (
	"context"
	"sync"
	"time"
)

type Client struct {
	mu       sync.RWMutex
	lifetime context.Context
	cancel   context.CancelFunc
	received uint64
	updated  time.Time
}

func NewClient(parent context.Context) *Client {
	ctx, cancel := context.WithCancel(parent)
	return &Client{lifetime: ctx, cancel: cancel, updated: time.Now().UTC()}
}

func (client *Client) Query(ctx context.Context, delay time.Duration) error {
	client.mu.Lock()
	client.lifetime = ctx
	client.mu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-client.Lifetime().Done():
		return client.Lifetime().Err()
	case <-time.After(delay):
		return nil
	}
}

func (client *Client) Receive() bool {
	select {
	case <-client.Lifetime().Done():
		return false
	default:
	}
	client.mu.Lock()
	client.received++
	client.updated = time.Now().UTC()
	client.mu.Unlock()
	return true
}

func (client *Client) Lifetime() context.Context {
	client.mu.RLock()
	defer client.mu.RUnlock()
	return client.lifetime
}

func (client *Client) Close() {
	client.mu.Lock()
	client.cancel()
	client.updated = time.Now().UTC()
	client.mu.Unlock()
}

func (client *Client) Status() (bool, uint64, time.Time) {
	client.mu.RLock()
	defer client.mu.RUnlock()
	active := client.lifetime.Err() == nil
	return active, client.received, client.updated
}
