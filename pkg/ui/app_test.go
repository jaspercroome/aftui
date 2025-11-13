package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestNewModel verifies that NewModel creates a properly initialized Model.
func TestNewModel(t *testing.T) {
	m := NewModel()

	if m.grid == nil {
		t.Error("expected grid to be initialized, got nil")
	}
	if m.renderer == nil {
		t.Error("expected renderer to be initialized, got nil")
	}
	if m.width != 80 {
		t.Errorf("expected width=80, got %d", m.width)
	}
	if m.height != 24 {
		t.Errorf("expected height=24, got %d", m.height)
	}
	if m.shouldQuit {
		t.Error("expected shouldQuit=false initially")
	}
}

// TestNewModelWithGrid verifies that NewModelWithGrid uses the provided grid.
func TestNewModelWithGrid(t *testing.T) {
	customGrid := NewGrid()
	m := NewModelWithGrid(customGrid)

	if m.grid != customGrid {
		t.Error("expected NewModelWithGrid to use the provided grid")
	}
	if m.renderer == nil {
		t.Error("expected renderer to be initialized")
	}
	if m.width != 80 {
		t.Errorf("expected width=80, got %d", m.width)
	}
	if m.height != 24 {
		t.Errorf("expected height=24, got %d", m.height)
	}
}

// TestInit verifies that Init returns commands to set up the TUI.
func TestInit(t *testing.T) {
	m := NewModel()
	cmd := m.Init()

	if cmd == nil {
		t.Error("expected Init to return a command, got nil")
	}
}

// TestUpdateWindowSizeMsg verifies that window resize events update dimensions.
func TestUpdateWindowSizeMsg(t *testing.T) {
	m := NewModel()
	newWidth := 120
	newHeight := 40

	msg := tea.WindowSizeMsg{
		Width:  newWidth,
		Height: newHeight,
	}

	model, cmd := m.Update(msg)

	if model != m {
		t.Error("expected Update to return the same model")
	}
	if cmd == nil {
		t.Error("expected Update to return a tick command")
	}
	if m.width != newWidth {
		t.Errorf("expected width=%d, got %d", newWidth, m.width)
	}
	if m.height != newHeight {
		t.Errorf("expected height=%d, got %d", newHeight, m.height)
	}
}

// TestUpdateWindowSizeMsgUpdatesRenderer verifies that the renderer is updated on resize.
func TestUpdateWindowSizeMsgUpdatesRenderer(t *testing.T) {
	m := NewModel()
	originalRendererWidth := m.renderer.width
	newWidth := 160
	newHeight := 50

	msg := tea.WindowSizeMsg{
		Width:  newWidth,
		Height: newHeight,
	}

	m.Update(msg)

	if m.renderer.width == originalRendererWidth {
		t.Error("expected renderer width to be updated on window resize")
	}
	if m.renderer.width != newWidth {
		t.Errorf("expected renderer width=%d, got %d", newWidth, m.renderer.width)
	}
	if m.renderer.height != newHeight {
		t.Errorf("expected renderer height=%d, got %d", newHeight, m.renderer.height)
	}
}

// TestUpdateQuitKey verifies that 'q' key causes quit.
func TestUpdateQuitKey(t *testing.T) {
	m := NewModel()
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}

	model, cmd := m.Update(msg)

	if model != m {
		t.Error("expected Update to return the same model")
	}
	if cmd == nil {
		t.Error("expected Update to return a quit command")
	}
	if !m.shouldQuit {
		t.Error("expected shouldQuit to be true after 'q' key")
	}
}

// TestUpdateCtrlCKey verifies that Ctrl+C causes quit.
func TestUpdateCtrlCKey(t *testing.T) {
	m := NewModel()
	msg := tea.KeyMsg{Type: tea.KeyCtrlC}

	model, cmd := m.Update(msg)

	if model != m {
		t.Error("expected Update to return the same model")
	}
	if cmd == nil {
		t.Error("expected Update to return a quit command")
	}
	if !m.shouldQuit {
		t.Error("expected shouldQuit to be true after Ctrl+C")
	}
}

// TestUpdateTickMsg verifies that tick messages trigger refresh.
func TestUpdateTickMsg(t *testing.T) {
	m := NewModel()
	msg := tickMsg{}

	model, cmd := m.Update(msg)

	if model != m {
		t.Error("expected Update to return the same model")
	}
	if cmd == nil {
		t.Error("expected Update to return a tick command for continuous refresh")
	}
}

// TestUpdateUnknownMsg verifies that unknown messages are ignored.
func TestUpdateUnknownMsg(t *testing.T) {
	m := NewModel()
	msg := "unknown message"

	model, cmd := m.Update(msg)

	if model != m {
		t.Error("expected Update to return the same model")
	}
	if cmd != nil {
		t.Error("expected Update to return nil command for unknown message")
	}
}

// TestView verifies that View returns rendered grid output.
func TestView(t *testing.T) {
	m := NewModel()
	// Set a test value in the grid
	m.grid.SetCell(7, 0, 0.0) // Top octave, first note

	output := m.View()

	if output == "" {
		t.Error("expected View to return non-empty string")
	}
	// Check that output contains ANSI color codes
	if len(output) < 2 || !contains(output, "O") {
		t.Error("expected View to contain octave label 'O'")
	}
}

// TestViewAfterQuit verifies that View returns empty string after quit.
func TestViewAfterQuit(t *testing.T) {
	m := NewModel()
	m.shouldQuit = true

	output := m.View()

	if output != "" {
		t.Errorf("expected View to return empty string after quit, got %q", output)
	}
}

// TestGridMethod verifies that Grid() returns the embedded grid.
func TestGridMethod(t *testing.T) {
	m := NewModel()

	grid := m.Grid()

	if grid != m.grid {
		t.Error("expected Grid() to return the embedded grid")
	}
	if grid == nil {
		t.Error("expected Grid() to return non-nil grid")
	}
}

// TestMultipleResizeEvents verifies that model handles multiple resize events.
func TestMultipleResizeEvents(t *testing.T) {
	m := NewModel()

	widths := []int{80, 120, 160, 100}
	heights := []int{24, 40, 50, 30}

	for i, w := range widths {
		h := heights[i]
		msg := tea.WindowSizeMsg{Width: w, Height: h}
		m.Update(msg)

		if m.width != w {
			t.Errorf("iteration %d: expected width=%d, got %d", i, w, m.width)
		}
		if m.height != h {
			t.Errorf("iteration %d: expected height=%d, got %d", i, h, m.height)
		}
	}
}

// TestGridPersistenceAcrossUpdates verifies that grid data persists during updates.
func TestGridPersistenceAcrossUpdates(t *testing.T) {
	m := NewModel()
	testValue := float32(10.5)
	m.grid.SetCell(3, 6, testValue)

	// Send a tick message (should not clear grid)
	m.Update(tickMsg{})

	retrieved := m.grid.GetCell(3, 6)
	if retrieved != testValue {
		t.Errorf("expected grid value to persist, got %f, expected %f", retrieved, testValue)
	}
}

// contains is a helper to check if a string contains a substring.
func contains(s, substr string) bool {
	for i := 0; i < len(s)-len(substr)+1; i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
