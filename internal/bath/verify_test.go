package bath_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-154/internal/bath"
	"github.com/wyw14/cry-154/internal/model"
)

func TestRecipePipePropagatesEncoderFailureToBathController(t *testing.T) {
	state := bath.NewState()
	controller := bath.NewController(state)
	coordinator := bath.NewCoordinator(controller, nil)
	recipe := model.Recipe{Materials: []model.Material{{Code: "base", PlannedLiters: 1, Concentration: 1}, {Code: "reject", PlannedLiters: 1, Concentration: 1}}}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	started := time.Now()
	err := coordinator.LoadRecipe(ctx, model.NewID(), recipe)
	if !errors.Is(err, model.ErrInvalidMaterial) {
		t.Fatalf("expected encoder failure identity, got %v", err)
	}
	if time.Since(started) > 80*time.Millisecond {
		t.Fatalf("reader waited for context instead of pipe error")
	}
}
