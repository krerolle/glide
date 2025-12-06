//go:build tests

package integration

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestLessAlternateScreenInitialization tests if less properly enters alternate screen.
func TestLessAlternateScreenInitialization(t *testing.T) {
	requireCommand(t, "less")

	var lines []string
	for i := 1; i <= 100; i++ {
		lines = append(lines, fmt.Sprintf("Line %d: %s", i, strings.Repeat("x", 50)))
	}
	content := strings.Join(lines, "\n")
	tmpFile := CreateTempFile(t, content)

	h := NewProgramHarness(t, "less", tmpFile)
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	rawOutput := h.GetRawOutput()
	t.Logf("Initial output length: %d bytes", len(rawOutput))

	// Check for alternate screen sequence: CSI ? 1049 h
	hasAltScreen := false
	hasAltScreenOld := false
	for i := 0; i < len(rawOutput)-7; i++ {
		if rawOutput[i] == 0x1b && rawOutput[i+1] == '[' && rawOutput[i+2] == '?' {
			seq := string(rawOutput[i : min(i+15, len(rawOutput))])
			if strings.Contains(seq, "1049h") || strings.Contains(seq, "?1049h") {
				hasAltScreen = true
				t.Logf("Found alternate screen sequence: %q", seq[:min(15, len(seq))])
			}
			if strings.Contains(seq, "47h") || strings.Contains(seq, "?47h") {
				hasAltScreenOld = true
				t.Logf("Found old alternate screen sequence: %q", seq[:min(10, len(seq))])
			}
		}
	}

	if !hasAltScreen && !hasAltScreenOld {
		t.Error("Less did not enter alternate screen mode")
	}

	// Check if content is visible (should see "Line 1:")
	if !bytes.Contains(rawOutput, []byte("Line 1:")) {
		t.Error("Line 1 content not found in output")
	} else {
		t.Log("✓ Line 1 visible")
	}

	h.SendCommand("q")
	time.Sleep(200 * time.Millisecond)
}

// TestLessBasicKeyInput tests if less receives basic character input.
func TestLessBasicKeyInput(t *testing.T) {
	requireCommand(t, "less")

	var lines []string
	for i := 1; i <= 100; i++ {
		lines = append(lines, fmt.Sprintf("Line %d", i))
	}
	content := strings.Join(lines, "\n")
	tmpFile := CreateTempFile(t, content)

	h := NewProgramHarness(t, "less", tmpFile)
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	// Clear output buffer
	_ = h.GetRawOutput()

	// Test 'j' (down one line) - this is a less command, not a terminal sequence
	t.Log("Testing 'j' key (less command to go down)...")
	h.SendCommand("j")
	time.Sleep(300 * time.Millisecond)

	output1 := h.GetRawOutput()
	t.Logf("After 'j': received %d bytes", len(output1))
	
	// After pressing 'j', less should scroll down and we should see Line 2
	if bytes.Contains(output1, []byte("Line 2")) {
		t.Log("✓ 'j' command worked - screen updated")
	} else {
		t.Error("✗ 'j' command did not update screen")
		t.Logf("Output sample: %q", string(output1[:min(500, len(output1))]))
	}

	// Test 'k' (up one line)
	t.Log("Testing 'k' key (less command to go up)...")
	h.SendCommand("k")
	time.Sleep(300 * time.Millisecond)

	output2 := h.GetRawOutput()
	t.Logf("After 'k': received %d bytes", len(output2))
	
	if len(output2) > 0 {
		t.Log("✓ 'k' command triggered output")
	} else {
		t.Error("✗ 'k' command produced no output")
	}

	h.SendCommand("q")
	time.Sleep(200 * time.Millisecond)
}

// TestLessArrowKeySequences tests if arrow keys are sent and if less responds.
func TestLessArrowKeySequences(t *testing.T) {
	requireCommand(t, "less")

	var lines []string
	for i := 1; i <= 100; i++ {
		lines = append(lines, fmt.Sprintf("Line %d", i))
	}
	content := strings.Join(lines, "\n")
	tmpFile := CreateTempFile(t, content)

	h := NewProgramHarness(t, "less", tmpFile)
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	// First, scroll down with 'j' to have content to scroll back up
	t.Log("Scrolling down with 'j' first...")
	for i := 0; i < 5; i++ {
		h.SendCommand("j")
		time.Sleep(100 * time.Millisecond)
	}

	_ = h.GetRawOutput() // Clear buffer

	// Now test up arrow
	t.Log("Testing UP arrow key...")
	h.SendKey("up")
	time.Sleep(300 * time.Millisecond)

	outputUp := h.GetRawOutput()
	t.Logf("After UP arrow: received %d bytes", len(outputUp))
	
	if len(outputUp) > 0 {
		t.Log("✓ UP arrow triggered output")
	} else {
		t.Error("✗ UP arrow produced no output - less may not be receiving it")
	}

	// Test down arrow
	t.Log("Testing DOWN arrow key...")
	h.SendKey("down")
	time.Sleep(300 * time.Millisecond)

	outputDown := h.GetRawOutput()
	t.Logf("After DOWN arrow: received %d bytes", len(outputDown))
	
	if len(outputDown) > 0 {
		t.Log("✓ DOWN arrow triggered output")
	} else {
		t.Error("✗ DOWN arrow produced no output")
	}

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
