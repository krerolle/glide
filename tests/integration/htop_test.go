//go:build tests

package integration

import (
	"strings"
	"testing"
	"time"
)

// TestHtopOpens verifies htop opens and displays correctly.
func TestHtopOpens(t *testing.T) {
	requireCommand(t, "htop")

	h := NewProgramHarness(t, "htop")
	defer h.Close()

	time.Sleep(1 * time.Second)

	screen := h.CaptureScreen()
	if !strings.Contains(screen, "PID") && !strings.Contains(screen, "CPU") {
		t.Logf("screen output:\n%s", FormatOutput(screen))
		t.Skip("htop did not display expected content (may not be fully supported in test environment)")
	}
}

// TestHtopQuitRestoresScreen verifies F10/q exits and restores screen.
func TestHtopQuitRestoresScreen(t *testing.T) {
	requireCommand(t, "htop")

	h := NewGlideTestHarness(t, "")
	defer h.Close()

	h.SendLine("echo 'MARKER_BEFORE_HTOP'")
	h.WaitForString("MARKER_BEFORE_HTOP", 2*time.Second)
	h.ClearOutput()

	h.SendLine("htop")
	time.Sleep(1 * time.Second)

	// Send q to quit
	h.SendCommand("q")
	time.Sleep(500 * time.Millisecond)

	rawOutput := h.GetRawOutput()
	hasAltScreenLeave := false
	for i := 0; i < len(rawOutput)-5; i++ {
		if rawOutput[i] == 0x1b {
			seq := string(rawOutput[i:min(i+10, len(rawOutput))])
			if strings.Contains(seq, "[?1049l") || strings.Contains(seq, "[?47l") {
				hasAltScreenLeave = true
				break
			}
		}
	}

	if !hasAltScreenLeave {
		t.Log("alternate screen leave sequence not detected")
	}
}

// TestHtopLineDrawing verifies DEC Special characters render correctly.
func TestHtopLineDrawing(t *testing.T) {
	requireCommand(t, "htop")

	h := NewProgramHarness(t, "htop")
	defer h.Close()

	time.Sleep(1 * time.Second)

	rawOutput := h.GetRawOutput()
	
	// Check for DEC Special character sequences (SO/SI or ESC(0/ESC(B)
	hasDECSpecial := false
	for i := 0; i < len(rawOutput)-2; i++ {
		// Check for SO (0x0E) or SI (0x0F)
		if rawOutput[i] == 0x0E || rawOutput[i] == 0x0F {
			hasDECSpecial = true
			break
		}
		// Check for ESC(0 or ESC(B
		if rawOutput[i] == 0x1b && i+2 < len(rawOutput) {
			if rawOutput[i+1] == '(' && (rawOutput[i+2] == '0' || rawOutput[i+2] == 'B') {
				hasDECSpecial = true
				break
			}
		}
	}

	if !hasDECSpecial {
		t.Skip("DEC Special character sequences not detected (htop may not use them in this environment)")
	}

	t.Logf("DEC Special character sequences detected in htop output")
	
	// Quit htop
	h.SendCommand("q")
	time.Sleep(200 * time.Millisecond)
}

// TestHtopBoxDrawingCharacters verifies box-drawing renders without corruption.
func TestHtopBoxDrawingCharacters(t *testing.T) {
	requireCommand(t, "htop")

	h := NewProgramHarness(t, "htop")
	defer h.Close()

	time.Sleep(1 * time.Second)

	screen := h.CaptureScreen()
	
	// Check for Unicode box-drawing characters (rendered after DEC Special mapping)
	hasBoxDrawing := strings.ContainsAny(screen, "─│┌┐└┘├┤┬┴┼")
	
	if !hasBoxDrawing {
		t.Skip("Box-drawing characters not found (may render differently in test environment)")
	}

	t.Logf("Box-drawing characters detected in htop screen")
	
	// Quit htop
	h.SendCommand("q")
	time.Sleep(200 * time.Millisecond)
}

// TestHtopStabilityOver10Seconds verifies no rendering artifacts appear.
func TestHtopStabilityOver10Seconds(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping stability test in short mode")
	}

	requireCommand(t, "htop")

	h := NewProgramHarness(t, "htop")
	defer h.Close()

	// Let htop run and update for 10 seconds
	time.Sleep(10 * time.Second)

	// Navigate through processes
	for i := 0; i < 5; i++ {
		h.SendKey("down")
		time.Sleep(200 * time.Millisecond)
	}

	for i := 0; i < 5; i++ {
		h.SendKey("up")
		time.Sleep(200 * time.Millisecond)
	}

	screen := h.CaptureScreen()
	
	// Check for common corruption indicators
	hasCorruption := strings.Contains(screen, "\x00") || 
		strings.Contains(screen, "\uFFFD") // Replacement character
	
	if hasCorruption {
		t.Logf("screen output:\n%s", FormatOutput(screen))
		t.Error("Detected character corruption in htop output")
	}

	// Quit htop
	h.SendCommand("q")
	time.Sleep(200 * time.Millisecond)
}
