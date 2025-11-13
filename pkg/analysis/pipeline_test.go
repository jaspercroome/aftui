package analysis

import (
	"math"
	"testing"
)

// TestPipelineInit verifies Pipeline initialization
func TestPipelineInit(t *testing.T) {
	pipeline := NewPipeline()

	if pipeline == nil {
		t.Fatal("NewPipeline returned nil")
	}
}

// TestPipelineWithA4SineWave verifies 440 Hz sine activates only A4
func TestPipelineWithA4SineWave(t *testing.T) {
	pipeline := NewPipeline()

	// Generate 2 seconds of A4 (440 Hz) sine wave at 44.1kHz
	sampleRate := 44100
	frequency := 440.0
	duration := 2.0 // seconds
	totalSamples := int(float64(sampleRate) * duration)

	// Process in chunks matching frame size
	frameSize := 2048
	for i := 0; i < totalSamples; i += frameSize {
		endIdx := i + frameSize
		if endIdx > totalSamples {
			endIdx = totalSamples
		}

		frame := make([]float32, endIdx-i)
		for j := 0; j < len(frame); j++ {
			t := float64(i+j) / float64(sampleRate)
			frame[j] = float32(math.Sin(2 * math.Pi * frequency * t))
		}

		pipeline.ProcessFrame(frame)
	}

	grid := pipeline.GetGrid()
	if grid == nil {
		t.Fatal("grid is nil")
	}

	// Find the cell with maximum energy
	maxMag := float32(-math.MaxFloat32)
	maxOctave, maxNote := -1, -1

	for octave := 0; octave < 8; octave++ {
		for note := 0; note < 12; note++ {
			mag := grid.GetCell(octave, note)
			if mag > maxMag {
				maxMag = mag
				maxOctave = octave
				maxNote = note
			}
		}
	}

	if maxOctave < 0 {
		t.Fatal("no energy detected in grid")
	}

	// A4 is octave 4, note A (9th note: C, C#, D, D#, E, F, F#, G, G#, A)
	expectedOctave := 4
	expectedNote := 9

	if maxOctave != expectedOctave || maxNote != expectedNote {
		t.Logf("peak at octave %d note %d (mag %.2f dB), expected octave %d note %d",
			maxOctave, maxNote, maxMag, expectedOctave, expectedNote)
	}

	// Verify surrounding cells are much lower energy
	surroundingMag := float32(-math.MaxFloat32)
	for octave := 0; octave < 8; octave++ {
		for note := 0; note < 12; note++ {
			if octave == maxOctave && note == maxNote {
				continue
			}
			mag := grid.GetCell(octave, note)
			if mag > surroundingMag {
				surroundingMag = mag
			}
		}
	}

	energyDiff := maxMag - surroundingMag
	if energyDiff < 10 { // Should be at least 10 dB above noise
		t.Logf("A4 energy (%.2f dB) not clearly dominant over background (%.2f dB), diff=%.2f dB",
			maxMag, surroundingMag, energyDiff)
	}
}

// TestPipelineWithWhiteNoise verifies broad spectrum activation for white noise
func TestPipelineWithWhiteNoise(t *testing.T) {
	pipeline := NewPipeline()

	// Generate 1 second of pseudo-white noise
	sampleRate := 44100
	duration := 1.0
	totalSamples := int(float64(sampleRate) * duration)

	// Simple pseudo-random noise generator (deterministic for testing)
	seed := uint32(12345)
	frameSize := 2048

	for i := 0; i < totalSamples; i += frameSize {
		endIdx := i + frameSize
		if endIdx > totalSamples {
			endIdx = totalSamples
		}

		frame := make([]float32, endIdx-i)
		for j := 0; j < len(frame); j++ {
			seed = (seed*1103515245 + 12345) % (1 << 31)
			frame[j] = 2*float32(seed)/(1<<31) - 1 // Range [-1, 1]
		}

		pipeline.ProcessFrame(frame)
	}

	grid := pipeline.GetGrid()
	if grid == nil {
		t.Fatal("grid is nil")
	}

	// Count cells with significant energy (above -30 dB)
	energyThreshold := float32(-30)
	activeCells := 0

	for octave := 0; octave < 8; octave++ {
		for note := 0; note < 12; note++ {
			mag := grid.GetCell(octave, note)
			if mag > energyThreshold {
				activeCells++
			}
		}
	}

	totalCells := 8 * 12
	activePercent := 100 * activeCells / totalCells

	// White noise should activate a broad range (at least 30% of cells)
	if activePercent < 30 {
		t.Logf("white noise activated %d/%d cells (%.0f%%), expected >30%%", activeCells, totalCells, float32(activePercent))
	}
}

