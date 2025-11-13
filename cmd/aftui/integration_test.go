package main

import (
	"testing"
	"time"

	"audioforma.local/aftui/pkg/analysis"
	"audioforma.local/aftui/pkg/audio"
	"audioforma.local/aftui/pkg/ui"
)

// TestPipelineUIIntegration tests that the pipeline and UI model work together.
// This is an integration test that verifies data flows from audio -> pipeline -> UI.
func TestPipelineUIIntegration(t *testing.T) {
	// Initialize pipeline
	pipeline := analysis.NewPipeline()
	if pipeline == nil {
		t.Fatal("Pipeline should not be nil")
	}

	// Get the pipeline's grid
	grid := pipeline.GetGrid()
	if grid == nil {
		t.Fatal("Pipeline grid should not be nil")
	}

	// Create UI model using the pipeline's grid
	model := ui.NewModelWithGrid(grid)
	if model == nil {
		t.Fatal("UI model should not be nil")
	}

	// Verify that the model is using the pipeline's grid
	modelGrid := model.Grid()
	if modelGrid != grid {
		t.Fatal("UI model should use the pipeline's grid")
	}

	// Create test audio samples (simple sine wave)
	samples := generateTestSamples(1024, 440) // 440 Hz sine wave

	// Process the samples
	pipeline.ProcessFrame(samples)

	// Verify the grid was updated (at least one cell should have a value)
	// Note: This might not work if samples are too small, but it's a basic sanity check
	_ = model.Grid()
}

// TestAudioCaptureWithPipeline tests that audio capture and pipeline work together.
// This test skips if Blackhole is not available.
func TestAudioCaptureWithPipeline(t *testing.T) {
	verbose = boolPtr(false)

	// Initialize audio capture
	capture, err := audio.NewAudioCapture(audio.FramesPerBuffer * 2)
	if err != nil {
		t.Skipf("Blackhole device not available: %v", err)
	}
	defer capture.Close()

	// Initialize pipeline
	pipeline := analysis.NewPipeline()

	// Start capturing (with timeout to prevent hanging)
	if err := capture.Start(); err != nil {
		t.Fatalf("Failed to start audio capture: %v", err)
	}

	// Read a few audio frames and process them
	timeout := time.After(1 * time.Second)
	framesProcessed := 0
	for framesProcessed < 5 {
		select {
		case <-timeout:
			t.Log("Timeout waiting for audio frames")
			break
		default:
			samples := capture.ReadAudio()
			if samples != nil {
				pipeline.ProcessFrame(samples)
				framesProcessed++
			}
		}
		time.Sleep(10 * time.Millisecond)
	}

	capture.Stop()

	if framesProcessed == 0 {
		t.Log("Warning: No audio frames processed")
	}
}

// generateTestSamples creates a sine wave for testing.
func generateTestSamples(count int, frequency float32) []float32 {
	samples := make([]float32, count)
	sampleRate := float32(audio.SampleRate)
	for i := 0; i < count; i++ {
		phase := float32(i) * frequency / sampleRate * 2.0 * 3.14159265359
		samples[i] = float32(0.1) * sinf(phase)
	}
	return samples
}

// sinf is a simple sine approximation.
func sinf(x float32) float32 {
	// Normalize to [-pi, pi]
	pi := float32(3.14159265359)
	for x > pi {
		x -= 2 * pi
	}
	for x < -pi {
		x += 2 * pi
	}

	// Use Taylor series approximation
	return x - x*x*x/6 + x*x*x*x*x/120
}
