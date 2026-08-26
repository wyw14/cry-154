package utility

import (
	"context"
	"errors"
	"sync"

	"github.com/wyw14/cry-154/internal/dryer"
)

var (
	ErrSteamUnavailable = errors.New("steam unavailable")
	ErrWaterPressureLow = errors.New("wash pressure low")
	ErrAirPressureLow   = errors.New("air pressure low")
)

type Manager struct {
	state *State
	mu    sync.Mutex
	open  int
}

func NewManager(state *State) *Manager {
	return &Manager{state: state}
}

func (manager *Manager) Open(ctx context.Context) (dryer.Drain, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	manager.mu.Lock()
	manager.open++
	manager.mu.Unlock()
	manager.state.OpenCondensate()
	return &managedDrain{manager: manager}, nil
}

func (manager *Manager) Check() error {
	snapshot := manager.state.Snapshot()
	var failures []error
	if !snapshot.SteamAvailable {
		failures = append(failures, ErrSteamUnavailable)
	}
	if snapshot.WaterPressure < 1.5 {
		failures = append(failures, ErrWaterPressureLow)
	}
	if snapshot.AirPressure < 3.0 {
		failures = append(failures, ErrAirPressureLow)
	}
	return errors.Join(failures...)
}

type managedDrain struct {
	manager *Manager
	once    sync.Once
}

func (drain *managedDrain) Close() error {
	drain.once.Do(func() {
		drain.manager.mu.Lock()
		if drain.manager.open > 0 {
			drain.manager.open--
		}
		drain.manager.mu.Unlock()
		drain.manager.state.CloseCondensate()
	})
	return nil
}
