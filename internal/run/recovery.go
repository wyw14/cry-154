package run

import (
	"sync"

	"github.com/wyw14/cry-154/internal/model"
)

type Recovery struct {
	mu      sync.Mutex
	pending map[model.ID][]model.RecoveryRecord
}

func NewRecovery() *Recovery {
	return &Recovery{pending: make(map[model.ID][]model.RecoveryRecord)}
}

func (recovery *Recovery) Add(record model.RecoveryRecord) {
	recovery.mu.Lock()
	recovery.pending[record.RunID] = append(recovery.pending[record.RunID], record)
	recovery.mu.Unlock()
}

func (recovery *Recovery) Resolve(runID model.ID, recordID model.ID) bool {
	recovery.mu.Lock()
	defer recovery.mu.Unlock()
	records := recovery.pending[runID]
	for index, record := range records {
		if record.ID == recordID {
			recovery.pending[runID] = append(records[:index], records[index+1:]...)
			return true
		}
	}
	return false
}
