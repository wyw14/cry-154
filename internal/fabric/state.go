package fabric

import (
	"sync"

	"github.com/wyw14/cry-154/internal/model"
)

type State struct {
	mu         sync.RWMutex
	rollID     string
	generation uint64
	meter      float64
	pending    string
}

func NewState() *State {
	return &State{}
}

func (state *State) SetCurrent(rollID string, generation uint64, meter float64) {
	state.mu.Lock()
	state.rollID = rollID
	state.generation = generation
	state.meter = meter
	state.pending = ""
	state.mu.Unlock()
}

func (state *State) BeginCutover(nextRoll string) (string, uint64, error) {
	state.mu.Lock()
	defer state.mu.Unlock()
	if nextRoll == "" || nextRoll == state.rollID {
		return "", 0, model.ErrStaleGeneration
	}
	state.pending = nextRoll
	return state.rollID, state.generation, nil
}

func (state *State) CompleteCutover(expected uint64) (string, uint64, error) {
	state.mu.Lock()
	defer state.mu.Unlock()
	if expected != state.generation || state.pending == "" {
		return "", 0, model.ErrStaleGeneration
	}
	state.rollID = state.pending
	state.pending = ""
	state.generation++
	state.meter = 0
	return state.rollID, state.generation, nil
}

func (state *State) Snapshot() (string, uint64, float64, string) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return state.rollID, state.generation, state.meter, state.pending
}

func (state *State) Advance(meter float64) error {
	state.mu.Lock()
	defer state.mu.Unlock()
	if meter < state.meter {
		return model.ErrStaleGeneration
	}
	state.meter = meter
	return nil
}
