package audio

import (
	"fmt"
	"sync"

	"github.com/gordonklaus/portaudio"
)

const (
	SampleRate      = 44100
	ChannelCount    = 1
	FramesPerBuffer = 2048
)

type AudioCapture struct {
	stream     *portaudio.Stream
	buffer     chan []float32
	bufferSize int
	mu         sync.Mutex
	isRunning  bool
	deviceName string
}

// NewAudioCapture initializes PortAudio and creates a capture stream from Blackhole
func NewAudioCapture(bufferSize int) (*AudioCapture, error) {
	if err := portaudio.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize portaudio: %w", err)
	}

	ac := &AudioCapture{
		buffer:     make(chan []float32, 4),
		bufferSize: bufferSize,
	}

	// Find Blackhole device
	device, err := findBlackholeDevice()
	if err != nil {
		portaudio.Terminate()
		return nil, fmt.Errorf("blackhole device not found: %w", err)
	}

	ac.deviceName = device.Name

	// Create input stream from Blackhole
	stream, err := portaudio.OpenStream(
		portaudio.StreamParameters{
			Input: portaudio.StreamDeviceParameters{
				Device:   device,
				Channels: ChannelCount,
				Latency:  device.DefaultLowInputLatency,
			},
			SampleRate:      SampleRate,
			FramesPerBuffer: FramesPerBuffer,
		},
		ac.processAudio,
	)
	if err != nil {
		portaudio.Terminate()
		return nil, fmt.Errorf("failed to open stream: %w", err)
	}

	ac.stream = stream
	return ac, nil
}

// Start begins audio capture
func (ac *AudioCapture) Start() error {
	ac.mu.Lock()
	defer ac.mu.Unlock()

	if ac.isRunning {
		return fmt.Errorf("capture already running")
	}

	if err := ac.stream.Start(); err != nil {
		return fmt.Errorf("failed to start stream: %w", err)
	}

	ac.isRunning = true
	return nil
}

// Stop ends audio capture
func (ac *AudioCapture) Stop() error {
	ac.mu.Lock()
	defer ac.mu.Unlock()

	if !ac.isRunning {
		return nil
	}

	if err := ac.stream.Stop(); err != nil {
		return fmt.Errorf("failed to stop stream: %w", err)
	}

	ac.isRunning = false
	return nil
}

// ReadAudio reads audio samples from the buffer
func (ac *AudioCapture) ReadAudio() []float32 {
	select {
	case samples := <-ac.buffer:
		return samples
	default:
		return nil
	}
}

// processAudio is the callback for PortAudio
func (ac *AudioCapture) processAudio(in []float32) {
	// Copy samples to non-blocking channel
	samples := make([]float32, len(in))
	copy(samples, in)
	select {
	case ac.buffer <- samples:
	default:
		// Drop frame if buffer full (prioritize realtime responsiveness)
	}
}

// Close cleans up resources
func (ac *AudioCapture) Close() error {
	ac.Stop()
	if ac.stream != nil {
		if err := ac.stream.Close(); err != nil {
			return fmt.Errorf("failed to close stream: %w", err)
		}
	}
	portaudio.Terminate()
	return nil
}

// GetDeviceName returns the name of the audio device being used
func (ac *AudioCapture) GetDeviceName() string {
	return ac.deviceName
}

// IsRunning returns whether audio capture is currently running.
func (ac *AudioCapture) IsRunning() bool {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	return ac.isRunning
}

// findBlackholeDevice searches for Blackhole device by name
func findBlackholeDevice() (*portaudio.DeviceInfo, error) {
	if err := portaudio.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize portaudio: %w", err)
	}
	defer portaudio.Terminate()

	devices, err := portaudio.Devices()
	if err != nil {
		return nil, err
	}

	// First, try to find Blackhole device by name
	for _, device := range devices {
		if device.MaxInputChannels > 0 && isBlackholeDevice(device.Name) {
			return device, nil
		}
	}

	// Fallback: return first available input device if no Blackhole found
	for _, device := range devices {
		if device.MaxInputChannels > 0 {
			return device, nil
		}
	}

	return nil, fmt.Errorf("no input device found")
}
