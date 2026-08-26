package utility_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wyw14/cry-154/internal/service"
)

func TestUtilityAggregatePreservesSteamAndWaterFailureIdentity(t *testing.T) {
	system, err := service.NewSystem(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	system.Utility.SetConditions(false, 0.5, 5)
	server := httptest.NewServer(system.API)
	defer server.Close()
	response, err := http.Get(server.URL + "/api/interlocks")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var payload struct {
		Actions []string `json:"actions"`
		Error   string   `json:"error"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, action := range payload.Actions {
		seen[action] = true
	}
	if !seen["slow_stenter"] || !seen["protect_wash"] {
		t.Fatalf("aggregate lost failure identity: %#v, %s", payload.Actions, payload.Error)
	}
}
