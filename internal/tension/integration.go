package tension

import (
	"context"
	"sync"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

type Integration struct {
	controller *Controller
	mu         sync.Mutex
	sequence   uint64
	subs       map[uint64]chan model.TensionSample
}

func NewIntegration(controller *Controller) *Integration {
	return &Integration{controller: controller, subs: make(map[uint64]chan model.TensionSample)}
}

func (integration *Integration) Observe(ctx context.Context, sample model.TensionSample) error {
	if sample.CapturedAt.IsZero() {
		sample.CapturedAt = time.Now().UTC()
	}
	if err := integration.controller.Stabilize(ctx, sample); err != nil {
		return err
	}
	integration.mu.Lock()
	for _, channel := range integration.subs {
		select {
		case channel <- sample:
		default:
		}
	}
	integration.mu.Unlock()
	return nil
}

func (integration *Integration) Subscribe() (<-chan model.TensionSample, func()) {
	integration.mu.Lock()
	integration.sequence++
	id := integration.sequence
	channel := make(chan model.TensionSample, 16)
	integration.subs[id] = channel
	integration.mu.Unlock()
	return channel, func() {
		integration.mu.Lock()
		if current, ok := integration.subs[id]; ok {
			delete(integration.subs, id)
			close(current)
		}
		integration.mu.Unlock()
	}
}

func (integration *Integration) PrepareCutover(ctx context.Context, nextRoll string, callback func() error) error {
	return integration.controller.PrepareCutover(ctx, nextRoll, callback)
}

func (integration *Integration) Snapshot() (float64, float64, string, bool, time.Time) {
	return integration.controller.state.Snapshot()
}
