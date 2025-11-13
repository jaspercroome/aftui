package analysis

import (
	"fmt"
	"sync"
	"time"
)

// FrameMetrics tracks timing information for a single frame of audio processing.
type FrameMetrics struct {
	Timestamp      time.Time
	WindowFillTime time.Duration
	FFTTime        time.Duration
	MagnitudeTime  time.Duration
	SmoothingTime  time.Duration
	MappingTime    time.Duration
	GridUpdateTime time.Duration
	TotalTime      time.Duration
}

// FrameTimer provides instrumentation for measuring performance of each stage
// in the audio processing pipeline.
type FrameTimer struct {
	mu      sync.Mutex
	metrics []FrameMetrics
	current FrameMetrics
	enabled bool
	maxSize int
}

// NewFrameTimer creates a new performance profiler with a circular buffer
// of up to maxSize frame metrics.
func NewFrameTimer(enabled bool, maxSize int) *FrameTimer {
	if maxSize < 1 {
		maxSize = 1000
	}
	return &FrameTimer{
		metrics: make([]FrameMetrics, 0, maxSize),
		enabled: enabled,
		maxSize: maxSize,
	}
}

// Start marks the beginning of a new frame.
func (ft *FrameTimer) Start() {
	if !ft.enabled {
		return
	}
	ft.mu.Lock()
	ft.current = FrameMetrics{Timestamp: time.Now()}
	ft.mu.Unlock()
}

// RecordWindowFill marks the time after ring buffer writes.
func (ft *FrameTimer) RecordWindowFill() {
	if !ft.enabled {
		return
	}
	ft.mu.Lock()
	ft.current.WindowFillTime = time.Since(ft.current.Timestamp)
	ft.mu.Unlock()
}

// RecordFFT marks the time after FFT computation.
func (ft *FrameTimer) RecordFFT() {
	if !ft.enabled {
		return
	}
	ft.mu.Lock()
	now := time.Now()
	ft.current.FFTTime = now.Sub(ft.current.Timestamp.Add(ft.current.WindowFillTime))
	ft.mu.Unlock()
}

// RecordMagnitude marks the time after magnitude extraction.
func (ft *FrameTimer) RecordMagnitude() {
	if !ft.enabled {
		return
	}
	ft.mu.Lock()
	now := time.Now()
	elapsed := now.Sub(ft.current.Timestamp)
	ft.current.MagnitudeTime = elapsed - ft.current.WindowFillTime - ft.current.FFTTime
	ft.mu.Unlock()
}

// RecordSmoothing marks the time after EMA smoothing.
func (ft *FrameTimer) RecordSmoothing() {
	if !ft.enabled {
		return
	}
	ft.mu.Lock()
	now := time.Now()
	elapsed := now.Sub(ft.current.Timestamp)
	ft.current.SmoothingTime = elapsed - ft.current.WindowFillTime - ft.current.FFTTime - ft.current.MagnitudeTime
	ft.mu.Unlock()
}

// RecordMapping marks the time after bin-to-note mapping.
func (ft *FrameTimer) RecordMapping() {
	if !ft.enabled {
		return
	}
	ft.mu.Lock()
	now := time.Now()
	elapsed := now.Sub(ft.current.Timestamp)
	ft.current.MappingTime = elapsed - ft.current.WindowFillTime - ft.current.FFTTime - ft.current.MagnitudeTime - ft.current.SmoothingTime
	ft.mu.Unlock()
}

// RecordGridUpdate marks the time after grid update.
func (ft *FrameTimer) RecordGridUpdate() {
	if !ft.enabled {
		return
	}
	ft.mu.Lock()
	ft.current.GridUpdateTime = time.Since(ft.current.Timestamp) - ft.current.WindowFillTime - ft.current.FFTTime - ft.current.MagnitudeTime - ft.current.SmoothingTime - ft.current.MappingTime
	ft.current.TotalTime = time.Since(ft.current.Timestamp)

	// Add to circular buffer
	if len(ft.metrics) < ft.maxSize {
		ft.metrics = append(ft.metrics, ft.current)
	} else {
		// Circular: overwrite oldest
		ft.metrics[len(ft.metrics)%ft.maxSize] = ft.current
	}
	ft.mu.Unlock()
}

// Stats returns aggregate statistics from collected frame metrics.
func (ft *FrameTimer) Stats() FrameTimingStats {
	ft.mu.Lock()
	defer ft.mu.Unlock()

	if len(ft.metrics) == 0 {
		return FrameTimingStats{}
	}

	stats := FrameTimingStats{
		FramesRecorded: len(ft.metrics),
		TargetFrameTime: 1000 / 60, // 16.67ms for 60Hz
	}

	var totalTime, maxTime time.Duration
	var ffts, mags, smooths, maps, updates []time.Duration

	for _, m := range ft.metrics {
		ffts = append(ffts, m.FFTTime)
		mags = append(mags, m.MagnitudeTime)
		smooths = append(smooths, m.SmoothingTime)
		maps = append(maps, m.MappingTime)
		updates = append(updates, m.GridUpdateTime)

		totalTime += m.TotalTime
		if m.TotalTime > maxTime {
			maxTime = m.TotalTime
		}
	}

	stats.AvgFrameTime = totalTime / time.Duration(len(ft.metrics))
	stats.MaxFrameTime = maxTime
	stats.AvgFFTTime = duration(ffts)
	stats.AvgMagnitudeTime = duration(mags)
	stats.AvgSmoothingTime = duration(smooths)
	stats.AvgMappingTime = duration(maps)
	stats.AvgGridUpdateTime = duration(updates)

	return stats
}

// FrameTimingStats aggregates timing information across multiple frames.
type FrameTimingStats struct {
	FramesRecorded     int
	TargetFrameTime    int           // milliseconds
	AvgFrameTime       time.Duration
	MaxFrameTime       time.Duration
	AvgFFTTime         time.Duration
	AvgMagnitudeTime   time.Duration
	AvgSmoothingTime   time.Duration
	AvgMappingTime     time.Duration
	AvgGridUpdateTime  time.Duration
}

// String returns a formatted summary of timing statistics.
func (s FrameTimingStats) String() string {
	return fmt.Sprintf(
		"Frame Timing Stats (n=%d frames):\n"+
		"  Target: %dms per frame (60 Hz)\n"+
		"  Avg:    %.2fms per frame\n"+
		"  Max:    %.2fms per frame\n"+
		"  FFT:    %.2fµs avg\n"+
		"  Magnitude: %.2fµs avg\n"+
		"  Smoothing: %.2fµs avg\n"+
		"  Mapping:   %.2fµs avg\n"+
		"  GridUpdate: %.2fµs avg\n",
		s.FramesRecorded,
		s.TargetFrameTime,
		s.AvgFrameTime.Seconds()*1000,
		s.MaxFrameTime.Seconds()*1000,
		s.AvgFFTTime.Microseconds(),
		s.AvgMagnitudeTime.Microseconds(),
		s.AvgSmoothingTime.Microseconds(),
		s.AvgMappingTime.Microseconds(),
		s.AvgGridUpdateTime.Microseconds(),
	)
}

// Helper to average a slice of durations
func duration(ds []time.Duration) time.Duration {
	if len(ds) == 0 {
		return 0
	}
	var total time.Duration
	for _, d := range ds {
		total += d
	}
	return total / time.Duration(len(ds))
}
