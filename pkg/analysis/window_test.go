package analysis

import (
	"math"
	"testing"
)

// TestHannWindow verifies Hann window coefficients match expected values
func TestHannWindow(t *testing.T) {
	tests := []struct {
		name          string
		size          int
		wantZero      float32 // First and last values should be 0
		peakTolerance float64 // Tolerance for peak value (varies with window size)
	}{
		{
			name:          "FFT window size",
			size:          4096,
			wantZero:      0.0,
			peakTolerance: 0.01,
		},
		{
			name:          "Small window",
			size:          8,
			wantZero:      0.0,
			peakTolerance: 0.05, // Smaller windows have less precision
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			window := HannWindow(tt.size)

			if len(window) != tt.size {
				t.Errorf("window length = %d, want %d", len(window), tt.size)
			}

			// First and last should be ~0
			if math.Abs(float64(window[0])) > 1e-6 || math.Abs(float64(window[len(window)-1])) > 1e-6 {
				t.Errorf("endpoints not zero: first=%v, last=%v", window[0], window[len(window)-1])
			}

			// Peak should be close to 1.0 (for symmetric Hann, peak is 1.0)
			maxVal := float32(0)
			for _, v := range window {
				if v > maxVal {
					maxVal = v
				}
			}
			if math.Abs(float64(maxVal-1.0)) > tt.peakTolerance {
				t.Errorf("peak value = %v, want ~1.0 (tolerance %v)", maxVal, tt.peakTolerance)
			}
		})
	}
}

// TestApplyWindow verifies window application (in-place multiply)
func TestApplyWindow(t *testing.T) {
	tests := []struct {
		name     string
		signal   []float32
		wantZero bool // Should first/last be ~0 after windowing
	}{
		{
			name:     "signal with window",
			signal:   []float32{1, 1, 1, 1, 1, 1},
			wantZero: true,
		},
		{
			name:     "constant signal",
			signal:   []float32{5, 5, 5, 5, 5, 5},
			wantZero: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			window := HannWindow(len(tt.signal))
			original := make([]float32, len(tt.signal))
			copy(original, tt.signal)

			ApplyWindow(tt.signal, window)

			// Check windowing applied (endpoints should be ~0 for Hann)
			if tt.wantZero {
				if math.Abs(float64(tt.signal[0])) > 0.01 || math.Abs(float64(tt.signal[len(tt.signal)-1])) > 0.01 {
					t.Errorf("endpoints not zero after windowing: first=%v, last=%v", tt.signal[0], tt.signal[len(tt.signal)-1])
				}
			}

			// Middle should be scaled by the Hann window coefficient
			mid := len(tt.signal) / 2
			expectedMid := original[mid] * window[mid]
			if math.Abs(float64(tt.signal[mid]-expectedMid)) > 0.01 {
				t.Errorf("center scaling incorrect: got %v, expected ~%v", tt.signal[mid], expectedMid)
			}
		})
	}
}
