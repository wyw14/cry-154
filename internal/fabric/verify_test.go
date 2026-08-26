package fabric_test

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-154/internal/fabric"
	"github.com/wyw14/cry-154/internal/model"
	"github.com/wyw14/cry-154/internal/tension"
)

type runCommitter struct {
	snapshot model.RunSnapshot
}

func (committer *runCommitter) CommitCutover(_ context.Context, rollID string) (model.RunSnapshot, error) {
	committer.snapshot.RollID = rollID
	committer.snapshot.Generation++
	committer.snapshot.Stage = model.StageThreading
	committer.snapshot.UpdatedAt = time.Now().UTC()
	return committer.snapshot, nil
}

func TestFabricCutoverDoesNotWaitForTensionUnderRunLock(t *testing.T) {
	now := time.Now().UTC()
	snapshot := model.RunSnapshot{RunID: model.NewID(), RollID: "roll-1", Generation: 1, Stage: model.StageCutover, StartedAt: now, UpdatedAt: now}
	state := fabric.NewState()
	ledger := fabric.NewLedger()
	tensionState := tension.NewState(18)
	tensionIntegration := tension.NewIntegration(tension.NewController(tensionState))
	committer := &runCommitter{snapshot: snapshot}
	coordinator := fabric.NewCoordinator(state, ledger, tensionIntegration, committer)
	if _, err := coordinator.Start(snapshot); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	updated, err := coordinator.Cutover(ctx, snapshot, "roll-2")
	if err != nil {
		t.Fatalf("cutover did not converge: %v", err)
	}
	if updated.RollID != "roll-2" {
		t.Fatalf("wrong roll after cutover: %#v", updated)
	}
}
