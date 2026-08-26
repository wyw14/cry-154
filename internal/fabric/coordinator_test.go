package fabric

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

// recordingTension drives PrepareCutover exactly like the real tension
// controller: it runs the supplied callback on a separate goroutine and
// returns only once the callback has produced its result. Before the fix the
// callback had to re-acquire the coordinator mutex that Cutover held across the
// whole call, so this combination deadlocked forever.
type recordingTension struct {
	t      *testing.T
	mu     sync.Mutex
	calls  int
	result error
}

func (r *recordingTension) PrepareCutover(ctx context.Context, nextRoll string, callback func() error) error {
	if nextRoll == "" {
		return errors.New("next roll is required")
	}
	r.mu.Lock()
	r.calls++
	r.mu.Unlock()
	done := make(chan error, 1)
	go func() {
		done <- callback()
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}

func (r *recordingTension) callsCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calls
}

// stubCommitter satisfies RunCommitter so Cutover does not need a full run stack.
type stubCommitter struct {
	roll string
}

func (s *stubCommitter) CommitCutover(ctx context.Context, roll string) (model.RunSnapshot, error) {
	s.roll = roll
	return model.RunSnapshot{RunID: "run-2", Generation: 2, RollID: roll, Stage: model.StageThreading}, nil
}

func newCutoverCoordinator(tension TensionExecutor) *Coordinator {
	return NewCoordinator(NewState(), NewLedger(), tension, &stubCommitter{})
}

// TestCutoverDoesNotDeadlock is the regression test for the "lock held while
// waiting on external control result" deadlock. With the bug present Cutover
// held coordinator.mu across PrepareCutover, while the tension callback (run on
// a separate goroutine by PrepareCutover) blocked forever trying to acquire
// that same mutex, making the whole cutover hang permanently.
func TestCutoverDoesNotDeadlock(t *testing.T) {
	tension := &recordingTension{t: t}
	coordinator := newCutoverCoordinator(tension)

	snapshot := model.RunSnapshot{
		RunID:      "run-1",
		Generation: 1,
		RollID:     "roll-A",
		Stage:      model.StageThreading,
		StartedAt:  time.Now().Add(-time.Minute).UTC(),
		UpdatedAt:  time.Now().UTC(),
	}
	if _, err := coordinator.Start(snapshot); err != nil {
		t.Fatalf("start: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		_, err := coordinator.Cutover(ctx, snapshot, "roll-B")
		done <- err
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("cutover returned error: %v", err)
		}
	case <-ctx.Done():
		t.Fatalf("cutover deadlocked: never completed within timeout")
	}

	if tension.callsCount() != 1 {
		t.Fatalf("expected PrepareCutover to be called once, got %d", tension.callsCount())
	}
	// fabric state must reflect the completed cutover to roll-B.
	roll, generation, _, pending := coordinator.state.Snapshot()
	if roll != "roll-B" || generation != 2 || pending != "" {
		t.Fatalf("cutover did not complete fabric state: roll=%q gen=%d pending=%q", roll, generation, pending)
	}
}

// TestCutoverPropagatesCallbackError ensures a failing tension callback still
// surfaces its error instead of hanging.
func TestCutoverPropagatesCallbackError(t *testing.T) {
	tension := &recordingTension{result: errors.New("tension unstable")}
	coordinator := newCutoverCoordinator(tension)

	// Wrap PrepareCutover so it injects the configured error after the callback runs.
	coordinator.tension = &failingTension{recordingTension: tension}

	snapshot := model.RunSnapshot{
		RunID:      "run-1",
		Generation: 1,
		RollID:     "roll-A",
		Stage:      model.StageThreading,
		StartedAt:  time.Now().Add(-time.Minute).UTC(),
		UpdatedAt:  time.Now().UTC(),
	}
	if _, err := coordinator.Start(snapshot); err != nil {
		t.Fatalf("start: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := coordinator.Cutover(ctx, snapshot, "roll-B")
	if err == nil {
		t.Fatalf("expected cutover to surface callback error, got nil")
	}
}

type failingTension struct {
	*recordingTension
}

func (f *failingTension) PrepareCutover(ctx context.Context, nextRoll string, callback func() error) error {
	wrapped := func() error {
		_ = callback()
		return f.recordingTension.result
	}
	return f.recordingTension.PrepareCutover(ctx, nextRoll, wrapped)
}
