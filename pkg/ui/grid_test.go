package ui

import (
	"math"
	"testing"
)

// TestGridInit verifies MagnitudeGrid initialization
func TestGridInit(t *testing.T) {
	grid := NewGrid()

	if grid == nil {
		t.Fatal("NewGrid returned nil")
	}

	// All cells should initialize to -40 dB (noise floor)
	noiseFloor := float32(-40)
	for octave := 0; octave < 8; octave++ {
		for note := 0; note < 12; note++ {
			mag := grid.GetCell(octave, note)
			if math.Abs(float64(mag-noiseFloor)) > 0.01 {
				t.Errorf("cell [%d][%d] = %.2f dB, want %.2f dB", octave, note, mag, noiseFloor)
			}
		}
	}
}

// TestGridDimensions verifies correct grid structure
func TestGridDimensions(t *testing.T) {
	grid := NewGrid()

	// Test valid access
	for octave := 0; octave < 8; octave++ {
		for note := 0; note < 12; note++ {
			_ = grid.GetCell(octave, note) // Should not panic
		}
	}
}

// TestGridSetCell verifies cell updates
func TestGridSetCell(t *testing.T) {
	tests := []struct {
		name      string
		octave    int
		note      int
		magnitude float32
	}{
		{
			name:      "low note",
			octave:    0,
			note:      0,
			magnitude: -20.0,
		},
		{
			name:      "high note",
			octave:    7,
			note:      11,
			magnitude: 30.0,
		},
		{
			name:      "middle",
			octave:    4,
			note:      9,
			magnitude: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grid := NewGrid()
			grid.SetCell(tt.octave, tt.note, tt.magnitude)

			got := grid.GetCell(tt.octave, tt.note)
			if math.Abs(float64(got-tt.magnitude)) > 0.01 {
				t.Errorf("GetCell = %.2f, want %.2f", got, tt.magnitude)
			}
		})
	}
}

// TestGridUpdateFromBins verifies grid population from FFT bins
func TestGridUpdateFromBins(t *testing.T) {
	grid := NewGrid()

	// Create mock FFT bins and bin-to-note mapping
	numBins := 2048
	bins := make([]float32, numBins)
	binToNote := make([]int, numBins)

	// Put peak at bin corresponding to A4 (semitone 48 = octave 4, note 9)
	// Assuming bin ~41 maps to A4
	peakBin := 41
	bins[peakBin] = 10.0 // 10 dB

	// Create a simple mapping: most bins map to their octave-weighted semitone
	for i := 0; i < numBins; i++ {
		// Simplified: higher bins → higher notes
		binToNote[i] = (i * 96) / numBins // Spread bins across 96 semitones
	}

	grid.UpdateFromBins(bins, binToNote)

	// Find peak in grid
	maxMag := float32(-math.MaxFloat32)
	maxOctave := -1

	for octave := 0; octave < 8; octave++ {
		for note := 0; note < 12; note++ {
			mag := grid.GetCell(octave, note)
			if mag > maxMag {
				maxMag = mag
				maxOctave = octave
			}
		}
	}

	if maxOctave < 0 {
		t.Fatal("no energy in grid after UpdateFromBins")
	}

	if maxMag <= -40 {
		t.Errorf("max magnitude %.2f dB, expected > -40 dB", maxMag)
	}
}
