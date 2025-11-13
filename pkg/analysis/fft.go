package analysis

import (
	"github.com/mjibson/go-dsp/fft"
)

// Compute performs FFT on the input signal and returns the complex result.
// Input: 4096 samples (typically windowed)
// Output: 4096 complex bins
// Frequency resolution: 44100 / 4096 = ~10.77 Hz per bin
func Compute(signal []float32) []complex128 {
	// Convert float32 signal to complex128 for FFT
	complexSignal := make([]complex128, len(signal))
	for i, v := range signal {
		complexSignal[i] = complex(float64(v), 0)
	}

	// Perform FFT
	result := fft.FFT(complexSignal)
	return result
}
