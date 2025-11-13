package analysis

import (
	"math"
	"testing"
)

// TestSmootherInit verifies Smoother initialization
func TestSmootherInit(t *testing.T) {
	tests := []struct {
		name    string
		numBins int
		alpha   float32
	}{
		{
			name:    "FFT bin count",
			numBins: 2048,
			alpha:   0.2,
		},
		{
			name:    "small bin count",
			numBins: 10,
			alpha:   0.1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			smoother := NewSmoother(tt.numBins, tt.alpha)

			if smoother == nil {
				t.Error("NewSmoother returned nil")
			}
		})
	}
}

// TestSmootherUpdate verifies EMA correctness
func TestSmootherUpdate(t *testing.T) {
	tests := []struct {
		name      string
		alpha     float32
		input     [][]float32 // Multiple frames
		wantTrend string      // "increasing", "decreasing", "stable"
	}{
		{
			name:  "step response (magnitude jumps from 0 to 10)",
			alpha: 0.2,
			input: [][]float32{
				{0, 0, 0},    // Frame 1
				{10, 10, 10}, // Frame 2
				{10, 10, 10}, // Frame 3
				{10, 10, 10}, // Frame 4
			},
			wantTrend: "increasing",
		},
		{
			name:  "constant input",
			alpha: 0.2,
			input: [][]float32{
				{5, 5, 5},
				{5, 5, 5},
				{5, 5, 5},
				{5, 5, 5}, // Need more frames to converge
				{5, 5, 5},
			},
			wantTrend: "increasing", // EMA converges to input asymptotically
		},
		{
			name:  "decay (magnitude drops from 10 to 0)",
			alpha: 0.2,
			input: [][]float32{
				{10, 10, 10},
				{0, 0, 0},
				{0, 0, 0},
				{0, 0, 0},
			},
			wantTrend: "decreasing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			smoother := NewSmoother(3, tt.alpha)
			var results [][]float32

			for _, frame := range tt.input {
				output := smoother.Update(frame)
				// Make a copy since Update() returns a reused slice
				outputCopy := make([]float32, len(output))
				copy(outputCopy, output)
				results = append(results, outputCopy)
			}

			if len(results) != len(tt.input) {
				t.Errorf("output frame count = %d, want %d", len(results), len(tt.input))
			}

			// Verify trend based on test case
			if len(results) >= 2 {
				val1 := results[0][0]
				val2 := results[len(results)-1][0]

				switch tt.wantTrend {
				case "increasing":
					if val2 <= val1 {
						t.Errorf("trend should be increasing, got %v → %v", val1, val2)
					}
				case "decreasing":
					if val2 >= val1 {
						t.Errorf("trend should be decreasing, got %v → %v", val1, val2)
					}
				case "stable":
					if math.Abs(float64(val2-val1)) > 0.1 {
						t.Errorf("trend should be stable, got %v → %v", val1, val2)
					}
				}
			}
		})
	}
}

// TestSmootherDecay verifies EMA decay rate
func TestSmootherDecay(t *testing.T) {
	// With alpha=0.2, decay factor is 0.8
	// After N frames of constant input:
	//   value ≈ input * (1 - 0.8^N)
	alpha := float32(0.2)
	smoother := NewSmoother(1, alpha)

	// Start with a step input
	zeroFrame := []float32{0}
	tenFrame := []float32{10}

	smoother.Update(zeroFrame)
	smoother.Update(tenFrame)
	smoother.Update(tenFrame)
	result3 := smoother.Update(tenFrame)

	// After 3 frames of 10: should be approaching 10
	// Frame 1: 0*0.2 + 0*0.8 = 0
	// Frame 2: 10*0.2 + 0*0.8 = 2
	// Frame 3: 10*0.2 + 2*0.8 = 2 + 1.6 = 3.6
	// Frame 4: 10*0.2 + 3.6*0.8 = 2 + 2.88 = 4.88
	expected := float32(4.88)
	tolerance := float32(0.1)

	if math.Abs(float64(result3[0]-expected)) > float64(tolerance) {
		t.Errorf("after 4 frames: got %v, want ~%v", result3[0], expected)
	}
}
