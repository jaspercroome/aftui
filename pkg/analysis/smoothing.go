package analysis

// Smoother applies exponential moving average smoothing to FFT magnitude values.
// It maintains per-bin state to smooth values over time while preserving transients.
type Smoother struct {
	state []float32 // Previous smoothed values per bin
	alpha float32   // EMA coefficient (typically 0.2)
}

// NewSmoother creates a new Smoother with the given number of bins and alpha coefficient.
// numBins should match the number of FFT bins (2048 for 4096 FFT).
// alpha controls the blend: smoothed = alpha*current + (1-alpha)*previous
// Typical alpha: 0.2 (20% new, 80% historical)
func NewSmoother(numBins int, alpha float32) *Smoother {
	return &Smoother{
		state: make([]float32, numBins),
		alpha: alpha,
	}
}

// Update applies exponential moving average to the input magnitudes.
// Returns the smoothed values (does not allocate on hot path).
// Formula: smoothed[i] = alpha * input[i] + (1-alpha) * state[i]
func (s *Smoother) Update(dbMagnitudes []float32) []float32 {
	decayFactor := 1 - s.alpha

	for i, val := range dbMagnitudes {
		if i < len(s.state) {
			// EMA formula
			s.state[i] = s.alpha*val + decayFactor*s.state[i]
		}
	}

	return s.state
}
