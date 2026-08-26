package run_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wyw14/cry-154/internal/model"
	"github.com/wyw14/cry-154/internal/service"
)

func postJSON(t *testing.T, url string, payload interface{}) *http.Response {
	t.Helper()
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.Post(url, "application/json", bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func readSnapshot(t *testing.T, url string) model.RunSnapshot {
	t.Helper()
	response, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var snapshot model.RunSnapshot
	if err := json.NewDecoder(response.Body).Decode(&snapshot); err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func TestRunSnapshotVersionPublishesAfterCompositeStateCommit(t *testing.T) {
	system, err := service.NewSystem(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(system.API)
	defer server.Close()
	response := postJSON(t, server.URL+"/api/operations", map[string]string{"roll_id": "roll-1", "recipe_id": "standard-blue"})
	response.Body.Close()
	for _, stage := range []model.Stage{model.StageDyeing, model.StageWashing, model.StageDrying, model.StageStentering, model.StageCutover} {
		response = postJSON(t, server.URL+"/api/operations/advance", map[string]model.Stage{"stage": stage})
		response.Body.Close()
	}
	before := readSnapshot(t, server.URL+"/api/operations")
	done := make(chan struct{})
	go func() {
		response := postJSON(t, server.URL+"/api/operations/cutover", map[string]string{"roll_id": "roll-2"})
		response.Body.Close()
		close(done)
	}()
	deadline := time.After(200 * time.Millisecond)
	for {
		select {
		case <-done:
			after := readSnapshot(t, server.URL+"/api/operations")
			if after.RollID != "roll-2" || after.Version <= before.Version {
				t.Fatalf("cutover did not publish final state: before=%#v after=%#v", before, after)
			}
			return
		case <-deadline:
			t.Fatal("cutover did not finish")
		default:
			current := readSnapshot(t, server.URL+"/api/operations")
			if current.Version > before.Version && current.RollID == before.RollID {
				t.Fatalf("new version exposed old roll: before=%#v current=%#v", before, current)
			}
		}
	}
}
