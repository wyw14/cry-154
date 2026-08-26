package stenter

import (
	"context"
	"errors"

	"github.com/wyw14/cry-154/internal/journal"
	"github.com/wyw14/cry-154/internal/model"
)

type Coordinator struct {
	state   *State
	runner  *Runner
	journal *journal.Store
}

func NewCoordinator(state *State, runner *Runner, store *journal.Store) *Coordinator {
	return &Coordinator{state: state, runner: runner, journal: store}
}

func (coordinator *Coordinator) Preview(disabled int) (model.Recipe, error) {
	preview := coordinator.state.Approved()
	if disabled <= 0 {
		return preview, nil
	}
	index := -1
	for candidate, zone := range preview.Zones {
		if zone.Number == disabled {
			index = candidate
			break
		}
	}
	if index < 0 {
		return model.Recipe{}, errors.New("zone not found")
	}
	preview.Zones = append(preview.Zones[:index], preview.Zones[index+1:]...)
	return preview, nil
}

func (coordinator *Coordinator) Approve(recipe model.Recipe) error {
	if err := model.ValidateRecipe(recipe); err != nil {
		return err
	}
	coordinator.state.Approve(recipe)
	return nil
}

func (coordinator *Coordinator) Execute(ctx context.Context, runID model.ID) error {
	recipe := coordinator.state.Approved()
	if err := coordinator.runner.Execute(ctx, recipe); err != nil {
		return err
	}
	if coordinator.journal != nil {
		_, err := coordinator.journal.Append(runID, "stenter.completed", coordinator.runner.Status())
		return err
	}
	return nil
}

func (coordinator *Coordinator) Approved() model.Recipe {
	return coordinator.state.Approved()
}

func (coordinator *Coordinator) Status() map[string]interface{} {
	result := coordinator.runner.Status()
	result["recipe"] = coordinator.state.Approved()
	return result
}
