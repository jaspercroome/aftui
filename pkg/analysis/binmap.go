package analysis

// BinToNoteMap precomputes FFT bin-to-semitone mappings.
// Each FFT bin maps to exactly one semitone based on its center frequency.
type BinToNoteMap struct {
	mapping []int // bin index → semitone index (0-95)
}

// NewBinToNoteMap creates a precomputed mapping from FFT bins to semitones.
// sampleRate: typically 44100 Hz
// fftSize: typically 4096
func NewBinToNoteMap(sampleRate int, fftSize int) *BinToNoteMap {
	mapping := make([]int, fftSize/2) // Only positive frequencies
	noteMap := NewNoteMap()

	// Precompute: bin index → frequency → semitone
	freqResolution := float32(sampleRate) / float32(fftSize)

	for binIdx := 0; binIdx < len(mapping); binIdx++ {
		// Frequency of this bin's center
		freq := float32(binIdx) * freqResolution

		// Skip DC and very low frequencies that map below our range
		if freq < 1.0 {
			mapping[binIdx] = 0
			continue
		}

		// Map frequency to semitone
		semitone := noteMap.FrequencyToSemitone(freq)
		mapping[binIdx] = semitone
	}

	return &BinToNoteMap{mapping: mapping}
}

// GetMapping returns the precomputed bin-to-semitone mapping.
// Each index in the returned slice is a bin number; the value is the semitone (0-95).
func (b *BinToNoteMap) GetMapping() []int {
	return b.mapping
}
