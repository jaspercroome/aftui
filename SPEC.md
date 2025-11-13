# Audioforma TUI Visualizer Spec

## Overview
Real-time terminal-based audio visualizer that captures system audio (via Blackhole), performs FFT analysis, maps frequencies to musical notes/octaves, and renders a heatmap grid where each "pipe" (column) represents a note and is colored by volume magnitude.

---

## Audio Processing Pipeline

### Input
- **Source**: Blackhole (system audio passthrough)
- **Sample Rate**: 44,100 Hz
- **Channels**: Mono
- **Frame Size**: 2,048 samples per PortAudio callback (~46ms)

### FFT Analysis
- **Window Size**: 4,096 samples
- **Hop Size**: 50% overlap (2,048 samples between windows)
- **Algorithm**: Radix-2 FFT via `go-dsp`
- **Window Function**: Hann window (reduce spectral leakage)
- **Frequency Resolution**: 44,100 Hz / 4,096 = ~10.77 Hz per bin

### Magnitude Processing
- **Scale**: Magnitude in dB (20*log10(|X[k]|))
- **Noise Floor**: -40 dB (suppress system noise)
- **Smoothing**: Exponential moving average (alpha=0.2)
  - `smoothed[t] = 0.2 * magnitude[t] + 0.8 * smoothed[t-1]`
  - Provides responsive transients without noise amplification

### Frequency-to-Note Mapping
- **Range**: A0 (27.5 Hz) to C8 (4,186 Hz) – full 88-key piano
- **Tuning**: A4 = 440 Hz (equal temperament)
- **Formula**: `freq = 440 * 2^((semitone - 48) / 12)` where semitone 48 = A4
- **Pitch Detection**: 
  - Map each FFT bin to nearest semitone by frequency
  - Allow off-pitch detection (bin frequency may not align exactly to 12-TET)
  - Group all bins within ±50 cents of semitone into that note

---

## Data Structure

### Note-Octave Grid
- **Octaves**: 8 octaves (0-7)
  - Octave 0 (C0-B0), Octave 1 (C1-B1), ..., Octave 7 (C7-B7)
