package pty

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/creack/pty"
)

// Spawner handles PTY creation and management.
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
