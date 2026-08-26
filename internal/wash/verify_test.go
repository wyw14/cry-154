package wash

import (
	"context"
	"testing"

	"github.com/wyw14/cry-154/internal/model"
)

func TestNoWashRecipeDoesNotExecuteTypedNilStep(t *testing.T) {
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("optional wash step panicked: %v", recovered)
		}
	}()
	state := NewState()
	coordinator := NewCoordinator(state, nil)
	if err := coordinator.Execute(context.Background(), model.NewID(), 0); err != nil {
		t.Fatalf("no-wash recipe failed: %v", err)
	}
	status := coordinator.Status()
	if status["requested"].(int) != 0 || status["running"].(bool) {
		t.Fatalf("no-wash recipe created side effects: %#v", status)
	}
}
