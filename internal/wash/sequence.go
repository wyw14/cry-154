package wash

import (
	"context"
	"time"
)

type Step interface {
	Execute(context.Context) error
	Cycles() int
}

type CycleStep struct {
	state  *State
	cycles int
	delay  time.Duration
}

func NewCycleStep(state *State, cycles int, delay time.Duration) *CycleStep {
	return &CycleStep{state: state, cycles: cycles, delay: delay}
}

func (step *CycleStep) Execute(ctx context.Context) error {
	step.state.Begin(step.cycles)
	for index := 0; index < step.cycles; index++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(step.delay):
			step.state.CompleteCycle()
		}
	}
	return nil
}

func (step *CycleStep) Cycles() int {
	return step.cycles
}

func BuildStep(state *State, cycles int) Step {
	if cycles <= 0 {
		state.Skip()
		var step *CycleStep
		return step
	}
	return NewCycleStep(state, cycles, time.Millisecond)
}
