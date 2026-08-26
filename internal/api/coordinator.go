package api

import (
	"context"
	"encoding/json"
	"io"
	"sync"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

type StreamCoordinator struct {
	mu       sync.Mutex
	sequence uint64
}

func NewStreamCoordinator() *StreamCoordinator {
	return &StreamCoordinator{}
}

func (coordinator *StreamCoordinator) Stream(ctx context.Context, writer io.Writer, sources ...<-chan model.StatusUpdate) error {
	merged := make(chan model.StatusUpdate, 32)
	var workers sync.WaitGroup
	for _, source := range sources {
		workers.Add(1)
		go func(input <-chan model.StatusUpdate) {
			defer workers.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case update, ok := <-input:
					if !ok {
						return
					}
					merged <- update
				}
			}
		}(source)
	}
	go func() {
		workers.Wait()
		close(merged)
	}()
	encoder := json.NewEncoder(writer)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case update, ok := <-merged:
			if !ok {
				return nil
			}
			coordinator.mu.Lock()
			coordinator.sequence++
			update.Sequence = coordinator.sequence
			if update.CreatedAt.IsZero() {
				update.CreatedAt = time.Now().UTC()
			}
			err := encoder.Encode(update)
			coordinator.mu.Unlock()
			if err != nil {
				return err
			}
			if flusher, ok := writer.(interface{ Flush() }); ok {
				flusher.Flush()
			}
		}
	}
}

func (coordinator *StreamCoordinator) Sequence() uint64 {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	return coordinator.sequence
}

type FragmentWriter struct {
	Writer io.Writer
	Delay  time.Duration
}

func (writer FragmentWriter) Write(payload []byte) (int, error) {
	total := 0
	for _, value := range payload {
		count, err := writer.Writer.Write([]byte{value})
		total += count
		if err != nil {
			return total, err
		}
		if writer.Delay > 0 {
			time.Sleep(writer.Delay)
		}
	}
	return total, nil
}

func (writer FragmentWriter) Flush() {
	if flusher, ok := writer.Writer.(interface{ Flush() }); ok {
		flusher.Flush()
	}
}
