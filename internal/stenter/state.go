package stenter

import (
	"sync"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

type State struct {
	mu       sync.RWMutex
	approved model.Recipe
	active   bool
	zone     int
	updated  time.Time
}

func NewState(recipe model.Recipe) *State {
	return &State{approved: model.CloneRecipe(recipe), updated: time.Now().UTC()}
}

func (state *State) Approve(recipe model.Recipe) {
	state.mu.Lock()
	state.approved = model.CloneRecipe(recipe)
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Approved() model.Recipe {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return model.CloneRecipe(state.approved)
}

func (state *State) Begin() {
	state.mu.Lock()
	state.active = true
	state.zone = 0
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) EnterZone(zone int) {
	state.mu.Lock()
	state.zone = zone
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Stop() {
	state.mu.Lock()
	state.active = false
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Running() (bool, int, time.Time) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return state.active, state.zone, state.updated
}
