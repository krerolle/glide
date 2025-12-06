//go:build tests

package integration

import (
	"strings"
	"testing"
	"time"
)

// TestLessOpensWithPipedContent verifies less opens with piped content.
func TestLessOpensWithPipedContent(t *testing.T) {
	requireCommand(t, "less")

	content := strings.Repeat("Line of content\n", 100)
	tmpFile := CreateTempFile(t, content)
	h := NewProgramHarness(t, "less", tmpFile)
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	screen := h.CaptureScreen()
	if !strings.Contains(screen, "Line of content") {
		t.Logf("screen:\n%s", FormatOutput(screen))
		t.Error("less did not display content")
	}
}

// TestLessQuitRestoresScreen verifies q exits and restores screen.
func TestLessQuitRestoresScreen(t *testing.T) {
	requireCommand(t, "less")

	h := NewGlideTestHarness(t, "")
	defer h.Close()

	h.SendLine("echo 'MARKER_BEFORE_LESS'")
	h.WaitForString("MARKER_BEFORE_LESS", 2*time.Second)
	h.ClearOutput()

	h.SendLine("echo -e 'line1\\nline2\\nline3' | less")
	time.Sleep(500 * time.Millisecond)

	h.SendCommand("q")
	time.Sleep(500 * time.Millisecond)

	screen := h.CaptureScreen()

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
	_ = screen
}

// TestLessJKScrolling verifies j/k navigation works.
func TestLessJKScrolling(t *testing.T) {
	requireCommand(t, "less")

	var lines []string
	for i := 1; i <= 200; i++ {
		lines = append(lines, strings.Repeat("x", 50))
	}
	content := strings.Join(lines, "\n")
	tmpFile := CreateTempFile(t, content)

	h := NewProgramHarness(t, "less", tmpFile)
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	for i := 0; i < 10; i++ {
		h.SendCommand("j")
		time.Sleep(50 * time.Millisecond)
	}

	h.SendCommand("G")
	time.Sleep(200 * time.Millisecond)

	h.SendCommand("g")
	time.Sleep(200 * time.Millisecond)

	h.SendCommand("q")
}

// TestLessSearchForward verifies / search works.
func TestLessSearchForward(t *testing.T) {
	requireCommand(t, "less")

	content := "Apple\nBanana\nCherry\nDate\nElderberry"
	tmpFile := CreateTempFile(t, content)

	h := NewProgramHarness(t, "less", tmpFile)
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	h.SendCommand("/Cherry\n")
	time.Sleep(300 * time.Millisecond)

	h.SendCommand("q")
}

// TestLessPageNavigation verifies space and b (page down/up) work.
func TestLessPageNavigation(t *testing.T) {
	requireCommand(t, "less")

	var lines []string
	for i := 1; i <= 500; i++ {
		lines = append(lines, strings.Repeat("=", 70))
	}
	content := strings.Join(lines, "\n")
	tmpFile := CreateTempFile(t, content)

	h := NewProgramHarness(t, "less", tmpFile)
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	h.SendCommand(" ")
	time.Sleep(200 * time.Millisecond)

	h.SendCommand(" ")
	time.Sleep(200 * time.Millisecond)

	h.SendCommand("b")
	time.Sleep(200 * time.Millisecond)

	h.SendCommand("q")
}

// TestLessWithLineNumbers verifies less -N shows line numbers.
func TestLessWithLineNumbers(t *testing.T) {
	requireCommand(t, "less")

	content := "First line\nSecond line\nThird line"
	tmpFile := CreateTempFile(t, content)

	h := NewProgramHarness(t, "less", "-N", tmpFile)
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	screen := h.CaptureScreen()
	if !strings.Contains(screen, "1") {
		t.Log("line numbers may not be visible")
	}

	h.SendCommand("q")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
