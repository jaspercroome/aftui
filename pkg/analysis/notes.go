package analysis

import "math"

const (
	// A4 reference pitch
	A4Frequency = 440.0
	A4Semitone  = 48

	// Range: A0 to C8 (96 semitones = 8 octaves)
	NumSemitones = 96
	A0Frequency  = 27.5

	// Semitone names
	noteNames = "C C#D D#E F F#G G#A A#B "
)

// NoteMap maps frequencies to semitones using 12-TET equal temperament.
// It provides bidirectional conversion between frequencies and musical semitones,
// with support for off-pitch detection and cent offset calculation.
//
// The mapping is based on:
//   - Reference: A4 = 440 Hz (semitone 48)
//   - Range: A0 to C8 (96 semitones, covering 8 octaves)
//   - Formula: semitone = 48 + 12 * log2(hz / 440)
type NoteMap struct {
	// Could store precomputed mappings here, but current implementation
	// calculates on-the-fly. Simple enough for the number of queries.
}

// NewNoteMap creates a new NoteMap for frequency-to-semitone conversions.
func NewNoteMap() *NoteMap {
	return &NoteMap{}
}

// FrequencyToSemitone maps a frequency (Hz) to the nearest semitone index (0-95).
// Uses the formula: semitone = 48 + 12 * log2(hz / 440)
// Where semitone 48 = A4 (440 Hz), and semitones range from A0 to C8.
func (nm *NoteMap) FrequencyToSemitone(hz float32) int {
	if hz <= 0 {
		return 0
	}

	// Formula: semitone = 48 + 12 * log2(hz / 440)
	// log2(x) = ln(x) / ln(2)
	semitoneFloat := 48 + 12*math.Log2(float64(hz)/A4Frequency)

	// Round to nearest semitone
	semitone := int(math.Round(semitoneFloat))

	// Clamp to valid range
	if semitone < 0 {
		semitone = 0
	}
	if semitone >= NumSemitones {
		semitone = NumSemitones - 1
	}

	return semitone
}

// GetNoteName returns the note name for a given semitone index (0-95).
// Examples: "A0", "A#0", "B0", "C1", "C#1", ..., "A4", ..., "C8"
func (nm *NoteMap) GetNoteName(semitone int) string {
	if semitone < 0 || semitone >= NumSemitones {
		return "???"
	}

	// Semitone 0 = A0
	// Within each octave starting from A:
	//   0: A, 1: A#, 2: B, 3: C, 4: C#, 5: D, 6: D#, 7: E, 8: F, 9: F#, 10: G, 11: G#
	// C4 = semitone 39 (3 semitones above A3=36)
	// A4 = semitone 48

	noteInOctave := semitone % 12
	noteOffset := semitone / 12

	notes := []string{"A", "A#", "B", "C", "C#", "D", "D#", "E", "F", "F#", "G", "G#"}

	// Calculate octave adjustment: if note is C or later in the 12-note cycle,
	// we're in a new octave relative to the A0 base
	if noteInOctave >= 3 { // C is index 3 within the A-based cycle
		// We're past C in the current octave, which means we're in the next octave
		// compared to the C-based octave numbering
		return notes[noteInOctave] + string(rune('0'+(noteOffset+1)))
	} else {
		// A, A#, B are in the "previous" octave relative to C-based numbering
		return notes[noteInOctave] + string(rune('0'+noteOffset))
	}
}

// SemitoneToFrequency converts a semitone index (0-95) to its frequency in Hz.
// Uses 12-TET equal temperament with A4 (semitone 48) = 440 Hz.
// Formula: freq = 440 * 2^((semitone - 48) / 12)
func (nm *NoteMap) SemitoneToFrequency(semitone int) float32 {
	if semitone < 0 || semitone >= NumSemitones {
		return 0
	}
	return float32(A4Frequency * math.Pow(2, float64(semitone-A4Semitone)/12))
}

// FrequencyOffsetCents calculates the offset between a frequency and the nearest
// semitone's center frequency, in cents (100 cents = 1 semitone).
// Positive values indicate the frequency is sharp; negative indicates flat.
func (nm *NoteMap) FrequencyOffsetCents(hz float32, semitone int) float32 {
	if hz <= 0 || semitone < 0 || semitone >= NumSemitones {
		return 0
	}

	targetFreq := nm.SemitoneToFrequency(semitone)
	if targetFreq <= 0 {
		return 0
	}

	// Cents formula: 1200 * log2(hz / targetFreq)
	cents := float32(1200 * math.Log2(float64(hz)/float64(targetFreq)))
	return cents
}

// IsWithinTolerance checks if a frequency is within ±50 cents of a semitone.
// This is used for off-pitch detection: frequencies that are close to a note
// (within the tolerance window) are grouped with that note.
func (nm *NoteMap) IsWithinTolerance(hz float32, semitone int, toleranceCents float32) bool {
	if hz <= 0 || semitone < 0 || semitone >= NumSemitones {
		return false
	}

	offset := math.Abs(float64(nm.FrequencyOffsetCents(hz, semitone)))
	return offset <= float64(toleranceCents)
}
