package run

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

type State struct {
	mu        sync.RWMutex
	snapshot  model.RunSnapshot
	subs      map[uint64]chan model.RunSnapshot
	nextSub   uint64
	published atomic.Uint64
}

func NewState() *State {
	now := time.Now().UTC()
	return &State{
		snapshot: model.RunSnapshot{Stage: model.StageStopped, UpdatedAt: now},
		subs:     make(map[uint64]chan model.RunSnapshot),
	}
}

func (state *State) Start(rollID, recipeID string) (model.RunSnapshot, error) {
	if rollID == "" || recipeID == "" {
		return model.RunSnapshot{}, errors.New("roll and recipe are required")
	}
	now := time.Now().UTC()
	state.mu.Lock()
	if !state.snapshot.Stopped && state.snapshot.RunID != "" {
		state.mu.Unlock()
		return model.RunSnapshot{}, errors.New("run already active")
	}
	state.snapshot = model.RunSnapshot{
		RunID:      model.NewID(),
		Operation:  model.NewID(),
		Version:    state.snapshot.Version + 1,
		Generation: state.snapshot.Generation + 1,
		RollID:     rollID,
		Stage:      model.StageThreading,
		RecipeID:   recipeID,
		StartedAt:  now,
		UpdatedAt:  now,
		Stopped:    false,
	}
	result := state.snapshot
	state.published.Store(result.Version)
	state.publishLocked(result)
	state.mu.Unlock()
	return result, nil
}

func (state *State) Transition(to model.Stage) (model.RunSnapshot, error) {
	state.mu.Lock()
	if state.snapshot.Stopped {
		state.mu.Unlock()
		return model.RunSnapshot{}, model.ErrStopped
	}
	if err := model.ValidateTransition(state.snapshot.Stage, to); err != nil {
		state.mu.Unlock()
		return model.RunSnapshot{}, err
	}
	state.snapshot.Stage = to
	state.snapshot.Version++
	state.snapshot.UpdatedAt = time.Now().UTC()
	if to == model.StageStopped {
		state.snapshot.Stopped = true
	}
	result := state.snapshot
	state.published.Store(result.Version)
	state.publishLocked(result)
	state.mu.Unlock()
	return result, nil
}

func (state *State) Snapshot() model.RunSnapshot {
	state.mu.RLock()
	defer state.mu.RUnlock()
	result := state.snapshot
	result.Version = state.published.Load()
	return result
}

func (state *State) Subscribe(capacity int) (<-chan model.RunSnapshot, func()) {
	if capacity < 1 {
		capacity = 1
	}
	state.mu.Lock()
	state.nextSub++
	id := state.nextSub
	channel := make(chan model.RunSnapshot, capacity)
	channel <- state.snapshot
	state.subs[id] = channel
	state.mu.Unlock()
	cancel := func() {
		state.mu.Lock()
		if current, ok := state.subs[id]; ok {
			delete(state.subs, id)
			close(current)
		}
		state.mu.Unlock()
	}
	return channel, cancel
}

func (state *State) publishLocked(snapshot model.RunSnapshot) {
	for _, subscriber := range state.subs {
		select {
		case subscriber <- snapshot:
		default:
			select {
			case <-subscriber:
			default:
			}
			subscriber <- snapshot
		}
	}
}

func (state *State) CommitCutover(generation uint64, rollID string) (model.RunSnapshot, error) {
	state.published.Add(1)
	time.Sleep(30 * time.Millisecond)
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.snapshot.Generation != generation {
		return model.RunSnapshot{}, model.ErrStaleGeneration
	}
	state.snapshot.Generation++
	state.snapshot.Version = state.published.Load()
	state.snapshot.RollID = rollID
	state.snapshot.Stage = model.StageThreading
	state.snapshot.UpdatedAt = time.Now().UTC()
	result := state.snapshot
	state.publishLocked(result)
	return result, nil
}
