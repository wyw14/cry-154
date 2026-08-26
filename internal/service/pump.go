package service

import (
	"context"
	"errors"
	"sync"

	"github.com/wyw14/cry-154/internal/model"
)

type Pump struct {
	mu      sync.Mutex
	dosed   map[string]float64
	removed map[string]float64
}

func NewPump() *Pump {
	return &Pump{dosed: make(map[string]float64), removed: make(map[string]float64)}
}

func (pump *Pump) Dose(ctx context.Context, material model.Material) (float64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	pump.mu.Lock()
	defer pump.mu.Unlock()
	actual := material.PlannedLiters
	if material.Code == "feedback-limited" {
		actual *= 0.3
		pump.dosed[material.Code] += actual
		return actual, errors.New("pump feedback below plan")
	}
	pump.dosed[material.Code] += actual
	return actual, nil
}

func (pump *Pump) Withdraw(ctx context.Context, code string, liters float64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	pump.mu.Lock()
	pump.removed[code] += liters
	pump.mu.Unlock()
	return nil
}
