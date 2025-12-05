package pty

import (
	"bufio"
	"context"
	"io"
	"os"
	"sync"
)

// Shell represents a running shell process with its PTY.
type Shell struct {
	ptmx   *os.File
	closer io.Closer

	mu       sync.RWMutex
	running  bool
	exitCode int

	cancel context.CancelFunc
}

// NewShell creates a new shell using the given spawner.
func NewShell(spawner *Spawner, shellPath string, cwd string) (*Shell, error) {
	ptmx, closer, err := spawner.Spawn(shellPath, cwd)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())

	shell := &Shell{
		ptmx:    ptmx,
		closer:  closer,
		running: true,
		cancel:  cancel,
	}

	go shell.waitForExit(ctx)

	return shell, nil
}

// PTY returns the PTY file descriptor.
func (s *Shell) PTY() *os.File {
	return s.ptmx
}

// Write sends input to the shell.
func (s *Shell) Write(p []byte) (int, error) {
	s.mu.RLock()
	if !s.running {
		s.mu.RUnlock()
		return 0, io.EOF
	}
	s.mu.RUnlock()

	return s.ptmx.Write(p)
}

// Read reads output from the shell.
func (s *Shell) Read(p []byte) (int, error) {
	return s.ptmx.Read(p)
}

// Resize updates the terminal size.
func (s *Shell) Resize(cols, rows int) error {
	spawner := NewSpawner()
	return spawner.Resize(s.ptmx, cols, rows)
}

// Running returns whether the shell is still running.
func (s *Shell) Running() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

// ExitCode returns the shell's exit code (0 if still running).
func (s *Shell) ExitCode() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.exitCode
}

// Close terminates the shell and cleans up resources.
func (s *Shell) Close() error {
	s.cancel()

	s.mu.Lock()
	s.running = false
	s.mu.Unlock()

	return s.closer.Close()
}

// waitForExit monitors the shell process for termination.
func (s *Shell) waitForExit(ctx context.Context) {
	reader := bufio.NewReader(s.ptmx)

	for {
		select {
		case <-ctx.Done():
			return
		default:
			_, err := reader.ReadByte()
			if err != nil {
				s.mu.Lock()
				s.running = false
				s.mu.Unlock()
				return
			}
			_ = reader.UnreadByte()

			buf := make([]byte, 4096)
			_, err = s.ptmx.Read(buf)
			if err != nil {
				s.mu.Lock()
				s.running = false
				s.mu.Unlock()
				return
			}
		}
	}
}

// OutputReader returns a channel that receives shell output.
func (s *Shell) OutputReader(ctx context.Context) <-chan []byte {
	ch := make(chan []byte, 100)

	go func() {
		defer close(ch)

		buf := make([]byte, 4096)
		for {
			select {
			case <-ctx.Done():
				return
			default:
				n, err := s.ptmx.Read(buf)
				if err != nil {
					return
				}
				if n > 0 {
					data := make([]byte, n)
					copy(data, buf[:n])
					select {
					case ch <- data:
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}()

	return ch
}
