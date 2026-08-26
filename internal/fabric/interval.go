package fabric

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

type Ledger struct {
	mu        sync.RWMutex
	intervals []model.Interval
}

func NewLedger() *Ledger {
	return &Ledger{intervals: make([]model.Interval, 0)}
}

func (ledger *Ledger) Open(runID model.ID, generation uint64, rollID string, meter float64, stage model.Stage) (model.Interval, error) {
	if runID == "" || rollID == "" || meter < 0 {
		return model.Interval{}, errors.New("invalid interval start")
	}
	ledger.mu.Lock()
	defer ledger.mu.Unlock()
	for _, interval := range ledger.intervals {
		if interval.RunID == runID && interval.ClosedAt == nil {
			return model.Interval{}, errors.New("run already has open interval")
		}
	}
	interval := model.Interval{
		ID:         model.NewID(),
		RunID:      runID,
		Generation: generation,
		RollID:     rollID,
		StartMeter: meter,
		EndMeter:   meter,
		Stage:      stage,
		OpenedAt:   time.Now().UTC(),
	}
	ledger.intervals = append(ledger.intervals, interval)
	return interval, nil
}

func (ledger *Ledger) Advance(runID model.ID, meter float64, stage model.Stage) (model.Interval, error) {
	ledger.mu.Lock()
	defer ledger.mu.Unlock()
	for index := len(ledger.intervals) - 1; index >= 0; index-- {
		current := &ledger.intervals[index]
		if current.RunID == runID && current.ClosedAt == nil {
			if meter < current.EndMeter {
				return model.Interval{}, errors.New("fabric meter moved backwards")
			}
			current.EndMeter = meter
			current.Stage = stage
			return *current, nil
		}
	}
	return model.Interval{}, errors.New("open interval not found")
}

func (ledger *Ledger) Close(runID model.ID, meter float64) (model.Interval, error) {
	ledger.mu.Lock()
	defer ledger.mu.Unlock()
	for index := len(ledger.intervals) - 1; index >= 0; index-- {
		current := &ledger.intervals[index]
		if current.RunID == runID && current.ClosedAt == nil {
			if meter < current.StartMeter {
				return model.Interval{}, errors.New("invalid interval end")
			}
			now := time.Now().UTC()
			current.EndMeter = meter
			current.ClosedAt = &now
			return *current, nil
		}
	}
	return model.Interval{}, errors.New("open interval not found")
}

func (ledger *Ledger) List(runID model.ID) []model.Interval {
	ledger.mu.RLock()
	defer ledger.mu.RUnlock()
	result := make([]model.Interval, 0)
	for _, interval := range ledger.intervals {
		if runID == "" || interval.RunID == runID {
			result = append(result, interval)
		}
	}
	return model.CloneIntervals(result)
}
