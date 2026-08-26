package model

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidRecipe   = errors.New("invalid recipe")
	ErrInvalidMaterial = errors.New("invalid material")
	ErrInvalidStage    = errors.New("invalid run stage")
	ErrStopped         = errors.New("run stopped")
	ErrStaleGeneration = errors.New("stale run generation")
)

func ValidateRecipe(recipe Recipe) error {
	if recipe.ID == "" || len(recipe.Materials) == 0 {
		return ErrInvalidRecipe
	}
	if recipe.DryerTarget < 20 || recipe.DryerTarget > 240 {
		return fmt.Errorf("%w: dryer target %.1f", ErrInvalidRecipe, recipe.DryerTarget)
	}
	for _, material := range recipe.Materials {
		if err := ValidateMaterial(material); err != nil {
			return err
		}
	}
	for index, zone := range recipe.Zones {
		if zone.Number != index+1 || zone.Temperature < 20 || zone.Temperature > 240 {
			return fmt.Errorf("%w: zone %d", ErrInvalidRecipe, zone.Number)
		}
	}
	return nil
}

func ValidateMaterial(material Material) error {
	if material.Code == "" || material.PlannedLiters <= 0 || material.Concentration <= 0 {
		return fmt.Errorf("%w: %s", ErrInvalidMaterial, material.Code)
	}
	return nil
}

func CanTransition(from, to Stage) bool {
	allowed := map[Stage][]Stage{
		StageThreading:  {StageDyeing, StageStopped},
		StageDyeing:     {StageWashing, StageDrying, StageStopped},
		StageWashing:    {StageDrying, StageStopped},
		StageDrying:     {StageStentering, StageStopped},
		StageStentering: {StageCutover, StageStopped},
		StageCutover:    {StageThreading, StageStopped},
		StageStopped:    {},
	}
	for _, candidate := range allowed[from] {
		if candidate == to {
			return true
		}
	}
	return false
}

func ValidateTransition(from, to Stage) error {
	if !CanTransition(from, to) {
		return fmt.Errorf("%w: %s to %s", ErrInvalidStage, from, to)
	}
	return nil
}
