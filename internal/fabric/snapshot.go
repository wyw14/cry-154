package fabric

import (
	"sync"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

type Snapshot struct {
	RunID      model.ID               `json:"run_id"`
	Generation uint64                 `json:"generation"`
	Intervals  []model.Interval       `json:"intervals"`
	Segments   []model.QualitySegment `json:"segments"`
	FrozenAt   time.Time              `json:"frozen_at"`
}

type Snapshotter struct {
	mu       sync.Mutex
	ledger   *Ledger
	segments func(model.ID) []model.QualitySegment
	last     Snapshot
}

func NewSnapshotter(ledger *Ledger, segments func(model.ID) []model.QualitySegment) *Snapshotter {
	return &Snapshotter{ledger: ledger, segments: segments}
}

func (snapshotter *Snapshotter) Freeze(runID model.ID, generation uint64) Snapshot {
	result := Snapshot{
		RunID:      runID,
		Generation: generation,
		Intervals:  snapshotter.ledger.List(runID),
		Segments:   model.CloneSegments(snapshotter.segments(runID)),
		FrozenAt:   time.Now().UTC(),
	}
	snapshotter.mu.Lock()
	snapshotter.last = result
	snapshotter.mu.Unlock()
	return result
}

func (snapshotter *Snapshotter) Last() Snapshot {
	snapshotter.mu.Lock()
	defer snapshotter.mu.Unlock()
	result := snapshotter.last
	result.Intervals = model.CloneIntervals(result.Intervals)
	result.Segments = model.CloneSegments(result.Segments)
	return result
}
