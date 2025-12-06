//go:build tests

package pty

import (
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

func TestConfigureRawMode(t *testing.T) {
	pty, err := New("/bin/sh", "/tmp")
	if err != nil {
		t.Fatalf("failed to create PTY: %v", err)
	}
	defer pty.Close()

	fd := int(pty.ptmx.Fd())
	termios, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		t.Fatalf("failed to get termios: %v", err)
	}

	if termios.Cc[unix.VMIN] != 1 {
		t.Errorf("expected VMIN=1 for immediate delivery, got %d", termios.Cc[unix.VMIN])
	}
	if termios.Cc[unix.VTIME] != 0 {
		t.Errorf("expected VTIME=0 for no timeout, got %d", termios.Cc[unix.VTIME])
	}
}

func TestConfigureRawMode_InvalidFD(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test-invalid-fd")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	err = configureRawMode(tmpFile)
	if err == nil {
		t.Error("expected error for non-PTY file descriptor")
	}
}
