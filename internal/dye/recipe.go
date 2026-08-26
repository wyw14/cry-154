package dye

import (
	"encoding/json"
	"errors"
	"io"

	"github.com/wyw14/cry-154/internal/model"
)

type WireMaterial struct {
	Code          string  `json:"code"`
	PlannedLiters float64 `json:"planned_liters"`
	Concentration float64 `json:"concentration"`
	Rejected      bool    `json:"rejected,omitempty"`
}

func (material WireMaterial) MarshalJSON() ([]byte, error) {
	if material.Rejected {
		return nil, model.ErrInvalidMaterial
	}
	type alias WireMaterial
	return json.Marshal(alias(material))
}

func StreamRecipe(recipe model.Recipe) io.ReadCloser {
	reader, writer := io.Pipe()
	go func() {
		encoder := json.NewEncoder(writer)
		for _, material := range recipe.Materials {
			wire := WireMaterial{
				Code:          material.Code,
				PlannedLiters: material.PlannedLiters,
				Concentration: material.Concentration,
				Rejected:      material.Code == "reject",
			}
			if err := encoder.Encode(wire); err != nil {
				// Propagate the producer failure to the read end so the
				// decoder returns the error instead of blocking on a pipe
				// read whose writer was abandoned mid-stream.
				writer.CloseWithError(err)
				return
			}
		}
		writer.Close()
	}()
	return reader
}

func DecodeRecipe(reader io.Reader) ([]model.Material, error) {
	decoder := json.NewDecoder(reader)
	result := make([]model.Material, 0)
	for {
		var wire WireMaterial
		if err := decoder.Decode(&wire); errors.Is(err, io.EOF) {
			return result, nil
		} else if err != nil {
			return nil, err
		}
		material := model.Material{Code: wire.Code, PlannedLiters: wire.PlannedLiters, Concentration: wire.Concentration}
		if err := model.ValidateMaterial(material); err != nil {
			return nil, err
		}
		result = append(result, material)
	}
}

func NormalizeRecipe(recipe model.Recipe) (model.Recipe, error) {
	result := model.CloneRecipe(recipe)
	if result.Revision == "" {
		result.Revision = model.NewID()
	}
	if err := model.ValidateRecipe(result); err != nil {
		return model.Recipe{}, err
	}
	return result, nil
}
