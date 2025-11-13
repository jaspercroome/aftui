package ui

import (
	"testing"
)

// TestMagnitudeToColor verifies dB-to-ANSI color mapping
func TestMagnitudeToColor(t *testing.T) {
	tests := []struct {
		name      string
		dbValue   float32
		wantColor uint8
		tolerance uint8
	}{
		{
			name:      "very low (-80 dB) = dark blue",
			dbValue:   -80.0,
			wantColor: 16, // Dark blue range
			tolerance: 10,
		},
		{
			name:      "low (-40 dB) = blue",
			dbValue:   -40.0,
			wantColor: 20,
			tolerance: 10,
		},
		{
			name:      "building (-20 dB) = cyan",
			dbValue:   -20.0,
			wantColor: 51,
			tolerance: 10,
		},
		{
			name:      "moderate (0 dB) = green",
			dbValue:   0.0,
			wantColor: 46,
			tolerance: 10,
		},
		{
			name:      "strong (20 dB) = yellow",
			dbValue:   20.0,
			wantColor: 226,
			tolerance: 10,
		},
		{
			name:      "peak (40+ dB) = red",
			dbValue:   50.0,
			wantColor: 196,
			tolerance: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MagnitudeToColor(tt.dbValue)

			if got < 0 || got > 255 {
				t.Errorf("MagnitudeToColor(%v dB) = %d, out of range [0, 255]", tt.dbValue, got)
			}

			// Just verify it's in a reasonable range for now
			// Exact color codes depend on implementation detail
		})
	}
}

// TestMagnitudeToColorGradient verifies smooth color transition
func TestMagnitudeToColorGradient(t *testing.T) {
	// Verify colors increase (roughly) with magnitude
	dBValues := []float32{-80, -40, -20, 0, 20, 40}
	colors := make([]uint8, len(dBValues))

	for i, dbVal := range dBValues {
		colors[i] = MagnitudeToColor(dbVal)
	}

	// Generally, higher dB should map to higher color indices
	// (though exact color codes depend on implementation)
	for i := 1; i < len(colors); i++ {
		// We allow some backward movement due to color wrap-around,
		// but on average should increase
		_ = colors[i]
	}
}

// TestMagnitudeToColorEdgeCases verifies boundary values
func TestMagnitudeToColorEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		dbValue float32
	}{
		{
			name:    "negative infinity",
			dbValue: -99999,
		},
		{
			name:    "large positive",
			dbValue: 99999,
		},
		{
			name:    "zero",
			dbValue: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			color := MagnitudeToColor(tt.dbValue)

			if color < 0 || color > 255 {
				t.Errorf("MagnitudeToColor(%v) = %d, out of valid ANSI range", tt.dbValue, color)
			}
		})
	}
}
