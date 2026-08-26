package model

import (
	"time"

	"github.com/google/uuid"
)

type ID string

func NewID() ID {
	return ID(uuid.NewString())
}

type Stage string

const (
	StageThreading  Stage = "threading"
	StageDyeing     Stage = "dyeing"
	StageWashing    Stage = "washing"
	StageDrying     Stage = "drying"
	StageStentering Stage = "stentering"
	StageCutover    Stage = "cutover"
	StageStopped    Stage = "stopped"
)

type RunSnapshot struct {
	RunID      ID        `json:"run_id"`
	Operation  ID        `json:"operation_id"`
	Version    uint64    `json:"version"`
	Generation uint64    `json:"generation"`
	RollID     string    `json:"roll_id"`
	Stage      Stage     `json:"stage"`
	RecipeID   string    `json:"recipe_id"`
	StartedAt  time.Time `json:"started_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Stopped    bool      `json:"stopped"`
}

type Interval struct {
	ID         ID         `json:"id"`
	RunID      ID         `json:"run_id"`
	Generation uint64     `json:"generation"`
	RollID     string     `json:"roll_id"`
	StartMeter float64    `json:"start_meter"`
	EndMeter   float64    `json:"end_meter"`
	Stage      Stage      `json:"stage"`
	OpenedAt   time.Time  `json:"opened_at"`
	ClosedAt   *time.Time `json:"closed_at,omitempty"`
}

type Material struct {
	Code          string  `json:"code"`
	PlannedLiters float64 `json:"planned_liters"`
	Concentration float64 `json:"concentration"`
}

type Recipe struct {
	ID          string     `json:"id"`
	Revision    ID         `json:"revision"`
	Materials   []Material `json:"materials"`
	WashCycles  int        `json:"wash_cycles"`
	DryerTarget float64    `json:"dryer_target"`
	Zones       []Zone     `json:"zones"`
	ApprovedAt  time.Time  `json:"approved_at"`
}

type Zone struct {
	Number      int           `json:"number"`
	Enabled     bool          `json:"enabled"`
	Temperature float64       `json:"temperature"`
	Dwell       time.Duration `json:"dwell"`
}

type TensionSample struct {
	RunID      ID        `json:"run_id"`
	RollID     string    `json:"roll_id"`
	Meter      float64   `json:"meter"`
	Newton     float64   `json:"newton"`
	CapturedAt time.Time `json:"captured_at"`
}

type VisionFrame struct {
	ID         ID        `json:"id"`
	RunID      ID        `json:"run_id"`
	RollID     string    `json:"roll_id"`
	Meter      float64   `json:"meter"`
	Brightness float64   `json:"brightness"`
	Defects    []string  `json:"defects"`
	CapturedAt time.Time `json:"captured_at"`
}

type QualitySegment struct {
	ID          ID        `json:"id"`
	RunID       ID        `json:"run_id"`
	RollID      string    `json:"roll_id"`
	StartMeter  float64   `json:"start_meter"`
	EndMeter    float64   `json:"end_meter"`
	Grade       string    `json:"grade"`
	Defects     []string  `json:"defects"`
	EvaluatedAt time.Time `json:"evaluated_at"`
}

type Equipment struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Online    bool      `json:"online"`
	State     string    `json:"state"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Incident struct {
	ID        ID        `json:"id"`
	Kind      string    `json:"kind"`
	Message   string    `json:"message"`
	Component string    `json:"component"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

type StatusUpdate struct {
	Kind      string      `json:"kind"`
	Sequence  uint64      `json:"sequence"`
	RunID     ID          `json:"run_id"`
	Payload   interface{} `json:"payload"`
	CreatedAt time.Time   `json:"created_at"`
}
