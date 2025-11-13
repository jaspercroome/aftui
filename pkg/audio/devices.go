package audio

import "fmt"

// PrintDevices is a utility function that prints all available audio devices.
func PrintDevices() error {
	devices, err := ListDevices()
	if err != nil {
		return err
	}

	fmt.Printf("Available audio devices (%d total):\n\n", len(devices))

	for i, device := range devices {
		fmt.Printf("[%d] %s\n", i, device.Name)
		fmt.Printf("    Input channels: %d\n", device.Channels)
		fmt.Printf("    Default sample rate: %.0f Hz\n", device.SampleRate)
		fmt.Println()
	}

	return nil
}
