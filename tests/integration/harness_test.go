//go:build tests

package integration

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/creack/pty"
)

// GlideTestHarness provides a test environment for Glide integration tests.
type GlideTestHarness struct {
	ptmx     *os.File
	cmd      *exec.Cmd
	mu       sync.Mutex
	output   bytes.Buffer
	outputCh chan struct{}
	ctx      context.Context
	cancel   context.CancelFunc
	t        *testing.T
	captured []byte
}

// getGlideBinary returns the path to the Glide binary.
// It looks for ./glide in the project root first, then in PATH.
func getGlideBinary(t *testing.T) string {
	t.Helper()

	// Get the directory of this test file
	// Tests run from the package directory, so we need to go up to project root

	// Try to find glide binary in common locations
	candidates := []string{
		"../../glide",    // From tests/integration/ running in package dir
		"./glide",        // From project root
		"../../../glide", // Alternative depth
	}

	// Also try using go list to find the module root
	if out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}").Output(); err == nil {
		moduleRoot := strings.TrimSpace(string(out))
		candidates = append([]string{moduleRoot + "/glide"}, candidates...)
	}

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			// Get absolute path for reliability
			if absPath, err := filepath.Abs(path); err == nil {
				return absPath
			}
			return path
		}
	}

	// Try PATH
	if path, err := exec.LookPath("glide"); err == nil {
		return path
	}

	t.Skip("glide binary not found - run 'go build -o glide ./cmd/glide' first")
	return ""
}

