package vision

import (
	"context"
	"errors"
	"sync"

	"github.com/wyw14/cry-154/internal/model"
)

var ErrNoWorker = errors.New("no worker available")

type Analysis struct {
	FrameID    model.ID `json:"frame_id"`
	Grade      string   `json:"grade"`
	Defects    []string `json:"defects"`
	Brightness float64  `json:"brightness"`
}

type Analyzer func(context.Context, model.VisionFrame) (Analysis, error)

type Coordinator struct {
	capacity chan struct{}
	analyzer Analyzer
	mu       sync.Mutex
	active   int
	finished uint64
}

func NewCoordinator(workers int, analyzer Analyzer) *Coordinator {
	if workers < 1 {
		workers = 1
	}
	if analyzer == nil {
		analyzer = DefaultAnalyzer
	}
	return &Coordinator{capacity: make(chan struct{}, workers), analyzer: analyzer}
}

func DefaultAnalyzer(ctx context.Context, frame model.VisionFrame) (Analysis, error) {
	if err := ctx.Err(); err != nil {
		return Analysis{}, err
	}
	grade := "A"
	if len(frame.Defects) > 0 || frame.Brightness < 0.8 {
		grade = "B"
	}
	return Analysis{FrameID: frame.ID, Grade: grade, Defects: append([]string(nil), frame.Defects...), Brightness: frame.Brightness}, nil
}

func (coordinator *Coordinator) Analyze(ctx context.Context, frame model.VisionFrame) (Analysis, error) {
	select {
	case coordinator.capacity <- struct{}{}:
	case <-ctx.Done():
		return Analysis{}, ctx.Err()
	default:
		return Analysis{}, ErrNoWorker
	}
	coordinator.mu.Lock()
	coordinator.active++
	coordinator.mu.Unlock()
	result := make(chan struct {
		analysis Analysis
		err      error
	}, 1)
	go func() {
		analysis, err := coordinator.analyzer(context.WithoutCancel(ctx), model.CloneFrame(frame))
		// The caller may have timed out and stopped reading. Use a non-blocking
		// send so the goroutine never gets stuck delivering a result nobody will
		// consume; otherwise the worker slot would leak and active would grow
		// without bound, eventually starving all new frames with ErrNoWorker.
		select {
		case result <- struct {
			analysis Analysis
			err      error
		}{analysis: analysis, err: err}:
		default:
		}
		<-coordinator.capacity
		coordinator.mu.Lock()
		coordinator.active--
		coordinator.finished++
		coordinator.mu.Unlock()
	}()
	select {
	case <-ctx.Done():
		return Analysis{}, ctx.Err()
	case completed := <-result:
		return completed.analysis, completed.err
	}
}

func (coordinator *Coordinator) Stats() (int, uint64, int) {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	return coordinator.active, coordinator.finished, cap(coordinator.capacity)
}
