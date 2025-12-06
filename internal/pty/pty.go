package pty

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"
)

// PTY wraps a pseudo-terminal for shell interaction.
type PTY struct {
	cmd      *exec.Cmd
	ptmx     *os.File
	mu       sync.Mutex
	exited   chan struct{}
	exitCode int
	closed   bool
	pgid     bool // true if process group was set
}

// Options configures PTY creation.
type Options struct {
	Shell    string // Shell command to run
	CWD      string // Working directory
	TermType string // TERM environment variable (default: xterm-256color)
	TabID    string // Tab ID for GLIDE_TAB environment variable
}

// New creates a new PTY running the specified shell in the given directory.
func New(shell string, cwd string) (*PTY, error) {
	return NewWithOptions(Options{
		Shell: shell,
		CWD:   cwd,
	})
}

// NewWithOptions creates a new PTY with the specified options.
func NewWithOptions(opts Options) (*PTY, error) {
	cwd := opts.CWD
	if cwd == "" {
		var err error
		cwd, err = os.Getwd()
		if err != nil {
			cwd = os.Getenv("HOME")
		}
	}

	termType := opts.TermType
	if termType == "" {
		termType = "xterm-256color"
	}

	env := append(os.Environ(),
		"TERM="+termType,
		"COLORTERM=truecolor",
		"GLIDE=1",
	)
	if opts.TabID != "" {
		env = append(env, "GLIDE_TAB="+opts.TabID)
	}

	cmd := exec.Command(opts.Shell)
	cmd.Dir = cwd
	cmd.Env = env

	// Try to set up process group for signal handling
	// This may fail in sandboxed environments (VS Code, containers)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	ptmx, err := pty.Start(cmd)
	if err != nil {
		// Retry without Setpgid if it failed
		cmd = exec.Command(opts.Shell)
		cmd.Dir = cwd
		cmd.Env = env
		// No SysProcAttr this time
		ptmx, err = pty.Start(cmd)
		if err != nil {
			return nil, fmt.Errorf("failed to start PTY: %w", err)
		}
	}

	// Configure PTY for immediate input delivery (no buffering delay)
	// This fixes fzf Ctrl+R delay by eliminating VTIME timeout
	if err := configureRawMode(ptmx); err != nil {
		// Non-fatal: log but continue (degraded performance but functional)
		fmt.Fprintf(os.Stderr, "Warning: failed to configure PTY raw mode: %v\n", err)
	}

	p := &PTY{
		cmd:      cmd,
		ptmx:     ptmx,
		exited:   make(chan struct{}),
		exitCode: -1,
		pgid:     cmd.SysProcAttr != nil && cmd.SysProcAttr.Setpgid,
	}

	// Start goroutine to wait for process exit
	go p.waitForExit()

	return p, nil
}

// Read reads from the PTY.
func (p *PTY) Read(b []byte) (int, error) {
	return p.ptmx.Read(b)
}

// Write writes to the PTY.
func (p *PTY) Write(b []byte) (int, error) {
	return p.ptmx.Write(b)
}

// waitForExit monitors the process and signals when it exits.
func (p *PTY) waitForExit() {
	if p.cmd == nil || p.cmd.Process == nil {
		return
	}

	state, _ := p.cmd.Process.Wait()
	p.mu.Lock()
	if state != nil {
		p.exitCode = state.ExitCode()
	}
	close(p.exited)
	p.mu.Unlock()
}

// Wait blocks until the process exits.
func (p *PTY) Wait() {
	<-p.exited
}

// Exited returns a channel that is closed when the process exits.
func (p *PTY) Exited() <-chan struct{} {
	return p.exited
}

// ExitCode returns the process exit code, or -1 if not yet exited.
func (p *PTY) ExitCode() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.exitCode
}

// Close terminates the shell process and closes the PTY.
func (p *PTY) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	p.mu.Unlock()

	return p.GracefulClose()
}

