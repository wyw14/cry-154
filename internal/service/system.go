package service

import (
	"context"
	"path/filepath"
	"time"

	"github.com/wyw14/cry-154/internal/api"
	"github.com/wyw14/cry-154/internal/bath"
	"github.com/wyw14/cry-154/internal/dryer"
	"github.com/wyw14/cry-154/internal/dye"
	"github.com/wyw14/cry-154/internal/fabric"
	"github.com/wyw14/cry-154/internal/journal"
	"github.com/wyw14/cry-154/internal/model"
	"github.com/wyw14/cry-154/internal/quality"
	"github.com/wyw14/cry-154/internal/run"
	"github.com/wyw14/cry-154/internal/stenter"
	"github.com/wyw14/cry-154/internal/tension"
	"github.com/wyw14/cry-154/internal/utility"
	"github.com/wyw14/cry-154/internal/vision"
	"github.com/wyw14/cry-154/internal/wash"
)

type System struct {
	API       *api.Server
	APIState  *api.State
	Runs      *run.Integration
	Fabric    *fabric.Integration
	Tension   *tension.Integration
	Dye       *dye.Coordinator
	Bath      *bath.Coordinator
	Wash      *wash.Coordinator
	Dryer     *dryer.Coordinator
	Stenter   *stenter.Coordinator
	Vision    *vision.Receiver
	Quality   *quality.Integration
	Utility   *utility.Integration
	Recovery  *Recovery
	Journal   *journal.Store
	Snapshots *journal.SnapshotStore
}

func NewSystem(ctx context.Context, dataDir string) (*System, error) {
	store, err := journal.Open(filepath.Join(dataDir, "events.jsonl"))
	if err != nil {
		return nil, err
	}
	snapshotStore := journal.NewSnapshotStore(filepath.Join(dataDir, "snapshot.json"))
	recoveryLog := journal.NewRecoveryLog(store)
	runRecovery := run.NewRecovery()
	recovery := NewRecovery(recoveryLog, runRecovery)
	runState := run.NewState()
	runCoordinator := run.NewCoordinator(runState, store)
	runIntegration := run.NewIntegration(runCoordinator)
	tensionState := tension.NewState(18)
	tensionController := tension.NewController(tensionState)
	tensionIntegration := tension.NewIntegration(tensionController)
	fabricState := fabric.NewState()
	fabricLedger := fabric.NewLedger()
	fabricCoordinator := fabric.NewCoordinator(fabricState, fabricLedger, tensionIntegration, runIntegration)
	qualityState := quality.NewState()
	client := vision.NewClient(ctx)
	receiver := vision.NewReceiver(client)
	analyzer := vision.NewCoordinator(8, nil)
	evaluator := quality.NewEvaluator(qualityState)
	qualityCoordinator := quality.NewCoordinator(qualityState, evaluator, analyzer, client, store)
	qualityIntegration := quality.NewIntegration(qualityCoordinator)
	snapshotter := fabric.NewSnapshotter(fabricLedger, qualityIntegration.Segments)
	fabricIntegration := fabric.NewIntegration(fabricCoordinator, snapshotter)
	pump := NewPump()
	dyeState := dye.NewState()
	dispatcher := dye.NewDispatcher(pump)
	dyeCoordinator := dye.NewCoordinator(dyeState, dispatcher, store)
	bathState := bath.NewState()
	bathController := bath.NewController(bathState)
	bathCoordinator := bath.NewCoordinator(bathController, store)
	washCoordinator := wash.NewCoordinator(wash.NewState(), store)
	utilityState := utility.NewState()
	utilityManager := utility.NewManager(utilityState)
	utilityCoordinator := utility.NewCoordinator(utilityState, utilityManager, store)
	utilityIntegration := utility.NewIntegration(utilityCoordinator)
	dryerState := dryer.NewState(8)
	dryerController := dryer.NewController(dryerState, utilityManager)
	dryerCoordinator := dryer.NewCoordinator(dryerController, dryerState, store)
	recipe := DefaultRecipe()
	stenterState := stenter.NewState(recipe)
	stenterRunner := stenter.NewRunner(stenterState)
	stenterCoordinator := stenter.NewCoordinator(stenterState, stenterRunner, store)
	apiState := api.NewState(filepath.Join(dataDir, "quality-export.json.gz"))
	apiState.SetEquipment(DefaultEquipment())
	apiIntegration := api.NewIntegration(qualityCoordinator, stenterCoordinator, utilityIntegration, tensionIntegration.Subscribe, qualityIntegration.Subscribe)
	exporter := quality.NewExporter(qualityState)
	system := &System{
		APIState:  apiState,
		Runs:      runIntegration,
		Fabric:    fabricIntegration,
		Tension:   tensionIntegration,
		Dye:       dyeCoordinator,
		Bath:      bathCoordinator,
		Wash:      washCoordinator,
		Dryer:     dryerCoordinator,
		Stenter:   stenterCoordinator,
		Vision:    receiver,
		Quality:   qualityIntegration,
		Utility:   utilityIntegration,
		Recovery:  recovery,
		Journal:   store,
		Snapshots: snapshotStore,
	}
	system.API = api.NewServer(apiState, runIntegration, qualityCoordinator, exporter, apiIntegration, system)
	return system, nil
}

func DefaultRecipe() model.Recipe {
	return model.Recipe{
		ID:       "standard-blue",
		Revision: model.NewID(),
		Materials: []model.Material{
			{Code: "dye-blue", PlannedLiters: 12, Concentration: 0.8},
			{Code: "salt", PlannedLiters: 8, Concentration: 0.5},
		},
		WashCycles:  2,
		DryerTarget: 8,
		Zones: []model.Zone{
			{Number: 1, Enabled: true, Temperature: 130, Dwell: time.Millisecond},
			{Number: 2, Enabled: true, Temperature: 145, Dwell: time.Millisecond},
			{Number: 3, Enabled: true, Temperature: 155, Dwell: time.Millisecond},
		},
		ApprovedAt: time.Now().UTC(),
	}
}

func DefaultEquipment() []model.Equipment {
	now := time.Now().UTC()
	return []model.Equipment{
		{ID: "feed-01", Name: "进布张力架", Kind: "tension", Online: true, State: "ready", UpdatedAt: now},
		{ID: "bath-01", Name: "染浴循环机", Kind: "bath", Online: true, State: "ready", UpdatedAt: now},
		{ID: "wash-01", Name: "连续水洗段", Kind: "wash", Online: true, State: "ready", UpdatedAt: now},
		{ID: "dryer-01", Name: "烘干段", Kind: "dryer", Online: true, State: "ready", UpdatedAt: now},
		{ID: "stenter-01", Name: "热定形机", Kind: "stenter", Online: true, State: "ready", UpdatedAt: now},
		{ID: "vision-01", Name: "布面相机", Kind: "vision", Online: true, State: "streaming", UpdatedAt: now},
	}
}
