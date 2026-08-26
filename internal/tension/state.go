package tension

import (
	"sync"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

type State struct {
	mu      sync.RWMutex
	target  float64
	current float64
	rollID  string
	stable  bool
	updated time.Time
	samples []model.TensionSample
}

func NewState(target float64) *State {
	return &State{target: target, updated: time.Now().UTC(), samples: make([]model.TensionSample, 0, 128)}
}

func (state *State) Apply(sample model.TensionSample) {
	state.mu.Lock()
	state.current = sample.Newton
	state.rollID = sample.RollID
	state.stable = sample.Newton >= state.target*0.95 && sample.Newton <= state.target*1.05
	state.updated = sample.CapturedAt
	state.samples = append(state.samples, sample)
	if len(state.samples) > 128 {
		state.samples = append([]model.TensionSample(nil), state.samples[len(state.samples)-128:]...)
	}
	state.mu.Unlock()
}

func (state *State) SetTarget(target float64) {
	state.mu.Lock()
	state.target = target
	state.stable = state.current >= target*0.95 && state.current <= target*1.05
	state.updated = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Snapshot() (float64, float64, string, bool, time.Time) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return state.target, state.current, state.rollID, state.stable, state.updated
}