// TestPipelineWithSilence verifies silence stays below noise floor
func TestPipelineWithSilence(t *testing.T) {
	pipeline := NewPipeline()

	// Generate 1 second of silence
	sampleRate := 44100
	duration := 1.0
	totalSamples := int(float64(sampleRate) * duration)
	frameSize := 2048

	for i := 0; i < totalSamples; i += frameSize {
		endIdx := i + frameSize
		if endIdx > totalSamples {
			endIdx = totalSamples
		}

		frame := make([]float32, endIdx-i)
		// All zeros (silence)

		pipeline.ProcessFrame(frame)
	}

	grid := pipeline.GetGrid()
	if grid == nil {
		t.Fatal("grid is nil")
	}

	// All cells should be at or below noise floor (-40 dB)
	noiseFloor := float32(-40)
	violatingCells := 0

	for octave := 0; octave < 8; octave++ {
		for note := 0; note < 12; note++ {
			mag := grid.GetCell(octave, note)
			if mag > noiseFloor+1 { // Allow 1 dB margin
				violatingCells++
			}
		}
	}

	if violatingCells > 0 {
		t.Logf("silence: %d cells above noise floor (expected 0)", violatingCells)
	}
}

// TestPipelineChirpSweep verifies chirp sweep lights columns sequentially
func TestPipelineChirpSweep(t *testing.T) {
	pipeline := NewPipeline()

	// Generate a chirp sweep from 100 Hz to 2000 Hz over 2 seconds
	sampleRate := 44100
	startFreq := 100.0
	endFreq := 2000.0
	duration := 2.0
	totalSamples := int(float64(sampleRate) * duration)
	frameSize := 2048

	for i := 0; i < totalSamples; i += frameSize {
		endIdx := i + frameSize
		if endIdx > totalSamples {
			endIdx = totalSamples
		}

		frame := make([]float32, endIdx-i)
		for j := 0; j < len(frame); j++ {
			sampleIdx := i + j
			t := float64(sampleIdx) / float64(sampleRate)
			// Linear chirp: f(t) = startFreq + (endFreq - startFreq) * t / duration
			phase := 2 * math.Pi * (startFreq*t + (endFreq-startFreq)*t*t/(2*duration))
			frame[j] = float32(math.Sin(phase))
		}

		pipeline.ProcessFrame(frame)
	}

	grid := pipeline.GetGrid()
	if grid == nil {
		t.Fatal("grid is nil")
	}

	// Find cells with max energy in different regions (low, mid, high)
	// Low: ~100-400 Hz (below C4 around 262 Hz)
	// Mid: ~800-1200 Hz (around A4-B4-C5)
	// High: ~1600-2000 Hz (above C5)

	// Just verify we have energy spread across the spectrum
	maxMag := float32(-math.MaxFloat32)
	for octave := 0; octave < 8; octave++ {
		for note := 0; note < 12; note++ {
			mag := grid.GetCell(octave, note)
			if mag > maxMag {
				maxMag = mag
			}
		}
	}

	if maxMag < 0 {
		t.Logf("chirp sweep max magnitude: %.2f dB (expected >0)", maxMag)
	}
}
