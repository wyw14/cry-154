package dryer

import (
	"context"
	"errors"

	"github.com/wyw14/cry-154/internal/journal"
	"github.com/wyw14/cry-154/internal/model"
)

type Coordinator struct {
	controller *Controller
	state      *State
	journal    *journal.Store
}

func NewCoordinator(controller *Controller, state *State, store *journal.Store) *Coordinator {
	return &Coordinator{controller: controller, state: state, journal: store}
}

func (coordinator *Coordinator) Run(ctx context.Context, runID model.ID, cycles int, startMoisture float64) error {
	moisture := startMoisture
	for index := 0; index < cycles; index++ {
		if err := coordinator.runCycle(ctx, runID, moisture); err != nil {
			return err
		}
		moisture *= 0.82
	}
	if coordinator.journal != nil {
		if _, err := coordinator.journal.Append(runID, "dryer.completed", coordinator.Status()); err != nil {
			return err
		}
	}
	if !coordinator.Stable() {
		return errors.New("dryer did not reach stable moisture")
	}
	return nil
}

func (coordinator *Coordinator) runCycle(ctx context.Context, runID model.ID, moisture float64) error {
	drain, err := coordinator.controller.factory.Open(ctx)
	if err != nil {
		return err
	}
	// Release the condensate connection as soon as this cycle ends. Deferring
	// from the outer Run loop would keep every cycle's drain open until the
	// whole drying stage finishes, exhausting the condensate connection pool
	// over a long production run. Close it here, within the iteration.
	coordinator.state.OpenDrain()
	closed := false
	closeDrain := func() {
		if closed {
			return
		}
		closed = true
		coordinator.state.CloseDrain()
		_ = drain.Close()
	}
	defer closeDrain()
	if err := ctx.Err(); err != nil {
		if coordinator.journal != nil {
			coordinator.journal.Append(runID, "dryer.failed", map[string]string{"error": err.Error()})
		}
		return err
	}
	coordinator.state.CompleteCycle(moisture)
	return nil
}

func (coordinator *Coordinator) Status() map[string]interface{} {
	cycles, active, peak, moisture, target, updated := coordinator.state.Snapshot()
	return map[string]interface{}{
		"cycles":        cycles,
		"active_drains": active,
		"peak_drains":   peak,
		"moisture":      moisture,
		"target":        target,
		"updated_at":    updated,
	}
}

func (coordinator *Coordinator) Stable() bool {
	_, active, _, moisture, target, _ := coordinator.state.Snapshot()
	return active == 0 && moisture <= target
}
