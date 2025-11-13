package analysis

import "math"

// HannWindow generates a Hann window of the specified size.
// The Hann window is a raised cosine window that tapers to zero at both ends,
// reducing spectral leakage in FFT analysis.
// Values range from 0 at the endpoints to 1.0 at the center.
func HannWindow(size int) []float32 {
	window := make([]float32, size)

	if size <= 1 {
		window[0] = 1.0
		return window
	}

	for i := 0; i < size; i++ {
		// Symmetric Hann window: 0.5 * (1 - cos(2*pi*n / (N-1)))
		// This guarantees zero at both endpoints for N >= 2
		cosArg := 2.0 * math.Pi * float64(i) / float64(size-1)
		window[i] = float32(0.5 * (1 - math.Cos(cosArg)))
	}

	return window
}

// ApplyWindow multiplies signal values by window coefficients in-place.
// This applies the window function to the input signal, attenuating the edges.
func ApplyWindow(signal []float32, window []float32) {
	for i := range signal {
		if i < len(window) {
			signal[i] *= window[i]
		}
	}
}
