package quality

import (
	"errors"
	"time"

	"github.com/wyw14/cry-154/internal/model"
	"github.com/wyw14/cry-154/internal/vision"
)

type Evaluator struct {
	state *State
}

func NewEvaluator(state *State) *Evaluator {
	return &Evaluator{state: state}
}

func (evaluator *Evaluator) Evaluate(frame model.VisionFrame, analysis vision.Analysis) (model.QualitySegment, error) {
	if frame.ID == "" || analysis.FrameID != frame.ID {
		return model.QualitySegment{}, errors.New("analysis does not match frame")
	}
	segment := model.QualitySegment{
		ID:          model.NewID(),
		RunID:       frame.RunID,
		RollID:      frame.RollID,
		StartMeter:  frame.Meter,
		EndMeter:    frame.Meter + 0.25,
		Grade:       analysis.Grade,
		Defects:     append([]string(nil), analysis.Defects...),
		EvaluatedAt: time.Now().UTC(),
	}
	evaluator.state.Add(segment)
	return segment, nil
}

func (evaluator *Evaluator) Segments(runID model.ID) []model.QualitySegment {
	return evaluator.state.ByRun(runID)
}
