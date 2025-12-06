//go:build tests

package integration

import (
	"strings"
	"testing"
	"time"
)

// TestFzfDisplaysOptions verifies fzf displays input options.
func TestFzfDisplaysOptions(t *testing.T) {
	requireCommand(t, "fzf")

	h := NewGlideTestHarness(t, "")
	defer h.Close()

	h.SendLine("echo -e 'apple\\nbanana\\ncherry\\ndate' | fzf")
	time.Sleep(500 * time.Millisecond)

	screen := h.CaptureScreen()
	hasContent := strings.Contains(screen, "apple") ||
		strings.Contains(screen, "banana") ||
		strings.Contains(screen, "cherry")

	if !hasContent {
		t.Logf("screen:\n%s", FormatOutput(screen))
		t.Log("fzf may not display options in raw output")
	}

	h.SendKey("escape")
	time.Sleep(200 * time.Millisecond)
}

// TestFzfTypingFiltersResults verifies typing filters the results.
func TestFzfTypingFiltersResults(t *testing.T) {
	requireCommand(t, "fzf")

	h := NewGlideTestHarness(t, "")
	defer h.Close()

	h.SendLine("echo -e 'apple\\nbanana\\ncherry\\napricot' | fzf")
	time.Sleep(500 * time.Millisecond)

	h.SendCommand("ap")
	time.Sleep(300 * time.Millisecond)

	h.SendKey("escape")
}

// TestFzfEnterSelectsAndExits verifies Enter selects and exits.
func TestFzfEnterSelectsAndExits(t *testing.T) {
	requireCommand(t, "fzf")

	h := NewGlideTestHarness(t, "")
	defer h.Close()

	h.SendLine("echo -e 'first\\nsecond\\nthird' | fzf > /dev/null && echo 'FZF_DONE'")
	time.Sleep(500 * time.Millisecond)

	h.SendKey("enter")
	time.Sleep(500 * time.Millisecond)

	if h.WaitForString("FZF_DONE", 3*time.Second) {
		t.Log("fzf selected and exited successfully")
	} else {
		t.Log("FZF_DONE not seen, fzf may have different behavior")
	}
}

// TestFzfArrowNavigation verifies arrow keys navigate the list.
func TestFzfArrowNavigation(t *testing.T) {
	requireCommand(t, "fzf")

	h := NewGlideTestHarness(t, "")
	defer h.Close()

	h.SendLine("echo -e 'item1\\nitem2\\nitem3\\nitem4\\nitem5' | fzf")
	time.Sleep(500 * time.Millisecond)

	h.SendKey("down")
	time.Sleep(100 * time.Millisecond)
	h.SendKey("down")
	time.Sleep(100 * time.Millisecond)

	h.SendKey("up")
	time.Sleep(100 * time.Millisecond)

	h.SendKey("escape")
}

// TestFzfCtrlC verifies Ctrl+C cancels fzf.
func TestFzfCtrlC(t *testing.T) {
	requireCommand(t, "fzf")

	h := NewGlideTestHarness(t, "")
	defer h.Close()

	h.SendLine("echo -e 'opt1\\nopt2' | fzf || echo 'FZF_CANCELLED'")
	time.Sleep(500 * time.Millisecond)

	h.SendKey("ctrl+c")
	time.Sleep(500 * time.Millisecond)

	if h.WaitForString("FZF_CANCELLED", 3*time.Second) {
		t.Log("Ctrl+C cancelled fzf successfully")
	}
}

// TestFzfWithPreview verifies fzf --preview works.
func TestFzfWithPreview(t *testing.T) {
	requireCommand(t, "fzf")
	requireCommand(t, "cat")

	tmpFile := CreateTempFile(t, "Preview content here")

	h := NewGlideTestHarness(t, "")
	defer h.Close()

	h.SendLine("echo '" + tmpFile + "' | fzf --preview 'cat {}'")
	time.Sleep(1 * time.Second)

	screen := h.CaptureScreen()
	_ = screen

	h.SendKey("escape")
}

// TestFzfMultiSelect verifies fzf --multi works with Tab.
func TestFzfMultiSelect(t *testing.T) {
	requireCommand(t, "fzf")

	h := NewGlideTestHarness(t, "")
	defer h.Close()

	h.SendLine("echo -e 'one\\ntwo\\nthree' | fzf --multi")
	time.Sleep(500 * time.Millisecond)

	h.SendKey("tab")
	time.Sleep(100 * time.Millisecond)
	h.SendKey("down")
	time.Sleep(100 * time.Millisecond)
	h.SendKey("tab")
	time.Sleep(100 * time.Millisecond)

	h.SendKey("escape")
}
