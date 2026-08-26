package fabric

import (
	"context"
	"sync"

	"github.com/wyw14/cry-154/internal/model"
)

type TensionExecutor interface {
	PrepareCutover(context.Context, string, func() error) error
}

type RunCommitter interface {
	CommitCutover(context.Context, string) (model.RunSnapshot, error)
}

type Coordinator struct {
	mu      sync.Mutex
	state   *State
	ledger  *Ledger
	tension TensionExecutor
	runs    RunCommitter
}

func NewCoordinator(state *State, ledger *Ledger, tension TensionExecutor, runs RunCommitter) *Coordinator {
	return &Coordinator{state: state, ledger: ledger, tension: tension, runs: runs}
}

func (coordinator *Coordinator) Start(snapshot model.RunSnapshot) (model.Interval, error) {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	coordinator.state.SetCurrent(snapshot.RollID, snapshot.Generation, 0)
	return coordinator.ledger.Open(snapshot.RunID, snapshot.Generation, snapshot.RollID, 0, snapshot.Stage)
}

func (coordinator *Coordinator) Advance(snapshot model.RunSnapshot, meter float64) (model.Interval, error) {
	if err := coordinator.state.Advance(meter); err != nil {
		return model.Interval{}, err
	}
	return coordinator.ledger.Advance(snapshot.RunID, meter, snapshot.Stage)
}

// Coordinator serializes fabric transitions across Start, Advance and
// Cutover. The mutex is only a short-lived critical-section guard; no method
// may hold it while waiting on tension (the external controller) or on the
// cutover callback, because the callback re-enters the mutex. Doing so would
// deadlock: the goroutine waiting for the tension result keeps the mutex while
// the callback goroutine blocks trying to acquire it.
func (coordinator *Coordinator) Cutover(ctx context.Context, snapshot model.RunSnapshot, nextRoll string) (model.RunSnapshot, error) {
	coordinator.mu.Lock()
	_, generation, err := coordinator.state.BeginCutover(nextRoll)
	coordinator.mu.Unlock()
	if err != nil {
		return model.RunSnapshot{}, err
	}
	callback := func() error {
		coordinator.mu.Lock()
		defer coordinator.mu.Unlock()
		_, _, err := coordinator.state.CompleteCutover(generation)
		return err
	}
	if err := coordinator.tension.PrepareCutover(ctx, nextRoll, callback); err != nil {
		return model.RunSnapshot{}, err
	}
	updated, err := coordinator.runs.CommitCutover(ctx, nextRoll)
	if err != nil {
		return model.RunSnapshot{}, err
	}
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	if _, err := coordinator.ledger.Close(snapshot.RunID, snapshot.UpdatedAt.Sub(snapshot.StartedAt).Seconds()); err != nil {
		return model.RunSnapshot{}, err
	}
	if _, err := coordinator.ledger.Open(updated.RunID, updated.Generation, updated.RollID, 0, updated.Stage); err != nil {
		return model.RunSnapshot{}, err
	}
	return updated, nil
}
