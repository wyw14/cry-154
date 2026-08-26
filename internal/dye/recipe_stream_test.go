package dye

import (
	"errors"
	"io"
	"testing"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

// Regression: when a producer encounters an illegal material, the encode
// failure must propagate to the read end of the pipe. Previously the writer
// goroutine returned without closing the pipe, leaving the decoder blocked
// forever on a read whose producer had already died.
func TestStreamRecipeRejectedMaterialUnblocks(t *testing.T) {
	recipe := model.Recipe{
		ID: "r",
		Materials: []model.Material{
			{Code: "dye-blue", PlannedLiters: 12, Concentration: 0.8},
			{Code: "reject", PlannedLiters: 8, Concentration: 0.5},
		},
	}
	stream := StreamRecipe(recipe)
	done := make(chan error, 1)
	go func() {
		_, err := DecodeRecipe(stream)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected error from rejected material, got nil")
		}
		if !errors.Is(err, model.ErrInvalidMaterial) {
			t.Fatalf("expected ErrInvalidMaterial, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("DecodeRecipe blocked forever: producer abandoned the pipe without closing with error")
	}
}

func TestStreamRecipeValidMaterials(t *testing.T) {
	recipe := model.Recipe{
		ID: "r",
		Materials: []model.Material{
			{Code: "dye-blue", PlannedLiters: 12, Concentration: 0.8},
			{Code: "salt", PlannedLiters: 8, Concentration: 0.5},
		},
	}
	stream := StreamRecipe(recipe)
	materials, err := DecodeRecipe(stream)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(materials) != 2 {
		t.Fatalf("expected 2 materials, got %d", len(materials))
	}
}

func TestStreamRecipeIsReadCloser(t *testing.T) {
	var rc io.ReadCloser = StreamRecipe(model.Recipe{
		ID: "r",
		Materials: []model.Material{{Code: "a", PlannedLiters: 1, Concentration: 1}},
	})
	if err := rc.Close(); err != nil {
		t.Fatalf("close failed: %v", err)
	}
}