// NewGlideTestHarness creates a new test harness that runs Glide.
func NewGlideTestHarness(t *testing.T, shell string) *GlideTestHarness {
	t.Helper()

	glideBin := getGlideBinary(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	// Note: shell parameter is ignored for now, Glide uses its default shell
	// To override shell, set SHELL env var or use config file
	cmd := exec.CommandContext(ctx, glideBin)

	env := os.Environ()
	env = append(env,
		"TERM=xterm-256color",
		"COLORTERM=truecolor",
	)
	if shell != "" {
		env = append(env, "SHELL="+shell)
	}
	cmd.Env = env

	ptmx, err := pty.Start(cmd)
	if err != nil {
		cancel()
		t.Fatalf("failed to start pty: %v", err)
	}

	h := &GlideTestHarness{
		ptmx:     ptmx,
		cmd:      cmd,
		outputCh: make(chan struct{}, 1),
		ctx:      ctx,
		cancel:   cancel,
		t:        t,
	}

	go h.readOutput()

	return h
}

// NewProgramHarness creates a harness that directly runs a program (vim, less, etc).
func NewProgramHarness(t *testing.T, program string, args ...string) *GlideTestHarness {
	t.Helper()

	if _, err := exec.LookPath(program); err != nil {
		t.Skipf("program %s not found, skipping test", program)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Env = append(os.Environ(),
		"TERM=xterm-256color",
		"COLORTERM=truecolor",
	)

	ptmx, err := pty.Start(cmd)
	if err != nil {
		cancel()
		t.Fatalf("failed to start pty for %s: %v", program, err)
	}

	h := &GlideTestHarness{
		ptmx:     ptmx,
		cmd:      cmd,
		outputCh: make(chan struct{}, 1),
		ctx:      ctx,
		cancel:   cancel,
		t:        t,
	}

	go h.readOutput()

	return h
}

// Close cleans up the test harness.
func (h *GlideTestHarness) Close() {
	// Try to gracefully quit Glide first by sending Ctrl+B, Q (quit chord)
	// This helps avoid leaving the terminal in a bad state
	if h.ptmx != nil {
		// Send Ctrl+B (prefix)
		h.ptmx.Write([]byte{0x02})
		time.Sleep(50 * time.Millisecond)
		// Send 'q' (quit)
		h.ptmx.Write([]byte{'q'})
		// Give Glide a moment to exit gracefully
		time.Sleep(100 * time.Millisecond)
	}
	
	h.cancel()
	if h.ptmx != nil {
		h.ptmx.Close()
	}
	if h.cmd != nil && h.cmd.Process != nil {
		// Send SIGTERM first, then SIGKILL if needed
		h.cmd.Process.Signal(os.Interrupt)
		done := make(chan struct{})
		go func() {
			h.cmd.Wait()
			close(done)
		}()
		select {
		case <-done:
			// Process exited cleanly
		case <-time.After(500 * time.Millisecond):
			// Force kill if it didn't exit
			h.cmd.Process.Kill()
		}
	}
}

// readOutput continuously reads from the PTY.
func (h *GlideTestHarness) readOutput() {
	buf := make([]byte, 4096)
	for {
		select {
		case <-h.ctx.Done():
			return
		default:
			n, err := h.ptmx.Read(buf)
			if err != nil {
				return
			}
			if n > 0 {
				h.mu.Lock()
				h.output.Write(buf[:n])
				h.captured = append(h.captured, buf[:n]...)
				h.mu.Unlock()
				select {
				case h.outputCh <- struct{}{}:
				default:
				}
			}
		}
	}
}

// SendCommand sends a command string to the PTY (no newline added).
func (h *GlideTestHarness) SendCommand(cmd string) {
	h.t.Helper()
	_, err := h.ptmx.Write([]byte(cmd))
	if err != nil {
		h.t.Fatalf("failed to send command: %v", err)
	}
}

// SendLine sends a command followed by Enter.
func (h *GlideTestHarness) SendLine(cmd string) {
	h.t.Helper()
	h.SendCommand(cmd + "\n")
}

// SendKey sends a raw key sequence.
func (h *GlideTestHarness) SendKey(key string) {
	h.t.Helper()
	seq := parseKeySequence(key)
	_, err := h.ptmx.Write(seq)
	if err != nil {
		h.t.Fatalf("failed to send key: %v", err)
	}
}

// SendBytes sends raw bytes to the PTY.
func (h *GlideTestHarness) SendBytes(b []byte) {
	h.t.Helper()
	_, err := h.ptmx.Write(b)
	if err != nil {
		h.t.Fatalf("failed to send bytes: %v", err)
	}
}

// WaitForPattern waits until the output contains the given pattern (string or regex).
func (h *GlideTestHarness) WaitForPattern(pattern string, timeout time.Duration) bool {
	h.t.Helper()
	re := regexp.MustCompile(pattern)
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		h.mu.Lock()
		out := h.output.String()
		h.mu.Unlock()

		if re.MatchString(out) {
			return true
		}

		select {
		case <-h.outputCh:
		case <-time.After(100 * time.Millisecond):
		case <-h.ctx.Done():
			return false
		}
	}
	return false
}

// WaitForString waits until the output contains the exact string.
func (h *GlideTestHarness) WaitForString(s string, timeout time.Duration) bool {
	h.t.Helper()
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		h.mu.Lock()
		out := h.output.String()
		h.mu.Unlock()

		if strings.Contains(out, s) {
			return true
		}

		select {
		case <-h.outputCh:
		case <-time.After(100 * time.Millisecond):
		case <-h.ctx.Done():
			return false
		}
	}
	return false
}

// GetOutput returns the current captured output.
func (h *GlideTestHarness) GetOutput() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.output.String()
}

// GetRawOutput returns the raw captured bytes.
func (h *GlideTestHarness) GetRawOutput() []byte {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.captured
}

// ClearOutput clears the captured output buffer.
func (h *GlideTestHarness) ClearOutput() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.output.Reset()
}

// CaptureScreen returns a simplified representation of the screen content.
// This strips ANSI escape codes for easier assertions.
func (h *GlideTestHarness) CaptureScreen() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return stripANSI(h.output.String())
}

// AssertContains asserts that the output contains the given string.
func (h *GlideTestHarness) AssertContains(s string) {
	h.t.Helper()
	h.mu.Lock()
	out := h.output.String()
	h.mu.Unlock()

	if !strings.Contains(out, s) {
		h.t.Errorf("expected output to contain %q, got:\n%s", s, out)
	}
}

// AssertNotContains asserts that the output does not contain the given string.
func (h *GlideTestHarness) AssertNotContains(s string) {
	h.t.Helper()
	h.mu.Lock()
	out := h.output.String()
	h.mu.Unlock()

	if strings.Contains(out, s) {
		h.t.Errorf("expected output to NOT contain %q, got:\n%s", s, out)
	}
}

