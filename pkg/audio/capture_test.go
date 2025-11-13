package audio

import (
	"sync/atomic"
	"testing"
	"time"
)

// TestNewAudioCapture tests AudioCapture initialization.
func TestNewAudioCapture(t *testing.T) {
	capture, err := NewAudioCapture(4096)
	if err != nil {
		t.Skipf("Failed to initialize capture (Blackhole may not be available): %v", err)
	}
	defer capture.Close()

	if capture.bufferSize != 4096 {
		t.Errorf("expected buffer size 4096, got %d", capture.bufferSize)
	}

	if capture.deviceName == "" {
		t.Error("device name should not be empty")
	}
}

// TestAudioCaptureStartStop tests the capture lifecycle.
func TestAudioCaptureStartStop(t *testing.T) {
	capture, err := NewAudioCapture(4096)
	if err != nil {
		t.Skipf("Failed to initialize capture: %v", err)
	}
	defer capture.Close()

	if err := capture.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if !capture.IsRunning() {
		t.Error("capture should be running after Start")
	}

	if err := capture.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	if capture.IsRunning() {
		t.Error("capture should not be running after Stop")
	}
}

// TestAudioCaptureStartAlreadyRunning tests that Start fails when already running.
func TestAudioCaptureStartAlreadyRunning(t *testing.T) {
	capture, err := NewAudioCapture(4096)
	if err != nil {
		t.Skipf("Failed to initialize capture: %v", err)
	}
	defer capture.Close()

	if err := capture.Start(); err != nil {
		t.Fatalf("first Start failed: %v", err)
	}

	if err := capture.Start(); err == nil {
		capture.Stop()
		t.Error("second Start should fail when already running")
	}

	capture.Stop()
}

// TestAudioCaptureReadAudio tests reading audio frames.
func TestAudioCaptureReadAudio(t *testing.T) {
	capture, err := NewAudioCapture(4096)
	if err != nil {
		t.Skipf("Failed to initialize capture: %v", err)
	}
	defer capture.Close()

	if err := capture.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Try to read audio for a short duration
	received := atomic.Bool{}
	timeout := time.After(500 * time.Millisecond)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			if !received.Load() {
				t.Error("no audio frames received after 500ms")
			}
			capture.Stop()
			return
		case <-ticker.C:
			frames := capture.ReadAudio()
			if frames != nil && len(frames) > 0 {
				received.Store(true)
				if len(frames) != FramesPerBuffer {
					t.Errorf("expected %d frames, got %d", FramesPerBuffer, len(frames))
				}
				capture.Stop()
				return
			}
		}
	}
}

// TestAudioCaptureGetDeviceName tests device name retrieval.
func TestAudioCaptureGetDeviceName(t *testing.T) {
	capture, err := NewAudioCapture(4096)
	if err != nil {
		t.Skipf("Failed to initialize capture: %v", err)
	}
	defer capture.Close()

	name := capture.GetDeviceName()
	if name == "" {
		t.Error("device name should not be empty")
	}
}

// TestAudioCaptureClose tests proper cleanup.
func TestAudioCaptureClose(t *testing.T) {
	capture, err := NewAudioCapture(4096)
	if err != nil {
		t.Skipf("Failed to initialize capture: %v", err)
	}

	if err := capture.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if err := capture.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	if capture.IsRunning() {
		t.Error("capture should not be running after Close")
	}
}
