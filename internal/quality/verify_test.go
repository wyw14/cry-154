package quality_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wyw14/cry-154/internal/service"
)

func TestQualityQueryDeadlineCannotCancelSharedVisionClient(t *testing.T) {
	system, err := service.NewSystem(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(system.API)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/quality/history?delay_ms=500", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = http.DefaultClient.Do(request)
	cancel()
	time.Sleep(20 * time.Millisecond)
	response, err := http.Get(server.URL + "/api/vision/status")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var status struct {
		Active bool `json:"active"`
	}
	if err := json.NewDecoder(response.Body).Decode(&status); err != nil {
		t.Fatal(err)
	}
	if !status.Active {
		t.Fatal("short quality query canceled shared vision lifetime")
	}
}
