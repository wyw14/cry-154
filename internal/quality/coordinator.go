package quality

import (
	"context"
	"time"

	"github.com/wyw14/cry-154/internal/journal"
	"github.com/wyw14/cry-154/internal/model"
	"github.com/wyw14/cry-154/internal/vision"
)

type Coordinator struct {
	state     *State
	evaluator *Evaluator
	analyzer  *vision.Coordinator
	client    *vision.Client
	journal   *journal.Store
}

func NewCoordinator(state *State, evaluator *Evaluator, analyzer *vision.Coordinator, client *vision.Client, store *journal.Store) *Coordinator {
	return &Coordinator{state: state, evaluator: evaluator, analyzer: analyzer, client: client, journal: store}
}

func (coordinator *Coordinator) Process(ctx context.Context, frame model.VisionFrame) (model.QualitySegment, error) {
	analysis, err := coordinator.analyzer.Analyze(ctx, frame)
	if err != nil {
		return model.QualitySegment{}, err
	}
	segment, err := coordinator.evaluator.Evaluate(frame, analysis)
	if err != nil {
		return model.QualitySegment{}, err
	}
	if coordinator.journal != nil {
		if _, err := coordinator.journal.Append(frame.RunID, "quality.evaluated", segment); err != nil {
			return model.QualitySegment{}, err
		}
	}
	return segment, nil
}

func (coordinator *Coordinator) Query(ctx context.Context, runID model.ID, delay time.Duration) ([]model.QualitySegment, error) {
	if err := coordinator.client.Query(ctx, delay); err != nil {
		return nil, err
	}
	return coordinator.state.ByRun(runID), nil
}

func (coordinator *Coordinator) Segments(runID model.ID) []model.QualitySegment {
	return coordinator.state.ByRun(runID)
}

func (coordinator *Coordinator) VisionStatus() (bool, uint64, time.Time) {
	return coordinator.client.Status()
}

func (coordinator *Coordinator) Stats() map[string]interface{} {
	segments, sequence, updated := coordinator.state.Snapshot()
	active, finished, capacity := coordinator.analyzer.Stats()
	return map[string]interface{}{
		"segments":         len(segments),
		"sequence":         sequence,
		"updated_at":       updated,
		"active_workers":   active,
		"finished_workers": finished,
		"worker_capacity":  capacity,
	}
}
