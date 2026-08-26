package stenter

import (
	"context"
	"errors"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

type Runner struct {
	state *State
}

func NewRunner(state *State) *Runner {
	return &Runner{state: state}
}

func (runner *Runner) Execute(ctx context.Context, recipe model.Recipe) error {
	if len(recipe.Zones) == 0 {
		return errors.New("stenter recipe has no zones")
	}
	runner.state.Begin()
	defer runner.state.Stop()
	for _, zone := range recipe.Zones {
		if !zone.Enabled {
			continue
		}
		dwell := zone.Dwell
		if dwell <= 0 || dwell > 20*time.Millisecond {
			dwell = time.Millisecond
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(dwell):
			runner.state.EnterZone(zone.Number)
		}
	}
	return nil
}

func (runner *Runner) Status() map[string]interface{} {
	active, zone, updated := runner.state.Running()
	return map[string]interface{}{"active": active, "zone": zone, "updated_at": updated}
}
