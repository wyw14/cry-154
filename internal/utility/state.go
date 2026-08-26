package utility

import (
	"sync"
	"time"
)

type Snapshot struct {
	SteamAvailable bool      `json:"steam_available"`
	WaterPressure  float64   `json:"water_pressure"`
	AirPressure    float64   `json:"air_pressure"`
	CondensateOpen int       `json:"condensate_open"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type State struct {
	mu       sync.RWMutex
	snapshot Snapshot
}

func NewState() *State {
	return &State{snapshot: Snapshot{SteamAvailable: true, WaterPressure: 3.2, AirPressure: 5.8, UpdatedAt: time.Now().UTC()}}
}

func (state *State) Update(steam bool, water, air float64) Snapshot {
	state.mu.Lock()
	state.snapshot.SteamAvailable = steam
	state.snapshot.WaterPressure = water
	state.snapshot.AirPressure = air
	state.snapshot.UpdatedAt = time.Now().UTC()
	result := state.snapshot
	state.mu.Unlock()
	return result
}

func (state *State) OpenCondensate() {
	state.mu.Lock()
	state.snapshot.CondensateOpen++
	state.snapshot.UpdatedAt = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) CloseCondensate() {
	state.mu.Lock()
	if state.snapshot.CondensateOpen > 0 {
		state.snapshot.CondensateOpen--
	}
	state.snapshot.UpdatedAt = time.Now().UTC()
	state.mu.Unlock()
}

func (state *State) Snapshot() Snapshot {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return state.snapshot
}
