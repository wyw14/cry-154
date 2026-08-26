package wash

import (
	"context"
	"errors"

	"github.com/wyw14/cry-154/internal/journal"
	"github.com/wyw14/cry-154/internal/model"
)

type Coordinator struct {
	state   *State
	journal *journal.Store
}

func NewCoordinator(state *State, store *journal.Store) *Coordinator {
	return &Coordinator{state: state, journal: store}
}

func (coordinator *Coordinator) Execute(ctx context.Context, runID model.ID, cycles int) error {
	step := BuildStep(coordinator.state, cycles)
	if step == nil {
		if coordinator.journal != nil {
			_, err := coordinator.journal.Append(runID, "wash.skipped", map[string]int{"cycles": 0})
			return err
		}
		return nil
	}
	if step.Cycles() <= 0 {
		return errors.New("wash step has no cycles")
	}
	if err := step.Execute(ctx); err != nil {
		if coordinator.journal != nil {
			coordinator.journal.Append(runID, "wash.failed", map[string]string{"error": err.Error()})
		}
		return err
	}
	if coordinator.journal != nil {
		_, err := coordinator.journal.Append(runID, "wash.completed", map[string]int{"cycles": step.Cycles()})
		return err
	}
	return nil
}

func (coordinator *Coordinator) Status() map[string]interface{} {
	requested, completed, running, updated := coordinator.state.Snapshot()
	return map[string]interface{}{
		"requested":  requested,
		"completed":  completed,
		"running":    running,
		"updated_at": updated,
	}
}

func (coordinator *Coordinator) CanAdvance() bool {
	requested, completed, running, _ := coordinator.state.Snapshot()
	return !running && completed >= requested
}
