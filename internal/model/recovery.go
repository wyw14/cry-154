package model

import "time"

type RecoveryRecord struct {
	ID         ID        `json:"id"`
	RunID      ID        `json:"run_id"`
	Generation uint64    `json:"generation"`
	Component  string    `json:"component"`
	Operation  string    `json:"operation"`
	Reason     string    `json:"reason"`
	Retryable  bool      `json:"retryable"`
	RecordedAt time.Time `json:"recorded_at"`
}

func NewRecovery(runID ID, generation uint64, component, operation string, err error) RecoveryRecord {
	reason := ""
	if err != nil {
		reason = err.Error()
	}
	return RecoveryRecord{
		ID:         NewID(),
		RunID:      runID,
		Generation: generation,
		Component:  component,
		Operation:  operation,
		Reason:     reason,
		Retryable:  err != nil,
		RecordedAt: time.Now().UTC(),
	}
}

func (record RecoveryRecord) Incident() Incident {
	return Incident{
		ID:        record.ID,
		Kind:      "recovery",
		Message:   record.Reason,
		Component: record.Component,
		Active:    record.Retryable,
		CreatedAt: record.RecordedAt,
	}
}
