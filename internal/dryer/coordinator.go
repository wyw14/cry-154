package dryer

import (
	"context"
	"errors"
	"time"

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
		drain, err := coordinator.controller.factory.Open(ctx)
		if err != nil {
			return err
		}
		coordinator.state.OpenDrain()
		defer func() {
			drain.Close()
			coordinator.state.CloseDrain()
		}()
		if err := ctx.Err(); err != nil {
			if coordinator.journal != nil {
				coordinator.journal.Append(runID, "dryer.failed", map[string]string{"error": err.Error()})
			}
			return err
		}
		coordinator.state.CompleteCycle(moisture)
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

func (coordinator *Coordinator) runCycle(ctx context.Context, moisture float64) error {
	cycleCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	return coordinator.controller.Cycle(cycleCtx, moisture)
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
