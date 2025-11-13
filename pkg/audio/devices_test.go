package audio

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

// TestPrintDevices tests the PrintDevices utility function.
func TestPrintDevices(t *testing.T) {
	// Capture stdout
	r, w, _ := os.Pipe()
	oldStdout := os.Stdout
	os.Stdout = w

	err := PrintDevices()

	w.Close()
	os.Stdout = oldStdout

	if err != nil {
		t.Fatalf("PrintDevices failed: %v", err)
	}

	// Read the captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Verify output contains expected content
	if !strings.Contains(output, "Available audio devices") {
		t.Error("output should contain 'Available audio devices'")
	}

	if !strings.Contains(output, "Input channels") {
		t.Error("output should contain 'Input channels'")
	}

	if !strings.Contains(output, "Default sample rate") {
		t.Error("output should contain 'Default sample rate'")
	}
}
