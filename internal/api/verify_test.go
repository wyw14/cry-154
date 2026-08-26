package api_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wyw14/cry-154/internal/model"
	"github.com/wyw14/cry-154/internal/service"
)

func TestStatusStreamSerializesConcurrentUpdateWriters(t *testing.T) {
	system, err := service.NewSystem(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(system.API)
	defer server.Close()
	response, err := http.Get(server.URL + "/api/stream")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	snapshot, err := system.Start(context.Background(), "roll-stream")
	if err != nil {
		t.Fatal(err)
	}
	_, err = system.CaptureFrame(context.Background(), model.VisionFrame{ID: model.NewID(), RunID: snapshot.RunID, RollID: snapshot.RollID, Meter: 1, Brightness: 1})
	if err != nil {
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(response.Body)
	seen := map[string]bool{}
	for scanner.Scan() {
		var update model.StatusUpdate
		if err := json.Unmarshal(scanner.Bytes(), &update); err != nil {
			t.Fatalf("corrupt stream frame %q: %v", scanner.Text(), err)
		}
		seen[update.Kind] = true
		if seen["tension"] && seen["quality"] {
			break
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if !seen["tension"] || !seen["quality"] || len(seen) != 2 {
		t.Fatalf("unexpected frames: %#v", seen)
	}
}
