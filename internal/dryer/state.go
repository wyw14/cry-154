package dryer

import (
	"sync"
	"time"
)

type State struct {
	mu       sync.RWMutex
	cycles   int
	active   int
	peak     int
	moisture float64
	target   float64
	updated  time.Time
}

func NewState(target float64) *State {
	return &State{target: target, moisture: 100, updated: time.Now().UTC()}
}

func (state *State) OpenDrain() {
	state.mu.Lock()
	state.active++
	if state.active > state.peak {
		state.peak = state.active
	}
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) CloseDrain() {
	state.mu.Lock()
	if state.active > 0 {
		state.active--
	}
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) CompleteCycle(moisture float64) {
	state.mu.Lock()
	state.cycles++
	state.moisture = moisture
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Snapshot() (int, int, int, float64, float64, time.Time) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return state.cycles, state.active, state.peak, state.moisture, state.target, state.updated
}
