package analysis

import "math"

// MagnitudeToDb converts magnitude to decibels using the formula: 20 * log10(magnitude).
// Handles the edge case where magnitude is 0 by returning negative infinity.
func MagnitudeToDb(magnitude float32) float32 {
	if magnitude <= 0 {
		return float32(math.Inf(-1))
	}
	return 20 * float32(math.Log10(float64(magnitude)))
}

// ApplyNoiseFloor clamps all dB values below the noise floor threshold to the floor value.
// This suppresses system noise below a specified dB level.
// Modifies the input slice in-place and returns it.
func ApplyNoiseFloor(dbArray []float32, floor float32) []float32 {
	for i := range dbArray {
		if dbArray[i] < floor {
			dbArray[i] = floor
		}
	}
	return dbArray
}
