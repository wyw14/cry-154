package tension

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

type Controller struct {
	state    *State
	mu       sync.Mutex
	commands uint64
}

func NewController(state *State) *Controller {
	return &Controller{state: state}
}

func (controller *Controller) Stabilize(ctx context.Context, sample model.TensionSample) error {
	if sample.CapturedAt.IsZero() {
		sample.CapturedAt = time.Now().UTC()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	controller.state.Apply(sample)
	_, _, _, stable, _ := controller.state.Snapshot()
	if !stable {
		return errors.New("tension outside stable band")
	}
	return nil
}

func (controller *Controller) PrepareCutover(ctx context.Context, nextRoll string, callback func() error) error {
	if nextRoll == "" {
		return errors.New("next roll is required")
	}
	controller.mu.Lock()
	controller.commands++
	controller.mu.Unlock()
	completed := make(chan error, 1)
	go func() {
		select {
		case <-ctx.Done():
			completed <- ctx.Err()
			return
		case <-time.After(time.Millisecond):
		}
		if err := callback(); err != nil {
			completed <- err
			return
		}
		controller.state.SetTarget(18)
		completed <- nil
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-completed:
		return err
	}
}