// GracefulClose terminates the process gracefully: SIGHUP → SIGTERM → SIGKILL.
func (p *PTY) GracefulClose() error {
	var errs []error

	if p.cmd != nil && p.cmd.Process != nil {
		// Try SIGHUP first (graceful)
		_ = p.cmd.Process.Signal(syscall.SIGHUP)

		// Wait a bit for graceful exit
		select {
		case <-p.exited:
			// Process exited gracefully
		case <-time.After(200 * time.Millisecond):
			// Try SIGTERM
			_ = p.cmd.Process.Signal(syscall.SIGTERM)

			select {
			case <-p.exited:
				// Process exited
			case <-time.After(300 * time.Millisecond):
				// Force kill
				if err := p.cmd.Process.Kill(); err != nil {
					errs = append(errs, fmt.Errorf("failed to kill process: %w", err))
				}
			}
		}
	}

	if p.ptmx != nil {
		if err := p.ptmx.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close PTY: %w", err))
		}
	}

	if len(errs) > 0 {
		return errs[0]
	}

	return nil
}

// Resize updates the PTY window size.
func (p *PTY) Resize(rows, cols uint16) error {
	size := &pty.Winsize{
		Cols: cols,
		Rows: rows,
	}

	if err := pty.Setsize(p.ptmx, size); err != nil {
		return fmt.Errorf("failed to resize PTY: %w", err)
	}

	return nil
}

// configureRawMode sets PTY to raw mode with immediate input delivery.
// Sets VMIN=1, VTIME=0 to eliminate read timeout delays that affect fzf.
func configureRawMode(ptmx *os.File) error {
	fd := int(ptmx.Fd())

	// Get current terminal attributes
	termios, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		return fmt.Errorf("failed to get termios: %w", err)
	}

	// Set raw mode with immediate delivery:
	// - VMIN=1: Return as soon as 1 byte is available
	// - VTIME=0: No inter-character timeout
	// This eliminates the delay fzf experiences waiting for input
	termios.Cc[unix.VMIN] = 1
	termios.Cc[unix.VTIME] = 0

	// Apply settings immediately (TCSANOW)
	if err := unix.IoctlSetTermios(fd, unix.TCSETS, termios); err != nil {
		return fmt.Errorf("failed to set termios: %w", err)
	}

	return nil
}


// Spawner handles PTY creation and management.
// Deprecated: Use New() directly instead.
type Spawner struct{}

// NewSpawner creates a new PTY spawner.
func NewSpawner() *Spawner {
	return &Spawner{}
}

// Spawn creates a new shell process with a PTY.
// Returns the PTY file and a closer to clean up resources.
func (s *Spawner) Spawn(shell string, cwd string) (*os.File, io.Closer, error) {
	cmd := exec.Command(shell)
	cmd.Dir = cwd
	cmd.Env = os.Environ()

	ptmx, err := pty.Start(cmd)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to start PTY: %w", err)
	}

	closer := &processCloser{
		cmd:  cmd,
		ptmx: ptmx,
	}

	return ptmx, closer, nil
}

// Resize updates the PTY window size.
func (s *Spawner) Resize(ptmx *os.File, cols, rows int) error {
	size := &pty.Winsize{
		Cols: uint16(cols),
		Rows: uint16(rows),
	}

	if err := pty.Setsize(ptmx, size); err != nil {
		return fmt.Errorf("failed to resize PTY: %w", err)
	}

	return nil
}

// processCloser handles cleanup of PTY and shell process.
type processCloser struct {
	cmd  *exec.Cmd
	ptmx *os.File
}

// Close terminates the shell process and closes the PTY.
func (pc *processCloser) Close() error {
	var errs []error

	if pc.cmd != nil && pc.cmd.Process != nil {
		if err := pc.cmd.Process.Kill(); err != nil {
			errs = append(errs, fmt.Errorf("failed to kill process: %w", err))
		}
		_, _ = pc.cmd.Process.Wait()
	}

	if pc.ptmx != nil {
		if err := pc.ptmx.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close PTY: %w", err))
		}
	}

	if len(errs) > 0 {
		return errs[0]
	}

	return nil
}
