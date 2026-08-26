package dryer_test

import (
	"context"
	"testing"

	"github.com/wyw14/cry-154/internal/dryer"
	"github.com/wyw14/cry-154/internal/model"
)

type drainFactory struct{}

type drain struct{}

func (drainFactory) Open(context.Context) (dryer.Drain, error) {
	return drain{}, nil
}

func (drain) Close() error {
	return nil
}

func TestDryerLoopClosesCondensateDrainEachCycle(t *testing.T) {
	state := dryer.NewState(8)
	controller := dryer.NewController(state, drainFactory{})
	coordinator := dryer.NewCoordinator(controller, state, nil)
	if err := coordinator.Run(context.Background(), model.NewID(), 20, 30); err != nil {
		t.Fatal(err)
	}
	status := coordinator.Status()
	if status["active_drains"].(int) != 0 || status["peak_drains"].(int) != 1 {
		t.Fatalf("drains accumulated across cycles: %#v", status)
	}
}
