package analysis

import (
	"math"
	"testing"
)

// TestNoteMapCreation verifies NoteMap initialization
func TestNoteMapCreation(t *testing.T) {
	nm := NewNoteMap()

	if nm == nil {
		t.Fatal("NewNoteMap returned nil")
	}
}

// TestFrequencyToSemitone verifies frequency-to-semitone mapping
func TestFrequencyToSemitone(t *testing.T) {
	tests := []struct {
		name      string
		hz        float32
		wantNote  int // Expected semitone index (0-95)
		tolerance int // Tolerance in semitones
	}{
		{
			name:      "A4 = 440 Hz should map to semitone 48",
			hz:        440.0,
			wantNote:  48,
			tolerance: 1,
		},
		{
			name:      "A0 = 27.5 Hz should map to semitone 0",
			hz:        27.5,
			wantNote:  0,
			tolerance: 2,
		},
		{
			name:      "C8 = 4186 Hz should map to semitone 87",
			hz:        4186.0,
			wantNote:  87, // C8 is 39 semitones above A4 (48+39=87)
			tolerance: 2,
		},
		{
			name:      "C4 = 261.63 Hz",
			hz:        261.63,
			wantNote:  39, // C4 is 9 semitones below A4 (48-9=39)
			tolerance: 1,
		},
		{
			name:      "A3 = 220 Hz (octave below A4)",
			hz:        220.0,
			wantNote:  36, // 12 semitones = 1 octave, A3 = 48-12 = 36
			tolerance: 1,
		},
		{
			name:      "E5 = 659.25 Hz",
			hz:        659.25,
			wantNote:  55, // E5 is 7 semitones above A4 (48+7=55)
			tolerance: 1,
		},
	}

	nm := NewNoteMap()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := nm.FrequencyToSemitone(tt.hz)

			if got < 0 || got > 95 {
				t.Errorf("semitone out of range: %d", got)
			}

			if math.Abs(float64(got-tt.wantNote)) > float64(tt.tolerance) {
				t.Errorf("FrequencyToSemitone(%v Hz) = %d, want %d (tolerance ±%d)", tt.hz, got, tt.wantNote, tt.tolerance)
			}
		})
	}
}

// TestGetNoteName verifies semitone index to note name mapping
func TestGetNoteName(t *testing.T) {
	tests := []struct {
		name     string
		semitone int
		wantName string
	}{
		{
			name:     "semitone 0 = A0",
			semitone: 0,
			wantName: "A0",
		},
		{
			name:     "semitone 48 = A4",
			semitone: 48,
			wantName: "A4",
		},
		{
			name:     "semitone 87 = C8",
			semitone: 87,
			wantName: "C8",
		},
		{
			name:     "semitone 37 = A#3",
			semitone: 37,
			wantName: "A#3",
		},
		{
			name:     "semitone 12 = A1",
			semitone: 12,
			wantName: "A1",
		},
	}

	nm := NewNoteMap()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := nm.GetNoteName(tt.semitone)

			if got != tt.wantName {
				t.Errorf("GetNoteName(%d) = %q, want %q", tt.semitone, got, tt.wantName)
			}
		})
	}
}

// TestOffPitchTolerance verifies nearest-neighbor semitone mapping
// Note: The ±50 cent tolerance mentioned in the spec is handled at the
// bin-to-note aggregation level, not in this basic frequency-to-semitone function.
func TestOffPitchTolerance(t *testing.T) {
	nm := NewNoteMap()

	// A4 = 440 Hz at semitone 48
	// B3 = 246.94 Hz at semitone 47
	// Midpoint between A4 and B3: 440 * 2^(0.5/12) ≈ 453 Hz
	// The function uses nearest-neighbor rounding, so:
	// - Frequencies below ~433 Hz map to B3
	// - Frequencies above ~433 Hz map to A4

	tests := []struct {
		name      string
		hz        float32
		wantNote  int
		tolerance int
	}{
		{
			name:      "440 Hz (exact A4)",
			hz:        440.0,
			wantNote:  48,
			tolerance: 0,
		},
		{
			name:      "453 Hz (+50 cents from A4, rounds to B4)",
			hz:        453.0,
			wantNote:  49, // Rounds to nearest: B4
			tolerance: 0,
		},
		{
			name:      "427 Hz (-50 cents from A4, rounds to A4)",
			hz:        427.0,
			wantNote:  48, // Still closer to A4
			tolerance: 1,
		},
		{
			name:      "415 Hz (closer to B3)",
			hz:        415.0,
			wantNote:  47, // B3
			tolerance: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			semitone := nm.FrequencyToSemitone(tt.hz)

			if math.Abs(float64(semitone-tt.wantNote)) > float64(tt.tolerance) {
				t.Errorf("%.0f Hz should map to semitone %d, got %d", tt.hz, tt.wantNote, semitone)
			}
		})
	}
}

