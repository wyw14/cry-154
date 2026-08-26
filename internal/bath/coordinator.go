package bath

import (
	"context"

	"github.com/wyw14/cry-154/internal/dye"
	"github.com/wyw14/cry-154/internal/journal"
	"github.com/wyw14/cry-154/internal/model"
)

type Coordinator struct {
	controller *Controller
	journal    *journal.Store
}

func NewCoordinator(controller *Controller, store *journal.Store) *Coordinator {
	return &Coordinator{controller: controller, journal: store}
}

func (coordinator *Coordinator) LoadRecipe(ctx context.Context, runID model.ID, recipe model.Recipe) error {
	stream := dye.StreamRecipe(recipe)
	materials, err := coordinator.controller.Load(ctx, stream)
	if err != nil {
		if coordinator.journal != nil {
			coordinator.journal.Append(runID, "bath.load_failed", map[string]string{"error": err.Error()})
		}
		return err
	}
	if coordinator.journal != nil {
		if _, err := coordinator.journal.Append(runID, "bath.loaded", materials); err != nil {
			return err
		}
	}
	return nil
}

func (coordinator *Coordinator) Start(ctx context.Context, runID model.ID, flow, temperature float64) error {
	if err := coordinator.controller.Circulate(ctx, flow, temperature); err != nil {
		return err
	}
	if coordinator.journal != nil {
		_, err := coordinator.journal.Append(runID, "bath.circulating", map[string]float64{"flow": flow, "temperature": temperature})
		return err
	}
	return nil
}

func (coordinator *Coordinator) Stop(runID model.ID) error {
	coordinator.controller.Stop()
	if coordinator.journal != nil {
		_, err := coordinator.journal.Append(runID, "bath.stopped", map[string]bool{"stopped": true})
		return err
	}
	return nil
}

func (coordinator *Coordinator) Snapshot() map[string]interface{} {
	materials, circulating, flow, temperature := coordinator.controller.State()
	return map[string]interface{}{
		"materials":   materials,
		"circulating": circulating,
		"flow":        flow,
		"temperature": temperature,
	}
}
