package fabric

import (
	"context"
	"sync"

	"github.com/wyw14/cry-154/internal/model"
)

type Integration struct {
	coordinator *Coordinator
	snapshotter *Snapshotter
	mu          sync.Mutex
	last        model.RunSnapshot
}

func NewIntegration(coordinator *Coordinator, snapshotter *Snapshotter) *Integration {
	return &Integration{coordinator: coordinator, snapshotter: snapshotter}
}

func (integration *Integration) Attach(snapshot model.RunSnapshot) error {
	if _, err := integration.coordinator.Start(snapshot); err != nil {
		return err
	}
	integration.mu.Lock()
	integration.last = snapshot
	integration.mu.Unlock()
	return nil
}

func (integration *Integration) Measure(snapshot model.RunSnapshot, meter float64) error {
	if _, err := integration.coordinator.Advance(snapshot, meter); err != nil {
		return err
	}
	integration.mu.Lock()
	integration.last = snapshot
	integration.mu.Unlock()
	return nil
}

func (integration *Integration) Cutover(ctx context.Context, nextRoll string) (model.RunSnapshot, error) {
	integration.mu.Lock()
	current := integration.last
	integration.mu.Unlock()
	updated, err := integration.coordinator.Cutover(ctx, current, nextRoll)
	if err != nil {
		return model.RunSnapshot{}, err
	}
	integration.mu.Lock()
	integration.last = updated
	integration.mu.Unlock()
	return updated, nil
}

func (integration *Integration) Freeze() Snapshot {
	integration.mu.Lock()
	current := integration.last
	integration.mu.Unlock()
	return integration.snapshotter.Freeze(current.RunID, current.Generation)
}
