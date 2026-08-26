package service

import (
	"context"
	"errors"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

func (system *System) Start(ctx context.Context, rollID string) (model.RunSnapshot, error) {
	recipe := DefaultRecipe()
	snapshot, err := system.Runs.StartRun(ctx, rollID, recipe.ID)
	if err != nil {
		return model.RunSnapshot{}, err
	}
	if err := system.Fabric.Attach(snapshot); err != nil {
		return model.RunSnapshot{}, err
	}
	sample := model.TensionSample{RunID: snapshot.RunID, RollID: rollID, Meter: 0, Newton: 18, CapturedAt: time.Now().UTC()}
	if err := system.Tension.Observe(ctx, sample); err != nil {
		return model.RunSnapshot{}, err
	}
	return snapshot, nil
}

func (system *System) ProcessRecipe(ctx context.Context, recipe model.Recipe) error {
	snapshot := system.Runs.Snapshot()
	if snapshot.RunID == "" || snapshot.Stopped {
		return errors.New("no active run")
	}
	if _, err := system.Dye.Execute(ctx, snapshot.RunID, recipe); err != nil {
		system.Recovery.Capture(snapshot.RunID, snapshot.Generation, "dye", "execute recipe", err)
		return err
	}
	if err := system.Bath.LoadRecipe(ctx, snapshot.RunID, recipe); err != nil {
		system.Recovery.Capture(snapshot.RunID, snapshot.Generation, "bath", "load recipe", err)
		return err
	}
	if err := system.Bath.Start(ctx, snapshot.RunID, 48, 62); err != nil {
		return err
	}
	if _, err := system.Runs.Advance(ctx, model.StageDyeing); err != nil {
		return err
	}
	return nil
}

func (system *System) Finish(ctx context.Context) error {
	snapshot := system.Runs.Snapshot()
	if err := system.Wash.Execute(ctx, snapshot.RunID, DefaultRecipe().WashCycles); err != nil {
		return err
	}
	if !system.Wash.CanAdvance() {
		return errors.New("wash sequence did not settle")
	}
	if _, err := system.Runs.Advance(ctx, model.StageWashing); err != nil {
		return err
	}
	if err := system.Dryer.Run(ctx, snapshot.RunID, 4, 24); err != nil {
		return err
	}
	if _, err := system.Runs.Advance(ctx, model.StageDrying); err != nil {
		return err
	}
	if err := system.Stenter.Execute(ctx, snapshot.RunID); err != nil {
		return err
	}
	if _, err := system.Runs.Advance(ctx, model.StageStentering); err != nil {
		return err
	}
	return system.Snapshots.Save(system.Fabric.Freeze())
}

func (system *System) CaptureFrame(ctx context.Context, frame model.VisionFrame) (model.QualitySegment, error) {
	if frame.ID == "" {
		frame.ID = model.NewID()
	}
	if frame.CapturedAt.IsZero() {
		frame.CapturedAt = time.Now().UTC()
	}
	if err := system.Fabric.Measure(system.Runs.Snapshot(), frame.Meter); err != nil {
		return model.QualitySegment{}, err
	}
	if err := system.Vision.Accept(ctx, frame); err != nil {
		return model.QualitySegment{}, err
	}
	return system.Quality.Process(ctx, frame)
}

func (system *System) Shutdown() error {
	snapshot := system.Runs.Snapshot()
	system.Bath.Stop(snapshot.RunID)
	system.Runs.Stop()
	return system.Snapshots.Save(map[string]interface{}{"run": snapshot, "quality": system.Quality.Segments(snapshot.RunID)})
}

func (system *System) SetUtility(steam bool, water, air float64) interface{} {
	return system.Utility.SetConditions(steam, water, air)
}

func (system *System) RecoveryIncidents() []model.Incident {
	return system.Recovery.Incidents()
}

func (system *System) ResolveRecovery(id model.ID) bool {
	return system.Recovery.Resolve(id)
}
