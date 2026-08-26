package dryer

import (
	"context"
	"sync"
)

type Drain interface {
	Close() error
}

type DrainFactory interface {
	Open(context.Context) (Drain, error)
}

type Controller struct {
	state   *State
	factory DrainFactory
	mu      sync.Mutex
	failure error
}

func NewController(state *State, factory DrainFactory) *Controller {
	return &Controller{state: state, factory: factory}
}

func (controller *Controller) Cycle(ctx context.Context, moisture float64) error {
	drain, err := controller.factory.Open(ctx)
	if err != nil {
		return err
	}
	controller.state.OpenDrain()
	if err := ctx.Err(); err != nil {
		drain.Close()
		controller.state.CloseDrain()
		return err
	}
	controller.state.CompleteCycle(moisture)
	if err := drain.Close(); err != nil {
		controller.state.CloseDrain()
		controller.mu.Lock()
		controller.failure = err
		controller.mu.Unlock()
		return err
	}
	controller.state.CloseDrain()
	return nil
}

func (controller *Controller) LastFailure() error {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	return controller.failure
}
