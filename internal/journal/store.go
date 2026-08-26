package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/wyw14/cry-154/internal/model"
)

type Store struct {
	mu       sync.Mutex
	path     string
	sequence uint64
}

func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("journal path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	store := &Store{path: path}
	events, err := store.List(model.ID(""))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	for _, event := range events {
		if event.Sequence > store.sequence {
			store.sequence = event.Sequence
		}
	}
	return store, nil
}

func (store *Store) Append(runID model.ID, kind string, payload interface{}) (Event, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.sequence++
	event, err := NewEvent(runID, store.sequence, kind, payload)
	if err != nil {
		store.sequence--
		return Event{}, err
	}
	file, err := os.OpenFile(store.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		store.sequence--
		return Event{}, err
	}
	encoder := json.NewEncoder(file)
	if err := encoder.Encode(event); err != nil {
		file.Close()
		store.sequence--
		return Event{}, err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		store.sequence--
		return Event{}, err
	}
	if err := file.Close(); err != nil {
		store.sequence--
		return Event{}, err
	}
	return event, nil
}

func (store *Store) List(runID model.ID) ([]Event, error) {
	file, err := os.Open(store.path)
	if errors.Is(err, os.ErrNotExist) {
		return []Event{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	result := make([]Event, 0)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		var event Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, err
		}
		if runID == "" || event.RunID == runID {
			result = append(result, event)
		}
	}
	return result, scanner.Err()
}

func (store *Store) Path() string {
	return store.path
}
