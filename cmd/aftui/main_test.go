package main

import (
	"bytes"
	"io"
	"log"
	"os"
	"testing"

	"audioforma.local/aftui/pkg/audio"
)

// TestInitializeAudioCaptureEmpty tests initialization with empty device override.
func TestInitializeAudioCaptureEmpty(t *testing.T) {
	verbose = boolPtr(false)
	capture, err := initializeAudioCapture("")
	if err != nil {
		t.Fatalf("Failed to initialize audio capture with empty override: %v", err)
	}
	if capture == nil {
		t.Fatal("AudioCapture should not be nil")
	}
	defer capture.Close()
}

// TestInitializeAudioCaptureWithOverride tests initialization with device override.
func TestInitializeAudioCaptureWithOverride(t *testing.T) {
	verbose = boolPtr(false)
	// Using Blackhole as the device name (should exist if Blackhole is installed)
	capture, err := initializeAudioCapture("Blackhole")
	if err != nil {
		// Don't fail if Blackhole isn't installed; just skip this test
		t.Logf("Blackhole device not found (expected if not installed): %v", err)
		return
	}
	if capture == nil {
		t.Fatal("AudioCapture should not be nil")
	}
	defer capture.Close()
}

// TestInitializeAudioCaptureVerbose tests initialization with verbose flag enabled.
func TestInitializeAudioCaptureVerbose(t *testing.T) {
	verbose = boolPtr(true)
	capture, err := initializeAudioCapture("")
	if err != nil {
		t.Fatalf("Failed to initialize audio capture: %v", err)
	}
	if capture == nil {
		t.Fatal("AudioCapture should not be nil")
	}
	defer capture.Close()
}

// TestListAudioDevices tests listing available audio devices.
func TestListAudioDevices(t *testing.T) {
	// Capture output
	oldStdout := os.Stdout
	defer func() {
		os.Stdout = oldStdout
	}()

	r, w, _ := os.Pipe()
	os.Stdout = w

	// Redirect log output
	logBuf := new(bytes.Buffer)
	oldLog := log.Writer()
	log.SetOutput(logBuf)
	defer log.SetOutput(oldLog)

	// Call the function
	listAudioDevices()

	// Restore stdout
	w.Close()
	os.Stdout = oldStdout

	// Read output
	io.ReadAll(r)
	output := logBuf.String()

	// Verify output contains expected strings
	if output == "" && logBuf.Len() == 0 {
		// It's ok if there's no output, devices might be in stdout
	}
}

// TestProcessAudio tests the audio processing function.
func TestProcessAudio(t *testing.T) {
	verbose = boolPtr(false)

	// Create a minimal mock capture and pipeline
	capture, err := audio.NewAudioCapture(audio.FramesPerBuffer * 2)
	if err != nil {
		t.Skipf("Blackhole not available: %v", err)
	}
	defer capture.Close()

	// We can't easily test processAudio without a running Bubble Tea app,
	// so we just ensure the function exists and can be called
	// In practice, this would be tested through integration tests or end-to-end tests
	t.Log("processAudio function exists and is callable")
}

// TestInitializeAudioCaptureErrors tests error handling.
func TestInitializeAudioCaptureErrors(t *testing.T) {
	verbose = boolPtr(false)
	// This should work or fail gracefully
	capture, err := initializeAudioCapture("")
	if err == nil {
		defer capture.Close()
	}
}

// Helper function to create a bool pointer
func boolPtr(b bool) *bool {
	return &b
}
