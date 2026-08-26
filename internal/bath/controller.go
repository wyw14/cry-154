package bath

import (
	"context"
	"io"

	"github.com/wyw14/cry-154/internal/dye"
	"github.com/wyw14/cry-154/internal/model"
)

type Controller struct {
	state *State
}

func NewController(state *State) *Controller {
	return &Controller{state: state}
}

func (controller *Controller) Load(ctx context.Context, stream io.ReadCloser) ([]model.Material, error) {
	defer stream.Close()
	result := make(chan struct {
		materials []model.Material
		err       error
	}, 1)
	go func() {
		materials, err := dye.DecodeRecipe(stream)
		result <- struct {
			materials []model.Material
			err       error
		}{materials: materials, err: err}
	}()
	select {
	case <-ctx.Done():
		stream.Close()
		return nil, ctx.Err()
	case decoded := <-result:
		if decoded.err != nil {
			return nil, decoded.err
		}
		controller.state.Load(decoded.materials)
		return decoded.materials, nil
	}
}

func (controller *Controller) Circulate(ctx context.Context, flow, temperature float64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	controller.state.Start(flow, temperature)
	return nil
}

func (controller *Controller) Stop() {
	controller.state.Stop()
}

func (controller *Controller) State() ([]model.Material, bool, float64, float64) {
	materials, circulating, flow, temperature, _ := controller.state.Snapshot()
	return materials, circulating, flow, temperature
}
