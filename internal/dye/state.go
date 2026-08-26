package dye

import (
	"sync"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

type State struct {
	mu      sync.RWMutex
	recipe  model.Recipe
	loaded  bool
	loading bool
	failure string
	updated time.Time
}

func NewState() *State {
	return &State{updated: time.Now().UTC()}
}

func (state *State) Begin(recipe model.Recipe) {
	state.mu.Lock()
	state.recipe = model.CloneRecipe(recipe)
	state.loading = true
	state.loaded = false
	state.failure = ""
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Complete() {
	state.mu.Lock()
	state.loading = false
	state.loaded = true
	state.failure = ""
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Fail(err error) {
	state.mu.Lock()
	state.loading = false
	state.loaded = false
	if err != nil {
		state.failure = err.Error()
	}
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Snapshot() (model.Recipe, bool, bool, string, time.Time) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return model.CloneRecipe(state.recipe), state.loaded, state.loading, state.failure, state.updated
}
