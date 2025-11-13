package analysis

import (
	"math"
	"testing"
)

// TestMagnitudeToDb verifies dB conversion (20*log10(mag))
func TestMagnitudeToDb(t *testing.T) {
	tests := []struct {
		name      string
		magnitude float32
		wantDb    float32
		tolerance float32
	}{
		{
			name:      "magnitude 1.0 = 0 dB",
			magnitude: 1.0,
			wantDb:    0.0,
			tolerance: 0.01,
		},
		{
			name:      "magnitude 10 = 20 dB",
			magnitude: 10.0,
			wantDb:    20.0,
			tolerance: 0.1,
		},
		{
			name:      "magnitude 0.1 = -20 dB",
			magnitude: 0.1,
			wantDb:    -20.0,
			tolerance: 0.1,
		},
		{
			name:      "magnitude 0.001 = -60 dB",
			magnitude: 0.001,
			wantDb:    -60.0,
			tolerance: 0.1,
		},
		{
			name:      "zero magnitude (handle log edge case)",
			magnitude: 0.0,
			wantDb:    -math.MaxFloat32, // Should return minimum float
			tolerance: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MagnitudeToDb(tt.magnitude)

			// Special case for zero
			if tt.magnitude == 0.0 {
				if math.IsInf(float64(got), -1) || got < -300 {
					// Acceptable: either -Inf or very negative value
					return
				}
				t.Errorf("MagnitudeToDb(0) = %v, want -Inf or < -300", got)
				return
			}

			if math.Abs(float64(got-tt.wantDb)) > float64(tt.tolerance) {
				t.Errorf("MagnitudeToDb(%v) = %v dB, want %v dB", tt.magnitude, got, tt.wantDb)
			}
		})
	}
}

// TestApplyNoiseFloor verifies noise floor clamping
func TestApplyNoiseFloor(t *testing.T) {
	tests := []struct {
		name       string
		input      []float32
		noiseFloor float32
		want       []float32
	}{
		{
			name:       "clamp below noise floor",
			input:      []float32{-50, -40, -30, -10, 0, 20},
			noiseFloor: -40.0,
			want:       []float32{-40, -40, -30, -10, 0, 20},
		},
		{
			name:       "all above floor",
			input:      []float32{-30, -20, -10, 0, 10},
			noiseFloor: -40.0,
			want:       []float32{-30, -20, -10, 0, 10},
		},
		{
			name:       "all below floor",
			input:      []float32{-80, -60, -50},
			noiseFloor: -40.0,
			want:       []float32{-40, -40, -40},
		},
		{
			name:       "empty array",
			input:      []float32{},
			noiseFloor: -40.0,
			want:       []float32{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := make([]float32, len(tt.input))
			copy(input, tt.input)

			got := ApplyNoiseFloor(input, tt.noiseFloor)

			if len(got) != len(tt.want) {
				t.Errorf("length = %d, want %d", len(got), len(tt.want))
				return
			}

			for i, v := range got {
				if math.Abs(float64(v-tt.want[i])) > 0.01 {
					t.Errorf("element [%d] = %v, want %v", i, v, tt.want[i])
				}
			}
		})
	}
}
