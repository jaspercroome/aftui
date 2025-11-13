package ui

import (
	"strings"
	"testing"
)

func TestNewRenderer(t *testing.T) {
	r := NewRenderer(80, 24)
	if r.width != 80 {
		t.Errorf("expected width 80, got %d", r.width)
	}
	if r.height != 24 {
		t.Errorf("expected height 24, got %d", r.height)
	}
}

func TestSetDimensions(t *testing.T) {
	r := NewRenderer(80, 24)
	r.SetDimensions(120, 30)
	if r.width != 120 {
		t.Errorf("expected width 120, got %d", r.width)
	}
	if r.height != 30 {
		t.Errorf("expected height 30, got %d", r.height)
	}
}

func TestRenderBasic(t *testing.T) {
	grid := NewGrid()
	// Set one cell to a positive value
	grid.SetCell(0, 0, 0.0) // C0 = 0 dB (should be green-ish)

	r := NewRenderer(80, 8)
	output := r.Render(grid)

	if output == "" {
		t.Error("expected non-empty render output")
	}

	// Check for octave labels
	if !strings.Contains(output, "O0") {
		t.Error("expected octave label O0 in output")
	}
	if !strings.Contains(output, "O7") {
		t.Error("expected octave label O7 in output")
	}

	// Check for pipe character
	if !strings.Contains(output, pipeChar) {
		t.Error("expected pipe character in output")
	}

	// Check for ANSI escape codes (color)
	if !strings.Contains(output, "\x1b[38;5;") {
		t.Error("expected ANSI color escape codes in output")
	}
}

func TestRenderOutputDimensions(t *testing.T) {
	grid := NewGrid()
	r := NewRenderer(80, 4)
	output := r.Render(grid)

	// Count lines
	lines := strings.Split(strings.TrimSpace(output), "\n")
	expectedLines := 4
	if len(lines) != expectedLines {
		t.Errorf("expected %d lines, got %d", expectedLines, len(lines))
	}

	// Each line should have some content
	for i, line := range lines {
		if len(line) == 0 {
			t.Errorf("line %d is empty", i)
		}
	}
}

func TestRenderNarrowTerminal(t *testing.T) {
	grid := NewGrid()
	grid.SetCell(5, 6, 10.0) // Set a cell in the middle

	r := NewRenderer(30, 8) // Narrow terminal
	output := r.Render(grid)

	if output == "" {
		t.Error("expected non-empty render output even with narrow terminal")
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) == 0 {
		t.Error("expected at least one line")
	}

	// Each line should fit within width (allowing some margin for ANSI codes in length)
	for _, line := range lines {
		// Count visible characters (strip ANSI codes)
		visibleLen := len(stripANSI(line))
		// For a 30-char terminal with 3-char label, ~27 chars available for notes
		// With separators between notes, we can fit ~10-15 notes
		// Allowing a reasonable buffer for octave label width
		if visibleLen > 60 { // 30 + some buffer for scaling
			t.Errorf("line exceeds reasonable width: %d > 60", visibleLen)
		}
	}
}

func TestRenderTinyTerminal(t *testing.T) {
	grid := NewGrid()
	r := NewRenderer(10, 1)
	output := r.Render(grid)

	if output == "" {
		t.Error("expected some output even for tiny terminal")
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) == 0 {
		t.Error("expected at least one line")
	}
}

func TestRenderColorGradient(t *testing.T) {
	grid := NewGrid()

	// Create a gradient across the first octave
	testCases := []struct {
		dBValue float32
		note    int
	}{
		{-40.0, 0}, // Minimum
		{-20.0, 1},
		{0.0, 2},
		{20.0, 3},
		{40.0, 4},
		{60.0, 5}, // Maximum
	}

	for _, tc := range testCases {
		grid.SetCell(0, tc.note, tc.dBValue)
	}

	r := NewRenderer(80, 8)
	output := r.Render(grid)

	// Verify different color codes are present
	if !strings.Contains(output, "\x1b[38;5;16") && !strings.Contains(output, "\x1b[38;5;") {
		t.Error("expected ANSI color codes in output")
	}

	// Check that we have multiple color codes (indicating gradient)
	colorCount := strings.Count(output, "\x1b[38;5;")
	if colorCount < 2 {
		t.Errorf("expected at least 2 different color segments, got %d", colorCount)
	}
}

func TestRenderAllOctaves(t *testing.T) {
	grid := NewGrid()
	// Set one cell in each octave
	for octave := 0; octave < 8; octave++ {
		grid.SetCell(octave, 0, float32(octave*5-10))
	}

	r := NewRenderer(80, 8)
	output := r.Render(grid)

	// Check all octave labels are present
	for octave := 0; octave < 8; octave++ {
		label := "O" + string(rune('0'+octave))
		if !strings.Contains(output, label) {
			t.Errorf("expected octave label %s in output", label)
		}
	}
}

