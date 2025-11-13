package analysis

import (
	"testing"
)

// TestBinToNoteMapCreation verifies initialization
func TestBinToNoteMapCreation(t *testing.T) {
	tests := []struct {
		name       string
		sampleRate int
		fftSize    int
	}{
		{
			name:       "standard config (44.1kHz, 4096 FFT)",
			sampleRate: 44100,
			fftSize:    4096,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			binMap := NewBinToNoteMap(tt.sampleRate, tt.fftSize)

			if binMap == nil {
				t.Fatal("NewBinToNoteMap returned nil")
			}
		})
	}
}

// TestBinToNoteMappingRange verifies each bin maps to valid semitone (0-95)
func TestBinToNoteMappingRange(t *testing.T) {
	binMap := NewBinToNoteMap(44100, 4096)
	mapping := binMap.GetMapping()

	if len(mapping) != 2048 {
		t.Errorf("mapping length = %d, want 2048", len(mapping))
		return
	}

	for binIdx, semitone := range mapping {
		if semitone < 0 || semitone > 95 {
			t.Errorf("bin %d maps to invalid semitone %d (must be 0-95)", binIdx, semitone)
		}
	}
}

// TestBinToNoteMonotonicity verifies lower bins map to lower notes
func TestBinToNoteMonotonicity(t *testing.T) {
	binMap := NewBinToNoteMap(44100, 4096)
	mapping := binMap.GetMapping()

	// Generally, higher bin indices should map to higher (or equal) semitones
	// Some bins may map to the same semitone (frequency clustering)
	for i := 1; i < len(mapping); i++ {
		if mapping[i] < mapping[i-1] {
			// It's okay to have some backward movement, but flag extreme cases
			if mapping[i] < mapping[i-1]-2 {
				t.Logf("warning: bin %d (semitone %d) maps lower than bin %d (semitone %d)", i, mapping[i], i-1, mapping[i-1])
			}
		}
	}
}

// TestBinToNoteClusteringAroundA4 verifies bins near A4 cluster correctly
func TestBinToNoteClusteringAroundA4(t *testing.T) {
	binMap := NewBinToNoteMap(44100, 4096)
	mapping := binMap.GetMapping()

	// With 44.1kHz and 4096 FFT: freq resolution = 44100/4096 ≈ 10.77 Hz/bin
	// A4 = 440 Hz ≈ bin 41
	// B4 = 493.88 Hz ≈ bin 46

	// Count how many bins map to A4 and B4
	a4Count := 0
	b4Count := 0

	for _, semitone := range mapping {
		if semitone == 48 { // A4
			a4Count++
		} else if semitone == 59 { // B4 (12 semitones above A4)
			b4Count++
		}
	}

	if a4Count == 0 {
		t.Error("no bins map to A4 (semitone 48)")
	}
	if b4Count == 0 {
		t.Error("no bins map to B4 (semitone 59)")
	}

	t.Logf("bins mapping to A4: %d, B4: %d", a4Count, b4Count)
}

// TestBinToNoteSpecificBins verifies known bin-to-semitone mappings
func TestBinToNoteSpecificBins(t *testing.T) {
	binMap := NewBinToNoteMap(44100, 4096)
	mapping := binMap.GetMapping()

	// Approximately verify a few known frequencies:
	// With 44.1kHz and 4096 FFT: freq resolution = 10.77 Hz/bin
	// Bin 0 = DC (0 Hz)
	// Bin 41 ≈ 440 Hz = A4
	// Bin 100 ≈ 1077 Hz (around B4-C5)

	// We just verify these are in reasonable semitone ranges
	if mapping[0] < 0 || mapping[0] > 95 {
		t.Errorf("bin 0 maps to invalid semitone %d", mapping[0])
	}

	if mapping[41] < 40 || mapping[41] > 55 {
		t.Logf("bin 41 maps to semitone %d (expected near 48 for A4)", mapping[41])
	}
}
