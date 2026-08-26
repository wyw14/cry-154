package dye

import (
	"context"

	"github.com/wyw14/cry-154/internal/journal"
	"github.com/wyw14/cry-154/internal/model"
)

type Coordinator struct {
	state      *State
	dispatcher *Dispatcher
	journal    *journal.Store
}

func NewCoordinator(state *State, dispatcher *Dispatcher, store *journal.Store) *Coordinator {
	return &Coordinator{state: state, dispatcher: dispatcher, journal: store}
}

func (coordinator *Coordinator) Execute(ctx context.Context, runID model.ID, recipe model.Recipe) (DispatchResult, error) {
	normalized, err := NormalizeRecipe(recipe)
	if err != nil {
		return DispatchResult{}, err
	}
	coordinator.state.Begin(normalized)
	result, err := coordinator.dispatcher.Execute(ctx, normalized)
	if err != nil {
		coordinator.state.Fail(err)
		if coordinator.journal != nil {
			coordinator.journal.Append(runID, "dye.failed", result)
		}
		return result, err
	}
	coordinator.state.Complete()
	if coordinator.journal != nil {
		if _, err := coordinator.journal.Append(runID, "dye.completed", result); err != nil {
			return DispatchResult{}, err
		}
	}
	return result, nil
}

func (coordinator *Coordinator) Recipe() model.Recipe {
	recipe, _, _, _, _ := coordinator.state.Snapshot()
	return recipe
}

func (coordinator *Coordinator) Status() map[string]interface{} {
	recipe, loaded, loading, failure, updated := coordinator.state.Snapshot()
	return map[string]interface{}{
		"recipe_id":  recipe.ID,
		"revision":   recipe.Revision,
		"loaded":     loaded,
		"loading":    loading,
		"failure":    failure,
		"updated_at": updated,
	}
}
