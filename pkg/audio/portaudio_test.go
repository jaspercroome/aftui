package audio

import (
	"testing"
)

func TestListDevices(t *testing.T) {
	devices, err := ListDevices()
	if err != nil {
		t.Fatalf("ListDevices() failed: %v", err)
	}

	if len(devices) == 0 {
		t.Error("ListDevices() returned no devices")
	}

	for _, device := range devices {
		if device.Name == "" {
			t.Error("ListDevices() returned device with empty name")
		}
		if device.Channels <= 0 {
			t.Errorf("ListDevices() returned device with invalid channels: %d", device.Channels)
		}
		if device.SampleRate <= 0 {
			t.Errorf("ListDevices() returned device with invalid sample rate: %f", device.SampleRate)
		}
	}
}

func TestFindBlackhole(t *testing.T) {
	device, err := FindBlackhole()

	// Blackhole may not be installed, so we just check the error path
	if err == nil && device != nil {
		if device.Name == "" {
			t.Error("FindBlackhole() returned device with empty name")
		}
		if device.Channels <= 0 {
			t.Errorf("FindBlackhole() returned device with invalid channels: %d", device.Channels)
		}
		if device.SampleRate <= 0 {
			t.Errorf("FindBlackhole() returned device with invalid sample rate: %f", device.SampleRate)
		}
	} else if err != nil {
		// Blackhole not installed is OK for testing
		t.Logf("FindBlackhole() returned expected error: %v", err)
	}
}

func TestGetDeviceInfo(t *testing.T) {
	devices, err := ListDevices()
	if err != nil {
		t.Fatalf("ListDevices() failed: %v", err)
	}

	if len(devices) == 0 {
		t.Skip("No audio devices available, skipping GetDeviceInfo test")
	}

	// Test with the first available device
	deviceName := devices[0].Name
	device, err := GetDeviceInfo(deviceName)
	if err != nil {
		t.Fatalf("GetDeviceInfo(%q) failed: %v", deviceName, err)
	}

	if device == nil {
		t.Fatalf("GetDeviceInfo(%q) returned nil", deviceName)
	}

	if device.Name != deviceName {
		t.Errorf("GetDeviceInfo() name mismatch: got %q, want %q", device.Name, deviceName)
	}

	if device.Channels <= 0 {
		t.Errorf("GetDeviceInfo() returned invalid channels: %d", device.Channels)
	}

	if device.SampleRate <= 0 {
		t.Errorf("GetDeviceInfo() returned invalid sample rate: %f", device.SampleRate)
	}
}

func TestGetDeviceInfoNotFound(t *testing.T) {
	device, err := GetDeviceInfo("NonExistentDevice_XYZ_ABC_123")
	if err == nil {
		t.Errorf("GetDeviceInfo() should have failed for non-existent device, got %v", device)
	}

	if device != nil {
		t.Error("GetDeviceInfo() should return nil for non-existent device")
	}
}
