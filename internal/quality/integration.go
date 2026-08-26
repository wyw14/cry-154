package quality

import (
	"context"
	"sync"

	"github.com/wyw14/cry-154/internal/model"
)

type Integration struct {
	coordinator *Coordinator
	mu          sync.Mutex
	updates     map[uint64]chan model.QualitySegment
	next        uint64
}

func NewIntegration(coordinator *Coordinator) *Integration {
	return &Integration{coordinator: coordinator, updates: make(map[uint64]chan model.QualitySegment)}
}

func (integration *Integration) Process(ctx context.Context, frame model.VisionFrame) (model.QualitySegment, error) {
	segment, err := integration.coordinator.Process(ctx, frame)
	if err != nil {
		return model.QualitySegment{}, err
	}
	integration.mu.Lock()
	for _, channel := range integration.updates {
		select {
		case channel <- segment:
		default:
		}
	}
	integration.mu.Unlock()
	return segment, nil
}

func (integration *Integration) Subscribe() (<-chan model.QualitySegment, func()) {
	integration.mu.Lock()
	integration.next++
	id := integration.next
	channel := make(chan model.QualitySegment, 16)
	integration.updates[id] = channel
	integration.mu.Unlock()
	return channel, func() {
		integration.mu.Lock()
		if current, ok := integration.updates[id]; ok {
			delete(integration.updates, id)
			close(current)
		}
		integration.mu.Unlock()
	}
}

func (integration *Integration) Segments(runID model.ID) []model.QualitySegment {
	return integration.coordinator.Segments(runID)
}

func (integration *Integration) Stats() map[string]interface{} {
	return integration.coordinator.Stats()
}
