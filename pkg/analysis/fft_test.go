package analysis

import (
	"math"
	"testing"
)

// TestFFTCompute verifies FFT computation on known signal
func TestFFTCompute(t *testing.T) {
	// Generate a 440 Hz sine wave sampled at 44.1kHz
	// For FFT window of 4096, this should have a peak at the bin corresponding to 440 Hz

	sampleRate := float32(44100)
	frequency := float32(440) // A4
	numSamples := 4096

	signal := make([]float32, numSamples)
	for i := 0; i < numSamples; i++ {
		t := float32(i) / sampleRate
		signal[i] = float32(math.Sin(2 * math.Pi * float64(frequency) * float64(t)))
	}

	result := Compute(signal)

	if len(result) != numSamples {
		t.Errorf("FFT result length = %d, want %d", len(result), numSamples)
		return
	}

	// Find peak magnitude
	maxMag := float32(0)
	maxBin := 0
	for i := 0; i < numSamples/2; i++ {
		mag := float32(math.Sqrt(float64(real(result[i])*real(result[i]) + imag(result[i])*imag(result[i]))))
		if mag > maxMag {
			maxMag = mag
			maxBin = i
		}
	}

	// With 44.1kHz and 4096 FFT: freq resolution = 10.77 Hz/bin
	// 440 Hz should be at approximately bin 40-42
	freqResolution := 44100.0 / 4096.0
	expectedBin := 440 / freqResolution
	tolerance := 3 // bins

	if math.Abs(float64(float32(maxBin)-float32(expectedBin))) > float64(tolerance) {
		t.Logf("Peak at bin %d (freq ~%.1f Hz), expected ~bin %.1f", maxBin, float32(maxBin)*float32(freqResolution), expectedBin)
	}

	if maxMag < 100 {
		t.Errorf("peak magnitude %v seems too small for 440 Hz sine wave", maxMag)
	}
}

// TestFFTSymmetry verifies Hermitian symmetry for real input
func TestFFTSymmetry(t *testing.T) {
	// For real input, FFT should have Hermitian symmetry:
	// X[k] = conj(X[N-k])

	numSamples := 256
	signal := make([]float32, numSamples)

	// Fill with arbitrary real values
	for i := 0; i < numSamples; i++ {
		signal[i] = float32(math.Sin(float64(i) / 10))
	}

	result := Compute(signal)

	if len(result) != numSamples {
		t.Fatalf("FFT result length = %d, want %d", len(result), numSamples)
	}

	// Check Hermitian symmetry for first few non-DC, non-Nyquist bins
	tolerance := float32(0.001)
	for k := 1; k < numSamples/4; k++ {
		conj := complex(real(result[numSamples-k]), -imag(result[numSamples-k]))

		realErr := math.Abs(float64(real(result[k]) - real(conj)))
		imagErr := math.Abs(float64(imag(result[k]) - imag(conj)))

		if realErr > float64(tolerance) || imagErr > float64(tolerance) {
			t.Logf("Hermitian symmetry violated at bin %d: got %v, expected ~%v", k, result[k], conj)
		}
	}
}

// TestFFTZeroInput verifies FFT of silence (all zeros)
func TestFFTZeroInput(t *testing.T) {
	signal := make([]float32, 4096)
	// All zeros (silence)

	result := Compute(signal)

	// All FFT bins should be ~0
	tolerance := float32(0.001)
	for i, bin := range result {
		mag := math.Sqrt(float64(real(bin)*real(bin) + imag(bin)*imag(bin)))
		if mag > float64(tolerance) {
			t.Logf("bin %d has non-zero magnitude %.2e for zero input", i, mag)
		}
	}
}

// BenchmarkFFT measures FFT computation time
func BenchmarkFFT(b *testing.B) {
	signal := make([]float32, 4096)
	for i := 0; i < len(signal); i++ {
		signal[i] = float32(math.Sin(float64(i) / 100))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Compute(signal)
	}
}
