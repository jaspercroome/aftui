// Package ui provides terminal rendering and grid management for the audio visualizer.
package ui

// MagnitudeToColor maps a dB magnitude value to an ANSI 256-color code.
// Uses a 5-segment color gradient:
// -40 dB to -20 dB → Blue (colors 16-40)
// -20 dB to 0 dB → Cyan (colors 51-87)
// 0 dB to +20 dB → Green (colors 46-82)
// +20 dB to +40 dB → Yellow (colors 226-230)
// +40 dB+ → Red (colors 196-201)
func MagnitudeToColor(dbValue float32) uint8 {
	// Clamp dB value to a reasonable range for visualization
	if dbValue < -40 {
		dbValue = -40
	}
	if dbValue > 60 {
		dbValue = 60
	}

	// Map dB range [-40, 60] to color ranges
	if dbValue < -20 {
		// -40 to -20 dB → Blue (colors 16-40)
		ratio := (dbValue + 40) / 20 // 0.0 to 1.0
		return uint8(16 + ratio*24)  // 16 to 40
	} else if dbValue < 0 {
		// -20 to 0 dB → Cyan (colors 51-87)
		ratio := (dbValue + 20) / 20 // 0.0 to 1.0
		return uint8(51 + ratio*36)  // 51 to 87
	} else if dbValue < 20 {
		// 0 to 20 dB → Green (colors 46-82)
		ratio := dbValue / 20       // 0.0 to 1.0
		return uint8(46 + ratio*36) // 46 to 82
	} else if dbValue < 40 {
		// 20 to 40 dB → Yellow (colors 226-230)
		ratio := (dbValue - 20) / 20 // 0.0 to 1.0
		return uint8(226 + ratio*4)  // 226 to 230
	} else {
		// 40+ dB → Red (colors 196-201)
		return 196 // Red
	}
}
