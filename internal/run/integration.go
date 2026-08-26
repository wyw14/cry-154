package run

import (
	"context"
	"sync"

	"github.com/wyw14/cry-154/internal/model"
)

type Integration struct {
	coordinator *Coordinator
	mu          sync.Mutex
	cancel      context.CancelFunc
}

func NewIntegration(coordinator *Coordinator) *Integration {
	return &Integration{coordinator: coordinator}
}

func (integration *Integration) Bind(parent context.Context) context.Context {
	integration.mu.Lock()
	if integration.cancel != nil {
		integration.cancel()
	}
	ctx, cancel := context.WithCancel(parent)
	integration.cancel = cancel
	integration.mu.Unlock()
	return ctx
}

func (integration *Integration) Stop() {
	integration.mu.Lock()
	if integration.cancel != nil {
		integration.cancel()
		integration.cancel = nil
	}
	integration.mu.Unlock()
}

func (integration *Integration) StartRun(ctx context.Context, rollID, recipeID string) (model.RunSnapshot, error) {
	runCtx := integration.Bind(ctx)
	return integration.coordinator.Start(runCtx, rollID, recipeID)
}

func (integration *Integration) Advance(ctx context.Context, stage model.Stage) (model.RunSnapshot, error) {
	return integration.coordinator.Advance(ctx, stage)
}

func (integration *Integration) Snapshot() model.RunSnapshot {
	return integration.coordinator.Snapshot()
}

func (integration *Integration) CommitCutover(ctx context.Context, rollID string) (model.RunSnapshot, error) {
	current := integration.coordinator.Snapshot()
	if current.Stage != model.StageCutover {
		if _, err := integration.coordinator.Advance(ctx, model.StageCutover); err != nil {
			return model.RunSnapshot{}, err
		}
	}
	return integration.coordinator.PublishComposite(ctx, rollID, model.StageCutover)
}
