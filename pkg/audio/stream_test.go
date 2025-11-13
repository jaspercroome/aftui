package audio

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestNewStream tests Stream creation with a valid device.
func TestNewStream(t *testing.T) {
	// Find Blackhole device for testing
	device, err := FindBlackhole()
	if err != nil {
		t.Skipf("Blackhole device not found, skipping test: %v", err)
	}

	stream, err := NewStream(*device, 2048)
	if err != nil {
		t.Fatalf("NewStream failed: %v", err)
	}
	defer stream.Close()

	if stream.sampleRate != 44100 {
		t.Errorf("expected sample rate 44100, got %d", stream.sampleRate)
	}

	if stream.frameSize != 2048 {
		t.Errorf("expected frame size 2048, got %d", stream.frameSize)
	}

	if stream.IsRunning() {
		t.Error("stream should not be running after creation")
	}
}

// TestNewStreamInvalidDevice tests Stream creation with an invalid device.
func TestNewStreamInvalidDevice(t *testing.T) {
	invalidDevice := AudioDevice{
		Name:       "NonExistentDevice",
		Channels:   1,
		SampleRate: 44100,
	}

	_, err := NewStream(invalidDevice, 2048)
	if err == nil {
		t.Error("NewStream should fail with invalid device")
	}
}

// TestStreamStartStop tests the stream lifecycle.
func TestStreamStartStop(t *testing.T) {
	device, err := FindBlackhole()
	if err != nil {
		t.Skipf("Blackhole device not found, skipping test: %v", err)
	}

	stream, err := NewStream(*device, 2048)
	if err != nil {
		t.Fatalf("NewStream failed: %v", err)
	}
	defer stream.Close()

	// Start the stream
	if err := stream.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if !stream.IsRunning() {
		t.Error("stream should be running after Start")
	}

	// Stop the stream
	if err := stream.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	if stream.IsRunning() {
		t.Error("stream should not be running after Stop")
	}
}

// TestStreamStartAlreadyRunning tests that Start fails when stream is already running.
func TestStreamStartAlreadyRunning(t *testing.T) {
	device, err := FindBlackhole()
	if err != nil {
		t.Skipf("Blackhole device not found, skipping test: %v", err)
	}

	stream, err := NewStream(*device, 2048)
	if err != nil {
		t.Fatalf("NewStream failed: %v", err)
	}
	defer stream.Close()

	if err := stream.Start(); err != nil {
		t.Fatalf("first Start failed: %v", err)
	}

	// Try to start again
	if err := stream.Start(); err == nil {
		stream.Stop()
		t.Error("second Start should fail when stream is already running")
	}

	stream.Stop()
}

// TestStreamStopWhenNotRunning tests that Stop is a no-op when not running.
func TestStreamStopWhenNotRunning(t *testing.T) {
	device, err := FindBlackhole()
	if err != nil {
		t.Skipf("Blackhole device not found, skipping test: %v", err)
	}

	stream, err := NewStream(*device, 2048)
	if err != nil {
		t.Fatalf("NewStream failed: %v", err)
	}
	defer stream.Close()

	// Stop without starting should not panic or error
	if err := stream.Stop(); err != nil {
		t.Fatalf("Stop failed when not running: %v", err)
	}
}

// TestStreamCallbacks tests that registered callbacks are invoked.
func TestStreamCallbacks(t *testing.T) {
	device, err := FindBlackhole()
	if err != nil {
		t.Skipf("Blackhole device not found, skipping test: %v", err)
	}

	stream, err := NewStream(*device, 2048)
	if err != nil {
		t.Fatalf("NewStream failed: %v", err)
	}
	defer stream.Close()

	var frameCount atomic.Int32
	var callbackMu sync.Mutex
	var receivedFrames [][]float32

	// Register a callback that counts frames
	stream.RegisterCallback(func(frames []float32) {
		if len(frames) > 0 {
			frameCount.Add(1)
			callbackMu.Lock()
			// Store a copy of the frame
			frameCopy := make([]float32, len(frames))
			copy(frameCopy, frames)
			receivedFrames = append(receivedFrames, frameCopy)
			callbackMu.Unlock()
		}
	})

	// Start the stream
	if err := stream.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Let it run for a short time to capture some frames
	time.Sleep(200 * time.Millisecond)

	// Stop the stream
	if err := stream.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	if frameCount.Load() == 0 {
		t.Error("no frames were captured")
	}

	// Verify frame data
	callbackMu.Lock()
	if len(receivedFrames) == 0 {
		callbackMu.Unlock()
		t.Error("no frames were received by callback")
		return
	}

	for i, frame := range receivedFrames {
		if len(frame) != 2048 {
			t.Errorf("frame %d has unexpected size %d, expected 2048", i, len(frame))
		}
	}
	callbackMu.Unlock()
}

// TestStreamMultipleCallbacks tests that multiple callbacks are all invoked.
func TestStreamMultipleCallbacks(t *testing.T) {
	device, err := FindBlackhole()
	if err != nil {
		t.Skipf("Blackhole device not found, skipping test: %v", err)
	}

	stream, err := NewStream(*device, 2048)
	if err != nil {
		t.Fatalf("NewStream failed: %v", err)
	}
	defer stream.Close()

	var cb1Count, cb2Count atomic.Int32

	// Register multiple callbacks
	stream.RegisterCallback(func(frames []float32) {
		if len(frames) > 0 {
			cb1Count.Add(1)
		}
	})

	stream.RegisterCallback(func(frames []float32) {
		if len(frames) > 0 {
			cb2Count.Add(1)
		}
	})

	// Start the stream
	if err := stream.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Let it run for a short time
	time.Sleep(200 * time.Millisecond)

	// Stop the stream
	if err := stream.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	if cb1Count.Load() == 0 {
		t.Error("first callback was not invoked")
	}

	if cb2Count.Load() == 0 {
		t.Error("second callback was not invoked")
	}

	// Both callbacks should have been invoked for the same frames
	if cb1Count.Load() != cb2Count.Load() {
		t.Errorf("callback invocation counts differ: cb1=%d, cb2=%d", cb1Count.Load(), cb2Count.Load())
	}
}

// TestStreamNilCallback tests that RegisterCallback handles nil gracefully.
func TestStreamNilCallback(t *testing.T) {
	device, err := FindBlackhole()
	if err != nil {
		t.Skipf("Blackhole device not found, skipping test: %v", err)
	}

	stream, err := NewStream(*device, 2048)
	if err != nil {
		t.Fatalf("NewStream failed: %v", err)
	}
	defer stream.Close()

	// Registering a nil callback should not panic
	stream.RegisterCallback(nil)

	// Start and stop should work fine
	if err := stream.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	if err := stream.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
}

// TestStreamClose tests that Close properly releases resources.
func TestStreamClose(t *testing.T) {
	device, err := FindBlackhole()
	if err != nil {
		t.Skipf("Blackhole device not found, skipping test: %v", err)
	}

	stream, err := NewStream(*device, 2048)
	if err != nil {
		t.Fatalf("NewStream failed: %v", err)
	}

	if err := stream.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Close should stop the stream and not panic
	if err := stream.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	if stream.IsRunning() {
		t.Error("stream should not be running after Close")
	}
}
