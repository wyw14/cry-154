package utility

import (
	"context"
	"errors"
	"sync"

	"github.com/wyw14/cry-154/internal/journal"
	"github.com/wyw14/cry-154/internal/model"
)

type Coordinator struct {
	state   *State
	manager *Manager
	journal *journal.Store
	mu      sync.Mutex
	last    error
}

func NewCoordinator(state *State, manager *Manager, store *journal.Store) *Coordinator {
	return &Coordinator{state: state, manager: manager, journal: store}
}

func (coordinator *Coordinator) Evaluate(ctx context.Context, runID model.ID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	err := coordinator.manager.Check()
	coordinator.mu.Lock()
	coordinator.last = err
	coordinator.mu.Unlock()
	if err != nil && coordinator.journal != nil {
		coordinator.journal.Append(runID, "utility.failed", map[string]string{"error": err.Error()})
	}
	return err
}

func (coordinator *Coordinator) Update(steam bool, water, air float64) Snapshot {
	return coordinator.state.Update(steam, water, air)
}

func (coordinator *Coordinator) Snapshot() Snapshot {
	return coordinator.state.Snapshot()
}

func (coordinator *Coordinator) LastFailure() error {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	return coordinator.last
}

func (coordinator *Coordinator) Actions(err error) []string {
	actions := make([]string, 0, 3)
	if errors.Is(err, ErrSteamUnavailable) {
		actions = append(actions, "slow_stenter")
	}
	if errors.Is(err, ErrWaterPressureLow) {
		actions = append(actions, "protect_wash")
	}
	if errors.Is(err, ErrAirPressureLow) {
		actions = append(actions, "hold_pneumatics")
	}
	return actions
}
