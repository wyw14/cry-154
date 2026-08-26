package dye_test

import (
	"context"
	"errors"
	"testing"

	"github.com/wyw14/cry-154/internal/dye"
	"github.com/wyw14/cry-154/internal/model"
)

type meteredPump struct {
	removed map[string]float64
}

func (pump *meteredPump) Dose(_ context.Context, material model.Material) (float64, error) {
	if material.Code == "second" {
		return 30, errors.New("pump stalled")
	}
	return material.PlannedLiters, nil
}

func (pump *meteredPump) Withdraw(_ context.Context, code string, liters float64) error {
	pump.removed[code] += liters
	return nil
}

func TestDyeCompensationUsesConfirmedPumpedVolume(t *testing.T) {
	pump := &meteredPump{removed: make(map[string]float64)}
	dispatcher := dye.NewDispatcher(pump)
	recipe := model.Recipe{Materials: []model.Material{{Code: "first", PlannedLiters: 100, Concentration: 1}, {Code: "second", PlannedLiters: 100, Concentration: 1}}}
	result, err := dispatcher.Execute(context.Background(), recipe)
	if err == nil {
		t.Fatal("expected pump failure")
	}
	if pump.removed["first"] != 100 || pump.removed["second"] != 30 {
		t.Fatalf("compensation used wrong volume: %#v", pump.removed)
	}
	if len(result.Compensated) != 2 || result.Compensated[0].Actual != 30 || result.Compensated[1].Actual != 100 {
		t.Fatalf("compensation record lost actual feedback: %#v", result.Compensated)
	}
}
