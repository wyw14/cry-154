package wash

import (
	"sync"
	"time"
)

type State struct {
	mu        sync.RWMutex
	requested int
	completed int
	running   bool
	updated   time.Time
}

func NewState() *State {
	return &State{updated: time.Now().UTC()}
}

func (state *State) Begin(cycles int) {
	state.mu.Lock()
	state.requested = cycles
	state.completed = 0
	state.running = cycles > 0
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) CompleteCycle() {
	state.mu.Lock()
	state.completed++
	if state.completed >= state.requested {
		state.running = false
	}
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Skip() {
	state.mu.Lock()
	state.requested = 0
	state.completed = 0
	state.running = false
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Snapshot() (int, int, bool, time.Time) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return state.requested, state.completed, state.running, state.updated
}
