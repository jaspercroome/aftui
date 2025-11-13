package audio

import (
	"sync"
)

// RingBuffer is a fixed-size, thread-safe circular buffer for audio frames.
// It's designed for low-allocation use in the audio processing hot path.
type RingBuffer struct {
	buffer   []float32
	capacity int
	writePos int
	readPos  int // Track read position for Read() method
	mu       sync.Mutex
}

// NewRingBuffer creates a ring buffer with the specified capacity.
func NewRingBuffer(capacity int) *RingBuffer {
	return &RingBuffer{
		buffer:   make([]float32, capacity),
		capacity: capacity,
		writePos: 0,
	}
}

// Write appends samples to the ring buffer, wrapping around if necessary.
// It returns the number of samples written (always len(samples)).
func (rb *RingBuffer) Write(samples []float32) int {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	for _, sample := range samples {
		rb.buffer[rb.writePos] = sample
		rb.writePos = (rb.writePos + 1) % rb.capacity
	}

	return len(samples)
}

// Read returns up to count samples from the buffer, starting from the current read position.
// The read pointer advances, effectively consuming the samples.
// If count is larger than the available data, returns what's available.
func (rb *RingBuffer) Read(count int) []float32 {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	// Calculate available data
	available := (rb.writePos - rb.readPos + rb.capacity) % rb.capacity
	if available == 0 && rb.readPos != rb.writePos {
		available = rb.capacity
	}

	if count > available {
		count = available
	}

	result := make([]float32, count)

	// Copy data, handling wrap-around
	if rb.readPos+count <= rb.capacity {
		// No wrap-around needed
		copy(result, rb.buffer[rb.readPos:rb.readPos+count])
	} else {
		// Data wraps around the buffer end
		firstPart := rb.capacity - rb.readPos
		copy(result, rb.buffer[rb.readPos:])
		copy(result[firstPart:], rb.buffer[:count-firstPart])
	}

	// Advance read position
	rb.readPos = (rb.readPos + count) % rb.capacity

	return result
}

// ReadWindow returns count samples without advancing the read pointer.
// This is useful for extracting overlapping windows without losing data.
func (rb *RingBuffer) ReadWindow(count int) []float32 {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	if count > rb.capacity {
		count = rb.capacity
	}

	// Calculate the read start position (oldest data, count samples back from writePos)
	readPos := (rb.writePos + rb.capacity - count) % rb.capacity

	result := make([]float32, count)

	// Copy data, handling wrap-around
	if readPos+count <= rb.capacity {
		// No wrap-around needed
		copy(result, rb.buffer[readPos:readPos+count])
	} else {
		// Data wraps around the buffer end
		firstPart := rb.capacity - readPos
		copy(result, rb.buffer[readPos:])
		copy(result[firstPart:], rb.buffer[:count-firstPart])
	}

	return result
}

// Capacity returns the maximum capacity of the ring buffer.
func (rb *RingBuffer) Capacity() int {
	return rb.capacity
}

// ExtractWindow returns a windowed frame from the ring buffer.
// It extracts size samples, applies a Hann window, and returns the result ready for FFT.
// This method does not advance the read pointer, allowing for overlapping windows.
// Window size should typically be 4096.
// Import analysis package and call analysis.ApplyWindow after this method for actual windowing.
// This method provides import-free extraction; see analysis.ApplyWindow for windowing.
func (rb *RingBuffer) ExtractWindow(size int) []float32 {
	// Note: This extracts the windowed samples.
	// The actual Hann window is applied via analysis.ApplyWindow()

	rb.mu.Lock()
	defer rb.mu.Unlock()

	if size > rb.capacity {
		size = rb.capacity
	}

	// Get the most recent 'size' samples from the ring buffer
	readPos := (rb.writePos + rb.capacity - size) % rb.capacity

	result := make([]float32, size)

	// Copy data, handling wrap-around
	if readPos+size <= rb.capacity {
		// No wrap-around needed
		copy(result, rb.buffer[readPos:readPos+size])
	} else {
		// Data wraps around the buffer end
		firstPart := rb.capacity - readPos
		copy(result, rb.buffer[readPos:])
		copy(result[firstPart:], rb.buffer[:size-firstPart])
	}

	return result
}

// Reset clears the buffer and resets both read and write positions.
func (rb *RingBuffer) Reset() {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	for i := range rb.buffer {
		rb.buffer[i] = 0
	}
	rb.writePos = 0
	rb.readPos = 0
}
