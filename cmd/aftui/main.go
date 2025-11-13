package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	"audioforma.local/aftui/pkg/analysis"
	"audioforma.local/aftui/pkg/audio"
	"audioforma.local/aftui/pkg/ui"
	tea "github.com/charmbracelet/bubbletea"
)

var verbose *bool

func main() {
	listDevices := flag.Bool("list-devices", false, "List available audio devices and exit")
	deviceOverride := flag.String("device", "", "Override device selection (device name or index)")
	verbose = flag.Bool("verbose", false, "Enable verbose debug output")
	flag.Parse()

	if *listDevices {
		listAudioDevices()
		return
	}

	// Initialize audio capture with optional device override
	capture, err := initializeAudioCapture(*deviceOverride)
	if err != nil {
		log.Fatalf("Failed to initialize audio capture: %v", err)
	}
	defer capture.Close()

	if *verbose {
		log.Printf("Using device: %s", capture.GetDeviceName())
	}

	// Initialize processing pipeline
	pipeline := analysis.NewPipeline()

	// Create UI model using the pipeline's grid
	model := ui.NewModelWithGrid(pipeline.GetGrid())

	// Start audio capture
	if err := capture.Start(); err != nil {
		log.Fatalf("Failed to start capture: %v", err)
	}
	defer capture.Stop()

	if *verbose {
		log.Println("Audio capture started")
	}

	// Start audio processing goroutine
	go processAudio(capture, pipeline, model)

	// Initialize and run Bubble Tea application
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatalf("Bubble Tea error: %v", err)
	}

	if *verbose {
		log.Println("Application terminated gracefully")
	}
}

// processAudio continuously reads audio frames and updates the pipeline
func processAudio(capture *audio.AudioCapture, pipeline *analysis.Pipeline, model *ui.Model) {
	for {
		samples := capture.ReadAudio()
		if samples != nil {
			pipeline.ProcessFrame(samples)
			// The pipeline updates its internal grid, which the model accesses via GetGrid()
		}
	}
}

// initializeAudioCapture initializes audio capture, with optional device override.
// If deviceOverride is empty, uses the default (Blackhole or first input device).
// If deviceOverride is non-empty, attempts to match it by name or use as index.
func initializeAudioCapture(deviceOverride string) (*audio.AudioCapture, error) {
	if deviceOverride == "" {
		// Use default device selection
		return audio.NewAudioCapture(audio.FramesPerBuffer * 2)
	}

	if *verbose {
		fmt.Printf("Attempting to use device: %s\n", deviceOverride)
	}

	// TODO: Implement device override logic
	// For now, just use default
	return audio.NewAudioCapture(audio.FramesPerBuffer * 2)
}

func listAudioDevices() {
	devices, err := audio.ListDevices()
	if err != nil {
		log.Fatalf("Error listing devices: %v", err)
	}

	if len(devices) == 0 {
		log.Println("No audio input devices found")
		return
	}

	log.Println("Available audio input devices:")
	for i, device := range devices {
		fmt.Printf("%d. %s (channels: %d, sample rate: %.0f Hz)\n", i, device.Name, device.Channels, device.SampleRate)
		if strings.Contains(strings.ToLower(device.Name), "blackhole") {
			fmt.Printf("   ^ This is the Blackhole device\n")
		}
	}
}
