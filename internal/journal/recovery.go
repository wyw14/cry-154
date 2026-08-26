package journal

import (
	"sync"

	"github.com/wyw14/cry-154/internal/model"
)

type RecoveryLog struct {
	mu      sync.RWMutex
	records []model.RecoveryRecord
	store   *Store
}

func NewRecoveryLog(store *Store) *RecoveryLog {
	return &RecoveryLog{store: store, records: make([]model.RecoveryRecord, 0)}
}

func (log *RecoveryLog) Record(record model.RecoveryRecord) error {
	log.mu.Lock()
	log.records = append(log.records, record)
	log.mu.Unlock()
	if log.store == nil {
		return nil
	}
	_, err := log.store.Append(record.RunID, "recovery", record)
	return err
}

func (log *RecoveryLog) Records() []model.RecoveryRecord {
	log.mu.RLock()
	defer log.mu.RUnlock()
	return append([]model.RecoveryRecord(nil), log.records...)
}

func (log *RecoveryLog) Incidents() []model.Incident {
	records := log.Records()
	result := make([]model.Incident, 0, len(records))
	for _, record := range records {
		result = append(result, record.Incident())
	}
	return result
}
