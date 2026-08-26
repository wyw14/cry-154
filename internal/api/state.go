package api

import (
	"sync"

	"github.com/wyw14/cry-154/internal/model"
	"github.com/wyw14/cry-154/internal/quality"
)

type State struct {
	mu         sync.RWMutex
	equipment  []model.Equipment
	exportPath string
	exportOpen func(string) (quality.CommitWriter, error)
}

func NewState(exportPath string) *State {
	state := &State{equipment: make([]model.Equipment, 0), exportPath: exportPath}
	state.SetExportWriter(func(path string) (quality.CommitWriter, error) { return quality.OpenFileCommitWriter(path) })
	return state
}

func (state *State) SetEquipment(items []model.Equipment) {
	state.mu.Lock()
	state.equipment = model.CloneEquipment(items)
	state.mu.Unlock()
}

func (state *State) Equipment() []model.Equipment {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return model.CloneEquipment(state.equipment)
}

func (state *State) ExportWriter() (quality.CommitWriter, error) {
	state.mu.RLock()
	opener := state.exportOpen
	path := state.exportPath
	state.mu.RUnlock()
	return opener(path)
}

func (state *State) SetExportWriter(opener func(string) (quality.CommitWriter, error)) {
	state.mu.Lock()
	state.exportOpen = opener
	state.mu.Unlock()
}

func (state *State) ExportPath() string {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return state.exportPath
}
