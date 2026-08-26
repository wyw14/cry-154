package vision

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

func TestVisionTimeoutCannotStrandWorkerOnResultSend(t *testing.T) {
	coordinator := NewCoordinator(2, func(ctx context.Context, frame model.VisionFrame) (Analysis, error) {
		select {
		case <-ctx.Done():
			return Analysis{}, ctx.Err()
		case <-time.After(15 * time.Millisecond):
			return DefaultAnalyzer(context.Background(), frame)
		}
	})
	for index := 0; index < 2; index++ {
		ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
		_, err := coordinator.Analyze(ctx, model.VisionFrame{ID: model.NewID(), Brightness: 1})
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected deadline, got %v", err)
		}
	}
	time.Sleep(40 * time.Millisecond)
	active, finished, capacity := coordinator.Stats()
	if active != 0 || finished != 2 || capacity != 2 {
		t.Fatalf("workers did not return to pool: active=%d finished=%d capacity=%d", active, finished, capacity)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := coordinator.Analyze(ctx, model.VisionFrame{ID: model.NewID(), Brightness: 1}); err != nil {
		t.Fatalf("worker pool remained unavailable: %v", err)
	}
}
