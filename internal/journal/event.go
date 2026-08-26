package journal

import (
	"encoding/json"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

type Event struct {
	ID        model.ID        `json:"id"`
	RunID     model.ID        `json:"run_id"`
	Sequence  uint64          `json:"sequence"`
	Kind      string          `json:"kind"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
}

func NewEvent(runID model.ID, sequence uint64, kind string, payload interface{}) (Event, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return Event{}, err
	}
	return Event{
		ID:        model.NewID(),
		RunID:     runID,
		Sequence:  sequence,
		Kind:      kind,
		Payload:   encoded,
		CreatedAt: time.Now().UTC(),
	}, nil
}

func (event Event) Decode(target interface{}) error {
	return json.Unmarshal(event.Payload, target)
}