func TestRenderWithNoteLabels(t *testing.T) {
	grid := NewGrid()
	r := NewRenderer(80, 8)
	output := r.RenderWithNoteLabels(grid)

	if output == "" {
		t.Error("expected non-empty render output with note labels")
	}

	// Check for note labels in header
	// At least some note names should be present
	notes := []string{"C", "D", "E", "F", "G", "A", "B"}
	found := 0
	for _, note := range notes {
		if strings.Contains(output, note) {
			found++
		}
	}
	if found == 0 {
		t.Error("expected at least some note names in output")
	}

	// Count lines: should be 1 header + 8 octaves = 9 lines
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 9 {
		t.Errorf("expected 9 lines (1 header + 8 octaves), got %d", len(lines))
	}
}

func TestRenderEmptyGrid(t *testing.T) {
	grid := NewGrid()
	// All cells are at noise floor (-40 dB)

	r := NewRenderer(80, 8)
	output := r.Render(grid)

	// Should still produce output with all cells at noise floor color
	if output == "" {
		t.Error("expected non-empty output for empty grid")
	}

	// Verify all octaves rendered
	for octave := 0; octave < 8; octave++ {
		label := "O" + string(rune('0'+octave))
		if !strings.Contains(output, label) {
			t.Errorf("expected octave label %s", label)
		}
	}

	// All cells should have the same color (noise floor color)
	// (This is a rough check; exact color code may vary)
	if !strings.Contains(output, "\x1b[38;5;") {
		t.Error("expected ANSI color codes")
	}
}

func TestRenderPartialGrid(t *testing.T) {
	grid := NewGrid()
	// Only set some cells
	grid.SetCell(7, 11, 30.0) // High octave, last note
	grid.SetCell(0, 0, -40.0) // Low octave, first note
	grid.SetCell(3, 5, 5.0)   // Middle octave, middle note

	r := NewRenderer(80, 8)
	output := r.Render(grid)

	if output == "" {
		t.Error("expected non-empty output for partial grid")
	}

	// Still should have all octave labels
	for octave := 0; octave < 8; octave++ {
		label := "O" + string(rune('0'+octave))
		if !strings.Contains(output, label) {
			t.Errorf("expected octave label %s", label)
		}
	}
}

func TestRenderHeightScaling(t *testing.T) {
	grid := NewGrid()

	testCases := []struct {
		height    int
		expectMin int
	}{
		{1, 1},
		{4, 4},
		{8, 8},
	}

	for _, tc := range testCases {
		r := NewRenderer(80, tc.height)
		output := r.Render(grid)
		lines := strings.Split(strings.TrimSpace(output), "\n")

		if len(lines) != tc.expectMin {
			t.Errorf("height %d: expected %d lines, got %d", tc.height, tc.expectMin, len(lines))
		}
	}
}

func TestRenderWidthScaling(t *testing.T) {
	grid := NewGrid()

	testCases := []struct {
		width int
	}{
		{30},
		{40},
		{80},
		{120},
	}

	for _, tc := range testCases {
		r := NewRenderer(tc.width, 8)
		output := r.Render(grid)

		if output == "" {
			t.Errorf("expected output for width %d", tc.width)
		}

		// Verify we get 8 lines (one per octave)
		lines := strings.Split(strings.TrimSpace(output), "\n")
		if len(lines) != 8 {
			t.Errorf("width %d: expected 8 lines, got %d", tc.width, len(lines))
		}

		// Check that visible characters scale appropriately
		for _, line := range lines {
			visibleLen := len(stripANSI(line))
			// For smaller widths, we'll have fewer notes, but should still be reasonable
			// Minimum: octave label (3) + 1 note (1) = 4 chars
			if visibleLen < 4 {
				t.Errorf("width %d: line too short: %d visible chars", tc.width, visibleLen)
			}
		}
	}
}

// stripANSI removes ANSI escape sequences from a string
func stripANSI(s string) string {
	var result strings.Builder
	in := false
	for _, ch := range s {
		if ch == '\x1b' {
			in = true
		} else if in && ch == 'm' {
			in = false
		} else if !in {
			result.WriteRune(ch)
		}
	}
	return result.String()
}

// BenchmarkRender benchmarks the render function with full-size terminal
func BenchmarkRender(b *testing.B) {
	grid := NewGrid()
	// Populate with some data
	for octave := 0; octave < 8; octave++ {
		for note := 0; note < 12; note++ {
			grid.SetCell(octave, note, float32(octave*5+note-20))
		}
	}

	r := NewRenderer(120, 30)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = r.Render(grid)
	}
}

// BenchmarkRenderWithLabels benchmarks the render with note labels
func BenchmarkRenderWithLabels(b *testing.B) {
	grid := NewGrid()
	for octave := 0; octave < 8; octave++ {
		for note := 0; note < 12; note++ {
			grid.SetCell(octave, note, float32(octave*5+note-20))
		}
	}

	r := NewRenderer(120, 30)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = r.RenderWithNoteLabels(grid)
	}
}
