package run

import (
	"context"
	"sync"

	"github.com/wyw14/cry-154/internal/journal"
	"github.com/wyw14/cry-154/internal/model"
)

type Coordinator struct {
	state   *State
	journal *journal.Store
	mu      sync.Mutex
	cache   map[uint64]model.RunSnapshot
}

func NewCoordinator(state *State, store *journal.Store) *Coordinator {
	return &Coordinator{state: state, journal: store, cache: make(map[uint64]model.RunSnapshot)}
}

func (coordinator *Coordinator) Start(ctx context.Context, rollID, recipeID string) (model.RunSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return model.RunSnapshot{}, err
	}
	snapshot, err := coordinator.state.Start(rollID, recipeID)
	if err != nil {
		return model.RunSnapshot{}, err
	}
	if coordinator.journal != nil {
		if _, err := coordinator.journal.Append(snapshot.RunID, "run.started", snapshot); err != nil {
			return model.RunSnapshot{}, err
		}
	}
	coordinator.remember(snapshot)
	return snapshot, nil
}

func (coordinator *Coordinator) Advance(ctx context.Context, stage model.Stage) (model.RunSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return model.RunSnapshot{}, err
	}
	snapshot, err := coordinator.state.Transition(stage)
	if err != nil {
		return model.RunSnapshot{}, err
	}
	if coordinator.journal != nil {
		if _, err := coordinator.journal.Append(snapshot.RunID, "run.transitioned", snapshot); err != nil {
			return model.RunSnapshot{}, err
		}
	}
	coordinator.remember(snapshot)
	return snapshot, nil
}

func (coordinator *Coordinator) PublishComposite(ctx context.Context, rollID string, stage model.Stage) (model.RunSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return model.RunSnapshot{}, err
	}
	current := coordinator.state.Snapshot()
	if current.Stopped {
		return model.RunSnapshot{}, model.ErrStopped
	}
	if current.Stage != stage {
		if !model.CanTransition(current.Stage, stage) {
			return model.RunSnapshot{}, model.ErrInvalidStage
		}
		updated, err := coordinator.state.Transition(stage)
		if err != nil {
			return model.RunSnapshot{}, err
		}
		current = updated
	}
	if rollID != "" && rollID != current.RollID {
		updated, err := coordinator.state.CommitCutover(current.Generation, rollID)
		if err != nil {
			return model.RunSnapshot{}, err
		}
		current = updated
	}
	coordinator.remember(current)
	return current, nil
}

func (coordinator *Coordinator) Snapshot() model.RunSnapshot {
	return coordinator.state.Snapshot()
}

func (coordinator *Coordinator) remember(snapshot model.RunSnapshot) {
	coordinator.mu.Lock()
	coordinator.cache[snapshot.Version] = snapshot
	for version := range coordinator.cache {
		if version+64 < snapshot.Version {
			delete(coordinator.cache, version)
		}
	}
	coordinator.mu.Unlock()
}
