package analysis

import (
	"audioforma.local/aftui/pkg/audio"
	"audioforma.local/aftui/pkg/ui"
	"math"
	"sync"
)

// Pipeline orchestrates the audio processing chain:
// audio capture → ring buffer → FFT → magnitude → smoothing → note mapping → grid update
type Pipeline struct {
	ringBuffer  *audio.RingBuffer
	smoother    *Smoother
	noteMap     *NoteMap
	binMap      *BinToNoteMap
	grid        *ui.MagnitudeGrid
	mu          sync.Mutex
	windowCount int
	profiler    *FrameTimer
}

const (
	FFTSize    = 4096
	HopSize    = 2048 // 50% overlap
	SampleRate = 44100
	NumBins    = FFTSize / 2
	NoiseFloor = -40.0
)

// NewPipeline initializes all pipeline components.
func NewPipeline() *Pipeline {
	return &Pipeline{
		ringBuffer:  audio.NewRingBuffer(FFTSize),
		smoother:    NewSmoother(NumBins, 0.2),
		noteMap:     NewNoteMap(),
		binMap:      NewBinToNoteMap(SampleRate, FFTSize),
		grid:        ui.NewGrid(),
		windowCount: 0,
	}
}

// ProcessFrame handles incoming audio samples from the capture stream.
// This is the main callback from AudioCapture.
func (p *Pipeline) ProcessFrame(samples []float32) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Write samples to ring buffer
	p.ringBuffer.Write(samples)

	// Check if we have enough data for a FFT window (HopSize = 2048)
	p.windowCount++
	if p.windowCount < HopSize/len(samples) {
		return
	}

	p.windowCount = 0

	// Extract a 4096-sample window
	window := p.ringBuffer.ReadWindow(FFTSize)
	if len(window) < FFTSize {
		return
	}

	// Apply Hann window
	hannWindow := HannWindow(FFTSize)
	ApplyWindow(window, hannWindow)

	// Compute FFT
	fftResult := Compute(window)

	// Extract magnitudes and convert to dB
	bins := make([]float32, NumBins)
	for i := 0; i < NumBins; i++ {
		// Magnitude = sqrt(real^2 + imag^2)
		real := real(fftResult[i])
		imag := imag(fftResult[i])
		magSquared := real*real + imag*imag

		if magSquared > 0 {
			// Convert to actual magnitude, then to dB
			mag := float32(math.Sqrt(float64(magSquared)))
			bins[i] = MagnitudeToDb(mag)
		} else {
			bins[i] = NoiseFloor
		}
	}

	// Apply noise floor
	ApplyNoiseFloor(bins, NoiseFloor)

	// Apply smoothing
	smoothedBins := p.smoother.Update(bins)

	// Update grid from bins
	mapping := p.binMap.GetMapping()
	p.grid.UpdateFromBins(smoothedBins, mapping)
}

// GetGrid returns the current magnitude grid.
func (p *Pipeline) GetGrid() *ui.MagnitudeGrid {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.grid
}