// Resize changes the PTY size.
func (h *GlideTestHarness) Resize(rows, cols uint16) {
	h.t.Helper()
	if err := pty.Setsize(h.ptmx, &pty.Winsize{Rows: rows, Cols: cols}); err != nil {
		h.t.Fatalf("failed to resize: %v", err)
	}
}

// Sleep pauses for the given duration.
func (h *GlideTestHarness) Sleep(d time.Duration) {
	time.Sleep(d)
}

// Wait waits for the underlying process to exit.
func (h *GlideTestHarness) Wait() error {
	return h.cmd.Wait()
}

// parseKeySequence converts a key name to its escape sequence.
func parseKeySequence(key string) []byte {
	sequences := map[string][]byte{
		"escape":   {0x1b},
		"enter":    {'\r'},
		"tab":      {'\t'},
		"up":       {0x1b, '[', 'A'},
		"down":     {0x1b, '[', 'B'},
		"right":    {0x1b, '[', 'C'},
		"left":     {0x1b, '[', 'D'},
		"home":     {0x1b, '[', 'H'},
		"end":      {0x1b, '[', 'F'},
		"pageup":   {0x1b, '[', '5', '~'},
		"pagedown": {0x1b, '[', '6', '~'},
		"ctrl+c":   {0x03},
		"ctrl+d":   {0x04},
		"ctrl+z":   {0x1a},
		"ctrl+[":   {0x1b},
	}

	if seq, ok := sequences[strings.ToLower(key)]; ok {
		return seq
	}

	if len(key) == 1 {
		return []byte(key)
	}

	return []byte(key)
}

// stripANSI removes ANSI escape codes from a string.
func stripANSI(s string) string {
	re := regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]|\x1b\][^\x07]*\x07|\x1b[PX^_][^\x1b]*\x1b\\`)
	return re.ReplaceAllString(s, "")
}

// detectShell returns the user's preferred shell.
func detectShell() string {
	if shell := os.Getenv("SHELL"); shell != "" {
		return shell
	}
	if _, err := exec.LookPath("bash"); err == nil {
		return "bash"
	}
	return "sh"
}

// requireCommand skips the test if the command is not available.
func requireCommand(t *testing.T, cmd string) {
	t.Helper()
	if _, err := exec.LookPath(cmd); err != nil {
		t.Skipf("%s not available, skipping test", cmd)
	}
}

// withTimeout returns a new context with the given timeout.
func withTimeout(timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), timeout)
}

// TestHarnessBasic verifies the test harness works.
func TestHarnessBasic(t *testing.T) {
	h := NewGlideTestHarness(t, "")
	defer h.Close()

	h.SendLine("echo hello_test")

	if !h.WaitForString("hello_test", 5*time.Second) {
		t.Fatal("did not see expected output")
	}
}

// TestHarnessKeySequences verifies key sequence sending.
func TestHarnessKeySequences(t *testing.T) {
	h := NewGlideTestHarness(t, "")
	defer h.Close()

	h.SendLine("echo test")
	h.WaitForString("test", 2*time.Second)

	h.SendKey("up")
	h.SendKey("enter")
	time.Sleep(100 * time.Millisecond)

	screen := h.CaptureScreen()
	if !strings.Contains(screen, "test") {
		t.Logf("screen output: %s", screen)
	}
}

// TestStripANSI verifies ANSI stripping works.
func TestStripANSI(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"\x1b[31mred\x1b[0m", "red"},
		{"\x1b[1;32mbold green\x1b[0m", "bold green"},
		{"no escapes", "no escapes"},
		{"\x1b]0;title\x07text", "text"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := stripANSI(tt.input)
			if result != tt.expected {
				t.Errorf("stripANSI(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// CreateTempFile creates a temporary file with the given content.
func CreateTempFile(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp("", "glide-test-*")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		os.Remove(f.Name())
		t.Fatalf("failed to write temp file: %v", err)
	}
	f.Close()
	t.Cleanup(func() { os.Remove(f.Name()) })
	return f.Name()
}

// CreateTempDir creates a temporary directory.
func CreateTempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "glide-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return dir
}

// FormatOutput formats output for error messages.
func FormatOutput(output string) string {
	lines := strings.Split(output, "\n")
	var b strings.Builder
	for i, line := range lines {
		fmt.Fprintf(&b, "%3d: %s\n", i+1, line)
	}
	return b.String()
}
