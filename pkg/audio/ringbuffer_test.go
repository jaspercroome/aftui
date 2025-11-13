package audio

import (
	"testing"
)

func TestRingBufferWrite(t *testing.T) {
	rb := NewRingBuffer(10)

	samples := []float32{1, 2, 3, 4, 5}
	written := rb.Write(samples)

	if written != 5 {
		t.Errorf("Write returned %d, expected 5", written)
	}
}

func TestRingBufferReadWindow(t *testing.T) {
	rb := NewRingBuffer(10)

	// Write initial data
	rb.Write([]float32{1, 2, 3, 4, 5})

	// Read window should return the 5 samples
	window := rb.ReadWindow(5)
	if len(window) != 5 {
		t.Errorf("ReadWindow returned %d samples, expected 5", len(window))
	}

	for i, v := range window {
		expected := float32(i + 1)
		if v != expected {
			t.Errorf("window[%d] = %f, expected %f", i, v, expected)
		}
	}
}

func TestRingBufferWrapAround(t *testing.T) {
	rb := NewRingBuffer(5)

	// Write 5 samples
	rb.Write([]float32{1, 2, 3, 4, 5})

	// Write 3 more (should wrap around and overwrite first 3)
	rb.Write([]float32{6, 7, 8})

	// Read 5 samples (should get 4, 5, 6, 7, 8)
	window := rb.ReadWindow(5)
	expected := []float32{4, 5, 6, 7, 8}

	for i, v := range window {
		if v != expected[i] {
			t.Errorf("window[%d] = %f, expected %f", i, v, expected[i])
		}
	}
}

func TestRingBufferReadWindowExceedsCapacity(t *testing.T) {
	rb := NewRingBuffer(5)

	rb.Write([]float32{1, 2, 3, 4, 5})

	// Try to read more than capacity
	window := rb.ReadWindow(10)

	if len(window) != 5 {
		t.Errorf("ReadWindow(10) on capacity 5 returned %d samples, expected 5", len(window))
	}

	for i, v := range window {
		expected := float32(i + 1)
		if v != expected {
			t.Errorf("window[%d] = %f, expected %f", i, v, expected)
		}
	}
}

func TestRingBufferCapacity(t *testing.T) {
	rb := NewRingBuffer(20)

	if rb.Capacity() != 20 {
		t.Errorf("Capacity() returned %d, expected 20", rb.Capacity())
	}
}

func TestRingBufferReset(t *testing.T) {
	rb := NewRingBuffer(5)

	rb.Write([]float32{1, 2, 3, 4, 5})
	rb.Reset()

	window := rb.ReadWindow(5)
	for i, v := range window {
		if v != 0 {
			t.Errorf("After Reset, window[%d] = %f, expected 0", i, v)
		}
	}
}

func TestRingBufferOverwrite(t *testing.T) {
	rb := NewRingBuffer(3)

	// Write 4 samples to a buffer of size 3
	rb.Write([]float32{1, 2, 3, 4})

	// Should wrap and overwrite: buffer is now [4, 2, 3] logically [2, 3, 4]
	window := rb.ReadWindow(3)
	expected := []float32{2, 3, 4}

	for i, v := range window {
		if v != expected[i] {
			t.Errorf("window[%d] = %f, expected %f", i, v, expected[i])
		}
	}
}

func TestRingBufferMultipleReadsWindow(t *testing.T) {
	rb := NewRingBuffer(10)

	rb.Write([]float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10})

	// Multiple ReadWindow calls should return consistent data
	window1 := rb.ReadWindow(5)
	window2 := rb.ReadWindow(5)

	for i := 0; i < 5; i++ {
		if window1[i] != window2[i] {
			t.Errorf("ReadWindow calls returned different data at index %d: %f vs %f", i, window1[i], window2[i])
		}
	}
}

// TestRingBufferRead tests the consuming Read method.
func TestRingBufferRead(t *testing.T) {
	rb := NewRingBuffer(10)

	// Write data
	rb.Write([]float32{1, 2, 3, 4, 5})

	// Read some data (consuming)
	read1 := rb.Read(3)
	if len(read1) != 3 {
		t.Errorf("Read(3) returned %d samples, expected 3", len(read1))
	}

	// Verify the data
	expected := []float32{1, 2, 3}
	for i, v := range read1 {
		if v != expected[i] {
			t.Errorf("read1[%d] = %v, expected %v", i, v, expected[i])
		}
	}

	// Read remaining data
	read2 := rb.Read(3)
	if len(read2) != 2 {
		t.Errorf("Read(3) after consuming 3 returned %d samples, expected 2", len(read2))
	}

	expected2 := []float32{4, 5}
	for i, v := range read2 {
		if v != expected2[i] {
			t.Errorf("read2[%d] = %v, expected %v", i, v, expected2[i])
		}
	}
}
