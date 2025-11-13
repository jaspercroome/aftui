// Package ui provides terminal rendering and grid management for the audio visualizer.
package ui

// MagnitudeGrid represents a 2D grid of frequency magnitudes organized by octave and note.
// Dimensions: 8 rows (octaves) × 12 columns (notes per octave).
// Each cell contains magnitude in dB.
type MagnitudeGrid struct {
	data [8][12]float32
}

const (
	NoiseFloor = -40.0
)

// NewGrid initializes a new MagnitudeGrid with all cells set to the noise floor (-40 dB).
func NewGrid() *MagnitudeGrid {
	grid := &MagnitudeGrid{}
	for octave := 0; octave < 8; octave++ {
		for note := 0; note < 12; note++ {
			grid.data[octave][note] = NoiseFloor
		}
	}
	return grid
}

// GetCell retrieves the magnitude value at the given octave and note.
// octave: 0-7, note: 0-11
func (g *MagnitudeGrid) GetCell(octave, note int) float32 {
	if octave < 0 || octave >= 8 || note < 0 || note >= 12 {
		return NoiseFloor
	}
	return g.data[octave][note]
}

// SetCell updates the magnitude value at the given octave and note.
// octave: 0-7, note: 0-11
func (g *MagnitudeGrid) SetCell(octave, note int, magnitude float32) {
	if octave < 0 || octave >= 8 || note < 0 || note >= 12 {
		return
	}
	g.data[octave][note] = magnitude
}

// semitoneToGridCoordinates converts a semitone index (0-95, A0-C8) to grid coordinates.
// Semitone 0 = A0, semitone 48 = A4, etc.
// Grid coordinates use C-based octaves: octave 0 = C0-B0, octave 1 = C1-B1, etc.
// Returns (octave, note) where octave is 0-7 and note is 0-11 (C=0, C#=1, ..., B=11).
func semitoneToGridCoordinates(semitone int) (int, int) {
	// Semitone 0-2 = A0, A#0, B0 (part of C0 octave in grid)
	// Semitone 3-14 = C0-B0
	// Semitone 48 = A4 (grid octave 4, note 9)

	// A-based position within octave: 0=A, 1=A#, 2=B, 3=C, ..., 11=G#
	noteWithinOctave := semitone % 12
	aBasedOctave := semitone / 12

	// Convert A-based note position to C-based note (C=0, C#=1, ..., B=11)
	// A-based 0 (A) -> C-based 9 (A), A-based 1 (A#) -> C-based 10, A-based 2 (B) -> C-based 11
	// A-based 3 (C) -> C-based 0, etc.
	// Formula: (noteWithinOctave + 9) % 12
	cBasedNote := (noteWithinOctave + 9) % 12

	// Determine C-based octave
	// If noteWithinOctave is 0-2 (A, A#, B), we're still in the same C-based octave
	// If noteWithinOctave is 3-11 (C-G#), we're in the next C-based octave
	cBasedOctave := aBasedOctave
	if noteWithinOctave >= 3 {
		cBasedOctave++
	}

	// Clamp to valid range
	if cBasedOctave < 0 || cBasedOctave >= 8 || cBasedNote < 0 || cBasedNote >= 12 {
		return -1, -1
	}

	return cBasedOctave, cBasedNote
}

// UpdateFromBins populates the grid from FFT bin magnitudes.
// bins: FFT output magnitudes (typically 2048 bins)
// binToNote: mapping from bin index to semitone (0-95)
// Each bin's magnitude is aggregated into the corresponding grid cell.
func (g *MagnitudeGrid) UpdateFromBins(bins []float32, binToNote []int) {
	// Reset grid
	for octave := 0; octave < 8; octave++ {
		for note := 0; note < 12; note++ {
			g.data[octave][note] = NoiseFloor
		}
	}

	// Aggregate bins into grid cells
	for binIdx := 0; binIdx < len(bins) && binIdx < len(binToNote); binIdx++ {
		semitone := binToNote[binIdx]

		// Convert semitone to C-based grid coordinates
		octave, note := semitoneToGridCoordinates(semitone)

		if octave < 0 || octave >= 8 || note < 0 || note >= 12 {
			continue
		}

		// Take the maximum magnitude for each cell
		if bins[binIdx] > g.data[octave][note] {
			g.data[octave][note] = bins[binIdx]
		}
	}
}
