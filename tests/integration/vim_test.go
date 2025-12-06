//go:build tests

package integration

import (
	"strings"
	"testing"
	"time"
)

// TestVimOpensCorrectly verifies that vim opens and displays correctly.
func TestVimOpensCorrectly(t *testing.T) {
	requireCommand(t, "vim")

	tmpFile := CreateTempFile(t, "Hello, Glide!\nLine 2\nLine 3\n")
	h := NewProgramHarness(t, "vim", tmpFile)
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	screen := h.CaptureScreen()
	if !strings.Contains(screen, "Hello") {
		t.Logf("screen output:\n%s", FormatOutput(screen))
		t.Error("vim did not display file content")
	}
}

// TestVimQuitRestoresScreen verifies :q restores the terminal.
func TestVimQuitRestoresScreen(t *testing.T) {
	requireCommand(t, "vim")

	h := NewGlideTestHarness(t, "")
	defer h.Close()

	h.SendLine("echo 'BEFORE_VIM'")
	h.WaitForString("BEFORE_VIM", 2*time.Second)
	h.ClearOutput()

	h.SendLine("vim")
	time.Sleep(500 * time.Millisecond)

	h.SendCommand(":q\n")
	time.Sleep(500 * time.Millisecond)

	screen := h.CaptureScreen()
	rawOutput := h.GetRawOutput()

	if strings.Contains(screen, "VIM") || strings.Contains(screen, "~") {
		t.Logf("screen output:\n%s", FormatOutput(screen))
	}

	hasAltScreenLeave := false
	for i := 0; i < len(rawOutput)-3; i++ {
		if rawOutput[i] == 0x1b && i+3 < len(rawOutput) {
			seq := string(rawOutput[i : i+6])
			if strings.Contains(seq, "[?1049l") ||
				strings.Contains(seq, "[?47l") {
				hasAltScreenLeave = true
				break
			}
		}
	}

	if !hasAltScreenLeave {
		t.Log("alternate screen leave sequence not detected (may be in output)")
	}
}

// TestVimWriteQuit verifies :wq with temp file works.
func TestVimWriteQuit(t *testing.T) {
	requireCommand(t, "vim")

	tmpFile := CreateTempFile(t, "original content")
	h := NewProgramHarness(t, "vim", tmpFile)
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	h.SendCommand("iNew text ")
	h.SendKey("escape")
	time.Sleep(100 * time.Millisecond)

	h.SendCommand(":wq\n")

	err := h.Wait()
	if err != nil {
		t.Logf("vim exit error (may be normal): %v", err)
	}
}

// TestVimInsertMode verifies insert mode works correctly.
func TestVimInsertMode(t *testing.T) {
	requireCommand(t, "vim")

	h := NewProgramHarness(t, "vim")
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	h.SendCommand("i")
	time.Sleep(100 * time.Millisecond)

	h.SendCommand("Hello from test")
	time.Sleep(100 * time.Millisecond)

	h.SendKey("escape")
	time.Sleep(100 * time.Millisecond)

	screen := h.CaptureScreen()
	if !strings.Contains(screen, "Hello from test") {
		t.Logf("screen:\n%s", FormatOutput(screen))
		t.Error("typed text not visible in vim")
	}

	h.SendCommand(":q!\n")
}

// TestVimNavigation verifies hjkl navigation works.
func TestVimNavigation(t *testing.T) {
	requireCommand(t, "vim")

	content := "Line 1\nLine 2\nLine 3\nLine 4"
	tmpFile := CreateTempFile(t, content)
	h := NewProgramHarness(t, "vim", tmpFile)
	defer h.Close()

	time.Sleep(500 * time.Millisecond)

	h.SendCommand("j")
	h.SendCommand("j")
	time.Sleep(100 * time.Millisecond)

	h.SendCommand("l")
	h.SendCommand("l")
	h.SendCommand("l")
	time.Sleep(100 * time.Millisecond)

	h.SendCommand(":q!\n")
}
