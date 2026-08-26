package service

import (
	"sync"

	"github.com/wyw14/cry-154/internal/journal"
	"github.com/wyw14/cry-154/internal/model"
	"github.com/wyw14/cry-154/internal/run"
)

type Recovery struct {
	mu      sync.Mutex
	journal *journal.RecoveryLog
	active  map[model.ID]model.RecoveryRecord
	runs    *run.Recovery
}

func NewRecovery(log *journal.RecoveryLog, runs *run.Recovery) *Recovery {
	return &Recovery{journal: log, runs: runs, active: make(map[model.ID]model.RecoveryRecord)}
}

func (recovery *Recovery) Capture(runID model.ID, generation uint64, component, operation string, err error) model.RecoveryRecord {
	record := model.NewRecovery(runID, generation, component, operation, err)
	recovery.mu.Lock()
	recovery.active[record.ID] = record
	recovery.mu.Unlock()
	recovery.runs.Add(record)
	if recovery.journal != nil {
		recovery.journal.Record(record)
	}
	return record
}

func (recovery *Recovery) Resolve(id model.ID) bool {
	recovery.mu.Lock()
	defer recovery.mu.Unlock()
	record, ok := recovery.active[id]
	if !ok {
		return false
	}
	delete(recovery.active, id)
	recovery.runs.Resolve(record.RunID, id)
	return true
}

func (recovery *Recovery) Active() []model.RecoveryRecord {
	recovery.mu.Lock()
	defer recovery.mu.Unlock()
	result := make([]model.RecoveryRecord, 0, len(recovery.active))
	for _, record := range recovery.active {
		result = append(result, record)
	}
	return result
}

func (recovery *Recovery) Incidents() []model.Incident {
	records := recovery.Active()
	result := make([]model.Incident, 0, len(records))
	for _, record := range records {
		result = append(result, record.Incident())
	}
	return result
}
