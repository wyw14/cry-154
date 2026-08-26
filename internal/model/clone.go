package model

func CloneRecipe(input Recipe) Recipe {
	result := input
	result.Materials = append([]Material(nil), input.Materials...)
	result.Zones = append([]Zone(nil), input.Zones...)
	return result
}

func CloneFrame(input VisionFrame) VisionFrame {
	result := input
	result.Defects = append([]string(nil), input.Defects...)
	return result
}

func CloneSegment(input QualitySegment) QualitySegment {
	result := input
	result.Defects = append([]string(nil), input.Defects...)
	return result
}

func CloneSegments(input []QualitySegment) []QualitySegment {
	result := make([]QualitySegment, len(input))
	for index := range input {
		result[index] = CloneSegment(input[index])
	}
	return result
}

func CloneEquipment(input []Equipment) []Equipment {
	return append([]Equipment(nil), input...)
}

func CloneIntervals(input []Interval) []Interval {
	return append([]Interval(nil), input...)
}
