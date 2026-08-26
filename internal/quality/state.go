package quality

import (
	"sync"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

type State struct {
	mu       sync.RWMutex
	segments []model.QualitySegment
	sequence uint64
	updated  time.Time
}

func NewState() *State {
	return &State{segments: make([]model.QualitySegment, 0), updated: time.Now().UTC()}
}

func (state *State) Add(segment model.QualitySegment) uint64 {
	state.mu.Lock()
	state.sequence++
	state.segments = append(state.segments, model.CloneSegment(segment))
	state.updated = time.Now().UTC()
	sequence := state.sequence
	state.mu.Unlock()
	return sequence
}

func (state *State) ByRun(runID model.ID) []model.QualitySegment {
	state.mu.RLock()
	defer state.mu.RUnlock()
	result := make([]model.QualitySegment, 0)
	for _, segment := range state.segments {
		if runID == "" || segment.RunID == runID {
			result = append(result, model.CloneSegment(segment))
		}
	}
	return result
}

func (state *State) Snapshot() ([]model.QualitySegment, uint64, time.Time) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return model.CloneSegments(state.segments), state.sequence, state.updated
}
