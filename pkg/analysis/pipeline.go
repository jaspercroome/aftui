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
	return NewPipelineWithProfiler(false)
}

// NewPipelineWithProfiler initializes pipeline with optional performance profiling.
func NewPipelineWithProfiler(enableProfiling bool) *Pipeline {
	return &Pipeline{
		ringBuffer:  audio.NewRingBuffer(FFTSize),
		smoother:    NewSmoother(NumBins, 0.2),
		noteMap:     NewNoteMap(),
		binMap:      NewBinToNoteMap(SampleRate, FFTSize),
		grid:        ui.NewGrid(),
		windowCount: 0,
		profiler:    NewFrameTimer(enableProfiling, 1000),
	}
}

// ProcessFrame handles incoming audio samples from the capture stream.
// This is the main callback from AudioCapture.
func (p *Pipeline) ProcessFrame(samples []float32) {
	p.profiler.Start()
	p.mu.Lock()
	defer p.mu.Unlock()

	// Write samples to ring buffer
	p.ringBuffer.Write(samples)
	p.profiler.RecordWindowFill()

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
	p.profiler.RecordFFT()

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
	p.profiler.RecordMagnitude()

	// Apply noise floor
	ApplyNoiseFloor(bins, NoiseFloor)

	// Apply smoothing
	smoothedBins := p.smoother.Update(bins)
	p.profiler.RecordSmoothing()

	// Update grid from bins
	mapping := p.binMap.GetMapping()
	p.grid.UpdateFromBins(smoothedBins, mapping)
	p.profiler.RecordGridUpdate()
}

// GetGrid returns the current magnitude grid.
func (p *Pipeline) GetGrid() *ui.MagnitudeGrid {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.grid
}

// GetProfiler returns the performance profiler for this pipeline.
func (p *Pipeline) GetProfiler() *FrameTimer {
	return p.profiler
}
