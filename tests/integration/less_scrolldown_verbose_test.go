//go:build tests

package integration

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func TestLessScrollDownVerbose(t *testing.T) {
	// Create test file with 100 numbered lines
	testFile := "/tmp/test_less_scroll_verbose.txt"
	content := ""
	for i := 1; i <= 100; i++ {
		content += fmt.Sprintf("Line %03d - This is test content for debugging scroll\n", i)
	}
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	defer os.Remove(testFile)

	sim := createSimulator(t, 80, 25)
	defer sim.Cleanup()

	// Launch less
	sim.SendKeys("less " + testFile + "\n")
	time.Sleep(500 * time.Millisecond)

	// Capture initial screen state
	t.Log("=== Initial screen state ===")
	captureAndLogScreen(t, sim, "Initial")

	// Press 'd' (scroll down half page) multiple times
	for iteration := 1; iteration <= 3; iteration++ {
		t.Logf("=== Pressing 'd' (iteration %d) ===", iteration)
		sim.SendKeys("d")
		time.Sleep(300 * time.Millisecond)

		captureAndLogScreen(t, sim, fmt.Sprintf("After 'd' #%d", iteration))
	}

	// Press 'u' (scroll up half page) to test reverse
	t.Log("=== Pressing 'u' (scroll up) ===")
	sim.SendKeys("u")
	time.Sleep(300 * time.Millisecond)
	captureAndLogScreen(t, sim, "After 'u'")

	// Quit less
	sim.SendKeys("q")
	time.Sleep(200 * time.Millisecond)
}

func captureAndLogScreen(t *testing.T, sim *Simulator, label string) {
	t.Logf("\n--- %s ---", label)

	// Capture first 10 lines
	for row := 0; row < 10; row++ {
		var line string
		for col := 0; col < 60; col++ {
			r, _, _, _ := sim.gui.screen.GetContent(col, row)
			if r == 0 || r == tcell.RuneDEL {
				r = ' '
			}
			line += string(r)
		}
		t.Logf("Row %02d: %s", row, line)
	}
}
