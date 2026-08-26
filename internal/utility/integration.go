package utility

import (
	"context"
	"sync"

	"github.com/wyw14/cry-154/internal/model"
)

type Integration struct {
	coordinator *Coordinator
	mu          sync.Mutex
	actions     []string
}

func NewIntegration(coordinator *Coordinator) *Integration {
	return &Integration{coordinator: coordinator, actions: make([]string, 0)}
}

func (integration *Integration) Guard(ctx context.Context, runID model.ID) error {
	err := integration.coordinator.Evaluate(ctx, runID)
	integration.mu.Lock()
	integration.actions = integration.coordinator.Actions(err)
	integration.mu.Unlock()
	return err
}

func (integration *Integration) Actions() []string {
	integration.mu.Lock()
	defer integration.mu.Unlock()
	return append([]string(nil), integration.actions...)
}

func (integration *Integration) ActionsFor(err error) []string {
	return integration.coordinator.Actions(err)
}

func (integration *Integration) Snapshot() Snapshot {
	return integration.coordinator.Snapshot()
}

func (integration *Integration) SetConditions(steam bool, water, air float64) Snapshot {
	return integration.coordinator.Update(steam, water, air)
}
