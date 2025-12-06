//go:build tests

package integration

import (
	"strings"
	"testing"
	"time"
)

// TestLessArrowKeyDiagnostic tests arrow key behavior in less with detailed logging.
func TestLessArrowKeyDiagnostic(t *testing.T) {
	requireCommand(t, "less")

	// Create test file with enough lines to scroll
	var lines []string
	for i := 1; i <= 100; i++ {
		lines = append(lines, strings.Repeat("x", 50))
	}
	content := strings.Join(lines, "\n")
	tmpFile := CreateTempFile(t, content)

	h := NewProgramHarness(t, "less", tmpFile)
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	// Test down arrow (should work)
	t.Log("Sending DOWN arrow key...")
	h.SendKey("down")
	time.Sleep(200 * time.Millisecond)
	
	// Test up arrow (reported as not working)
	t.Log("Sending UP arrow key...")
	h.SendKey("up")
	time.Sleep(200 * time.Millisecond)

	// Test PageDown (reported as working)
	t.Log("Sending PageDown key...")
	h.SendKey("pgdn")
	time.Sleep(200 * time.Millisecond)

	// Test PageUp (reported as not working)
	t.Log("Sending PageUp key...")
	h.SendKey("pgup")
	time.Sleep(200 * time.Millisecond)

	// Test 'j' key (down in less, should work)
	t.Log("Sending 'j' key (down)...")
	h.SendCommand("j")
	time.Sleep(200 * time.Millisecond)

	// Test 'k' key (up in less, should work)
	t.Log("Sending 'k' key (up)...")
	h.SendCommand("k")
	time.Sleep(200 * time.Millisecond)

	// Get raw output to analyze
	rawOutput := h.GetRawOutput()
	t.Logf("Raw output length: %d bytes", len(rawOutput))
	
	// Check for arrow key sequences in output
	hasUpArrow := false
	hasDownArrow := false
	hasPgUp := false
	hasPgDn := false
	
	for i := 0; i < len(rawOutput)-3; i++ {
		if rawOutput[i] == 0x1b && rawOutput[i+1] == '[' {
			if rawOutput[i+2] == 'A' {
				hasUpArrow = true
				t.Log("Found UP arrow sequence in output: \\x1b[A")
			}
			if rawOutput[i+2] == 'B' {
				hasDownArrow = true
				t.Log("Found DOWN arrow sequence in output: \\x1b[B")
			}
		}
		if rawOutput[i] == 0x1b && i+4 < len(rawOutput) {
			seq := string(rawOutput[i:i+5])
			if strings.Contains(seq, "[5~") {
				hasPgUp = true
				t.Log("Found PageUp sequence in output: \\x1b[5~")
			}
			if strings.Contains(seq, "[6~") {
				hasPgDn = true
				t.Log("Found PageDown sequence in output: \\x1b[6~")
			}
		}
	}

	t.Logf("Sequences detected - Up: %v, Down: %v, PgUp: %v, PgDn: %v",
		hasUpArrow, hasDownArrow, hasPgUp, hasPgDn)

	// Quit less
	h.SendCommand("q")
	time.Sleep(200 * time.Millisecond)
}

// TestLessScrollWithAllKeys tests all possible scroll keys in less.
func TestLessScrollWithAllKeys(t *testing.T) {
	requireCommand(t, "less")

	var lines []string
	for i := 1; i <= 100; i++ {
		lines = append(lines, strings.Repeat("Line ", 10))
	}
	content := strings.Join(lines, "\n")
	tmpFile := CreateTempFile(t, content)

	h := NewProgramHarness(t, "less", tmpFile)
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	tests := []struct {
		name string
		key  string
		desc string
	}{
		{"j", "j", "scroll down one line"},
		{"k", "k", "scroll up one line"},
		{"d", "d", "scroll down half screen"},
		{"u", "u", "scroll up half screen"},
		{"f", "f", "scroll forward one screen"},
		{"b", "b", "scroll backward one screen"},
		{"down", "down", "arrow down"},
		{"up", "up", "arrow up"},
		{"pgdn", "pgdn", "page down"},
		{"pgup", "pgup", "page up"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Logf("Testing %s (%s)...", tt.name, tt.desc)
			if tt.key == "down" || tt.key == "up" || tt.key == "pgdn" || tt.key == "pgup" {
				h.SendKey(tt.key)
			} else {
				h.SendCommand(tt.key)
			}
			time.Sleep(100 * time.Millisecond)
			
			screen := h.CaptureScreen()
			if screen == "" {
				t.Errorf("No screen content after %s key", tt.name)
			}
		})
	}

	// Quit less
	h.SendCommand("q")
	time.Sleep(200 * time.Millisecond)
}