// TestSemitoneToFrequency verifies inverse frequency calculation
func TestSemitoneToFrequency(t *testing.T) {
	nm := NewNoteMap()

	tests := []struct {
		name      string
		semitone  int
		wantFreq  float32
		tolerance float32
	}{
		{
			name:      "semitone 48 (A4) = 440 Hz",
			semitone:  48,
			wantFreq:  440.0,
			tolerance: 0.1,
		},
		{
			name:      "semitone 0 (A0) = 27.5 Hz",
			semitone:  0,
			wantFreq:  27.5,
			tolerance: 0.1,
		},
		{
			name:      "semitone 36 (A3) = 220 Hz",
			semitone:  36,
			wantFreq:  220.0,
			tolerance: 0.1,
		},
		{
			name:      "semitone 60 (A5) = 880 Hz",
			semitone:  60,
			wantFreq:  880.0,
			tolerance: 0.1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			freq := nm.SemitoneToFrequency(tt.semitone)
			diff := math.Abs(float64(freq - tt.wantFreq))

			if diff > float64(tt.tolerance) {
				t.Errorf("SemitoneToFrequency(%d) = %.2f Hz, want %.2f Hz (diff: %.4f)", tt.semitone, freq, tt.wantFreq, diff)
			}
		})
	}
}

// TestFrequencyOffsetCents verifies cent offset calculation
func TestFrequencyOffsetCents(t *testing.T) {
	nm := NewNoteMap()

	tests := []struct {
		name         string
		hz           float32
		semitone     int
		wantCents    float32
		tolerance    float32
	}{
		{
			name:         "exact A4 (440 Hz)",
			hz:           440.0,
			semitone:     48,
			wantCents:    0.0,
			tolerance:    0.1,
		},
		{
			name:         "sharp A4 (+50 cents)",
			hz:           453.0,
			semitone:     48,
			wantCents:    50.0,
			tolerance:    2.0,
		},
		{
			name:         "flat A4 (-50 cents)",
			hz:           427.0,
			semitone:     48,
			wantCents:    -50.0,
			tolerance:    2.0,
		},
		{
			name:         "one octave higher (880 Hz, sharp A5)",
			hz:           880.0,
			semitone:     60, // A5 = semitone 60
			wantCents:    0.0,
			tolerance:    0.1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cents := nm.FrequencyOffsetCents(tt.hz, tt.semitone)
			diff := math.Abs(float64(cents - tt.wantCents))

			if diff > float64(tt.tolerance) {
				t.Errorf("FrequencyOffsetCents(%.0f Hz, semitone %d) = %.2f cents, want %.2f cents (diff: %.2f)", tt.hz, tt.semitone, cents, tt.wantCents, diff)
			}
		})
	}
}

// TestIsWithinTolerance verifies ±50 cent tolerance window check
func TestIsWithinTolerance(t *testing.T) {
	nm := NewNoteMap()
	toleranceCents := float32(50.0)

	tests := []struct {
		name     string
		hz       float32
		semitone int
		want     bool
	}{
		{
			name:     "exact A4 (440 Hz)",
			hz:       440.0,
			semitone: 48,
			want:     true,
		},
		{
			name:     "sharp A4 at ~+50 cents (452 Hz)",
			hz:       452.0,
			semitone: 48,
			want:     true, // Near the boundary
		},
		{
			name:     "flat A4 at ~-50 cents (428 Hz)",
			hz:       428.0,
			semitone: 48,
			want:     true, // Near the boundary
		},
		{
			name:     "very sharp (+60 cents)",
			hz:       460.0,
			semitone: 48,
			want:     false, // Outside tolerance
		},
		{
			name:     "very flat (-60 cents)",
			hz:       415.0,
			semitone: 48,
			want:     false, // Outside tolerance
		},
		{
			name:     "off-pitch frequency for different note",
			hz:       220.0, // A3, should not be within tolerance of A4
			semitone: 48,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := nm.IsWithinTolerance(tt.hz, tt.semitone, toleranceCents)

			if got != tt.want {
				cents := nm.FrequencyOffsetCents(tt.hz, tt.semitone)
				t.Errorf("IsWithinTolerance(%.0f Hz, semitone %d, ±%v cents) = %v, want %v (actual offset: %.1f cents)", tt.hz, tt.semitone, toleranceCents, got, tt.want, cents)
			}
		})
	}
}
