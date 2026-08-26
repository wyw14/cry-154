package dye

import (
	"context"
	"errors"
	"sync"

	"github.com/wyw14/cry-154/internal/model"
)

type Pump interface {
	Dose(context.Context, model.Material) (float64, error)
	Withdraw(context.Context, string, float64) error
}

type Action struct {
	Material model.Material `json:"material"`
	Actual   float64        `json:"actual_liters"`
	Error    string         `json:"error,omitempty"`
}

type DispatchResult struct {
	Actions     []Action `json:"actions"`
	Compensated []Action `json:"compensated"`
	Failure     string   `json:"failure,omitempty"`
}

type Dispatcher struct {
	pump Pump
	mu   sync.Mutex
	last DispatchResult
}

func NewDispatcher(pump Pump) *Dispatcher {
	return &Dispatcher{pump: pump}
}

func (dispatcher *Dispatcher) Execute(ctx context.Context, recipe model.Recipe) (DispatchResult, error) {
	result := DispatchResult{Actions: make([]Action, 0, len(recipe.Materials)), Compensated: make([]Action, 0)}
	for _, material := range recipe.Materials {
		if err := ctx.Err(); err != nil {
			result.Failure = err.Error()
			dispatcher.compensate(context.WithoutCancel(ctx), &result)
			dispatcher.remember(result)
			return result, err
		}
		actual, err := dispatcher.pump.Dose(ctx, material)
		action := Action{Material: material, Actual: actual}
		if err != nil {
			action.Error = err.Error()
			result.Actions = append(result.Actions, action)
			result.Failure = err.Error()
			dispatcher.compensate(context.WithoutCancel(ctx), &result)
			dispatcher.remember(result)
			return result, err
		}
		result.Actions = append(result.Actions, action)
	}
	dispatcher.remember(result)
	return result, nil
}

func (dispatcher *Dispatcher) compensate(ctx context.Context, result *DispatchResult) {
	var failures []error
	for index := len(result.Actions) - 1; index >= 0; index-- {
		action := result.Actions[index]
		if action.Actual <= 0 {
			continue
		}
		// Retract only what the flow meter confirmed was actually dosed. A
		// failing pump may deliver a fraction of the planned volume; basing
		// the retraction on PlannedLiters would pull more out of the bath
		// than was ever injected, dropping the bath level below its start.
		volume := action.Actual
		compensated := Action{Material: action.Material, Actual: volume}
		if err := dispatcher.pump.Withdraw(ctx, action.Material.Code, volume); err != nil {
			compensated.Error = err.Error()
			failures = append(failures, err)
		}
		result.Compensated = append(result.Compensated, compensated)
	}
	if len(failures) > 0 {
		result.Failure = errors.Join(failures...).Error()
	}
}

func (dispatcher *Dispatcher) remember(result DispatchResult) {
	dispatcher.mu.Lock()
	dispatcher.last = cloneResult(result)
	dispatcher.mu.Unlock()
}

func (dispatcher *Dispatcher) Last() DispatchResult {
	dispatcher.mu.Lock()
	defer dispatcher.mu.Unlock()
	return cloneResult(dispatcher.last)
}

func cloneResult(input DispatchResult) DispatchResult {
	result := input
	result.Actions = append([]Action(nil), input.Actions...)
	result.Compensated = append([]Action(nil), input.Compensated...)
	return result
}
