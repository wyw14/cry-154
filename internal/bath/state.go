package bath

import (
	"sync"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

type State struct {
	mu          sync.RWMutex
	materials   []model.Material
	circulating bool
	flow        float64
	temperature float64
	updated     time.Time
}

func NewState() *State {
	return &State{materials: make([]model.Material, 0), updated: time.Now().UTC()}
}

func (state *State) Load(materials []model.Material) {
	state.mu.Lock()
	state.materials = append([]model.Material(nil), materials...)
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Start(flow, temperature float64) {
	state.mu.Lock()
	state.circulating = true
	state.flow = flow
	state.temperature = temperature
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Stop() {
	state.mu.Lock()
	state.circulating = false
	state.flow = 0
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Snapshot() ([]model.Material, bool, float64, float64, time.Time) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return append([]model.Material(nil), state.materials...), state.circulating, state.flow, state.temperature, state.updated
}
