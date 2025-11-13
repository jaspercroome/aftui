// Package ui provides terminal rendering and grid management for the audio visualizer.
package ui

import (
	"fmt"
	"strings"
)

const (
	// Pipe character used for visualization
	pipeChar = "█"
	// Separator between notes
	separator = " "
	// Octave label width
	octaveLabelWidth = 3
)

// Renderer renders a MagnitudeGrid as colored ANSI output for terminal display.
type Renderer struct {
	// Width and height of the terminal in characters
	width  int
	height int
}

// NewRenderer creates a new Renderer with the given terminal dimensions.
func NewRenderer(width, height int) *Renderer {
	return &Renderer{
		width:  width,
		height: height,
	}
}

// SetDimensions updates the renderer's terminal dimensions.
func (r *Renderer) SetDimensions(width, height int) {
	r.width = width
	r.height = height
}

// Render converts a MagnitudeGrid into an ANSI-colored string suitable for terminal output.
// Layout:
// - Octave 7 at top, Octave 0 at bottom
// - Each octave is 1 row with 12 notes
// - Each note is 1 character (pipe) + separator
// - Scaling: drops columns/rows if terminal is too narrow/short
func (r *Renderer) Render(grid *MagnitudeGrid) string {
	var sb strings.Builder

	// Determine how many columns we can actually display
	// Each note needs: 1 char (pipe) + 1 char (separator) = 2 chars
	// Label takes octaveLabelWidth chars + 1 margin
	availableWidth := r.width - octaveLabelWidth - 1

	// Calculate how many notes per octave we can display
	// Formula: each note = 1 pipe + 1 separator (except last has no separator)
	// So for N notes: width = N + (N-1) = 2N - 1
	// Given available width W: 2N - 1 <= W => N <= (W+1)/2
	notesPerOctave := 12
	if availableWidth < 23 { // 23 = 2*12 - 1 (minimum for 12 notes)
		// Scale down: N = (availableWidth + 1) / 2
		notesPerOctave = (availableWidth + 1) / 2
		if notesPerOctave < 1 {
			notesPerOctave = 1
		}
	}

	// Determine how many octaves we can display
	// Each octave is 1 row
	maxOctaves := r.height
	if maxOctaves < 1 {
		maxOctaves = 1
	}

	// Start from octave 7 and go down
	// Display up to maxOctaves octaves
	startOctave := 7
	if maxOctaves < 8 {
		startOctave = maxOctaves - 1
	}

	// Render each visible octave (top to bottom = octave 7 to lower octaves)
	for octaveIdx := 0; octaveIdx < maxOctaves && startOctave-octaveIdx >= 0; octaveIdx++ {
		octave := startOctave - octaveIdx

		// Octave label
		label := fmt.Sprintf("O%d", octave)
		sb.WriteString(label)
		// Pad label to octaveLabelWidth
		for i := len(label); i < octaveLabelWidth; i++ {
			sb.WriteRune(' ')
		}

		// Render notes for this octave
		for noteIdx := 0; noteIdx < notesPerOctave; noteIdx++ {
			magnitude := grid.GetCell(octave, noteIdx)
			color := MagnitudeToColor(magnitude)

			// ANSI 256-color escape sequence: \x1b[38;5;{color}m
			colorCode := fmt.Sprintf("\x1b[38;5;%dm", color)
			resetCode := "\x1b[0m"

			sb.WriteString(colorCode)
			sb.WriteString(pipeChar)
			sb.WriteString(resetCode)

			// Separator (except after last note)
			if noteIdx < notesPerOctave-1 {
				sb.WriteString(separator)
			}
		}

		// End of line
		sb.WriteRune('\n')
	}

	return sb.String()
}

// RenderWithNoteLabels renders the grid with note name labels at the top.
// This helps identify which column corresponds to which note.
func (r *Renderer) RenderWithNoteLabels(grid *MagnitudeGrid) string {
	var sb strings.Builder

	// Available width for content (after label space)
	availableWidth := r.width - octaveLabelWidth - 1

	// Calculate notes per octave
	notesPerOctave := 12
	if availableWidth < 12 {
		notesPerOctave = (availableWidth) / 2
		if notesPerOctave < 1 {
			notesPerOctave = 1
		}
	}

	// Note names: C, C#, D, D#, E, F, F#, G, G#, A, A#, B
	noteNames := []string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

	// Render header with note labels
	sb.WriteString(strings.Repeat(" ", octaveLabelWidth+1))
	for noteIdx := 0; noteIdx < notesPerOctave; noteIdx++ {
		noteName := noteNames[noteIdx]
		if len(noteName) == 1 {
			sb.WriteString(noteName)
		} else {
			// For note names with # (2 chars), truncate or squeeze
			sb.WriteString(noteName[0:1])
		}
		if noteIdx < notesPerOctave-1 {
			sb.WriteString(separator)
		}
	}
	sb.WriteRune('\n')

	// Render grid (reuse main render logic)
	mainRender := r.Render(grid)
	sb.WriteString(mainRender)

	return sb.String()
}