- **Notes per Octave**: 12 semitones (C, C#, D, D#, E, F, F#, G, G#, A, A#, B)
- **Cell Value**: Magnitude in dB, smoothed

### Circle of Fifths Position Mapping
Each octave maps 12 notes to 12 positions on a clock-like arrangement (circle of fifths):
```
Position order (clockwise from top):
 C (12:00)
G# (1:00)
D# (2:00)
A# (3:00)
F (4:00)
C# (5:00)
G# (6:00)
D# (7:00)
A# (8:00)
F (9:00)
C# (10:00)
G# (11:00)
```

### Grid Resolution
```
Total: 8 octaves × 12 notes = 96 total notes
Per Octave: 12 positions in circular arrangement
Cell Type: float32 (magnitude in dB)
```

---

## Visualization

### Display Mode: "Stacked Circles of Fifths"
Each octave is rendered as a circle of fifths (12 positions arranged in circular pattern), stacked vertically. Each note position uses ASCII character art to represent volume magnitude.

### ASCII Volume Representation
Magnitude (dB) → ASCII character mapping (increasing "visual size"):
- **-40 dB to -30 dB**: `.` (minimal)
- **-30 dB to -20 dB**: `:` (low-mid)
- **-20 dB to -10 dB**: `=` (mid)
- **-10 dB to 0 dB**: `*` (strong)
- **0 dB to +10 dB**: `@` (peak)
- **+10 dB+**: `#` (maximal)

Silence (<-40 dB): blank space

### Layout: Circle of Fifths
Each octave rendered as circular arrangement:
```
Octave 7:        F#   C#   G#
                D#       A#
                  B   F#  C#
               E       B   F#
            A       E       B
         D       A       E
      G       D       A
   C       G       D
 F       C       G
```

Rendering as concentric circles stacked vertically (one per octave, 0-7).

### Spatial Arrangement
- **Octave 7** (top circle) — highest frequencies
- **Octave 6** (below) — intermediate
- ...
- **Octave 0** (bottom circle) — lowest frequencies

Each circle prints as ASCII block (~7 lines height per octave, centered position labels).

### Window Resizing
- Bubble Tea handles terminal resize events
- Circles scale/simplify if terminal too narrow (compress to 2 columns)
- Stack adapts to available height
- Gracefully drop octaves if terminal too short

---

## Performance Targets

| Metric | Target | Notes |
|--------|--------|-------|
| Refresh Rate | 60 Hz | Bubble Tea tick every 16.67ms |
| Latency (end-to-end) | <100ms | Capture→FFT→Display |
| FFT Compute | <16ms | Must fit in frame budget |
| Memory | <50MB | Fixed buffers, no allocations in hot path |

---

## Testing Strategy

### Unit Tests
1. **Frequency-to-Note Mapping**
   - Verify A4 (440 Hz) → semitone 48
   - Test octave boundaries (e.g., C0, C8)
   - Test off-pitch detection (±50 cent tolerance)

2. **Color Mapping**
   - Verify dB range → ANSI color code
   - Edge cases: very low (-80dB), very high (+60dB)

3. **Smoothing**
   - EMA correctness with alpha=0.2
   - Verify decay behavior over N frames

### Integration Tests
1. **Synthetic Signal Tests** (mock audio input)
   - 440 Hz sine wave → should light up A4 only
   - Chirp sweep (100-2000 Hz) → should light columns sequentially
   - Silence → all cells below noise floor (-40dB)
   - White noise → broad spectrum activation

2. **Latency Profiling**
   - Measure capture→FFT timing
   - Measure FFT→render timing
   - Target: <100ms end-to-end

3. **Buffer Management**
   - Verify no memory leaks during 10min continuous capture
   - Test audio device disconnect/reconnect handling

---

## UI/UX

### Status Bar (Cmd/Option key toggle)
```
Device: Blackhole 2ch | Peak: C#4 (277 Hz) | Latency: 45ms | Frame: 1024/60fps
```

### Keyboard Controls
- `q` or `Ctrl+C`: Quit
- `Cmd/Opt`: Toggle status bar

### Color Gradient Adjustment
Reserved for future: user-configurable color schemes.

---

## Known Constraints & Assumptions

1. **Blackhole Installation**: User must have Blackhole installed and routed system audio to it
2. **Mono Input**: Only captures mono; stereo devices will be downmixed
3. **Fixed Tuning**: A4 = 440 Hz; no adaptive tuning
4. **No Recording**: Visualizer is real-time only; no WAV export
5. **Terminal Size**: Minimum 80x24; smaller terminals will degrade UX

---

---

## Package Architecture

### `pkg/audio`
Handles PortAudio device detection and real-time audio capture.

**Key Types:**
- `Stream`: Wraps PortAudio stream with callback-based capture
- `RingBuffer`: Lock-free circular buffer for sample data
- `Device`: Audio device metadata (name, sample rate, channels)

**Responsibilities:**
- Initialize PortAudio and detect available devices
- Open a stream from Blackhole (mono, 44.1 kHz, 2048 frame size)
- Write captured samples to ring buffer
- Handle device disconnection/reconnection

**API:**
```go
func NewStream(device *Device) (*Stream, error)
func (s *Stream) Read(frames int) ([]float32, error)
func (s *Stream) Close() error
```

### `pkg/analysis`
Transforms raw audio samples into a frequency→magnitude grid.

**Key Types:**
- `Pipeline`: Orchestrates window → FFT → magnitude → smoothing → note mapping
- `Window`: Applies Hann window to sample buffer
- `Magnitude`: Converts FFT bins to dB scale
- `Smoother`: Exponential moving average filter
- `NoteMap`: Maps FFT bins to semitones + magnitude aggregation

**Responsibilities:**
- Maintain a rolling 4096-sample buffer with 50% overlap
- Apply Hann window and compute FFT
- Convert magnitude to dB and apply noise floor (-40dB)
- Smooth with EMA (alpha=0.2)
- Aggregate FFT bins into 12-semitone notes per octave
- Handle off-pitch detection (±50 cents tolerance)

**API:**
```go
func NewPipeline() *Pipeline
func (p *Pipeline) Process(samples []float32) GridFrame
type GridFrame map[Note]float64  // semitone → smoothed magnitude (dB)
```

### `pkg/ui`
Renders the frequency grid to terminal with Bubble Tea using stacked circles of fifths.

**Key Types:**
- `Grid`: 8×12 data structure (octaves × semitones)
- `CircleRenderer`: Converts magnitude values to ASCII characters and positions
- `Model`: Bubble Tea model managing state, input, rendering

**Responsibilities:**
- Maintain an 8×12 grid of dB magnitudes
- Map magnitudes to 6-level ASCII character scale (. : = * @ #)
- Render each octave as a circle of fifths with ASCII art
- Stack octaves vertically (7 at top, 0 at bottom)
- Display status bar (device, peak frequency, latency)
- Handle terminal resize events (scale/collapse circles as needed)
- Process user input (q to quit, Cmd/Opt to toggle status bar)

**API:**
```go
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd)
func (m *Model) View() string
func NewASCIIMapper(minDB, maxDB float64) map[float32]rune
```

### `cmd/aftui`
CLI entrypoint orchestrating the entire pipeline.

**Responsibilities:**
- Parse flags (optional: device selection, debug output)
- Initialize PortAudio
- Detect and select Blackhole device
- Start audio stream
- Launch analysis pipeline in goroutine
- Start Bubble Tea TUI
- Gracefully shutdown on exit

---

## Execution Flow

```
main()
  ├─ Initialize PortAudio
  ├─ Detect Blackhole device
  ├─ Create RingBuffer & Stream
  ├─ Create Analysis Pipeline
  ├─ Start stream (spawns audio callback goroutine)
  ├─ Launch Bubble Tea model
  │  └─ Model.Update() loop
  │     ├─ Check for new GridFrame from analysis
  │     ├─ Update Grid UI
  │     ├─ Handle resize/input
  │     └─ Re-render
  └─ On quit: Close stream, shutdown PortAudio
```

---

## Data Flow

```
Blackhole (system audio)
  ↓ [PortAudio callback, 44.1kHz, mono, 2048 samples]
RingBuffer (4096 samples, rolling)
  ↓ [10.77 Hz frequency resolution]
FFT Pipeline
  ├─ Hann Window
  ├─ Radix-2 FFT (4096 → 2048 bins)
  ├─ Magnitude (dB scale)
  ├─ Noise floor (-40 dB)
  ├─ EMA smoothing (alpha=0.2)
  └─ Semitone aggregation (bin → note)
  ↓ [GridFrame: note → magnitude]
UI Grid (8 octaves × 12 semitones)
  ↓ [Color mapping via heatmap]
Terminal Renderer
  ↓ [ANSI color codes]
Display: Colored pipes (columns)
```

---

## Interface Contracts (for implementation)

### Audio Capture → Analysis
- `RingBuffer.Read()` supplies 4096 samples
- `Pipeline.Process(samples)` returns `GridFrame`
- Interface: `Processor interface { Process([]float32) GridFrame }`

### Analysis → UI
- Analysis writes `GridFrame` to channel
- UI consumes and updates grid state
- Interface: `<-chan GridFrame`

### UI → Terminal
- Bubble Tea `Model` receives `GridFrame` messages
- `Update()` merges frame into grid state
- `View()` renders grid + status bar as ANSI string

---

## Future Enhancements (Phase 2+)

- 3D sphere visualization (distance = magnitude)
- Stereo support (left/right channels)
- Configurable color schemes
- Peak frequency overlay
- Time-domain waveform display
- Recording & playback
- Customizable tuning (A3 = 432 Hz, etc.)
