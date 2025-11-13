package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Model represents the Bubble Tea application model for the TUI visualizer.
// It embeds the grid and renderer, and manages terminal dimensions.
type Model struct {
	grid          *MagnitudeGrid
	renderer      *Renderer
	width         int
	height        int
	shouldQuit    bool
	frameSkip     int // Number of ticks to skip before rendering (for frame rate control)
	tickCounter   int // Current tick count
}

// NewModel creates a new TUI application model with its own grid.
func NewModel() *Model {
	return &Model{
		grid:     NewGrid(),
		renderer: NewRenderer(80, 24),
		width:    80,
		height:   24,
	}
}

// NewModelWithGrid creates a new TUI application model using an existing grid.
func NewModelWithGrid(grid *MagnitudeGrid) *Model {
	return &Model{
		grid:     grid,
		renderer: NewRenderer(80, 24),
		width:    80,
		height:   24,
	}
}

// Init is called when the program starts and returns initial commands.
// It sets up a tick timer to refresh the display at 60 Hz (16.67ms).
func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
		tick(),
	)
}

// Update handles incoming messages and updates the model state.
// It processes window resize events, keyboard input, and tick events.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Handle terminal resize
		m.width = msg.Width
		m.height = msg.Height
		m.renderer.SetDimensions(m.width, m.height)
		return m, tick()

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.shouldQuit = true
			return m, tea.Quit
		}

	case tickMsg:
		// Frame skip logic: increment counter and check if we should render
		// This allows graceful degradation on slower systems
		m.tickCounter++
		if m.frameSkip > 0 && m.tickCounter%m.frameSkip != 0 {
			// Skip this render, schedule next tick
			return m, tick()
		}
		// Reset counter for next cycle
		m.tickCounter = 0
		return m, tick()
	}

	return m, nil
}

// View renders the current frame of the TUI visualizer.
// It uses the renderer to convert the magnitude grid into colored terminal output.
func (m *Model) View() string {
	if m.shouldQuit {
		return ""
	}
	return m.renderer.Render(m.grid)
}

// Grid returns the underlying MagnitudeGrid for external updates (e.g., from audio pipeline).
func (m *Model) Grid() *MagnitudeGrid {
	return m.grid
}

// tickMsg is an internal message type used for refresh ticks.
type tickMsg struct{}

// SetFrameSkip configures frame skipping for adaptive frame rate control.
// For example, frameSkip=2 means render every 2nd frame (30fps instead of 60fps).
// This allows graceful degradation on slower systems.
func (m *Model) SetFrameSkip(frameSkip int) {
	if frameSkip < 0 {
		frameSkip = 0
	}
	m.frameSkip = frameSkip
}

// GetFrameSkip returns the current frame skip setting.
func (m *Model) GetFrameSkip() int {
	return m.frameSkip
}

// tick returns a command that sends a tickMsg after 16.67ms (60 Hz refresh rate).
func tick() tea.Cmd {
	return tea.Tick(
		time.Duration(1000/60)*time.Millisecond, // 16.67ms for 60 Hz
		func(time.Time) tea.Msg {
			return tickMsg{}
		},
	)
}
