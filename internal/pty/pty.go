package pty

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/creack/pty"
)

// PTY wraps a pseudo-terminal for shell interaction.
type PTY struct {
	cmd  *exec.Cmd
	ptmx *os.File
}

// New creates a new PTY running the specified shell in the given directory.
func New(shell string, cwd string) (*PTY, error) {
	if cwd == "" {
		var err error
		cwd, err = os.Getwd()
		if err != nil {
			cwd = os.Getenv("HOME")
		}
	}

	cmd := exec.Command(shell)
	cmd.Dir = cwd
	cmd.Env = os.Environ()

	ptmx, err := pty.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("failed to start PTY: %w", err)
	}

	return &PTY{
		cmd:  cmd,
		ptmx: ptmx,
	}, nil
}

// Read reads from the PTY.
func (p *PTY) Read(b []byte) (int, error) {
	return p.ptmx.Read(b)
}

// Write writes to the PTY.
func (p *PTY) Write(b []byte) (int, error) {
	return p.ptmx.Write(b)
}

// Close terminates the shell process and closes the PTY.
func (p *PTY) Close() error {
	var errs []error

	if p.cmd != nil && p.cmd.Process != nil {
		if err := p.cmd.Process.Kill(); err != nil {
			errs = append(errs, fmt.Errorf("failed to kill process: %w", err))
		}
		_, _ = p.cmd.Process.Wait()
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
