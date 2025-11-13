package audio

import (
	"fmt"
	"sync"

	"github.com/gordonklaus/portaudio"
)

// FrameCallback is the signature for audio frame callbacks.
type FrameCallback func(frames []float32)

// Stream represents an active audio input stream from PortAudio.
// It manages the lifecycle of audio capture and dispatches frames to registered callbacks.
type Stream struct {
	stream        *portaudio.Stream
	device        *portaudio.DeviceInfo
	sampleRate    int
	frameSize     int
	isRunning     bool
	mu            sync.Mutex
	callbacks     []FrameCallback
	callbackMu    sync.RWMutex
	paInitialized bool
}

// NewStream creates a new audio stream from the specified device.
// frameSize should be 2048 samples for ~46ms at 44.1kHz.
// The sample rate is fixed to 44,100 Hz (mono).
func NewStream(device AudioDevice, frameSize int) (*Stream, error) {
	// Initialize PortAudio if not already done
	if err := portaudio.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize portaudio: %w", err)
	}

	// Find the PortAudio device by name
	paDevices, err := portaudio.Devices()
	if err != nil {
		portaudio.Terminate()
		return nil, fmt.Errorf("failed to list portaudio devices: %w", err)
	}

	var paDevice *portaudio.DeviceInfo
	for _, d := range paDevices {
		if d.Name == device.Name && d.MaxInputChannels > 0 {
			paDevice = d
			break
		}
	}

	if paDevice == nil {
		portaudio.Terminate()
		return nil, fmt.Errorf("device %q not found or has no input channels", device.Name)
	}

	s := &Stream{
		device:        paDevice,
		sampleRate:    44100, // Fixed at 44.1kHz
		frameSize:     frameSize,
		isRunning:     false,
		callbacks:     make([]FrameCallback, 0),
		paInitialized: true,
	}

	// Create the PortAudio stream with mono input
	stream, err := portaudio.OpenStream(
		portaudio.StreamParameters{
			Input: portaudio.StreamDeviceParameters{
				Device:   paDevice,
				Channels: 1, // Mono
				Latency:  paDevice.DefaultLowInputLatency,
			},
			SampleRate:      float64(s.sampleRate),
			FramesPerBuffer: frameSize,
		},
		s.processFrames,
	)
	if err != nil {
		portaudio.Terminate()
		return nil, fmt.Errorf("failed to open portaudio stream: %w", err)
	}

	s.stream = stream
	return s, nil
}

// Start begins audio capture from the stream.
// Returns an error if the stream is already running or if PortAudio fails.
func (s *Stream) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isRunning {
		return fmt.Errorf("stream is already running")
	}

	if err := s.stream.Start(); err != nil {
		return fmt.Errorf("failed to start stream: %w", err)
	}

	s.isRunning = true
	return nil
}

// Stop halts audio capture from the stream.
// If the stream is not running, it's a no-op.
func (s *Stream) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.isRunning {
		return nil
	}

	if err := s.stream.Stop(); err != nil {
		return fmt.Errorf("failed to stop stream: %w", err)
	}

	s.isRunning = false
	return nil
}

// RegisterCallback registers a callback function to be invoked with each audio frame.
// Multiple callbacks can be registered; they are called sequentially.
func (s *Stream) RegisterCallback(fn FrameCallback) {
	if fn == nil {
		return
	}
	s.callbackMu.Lock()
	defer s.callbackMu.Unlock()
	s.callbacks = append(s.callbacks, fn)
}

// Close stops the stream and releases all PortAudio resources.
// After Close, the Stream should not be used.
func (s *Stream) Close() error {
	s.Stop()
	if s.stream != nil {
		if err := s.stream.Close(); err != nil {
			return fmt.Errorf("failed to close stream: %w", err)
		}
	}
	if s.paInitialized {
		portaudio.Terminate()
		s.paInitialized = false
	}
	return nil
}

// IsRunning returns whether the stream is currently running.
func (s *Stream) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.isRunning
}

// processFrames is the internal PortAudio callback that dispatches frames to registered callbacks.
func (s *Stream) processFrames(in []float32) {
	// Copy the input to avoid aliasing issues with PortAudio's buffer management
	frames := make([]float32, len(in))
	copy(frames, in)

	// Invoke all registered callbacks with the frame data
	s.callbackMu.RLock()
	callbacks := s.callbacks
	s.callbackMu.RUnlock()

	for _, cb := range callbacks {
		cb(frames)
	}
}
