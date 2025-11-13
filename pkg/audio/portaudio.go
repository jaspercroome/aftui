// Package audio provides audio capture and device management using PortAudio.
package audio

import (
	"fmt"
	"strings"

	"github.com/gordonklaus/portaudio"
)

// AudioDevice represents an audio input device with its properties.
type AudioDevice struct {
	// Name is the device name
	Name string
	// Channels is the maximum number of input channels
	Channels int
	// SampleRate is the default sample rate in Hz
	SampleRate float64
}

// ListDevices returns all available audio devices.
// It initializes and terminates PortAudio internally.
func ListDevices() ([]AudioDevice, error) {
	if err := portaudio.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize portaudio: %w", err)
	}
	defer portaudio.Terminate()

	devices, err := portaudio.Devices()
	if err != nil {
		return nil, fmt.Errorf("failed to list devices: %w", err)
	}

	var result []AudioDevice
	for _, device := range devices {
		if device.MaxInputChannels > 0 {
			result = append(result, AudioDevice{
				Name:       device.Name,
				Channels:   device.MaxInputChannels,
				SampleRate: device.DefaultSampleRate,
			})
		}
	}

	return result, nil
}

// FindBlackhole searches for a Blackhole audio device.
// Returns an error if no Blackhole device is found.
func FindBlackhole() (*AudioDevice, error) {
	if err := portaudio.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize portaudio: %w", err)
	}
	defer portaudio.Terminate()

	devices, err := portaudio.Devices()
	if err != nil {
		return nil, fmt.Errorf("failed to list devices: %w", err)
	}

	for _, device := range devices {
		if device.MaxInputChannels > 0 && isBlackholeDevice(device.Name) {
			return &AudioDevice{
				Name:       device.Name,
				Channels:   device.MaxInputChannels,
				SampleRate: device.DefaultSampleRate,
			}, nil
		}
	}

	return nil, fmt.Errorf("blackhole device not found")
}

// GetDeviceInfo retrieves device properties by name.
// Returns nil if the device is not found.
func GetDeviceInfo(name string) (*AudioDevice, error) {
	if err := portaudio.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize portaudio: %w", err)
	}
	defer portaudio.Terminate()

	devices, err := portaudio.Devices()
	if err != nil {
		return nil, fmt.Errorf("failed to list devices: %w", err)
	}

	for _, device := range devices {
		if device.Name == name && device.MaxInputChannels > 0 {
			return &AudioDevice{
				Name:       device.Name,
				Channels:   device.MaxInputChannels,
				SampleRate: device.DefaultSampleRate,
			}, nil
		}
	}

	return nil, fmt.Errorf("device %q not found", name)
}

// isBlackholeDevice checks if a device name matches Blackhole.
func isBlackholeDevice(name string) bool {
	return strings.Contains(strings.ToLower(name), "blackhole")
}
