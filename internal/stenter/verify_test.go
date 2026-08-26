package stenter_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wyw14/cry-154/internal/model"
	"github.com/wyw14/cry-154/internal/service"
)

func TestStenterPreviewCannotResliceApprovedZoneSettings(t *testing.T) {
	system, err := service.NewSystem(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(system.API)
	defer server.Close()
	response, err := http.Get(server.URL + "/api/stenter/preview?disabled=2")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	response, err = http.Get(server.URL + "/api/stenter/recipe")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var recipe model.Recipe
	if err := json.NewDecoder(response.Body).Decode(&recipe); err != nil {
		t.Fatal(err)
	}
	if len(recipe.Zones) != 3 || recipe.Zones[0].Number != 1 || recipe.Zones[1].Number != 2 || recipe.Zones[2].Number != 3 {
		t.Fatalf("preview mutated approved zones: %#v", recipe.Zones)
	}
}
